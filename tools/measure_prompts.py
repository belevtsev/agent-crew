#!/usr/bin/env python3
"""Count the rendered ordinary behavior-change instructions once per file."""

from __future__ import annotations

import argparse
import sys

if __package__:
    from . import build
else:
    import build


ORDINARY = (
    "agent-crew/SKILL.md",
    "agent-crew/references/skill-routing.md",
    "agent-crew/references/assignments.md",
    "agent-crew/references/review.md",
    "agent-crew/references/direct-git.md",
    "agent-crew/references/test-first.md",
    "agent-crew/references/review-policy.md",
)
# Same files in the last Git-first revision of PR #8 (a849d85).
BASELINE = {"codex": 8102, "claude": 8111}


def sizes(files, client, measure):
    return {path: measure(files[f"{client}/skills/{path}"].decode()) for path in ORDINARY}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="require at least 60%% fewer tokens than the baseline")
    args = parser.parse_args()
    try:
        import tiktoken
    except ImportError:
        sys.exit("For this optional comparison install tiktoken==0.14.0")
    encoding = tiktoken.get_encoding("o200k_base")
    files = build.payload()
    oversize = False
    for client, baseline in BASELINE.items():
        counts = sizes(files, client, lambda text: len(encoding.encode_ordinary(text)))
        for path, count in counts.items():
            print(f"{client:6} {count:5} {path}")
        total = sum(counts.values())
        print(f"{client:6} {total:5} total vs {baseline} ({1-total/baseline:.1%} reduction)")
        oversize |= total * 5 > baseline * 2
    return int(args.check and oversize)


if __name__ == "__main__":
    raise SystemExit(main())
