# FIX-R2-01 · Bind every release preflight to a clean full commit

[Story index](README.md#f09) · [Finding R2](../findings.md#r2) · [F09 design](../../changes/qualify-fresh-release-assets/design.md) · [Tasks 1.1–1.2](../../changes/qualify-fresh-release-assets/tasks.md#1-fix-r2-01-bind-every-release-preflight-to-a-clean-full-commit)

**P2** · Release qualification · Critical review · Proposed lead coder_pro

## Outcome

Release preflight must require the full approved commit for a clean repository root and rebuild both profiles from the exported revision before reporting success.

## Dependencies

- Requires — None.
- Direct dependents — [FIX-R3-01](FIX-R3-01.md).
- Earliest stage — 1.

## Work boundary

Remove the unbound success path and update the test that currently grants it. Enforce checkout, path, identity and package checks before qualification. Retain an offline path without comparison reports.

**Affected paths at review time**

- [tools/release_gate.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/release_gate.py)
- [tools/check_evidence.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/check_evidence.py)
- [tests/test_release_gate.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_release_gate.py)
- [docs/release.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/release.md)

## Acceptance criteria

[OpenSpec requirement](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#requirement-fix-r2-01-bind-every-release-preflight-to-a-clean-full-commit) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Missing identity](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r2-01-missing-identity) | the caller supplies no commit, a shortened ID, another full commit or a source copy outside the expected root | preflight refuses qualification and emits no successful identity |
| [Dirty or mismatched source](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r2-01-dirty-or-mismatched-source) | staging, worktree, relevant ignored inputs, hidden index flags, untracked files or package bytes disagree with the approved source | preflight refuses the candidate and identifies the class of mismatch |
| [Verified export](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r2-01-verified-export) | the clean commit and the balanced and premium packages match the independent export | preflight returns the exact source identity with both verified inventories and uses no credentials or live reports |

## Evidence to retain

Record CLI exits, producer identity, evaluator source digest and both rebuild comparisons. Verify the current CI and publication invocations provide the full commit.
