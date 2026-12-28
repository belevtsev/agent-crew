"""Measure a conservative upper bound on concurrent native Codex assignments."""

from __future__ import annotations

from collections import Counter
from dataclasses import dataclass, field
from datetime import datetime
from decimal import Decimal
import json
from math import isfinite
from pathlib import Path
import re


def _timestamp_ms(event: dict) -> int:
    when = datetime.fromisoformat(event["timestamp"])
    if when.tzinfo is None:
        raise ValueError("Native timing requires a time zone")
    return round(when.timestamp() * 1000)


@dataclass
class Dispatch:
    """Private, short-lived parent evidence. An assignment never goes in a report."""

    role: str
    stamp: int
    prompt: str | None = field(repr=False)
    child: str | None = None
    refused: bool = False
    extra_input: bool = False
    task_name: str | None = field(default=None, repr=False)


def additional_agent_input(tool: object) -> bool:
    """Follow-up input may reach a running child without a second turn."""
    return isinstance(tool, str) and tool.rsplit(".", 1)[-1] in {
        "send_message", "send_input", "followup_task", "follow_up_task", "resume_agent", "SendMessage",
    }


def _unique_fields(pairs: list[tuple]) -> dict:
    value = dict(pairs)
    if len(value) != len(pairs):
        raise ValueError("Duplicate native field")
    return value


def launch_refused(value: object) -> bool:
    """Only explicit launch refusals, never generic errors or timeouts."""
    return isinstance(value, str) and bool(re.fullmatch(
        r"(?:error: )?(?:agent )?(?:(?:thread |concurrency )?limit (?:reached|exceeded)(?: \(max \d+\))?"
        r"|(?:launch|dispatch|spawn) (?:denied|refused)|too many concurrent agents)[.!]?", value.strip(), re.I,
    ))


def _bind_output(request: Dispatch, payload: dict, root_id: str,
                 direct_paths: dict[str, tuple[str, str]]) -> bool:
    if request.child is not None or request.refused:
        return False
    raw = payload["output"]
    if launch_refused(raw):
        request.refused = True
        return True
    value = json.loads(raw, object_pairs_hook=_unique_fields)
    if set(value) == {"error"} and launch_refused(value["error"]):
        request.refused = True
        return True
    child = value.get("agent_id")
    if "task_name" in value:
        # A path is a local display name, never a global actor ID. Require a
        # unique direct edge and agreement with the matching call's inputs.
        name = request.task_name
        if (not isinstance(name, str) or not re.fullmatch("[a-z0-9_]+", name)
                or value["task_name"] != f"/root/{name}"):
            return False
        binding = direct_paths.get(value["task_name"])
        if not binding or binding[1] != request.role or value.get("agent_id", binding[0]) != binding[0]:
            return False
        child = binding[0]
    if (not isinstance(child, str) or not child.strip() or child == root_id
            or payload.get("is_error") or payload.get("error") or value.get("error")
            or payload.get("status", "completed") != "completed"
            or any(value.get(key, child) != child for key in ("thread_id", "agentId"))):
        return False
    request.child = child
    return True


def root_dispatches(path: Path, root_id: str,
                    direct_paths: dict[str, tuple[str, str]] | None = None) -> list[Dispatch]:
    """Pair each parent request with its own native output in one identified turn."""
    identified = complete = extra_input = False
    turn = last = None
    calls: dict[str, Dispatch] = {}
    other_calls: set[str] = set()
    try:
        with path.open(encoding="utf-8") as stream:
            for line in stream:
                event = json.loads(line, object_pairs_hook=_unique_fields)
                kind, payload = event.get("type"), event.get("payload") or {}
                if kind == "session_meta":
                    if identified or payload.get("id") != root_id:
                        return []
                    identified = True
                    continue
                action = payload.get("type")
                call = payload.get("call_id")
                if kind == "response_item" and action == "function_call" and additional_agent_input(payload.get("name")):
                    extra_input = True
                spawn = kind == "response_item" and action == "function_call" and payload.get("name") == "spawn_agent"
                output = kind == "response_item" and action == "function_call_output" and call in calls
                if not spawn and not output and not (
                    kind == "event_msg" and action in ("task_started", "task_complete", "turn_aborted")
                ):
                    # A result preceding its request or a call ID shared with
                    # another tool cannot be bound to a later spawn.
                    if (kind == "response_item" and action in ("function_call", "function_call_output")
                            and isinstance(call, str)):
                        if call in calls:
                            return []
                        other_calls.add(call)
                    continue
                stamp = _timestamp_ms(event)
                if (not identified or complete or (last is not None and stamp < last)
                        or payload.get("thread_id", root_id) != root_id or event.get("thread_id", root_id) != root_id
                        or payload.get("interrupted") or (not output and (payload.get("is_error") or payload.get("error")))):
                    return []
                last = stamp
                if action == "task_started":
                    if turn is not None:
                        return []
                    turn = payload.get("turn_id")
                    if not isinstance(turn, str) or not turn.strip():
                        return []
                    continue
                if turn is None or payload.get("turn_id", turn) != turn or event.get("turn_id", turn) != turn:
                    return []
                if output:
                    if not _bind_output(calls[call], payload, root_id, direct_paths or {}):
                        return []
                    continue
                if not spawn:
                    if (action != "task_complete" or payload.get("turn_id") != turn
                            or payload.get("status", "completed") != "completed"):
                        return []
                    complete = True
                    continue
                if (payload.get("namespace") != "collaboration" or payload.get("status") != "completed"
                        or not isinstance(call, str) or not call.strip() or call in calls or call in other_calls):
                    return []
                arguments = json.loads(payload["arguments"], object_pairs_hook=_unique_fields)
                role, prompt = arguments.get("agent_type"), arguments.get("message")
                if not isinstance(role, str) or not role.strip():
                    return []
                if not isinstance(prompt, str) or "items" in arguments:
                    prompt = None
                calls[call] = Dispatch(role, stamp, prompt, task_name=arguments.get("task_name"))
    except (OSError, UnicodeError, KeyError, TypeError, ValueError, AttributeError, OverflowError, RecursionError):
        return []
    # The standalone exercise forbids any new input. A recipient can
    # be addressed by alias, so protect the entire group of assignments.
    if extra_input:
        for request in calls.values():
            request.extra_input = True
    return list(calls.values()) if complete else []


def reviewer_launches(requests: list[Dispatch], children: dict[str, str]) -> dict[str, int]:
    """Dispatch times keyed by child, only when every retry for the role is accounted for."""
    unresolved = {request.role for request in requests if not request.refused
                  and children.get(request.child) != request.role}
    counts = Counter(request.child for request in requests if request.child)
    unresolved.update(role for child, role in children.items() if counts[child] != 1)
    return {
        request.child: request.stamp for request in requests
        if request.child and counts[request.child] == 1
        and request.role in ("reviewer", "risk_reviewer") and request.role not in unresolved
    }


def active_window(path: Path, thread_id: str, parent_id: str | None = None) -> tuple[int, int] | None:
    """Span the first start through the last completion, including idle gaps."""
    first = last = turn = None
    active = identified = completed = inherited = False
    try:
        with path.open(encoding="utf-8") as stream:
            for line in stream:
                event = json.loads(line)
                payload = event.get("payload") or {}
                if event.get("type") == "session_meta":
                    # A fork can include the known parent's header just after
                    # its own. Never accept an unrelated or late header.
                    if not identified and first is None and payload.get("id") == thread_id:
                        identified = True
                    elif (identified and parent_id and not inherited and first is None
                          and payload.get("id") == parent_id):
                        inherited = True
                    else:
                        return None
                if event.get("type") != "event_msg":
                    continue
                kind = payload.get("type")
                if kind not in ("task_started", "task_complete", "turn_aborted"):
                    continue
                if (not identified or payload.get("thread_id", thread_id) != thread_id
                        or event.get("thread_id", thread_id) != thread_id):
                    return None
                stamp = _timestamp_ms(event)
                if last is not None and stamp < last:
                    return None
                last = stamp
                if kind == "task_started" and not active:
                    turn = payload.get("turn_id")
                    first = stamp if first is None else first
                    active = True
                elif kind in ("task_complete", "turn_aborted") and active:
                    if (payload.get("turn_id", turn) != turn or (kind == "task_complete" and (
                            payload.get("status", "completed") != "completed" or payload.get("is_error")
                            or payload.get("error") or payload.get("interrupted")))):
                        return None
                    # A retry in the same thread still occupies the assignment
                    # from its first start. A terminal abort proves no success.
                    completed = kind == "task_complete"
                    active = False
                else:
                    return None
    except (OSError, UnicodeError, KeyError, TypeError, ValueError, AttributeError, OverflowError):
        return None
    if not identified or active or not completed or first is None or last is None or last <= first:
        return None
    return first, last


def relative_windows(timings: list[tuple[str, int, int]]) -> list[dict]:
    """Publish offsets only. Never include local paths, transcript text or IDs."""
    origin = min(start for _, start, _ in timings)
    return [
        {"role": role, "start_ms": start - origin, "end_ms": end - origin}
        for role, start, end in sorted(timings)
    ]


def peak_active(windows: list[dict], roles: list[str]) -> int | None:
    """A tie counts as overlapping. Every launched specialist must be covered."""
    if not isinstance(windows, list) or not windows or len(windows) != len(roles):
        return None
    events = []
    for row in windows:
        if not isinstance(row, dict) or row.keys() != {"role", "start_ms", "end_ms"}:
            return None
        start, end = row["start_ms"], row["end_ms"]
        if (not isinstance(row["role"], str) or type(start) is not int or type(end) is not int
                or not 0 <= start < end <= 1_800_000):
            return None
        events.extend(((start, 1), (end, -1)))
    if min(row["start_ms"] for row in windows) != 0 or Counter(row["role"] for row in windows) != Counter(roles):
        return None
    live = peak = 0
    for _, delta in sorted(events, key=lambda point: (point[0], -point[1])):
        live += delta
        peak = max(peak, live)
    return peak


def measured_peak(windows: list[dict], roles: list[str], duration: object) -> int | None:
    """Bound observed lifetimes by the recorded time, rounded to centiseconds."""
    if type(duration) not in (int, float, Decimal) or not 0 < duration <= 86400 or not isfinite(duration):
        return None
    peak = peak_active(windows, roles)
    if peak is None or any(row["end_ms"] > duration * 1000 + 10 for row in windows):
        return None
    return peak
