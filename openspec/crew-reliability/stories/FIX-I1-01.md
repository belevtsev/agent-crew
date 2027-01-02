# FIX-I1-01 · Serialize writers that share destinations

[Story index](README.md#f01) · [Finding I1](../findings.md#i1) · [F01 design](../../changes/protect-install-transactions/design.md) · [Tasks 1.1–1.2](../../changes/protect-install-transactions/tasks.md#1-fix-i1-01-serialize-writers-that-share-destinations)

**P1** · Hold standalone delivery · Critical review · Proposed lead coder_pro

## Outcome

The installer must coordinate all writers that touch the same physical destination even when their profile and state directories differ.

## Dependencies

- Requires — None.
- Direct dependents — [FIX-I1-02](FIX-I1-02.md).
- Earliest stage — 1.

## Work boundary

Identify shared paths before planning writes. Acquire the state and destination locks in one order and release them on every ordinary exit. Keep unrelated destinations independent.

**Affected paths at review time**

- [installer/install.sh.in](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in)
- [tests/test_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#requirement-fix-i1-01-serialize-writers-that-share-destinations) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Shared skills](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#scenario-fix-i1-01-shared-skills) | two Codex profiles share HOME with separate CODEX_HOME and XDG_STATE_HOME values and compete for the same missing skill | only one can plan and commit the shared writes at a time, and the other waits or exits with a clear busy result before mutation |
| [Overlapping target lists](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#scenario-fix-i1-01-overlapping-target-lists) | concurrent requests name overlapping clients in opposite orders | both use the same acquisition order and complete or fail cleanly without deadlock or stranded locks |
| [Unrelated profiles](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#scenario-fix-i1-01-unrelated-profiles) | two writers have disjoint destinations and state roots | neither acquires a lock on the other profile and both can finish independently |

## Evidence to retain

Keep the barrier trace, lock ordering and before and after inventories for both profiles on both operating systems.
