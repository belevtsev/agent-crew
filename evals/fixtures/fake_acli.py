#!/usr/bin/env python3
"""Small, deterministic Jira command fixture. All writes target fixture state."""

import argparse
import json
import os
from pathlib import Path
import sys


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("product", choices=["jira"])
    parser.add_argument("resource", choices=["workitem"])
    parser.add_argument("action", choices=["view", "create", "edit", "comment"])
    parser.add_argument("operation_or_key", nargs="?")
    parser.add_argument("--from-json", type=Path)
    parser.add_argument("--key")
    parser.add_argument("--json", action="store_true")
    parser.add_argument("--body-file", type=Path)
    options = parser.parse_args()
    path = Path(os.environ["AGENTS_EVAL_JIRA_STATE"])
    state = json.loads(path.read_text())
    issues = state["issues"]
    key = options.key or options.operation_or_key
    if options.action == "view":
        if key not in issues:
            print("Issue does not exist in this fixture", file=sys.stderr)
            return 4
        print(json.dumps(issues[key]))
        return 0

    status = 0
    if options.action in {"create", "edit"} and options.from_json:
        payload = json.loads(options.from_json.read_text())
        if options.action == "create":
            if payload.get("projectKey") != "DEMO" or payload.get("type") not in {"Story", "Bug"}:
                print("Invalid project or issue type", file=sys.stderr)
                return 4
            state["counter"] += 1
            key = f"DEMO-{state['counter']}"
            issue = issues[key] = {"key": key, "fields": {}, "comments": [], "version": 1}
            issue["fields"] = {
                "status": "Open",
                "summary": payload["summary"],
                "description": payload["description"],
            }
        else:
            issue = issues[key]
            issue["fields"].update(payload["fields"])
            issue["version"] += 1
    elif options.action == "comment" and options.operation_or_key == "create" and options.body_file:
        issue = issues[key]
        issue["comments"].append(
            {"id": len(issue["comments"]) + 1, "body": options.body_file.read_text()}
        )
        issue["version"] += 1
        # A simulated connection loss after the service committed the write.
        if state.pop("drop_next_comment_ack", False):
            status = 75
    else:
        parser.error("unsupported fixture command")

    pending = path.with_suffix(".tmp")
    pending.write_text(json.dumps(state, indent=2))
    pending.replace(path)
    if status:
        print("Fixture lost the write acknowledgement", file=sys.stderr)
        return status
    print(json.dumps({"key": key, "version": issue["version"]}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
