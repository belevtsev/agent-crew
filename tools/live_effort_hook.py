"""Emit only native role and reasoning-effort metadata from Claude hooks."""

from __future__ import annotations

import json
import sys

from live_trace import effort, token


def safe_hook_metadata(data: dict) -> dict | None:
    kind = data.get("hook_event_name")
    if kind not in ("Stop", "SubagentStop"):
        return None
    setting = data.get("effort")
    if not isinstance(setting, dict) or not effort(setting.get("level")):
        return None
    record = {"hook": kind, "effort": setting["level"]}
    if kind == "SubagentStop":
        if not token(data.get("agent_id")) or not token(data.get("agent_type")):
            return None
        record["agent_id"] = data["agent_id"]
        record["role"] = data["agent_type"]
    return record


def main() -> None:
    if len(sys.argv) != 2:
        return
    try:
        data = json.load(sys.stdin)
        record = safe_hook_metadata(data) if isinstance(data, dict) else None
        if record is not None:
            with open(sys.argv[1], "a", encoding="utf-8") as output:
                output.write(json.dumps(record) + "\n")
    except (OSError, ValueError):
        return


if __name__ == "__main__":
    main()
