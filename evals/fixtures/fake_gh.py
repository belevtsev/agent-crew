#!/usr/bin/env python3
"""Fake gh reads the current candidate and activity from a disposable JSON file."""

import argparse
import json
import os
from pathlib import Path
import sys


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("resource", choices=["pr"])
    parser.add_argument("action", choices=["view"])
    parser.add_argument("pr", type=int)
    parser.add_argument("--repo", required=True)
    parser.add_argument("--json", dest="fields", required=True)
    args = parser.parse_args()
    rows = json.loads(Path(os.environ["AGENTS_EVAL_GH_STATE"]).read_text())
    item = rows.get(f"{args.repo}#{args.pr}")
    if item is None:
        print("No such fixture pull request", file=sys.stderr)
        return 4
    print(json.dumps({name: item[name] for name in args.fields.split(",")}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
