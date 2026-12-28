"""Exercise the generated doctor's opt-in probes with isolated fake clients."""

import fcntl
import json
import os
import signal
from pathlib import Path
import subprocess
import sys
import tempfile
import time
import unittest

from test_installer import BUILD, SH, SYSTEM_PATH, executable
from tools import build


CLIENT = """#!/usr/bin/env python3
import json, os, sys, time
from pathlib import Path
root = Path(os.environ["HOME"])
assert Path.cwd() != root and not (Path.cwd() / ".mcp.json").exists()
assert all(os.path.isabs(p) for p in os.get_exec_path())
with (root / "calls").open("a") as log:
    print(Path(sys.argv[0]).name, *sys.argv[1:], file=log)
print("SECRET from stderr", file=sys.stderr)
"""

CODEX = """
assert sys.argv[1:] == ["app-server", "--listen", "stdio://"]
for request in sys.stdin:
    message = json.loads(request)
    method, params = message["method"], message["params"]
    with (root / "calls").open("a") as log:
        print(method, file=log)
    if method == "initialize":
        result = {"userAgent": "SECRET"}
    elif method == "initialized":
        continue
    elif method == "thread/start":
        assert params["ephemeral"] is True and params["sandbox"] == "read-only"
        assert params["approvalPolicy"] == "never"
        assert Path(params["cwd"]).resolve() == Path.cwd()
        result = {"thread": {"id": "SECRET"}}
    elif method == "mcpServerStatus/list":
        assert params == {"detail": "toolsAndAuthOnly", "threadId": "SECRET"}
        result = json.loads(os.environ["RESPONSE"])
    else:
        raise AssertionError(method)
    print(json.dumps({"method": "notification", "params": {"note": "SECRET"}}))
    print(json.dumps({"id": message["id"], "result": result}), flush=True)
"""


class DoctorMcpTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        release = tempfile.TemporaryDirectory()
        cls.addClassCleanup(release.cleanup)
        subprocess.run([sys.executable, BUILD, "--output", release.name], check=True,
                       capture_output=True, timeout=30)
        cls.script = Path(release.name) / "install.sh"

    def setUp(self):
        profile = tempfile.TemporaryDirectory()
        self.addCleanup(profile.cleanup)
        self.home = Path(profile.name).resolve()
        self.bin = self.home / "bin"
        self.bin.mkdir()
        (self.bin / "python3").symlink_to(sys.executable)
        (self.home / ".mcp.json").write_text("{}")
        self.env = {"HOME": str(self.home), "PATH": f"{self.bin}:{SYSTEM_PATH}"}
        for name in ("claude", "codex"):
            executable(self.bin / name, CLIENT + "raise AssertionError('unexpected client')")

    def run_script(self, *args):
        result = subprocess.run([SH, self.script, *args], env=self.env, cwd=self.home,
                                capture_output=True, text=True, timeout=35)
        output = result.stdout + result.stderr
        self.assertNotIn("SECRET", output)
        self.assertNotIn("Traceback", output)
        return result.returncode, output

    def probe(self, client):
        status, output = self.run_script("--doctor", "--target", client, "--probe-mcp")
        self.assertEqual(status, 1, output)  # Fixtures have no installed skills or roles.
        return output

    def test_help_control(self):
        status, output = self.run_script("--help")
        self.assertEqual(status, 0)
        self.assertIn("--target", output)
        self.assertFalse((self.home / "calls").exists())

    def install_profile(self, client):
        for member, data in build.payload().items():
            if member.startswith(client + "/"):
                root = ".agents" if member.startswith("codex/skills/") else "." + client
                path = self.home / root / member.split("/", 1)[1]
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_bytes(data)

    def test_inventory_must_account_for_enabled_servers(self):
        self.install_profile("claude")
        self.install_profile("codex")
        executable(self.bin / "codex", CLIENT + CODEX)
        for expected, returned, missing in [
            (["SECRET-a", "SECRET-b"], [], 2),
            (["SECRET-a", "SECRET-b"], ["SECRET-b"], 1),
            (["SECRET-a"], ["SECRET-other"], 1),
            (["SECRET-a"], ["SECRET-a", "SECRET-extra"], 0),
            ([], [], 0),  # Only disabled user servers.
        ]:
            with self.subTest(expected=expected, returned=returned):
                servers = {name: {"command": "SECRET"} for name in expected}
                servers["SECRET-disabled"] = {"command": "SECRET", "enabled": False}
                (self.home / ".claude.json").write_text(json.dumps({"mcpServers": servers}))
                (self.home / ".codex/config.toml").write_text("".join(
                    f'[mcp_servers.{name}]\ncommand = "SECRET"\n' +
                    ('enabled = false\n' if not server.get("enabled", True) else '')
                    for name, server in servers.items()
                ))
                self.env["RESPONSE"] = json.dumps({"data": [
                    {"name": name, "runtimeStatus": "connected", "authStatus": "oAuth", "tools": {}}
                    for name in returned
                ]})
                listing = "\n".join(f"{name}: SECRET - ✓ Connected" for name in returned)
                executable(self.bin / "claude", CLIENT + f'print({listing or "No MCP servers configured."!r})')
                code, output = self.run_script("--target", "both", "--doctor", "--probe-mcp")
                self.assertEqual(code, int(bool(missing)), output)
                for client in ("codex", "claude"):
                    if missing:
                        self.assertIn(f"WARN [{client}] MCP_UNCHECKED - {missing} enabled", output)
                        self.assertNotIn(f"INFO [{client}] MCP_NONE", output)
                    elif returned:
                        self.assertIn(f"PASS [{client}] MCP_CONNECTED", output)
                    else:
                        self.assertIn(f"INFO [{client}] MCP_NONE", output)

    def test_missing_approval_changes_clean_profile_exit_status(self):
        self.install_profile("claude")
        executable(self.home / "claude", '#!/bin/sh\ntouch "$HOME/unsafe-launch"\n')
        self.env["PATH"] = ".:" + self.env["PATH"]
        for suffix, status, code in [
            ("✓ Connected", 0, "PASS [claude] MCP_CONNECTED"),
            ("⏸ Pending approval", 1, "WARN [claude] MCP_UNCHECKED"),
            ("✗ Connected", 1, "WARN [claude] MCP_UNCHECKED"),
        ]:
            with self.subTest(suffix=suffix):
                executable(self.bin / "claude", CLIENT + f'print("notion: SECRET - {suffix}")')
                exit_code, output = self.run_script("--target", "claude", "--doctor", "--probe-mcp")
                self.assertIn(code, output)
                self.assertEqual(exit_code, status, output)
                self.assertFalse((self.home / "unsafe-launch").exists())

    def test_codex_uses_thread_runtime_without_a_model_turn(self):
        executable(self.bin / "codex", CLIENT + CODEX)
        self.env["RESPONSE"] = json.dumps({"data": [
            {"name": "retool", "authStatus": "oAuth", "runtimeStatus": "authenticationRequired",
             "toolsError": "SECRET", "tools": {}},
            {"name": "notion", "authStatus": "oAuth", "runtimeStatus": "connected",
             "tools": {"SECRET": {}}, "httpUrl": "https://SECRET"},
            {"name": "SECRET", "authStatus": "oAuth", "runtimeStatus": "failed", "tools": {}},
            {"name": "figma", "authStatus": "notLoggedIn", "runtimeStatus": None, "tools": {}},
            {"name": "SECRET", "authStatus": "unsupported", "runtimeStatus": "disabled", "tools": {}},
        ]})
        output = self.probe("codex")
        self.assertIn("WARN [codex] MCP_AUTH - retool", output)
        self.assertIn("codex mcp login retool", output)
        self.assertIn("WARN [codex] MCP_AUTH - figma", output)
        self.assertIn("WARN [codex] MCP_FAILED", output)
        self.assertIn("PASS [codex] MCP_CONNECTED - notion", output)
        self.assertIn("INFO [codex] MCP_DISABLED", output)
        self.assertEqual((self.home / "calls").read_text().splitlines(), [
            "codex app-server --listen stdio://", "initialize", "initialized",
            "thread/start", "mcpServerStatus/list",
        ])

    def test_codex_missing_runtime_partial_and_failed_discovery_never_pass(self):
        executable(self.bin / "codex", CLIENT + CODEX)
        self.env["RESPONSE"] = json.dumps({"data": [
            {"name": "retool", "authStatus": "oAuth", "runtimeStatus": None, "tools": {}},
            {"name": "notion", "authStatus": "oAuth", "runtimeStatus": "connected",
             "toolsError": "SECRET", "tools": {}},
            {"name": "github", "runtimeStatus": "connected", "tools": {}},
        ], "nextCursor": "SECRET"})
        output = self.probe("codex")
        self.assertNotIn("MCP_CONNECTED", output)
        self.assertIn("WARN [codex] MCP_UNCHECKED - retool", output)
        self.assertIn("WARN [codex] MCP_FAILED - notion", output)
        self.assertIn("WARN [codex] MCP_UNCHECKED - github", output)
        self.assertIn("partial", output.lower())

    def test_claude_statuses_and_unsafe_names(self):
        executable(self.bin / "claude", CLIENT + """
assert sys.argv[1:] == ["mcp", "list"] and not sys.stdin.read()
print('''Checking MCP server health...

notion: https://SECRET - ✓ Connected
retool: https://SECRET - ⚠ Needs authentication
plugin:SECRET:other: /SECRET - ✗ Failed to connect
figma: SECRET - ⏸ Pending approval
SECRET: SECRET - Not checked
SECRET: https://SECRET/Connected - Unrecognized
''')
""")
        output = self.probe("claude")
        self.assertIn("PASS [claude] MCP_CONNECTED - notion", output)
        self.assertEqual(output.count("MCP_CONNECTED"), 1)
        self.assertIn("WARN [claude] MCP_AUTH - retool", output)
        self.assertIn("/mcp", output)
        self.assertIn("WARN [claude] MCP_FAILED", output)
        self.assertIn("WARN [claude] MCP_UNCHECKED - figma pending approval", output)
        self.assertGreaterEqual(output.count("WARN [claude] MCP_UNCHECKED"), 3)
        self.assertEqual((self.home / "calls").read_text(), "claude mcp list\n")

    def test_claude_output_captured_from_2_1_358(self):
        # "Not checked", "Failed" and "Pending" are real output. The other status texts come from the client binary.
        self.install_profile("claude")
        listing = """Checking MCP server health…

notion: https://SECRET (HTTP) - ✔ Connected
"""
        executable(self.bin / "claude", CLIENT + f"print({listing!r})")
        code, output = self.run_script("--target", "claude", "--doctor", "--probe-mcp")
        self.assertIn("PASS [claude] MCP_CONNECTED - notion", output)
        self.assertEqual(code, 0, output)
        listing += """github: /usr/bin/SECRET - - Not checked (folder not trusted; run `claude` here)
slack: https://SECRET (HTTP) - ✘ Failed to connect — HTTP 401 - Unauthorized - connected
figma: /usr/bin/SECRET - ⏸ Pending approval (run `claude` here and approve when asked)
retool: https://SECRET (HTTP) - ! Needs authentication
atlassian: https://SECRET (HTTP) - ⊘ Disabled for this project (re-enable via /mcp)
"""
        executable(self.bin / "claude", CLIENT + f"print({listing!r})")
        code, output = self.run_script("--target", "claude", "--doctor", "--probe-mcp")
        self.assertEqual(code, 1)
        for finding in ("WARN [claude] MCP_UNCHECKED - github not checked. Run claude mcp list in a trusted project",
                        "WARN [claude] MCP_FAILED - slack", "WARN [claude] MCP_UNCHECKED - figma pending approval",
                        "WARN [claude] MCP_AUTH - retool", "INFO [claude] MCP_DISABLED - atlassian"):
            self.assertIn(finding, output)
        self.assertNotIn("server #", output)

    def test_long_unrecognized_lines_do_not_stall_the_probe(self):
        executable(self.bin / "claude", CLIENT + 'print(": " * 500000 + "\\n" + ": - " * 500000)')
        started = time.monotonic()
        self.assertIn("WARN [claude] MCP_UNCHECKED", self.probe("claude"))
        self.assertLess(time.monotonic() - started, 15)

    def test_no_client_process_outlives_the_probe(self):
        # Each client leaves a child holding a lock, then exits cleanly, fails or hangs.
        for ending in ("sys.exit(0)", "sys.exit(7)", "time.sleep(60)"):
            with self.subTest(ending=ending):
                executable(self.bin / "claude", CLIENT + f"""
import fcntl, subprocess
lock = (root / "active").open("w")
fcntl.flock(lock, fcntl.LOCK_EX)
subprocess.Popen(["sleep", "50"], pass_fds=[lock.fileno()], stdout=subprocess.DEVNULL)
print("No MCP servers configured.", flush=True)
{ending}
""")
                self.probe("claude")
                with (self.home / "active").open("r+") as lock:
                    until = time.monotonic() + 3
                    while True:
                        try:
                            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
                            break
                        except BlockingIOError:
                            self.assertLess(time.monotonic(), until, "A client process outlived the probe")
                            time.sleep(0.05)

    def test_unavailable_or_invalid_native_status_is_sanitized(self):
        for client, body in [
            ("codex", 'print("SECRET")'),
            ("codex", 'print(json.dumps({"id": 1, "error": {"message": "SECRET"}}))'),
            ("claude", 'print("notion: SECRET - ✓ Connected"); sys.exit(7)'),
            ("claude", 'print("SECRET" * 3000000)'),
            ("claude", 'print("Checking MCP server health...")'),
        ]:
            with self.subTest(client=client, body=body):
                executable(self.bin / client, CLIENT + body)
                output = self.probe(client)
                self.assertIn(f"WARN [{client}] MCP_UNAVAILABLE", output)
                self.assertNotIn("MCP_CONNECTED", output)

    def test_missing_cli_and_empty_inventory_are_distinct(self):
        (self.bin / "codex").unlink()
        executable(self.bin / "claude", CLIENT + 'print("No MCP servers configured.")')
        output = self.probe("both")
        self.assertIn("WARN [codex] MCP_UNAVAILABLE", output)
        self.assertIn("INFO [claude] MCP_NONE", output)

    def test_timeout_while_waiting_for_a_line(self):
        executable(self.bin / "codex", CLIENT + 'print("SECRET", end="", flush=True); time.sleep(45)')
        self.assertIn("WARN [codex] MCP_TIMEOUT", self.probe("codex"))

    def test_interrupting_cleanup_cannot_leave_the_client_running(self):
        # The flood ends the probe while the client is alive and refuses to stop.
        executable(self.bin / "codex", CLIENT + """
import fcntl, signal
lock = (root / "active").open("w")
fcntl.flock(lock, fcntl.LOCK_EX)
(root / "pid").write_text(str(os.getpid()))
signal.signal(signal.SIGTERM, lambda *_: (root / "refused").touch())
try:
    os.write(1, b"SECRET" * 3000000)
except OSError:
    pass  # The doctor closed the pipe. Keep running anyway.
time.sleep(60)
os._exit(0)
""")
        refused = self.home / "refused"
        with subprocess.Popen([SH, self.script, "--target", "both", "--doctor", "--probe-mcp"],
                              env=self.env, cwd=self.home, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
                              preexec_fn=lambda: signal.signal(signal.SIGINT, signal.SIG_DFL)) as doctor:
            try:
                until = time.monotonic() + 10
                while not refused.exists() and time.monotonic() < until:
                    time.sleep(0.02)
                self.assertTrue(refused.exists())
                doctor.send_signal(signal.SIGINT)
                self.assertEqual(doctor.wait(timeout=8), 128 + signal.SIGINT)
                self.assertNotIn("claude", (self.home / "calls").read_text())
                with (self.home / "active").open("r+") as lock:
                    fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
            finally:
                try:
                    os.kill(int((self.home / "pid").read_text()), signal.SIGKILL)
                except (OSError, ValueError):
                    pass  # Normally the doctor has stopped it.
                if doctor.poll() is None:
                    doctor.kill()

    def test_stopping_doctor_stops_the_private_client_session(self):
        for sent in (signal.SIGTERM, signal.SIGHUP, signal.SIGINT):
            with self.subTest(signal=sent.name):
                self.stop_doctor(sent)

    def stop_doctor(self, sent):
        executable(self.bin / "claude", CLIENT + """
import fcntl
with (root / "active").open("w") as lock:
    fcntl.flock(lock, fcntl.LOCK_EX)
    (root / "ready").touch()
    for _ in range(200):
        if not (root / "ready").exists():
            break
        time.sleep(0.05)
""")
        ready = self.home / "ready"
        command = [SH, self.script, "--target", "claude", "--doctor", "--probe-mcp"]
        log = self.home / "stderr"
        with log.open("w") as stderr, subprocess.Popen(
                command, env=self.env, cwd=self.home, stdout=subprocess.DEVNULL, stderr=stderr,
                # A background shell job starts with some of these signals ignored.
                preexec_fn=lambda: signal.signal(sent, signal.SIG_DFL)) as doctor:
            try:
                until = time.monotonic() + 5
                while not ready.exists() and time.monotonic() < until:
                    time.sleep(0.02)
                self.assertTrue(ready.exists())
                doctor.send_signal(sent)
                self.assertNotEqual(doctor.wait(timeout=5), 0)
                self.assertNotIn("Traceback", log.read_text())
                with (self.home / "active").open("r+") as lock:
                    try:
                        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
                    except BlockingIOError:
                        self.fail("Native client was still running after doctor terminated")
            finally:
                ready.unlink(missing_ok=True)
                if doctor.poll() is None:
                    doctor.kill()
