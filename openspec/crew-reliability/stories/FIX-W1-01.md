# FIX-W1-01 · Compare executable modes when capturing a candidate

[Story index](README.md#f07) · [Finding W1](../findings.md#w1) · [F07 design](../../changes/preserve-verified-workflows/design.md) · [Tasks 1.1–1.2](../../changes/preserve-verified-workflows/tasks.md#1-fix-w1-01-compare-executable-modes-when-capturing-a-candidate)

**P2** · Git delivery guard · Critical review · Proposed lead coder_pro

## Outcome

Import and freeze must compare the working owner-executable bit for each selected regular file with the mode captured by Git, even when core.fileMode is false.

## Dependencies

- Requires — None.
- Direct dependents — [FIX-W1-02](FIX-W1-02.md).
- Earliest stage — 1.

## Work boundary

Extend content checks to the represented file type and 100644 or 100755 mode. Hold mismatches without changing the working permissions, Git configuration or caller index. Retain existing treatment of removals.

**Affected paths at review time**

- [skills/agent-crew/scripts/candidate.sh](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/scripts/candidate.sh)
- [tests/test_direct_git.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_direct_git.py)
- [tests/test_isolated_git.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_isolated_git.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md#requirement-fix-w1-01-compare-executable-modes-when-capturing-a-candidate) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Edited script changes mode](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md#scenario-fix-w1-01-edited-script-changes-mode) | a tracked 100644 script changes contents and becomes owner-executable while Git ignores file mode | capture identifies the mismatched path and refuses to certify a non-executable tree without altering the caller’s index |
| [Supported mode](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md#scenario-fix-w1-01-supported-mode) | a regular file is captured with a matching mode, including a 100755 script, under ordinary or ignored file-mode tracking | capture accepts matching content and permissions and existing removal and special-file rules still apply |

## Evidence to retain

Keep index and tree mode snapshots and before and after worktree fingerprints for direct and isolated paths.
