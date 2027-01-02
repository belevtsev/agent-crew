# FIX-I1-03 · Recover only writes owned by the interrupted transaction

[Story index](README.md#f01) · [Finding I1](../findings.md#i1) · [F01 design](../../changes/protect-install-transactions/design.md) · [Tasks 5.1–5.2](../../changes/protect-install-transactions/tasks.md#5-fix-i1-03-recover-only-writes-owned-by-the-interrupted-transaction)

**P1** · Hold standalone delivery · Critical review · Proposed lead coder_pro

## Outcome

Recovery must reconcile pending operations under the destination locks, undo only proven writes from that transaction and preserve other profiles and later user edits.

## Dependencies

- Requires — [FIX-I1-02](FIX-I1-02.md), [FIX-I2-02](FIX-I2-02.md).
- Direct dependents — [FIX-I3-02](FIX-I3-02.md), [FIX-I5-01](FIX-I5-01.md).
- Earliest stage — 3.

## Work boundary

Use the recorded operation state during handled failure, hard-stop recovery and retry. Reconcile reservations before accepting another writer. Refuse ambiguity without advancing heads or destroying recovery data.

**Affected paths at review time**

- [installer/install.sh.in](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in)
- [tests/test_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#requirement-fix-i1-03-recover-only-writes-owned-by-the-interrupted-transaction) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Equal bytes from a different writer](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#scenario-fix-i1-03-equal-bytes-from-a-different-writer) | a fixture pauses B with only its journal published and presents A’s independently committed matching skill before B recovers | B leaves A’s skill and successful receipt intact and never removes an unstarted operation |
| [Owned partial install](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#scenario-fix-i1-03-owned-partial-install) | the current process writes only the first of several destinations and stops before committing the heads | recovery returns its proven changes to their prior bytes and modes, leaves untouched paths alone and a second retry is harmless |
| [Ambiguous write](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#scenario-fix-i1-03-ambiguous-write) | a reserved path has later edits or an interrupted write cannot be attributed | recovery preserves that path and its evidence, reports manual resolution and never certifies the installation as restored |

## Evidence to retain

Show A still passes its own check and B has no phantom success receipt. Repeat with handled termination, forced process exit and an edit after interruption.
