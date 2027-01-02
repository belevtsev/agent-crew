# FIX-W1-02 · Detect mode drift through final readback

[Story index](README.md#f07) · [Finding W1](../findings.md#w1) · [F07 design](../../changes/preserve-verified-workflows/design.md) · [Tasks 2.1–2.2](../../changes/preserve-verified-workflows/tasks.md#2-fix-w1-02-detect-mode-drift-through-final-readback)

**P2** · Git delivery guard · Critical review · Proposed lead coder_pro

## Outcome

Candidate recheck, precommit validation and final readback must refuse drift in executable status even when content hashes and the expected tree match.

## Dependencies

- Requires — [FIX-W1-01](FIX-W1-01.md).
- Direct dependents — None.
- Earliest stage — 2.

## Work boundary

Use the same comparison at every boundary against the intended tree and the final committed mode. On post-hook drift report a new candidate without discarding hook changes or rewinding history.

**Affected paths at review time**

- [skills/agent-crew/scripts/candidate.sh](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/scripts/candidate.sh)
- [skills/agent-crew/references/review.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/references/review.md)
- [tests/test_direct_git.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_direct_git.py)
- [tests/test_isolated_git.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_isolated_git.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md#requirement-fix-w1-02-detect-mode-drift-through-final-readback) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Mode-only drift](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md#scenario-fix-w1-02-mode-only-drift) | owner-executable status changes after freeze and before recheck or commit | the guard holds delivery before a new commit even though the script contents have not changed |
| [Post-hook drift](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md#scenario-fix-w1-02-post-hook-drift) | a fixture hook alters only the working mode after recording the expected tree | readback withholds approval and preserves evidence for review without an automatic reset |
| [Fresh checkout](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md#scenario-fix-w1-02-fresh-checkout) | the mode and content remain consistent through a disposable commit | a new checkout reproduces the expected owner-executable bit and bytes |

## Evidence to retain

Keep fixture commit, tree and clean-checkout mode readbacks for both file-mode settings. Restrict commit exercises to generated disposable repositories.
