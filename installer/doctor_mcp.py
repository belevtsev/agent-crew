"""Optional native MCP status checks embedded in the standalone installer."""

import json
import os
import re
import select
import signal
import subprocess
import tempfile
import time


def _mcp_lines(stream, deadline):
    # A single Codex JSON line can contain the entire tool catalog. Bound
    # bytes and elapsed time even when a client never writes a newline.
    budget = 8 * 1024 * 1024
    line = bytearray()
    while True:
        left = deadline - time.monotonic()
        if left <= 0 or not select.select([stream], [], [], left)[0]:
            raise TimeoutError
        chunk = os.read(stream.fileno(), 65536)
        if not chunk:
            if line:
                yield line.decode().strip()
            return
        budget -= len(chunk)
        if budget < 0:
            raise ValueError
        for part in chunk.splitlines(keepends=True):
            line.extend(part)
            if part.endswith(b"\n"):
                yield line.decode().strip()
                line.clear()


def _codex_mcp(stdin, lines, cwd):
    def rpc(number, method, params):
        request = {"method": method, "params": params}
        if number:
            request["id"] = number
        stdin.write(json.dumps(request).encode() + b"\n")
        stdin.flush()
        if number:
            for line in lines:
                reply = json.loads(line)
                if not isinstance(reply, dict):
                    raise ValueError
                if "method" in reply and "id" not in reply:
                    continue  # Notifications only. Never answer approval requests.
                if (type(reply.get("id")) is not int or reply["id"] != number
                        or "error" in reply or "method" in reply
                        or not isinstance(reply.get("result"), dict)):
                    raise ValueError
                return reply["result"]
            raise ValueError

    rpc(1, "initialize", {"clientInfo": {"name": "agents_doctor", "version": "1"}})
    rpc(0, "initialized", {})
    # Without a thread, runtimeStatus can be null even for a failed server.
    # Start an ephemeral runtime only. Never start a turn or call a tool.
    thread = rpc(2, "thread/start", {
        "cwd": cwd, "ephemeral": True, "sandbox": "read-only", "approvalPolicy": "never",
    }).get("thread")
    thread_id = thread.get("id") if isinstance(thread, dict) else None
    if not isinstance(thread_id, str) or not 0 < len(thread_id) <= 128:
        raise ValueError
    response = rpc(3, "mcpServerStatus/list", {"threadId": thread_id, "detail": "toolsAndAuthOnly"})
    servers = response.get("data")
    if not isinstance(servers, list):
        raise ValueError
    statuses = []
    for item in servers[:256]:
        if not isinstance(item, dict) or not isinstance(item.get("name"), str):
            raise ValueError
        state, auth = item.get("runtimeStatus"), item.get("authStatus")
        if state != "disabled":
            if state == "authenticationRequired" or auth == "notLoggedIn":
                state = "auth"
            elif item.get("toolsError") is not None:
                state = "failed"
            elif (auth not in ("oAuth", "bearerToken", "unsupported", "unknown")
                  or not isinstance(item.get("tools"), dict) or not item["name"]):
                state = None
        statuses.append((item["name"], state))
    return statuses, response.get("nextCursor") is not None or len(servers) > 256


def _claude_mcp(lines):
    statuses = []
    empty = False
    for line in lines:
        if not line or line.startswith("Checking MCP server health"):
            continue
        if line.startswith("No MCP servers configured."):
            empty = True
            continue
        if len(statuses) >= 256:
            return statuses, True
        name, _, details = line.partition(": ")
        # The last marker starts the status. A reason after it can contain " - " as well.
        match = re.fullmatch(r".+ - ([✓✔⚠✗✘⏸⊘!-])\ufe0f? (.+)", details)
        marker, status = match.groups() if match else ("", "")
        status = status.strip().casefold()
        if marker and marker in "✓✔":
            state = "connected" if status == "connected" else None
        else:
            # The client appends reasons and hints to these labels.
            state = next((state for label, state in (
                ("needs authentication", "auth"), ("failed to connect", "failed"),
                ("disabled", "disabled"), ("pending approval", "pending"),
                ("not checked (folder not trusted", "untrusted"),
            ) if status.startswith(label)), None)
        statuses.append((name, state))
    if not statuses and not empty:
        raise ValueError
    return statuses, False


def _native_mcp(client, cwd):
    codex = client == "codex"
    command = ["codex", "app-server", "--listen", "stdio://"] if codex else ["claude", "mcp", "list"]
    deadline = time.monotonic() + 20
    with subprocess.Popen(
        command, cwd=cwd, env=dict(os.environ, PWD=cwd, NO_COLOR="1"),
        stdin=subprocess.PIPE if codex else subprocess.DEVNULL,
        stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, start_new_session=True,
    ) as process:
        try:
            lines = _mcp_lines(process.stdout, deadline)
            if codex:
                result = _codex_mcp(process.stdin, lines, cwd)
                process.stdin.close()
            else:
                result = _claude_mcp(lines)
            for _ in lines:
                pass
            if process.wait(timeout=deadline - time.monotonic()) != 0:
                raise ValueError
            return result
        finally:
            # An interrupted cleanup could wait forever for a client that ignores SIGTERM.
            # Finish it first, then honor the signal instead of starting another client.
            interrupted = []
            for number in (signal.SIGTERM, signal.SIGHUP, signal.SIGINT):
                if signal.getsignal(number) != signal.SIG_IGN:
                    signal.signal(number, lambda signum, _frame: interrupted.append(signum))
            # Give a running client time to stop its servers. Then end whatever
            # is left in the private group, even if the client has exited.
            for sent in (signal.SIGTERM, signal.SIGKILL):
                try:
                    os.killpg(process.pid, sent)
                    process.wait(timeout=2)
                except (ProcessLookupError, PermissionError):
                    break  # Nothing is left to signal.
                except subprocess.TimeoutExpired:
                    pass
            if interrupted:
                raise SystemExit(128 + interrupted[0])


def probe_mcp(client, report, enabled_servers):
    if client not in ("codex", "claude"):
        report("INFO", "MCP_PROBE_UNSUPPORTED",
               f"Live MCP probing is only supported for Codex and Claude Code. Check MCP servers directly in {client}.")
        return
    previous = {number: signal.getsignal(number)
                for number in (signal.SIGTERM, signal.SIGHUP, signal.SIGINT)}

    def cancel(signum, _frame):
        # Unwind through the private client session's process-group cleanup.
        for number in previous:
            signal.signal(number, signal.SIG_IGN)
        raise SystemExit(128 + signum)

    try:
        for number, handler in previous.items():
            if handler != signal.SIG_IGN:
                signal.signal(number, cancel)
        with tempfile.TemporaryDirectory(dir="/tmp") as cwd:
            servers, partial = _native_mcp(client, cwd)
    except (TimeoutError, subprocess.TimeoutExpired):
        report("WARN", "MCP_TIMEOUT", "Native MCP check timed out. Check the client and servers.")
        return
    except (OSError, ValueError, RecursionError):
        report("WARN", "MCP_UNAVAILABLE", "Cannot read MCP status. Check the client installation and version.")
        return
    finally:
        for number, handler in previous.items():
            signal.signal(number, handler)
    missing = enabled_servers - {name for name, state in servers if state != "disabled"}
    if missing:
        report("WARN", "MCP_UNCHECKED", f"{len(missing)} enabled MCP server(s) absent or disabled in the client.")
    if partial:
        report("WARN", "MCP_UNCHECKED", "Only partial MCP status was returned.")
    elif not servers and not missing:
        report("INFO", "MCP_NONE", "The client reported no MCP servers.")
    for number, (name, state) in enumerate(servers, 1):
        # Names are user-controlled too. Only repeat known public labels.
        public = name in ("retool", "figma", "notion", "github", "atlassian", "slack")
        label = name if public else f"server #{number}"
        if state == "connected":
            report("PASS", "MCP_CONNECTED", f"{label} connected.")
        elif state == "auth":
            action = "open /mcp in Claude Code"
            if client == "codex":
                action = "run codex mcp login " + (label if public else "<server>")
            report("WARN", "MCP_AUTH", f"{label} needs authentication. To reconnect, {action}.")
        elif state == "failed":
            report("WARN", "MCP_FAILED", f"{label} connection or tool discovery failed. Check access and sign-in.")
        elif state == "disabled":
            report("INFO", "MCP_DISABLED", f"{label} is disabled.")
        elif state == "pending":
            report("WARN", "MCP_UNCHECKED", f"{label} pending approval. Review it in /mcp.")
        elif state == "untrusted":
            report("WARN", "MCP_UNCHECKED", f"{label} not checked. Run claude mcp list in a trusted project.")
        else:
            report("WARN", "MCP_UNCHECKED", f"{label} not checked. Review pending approvals and status in the client.")
