# FIX-I1-02 · Record which writes the installer owns

[Story index](README.md#f01) · [Finding I1](../findings.md#i1) · [F01 design](../../changes/protect-install-transactions/design.md) · [Tasks 4.1–4.2](../../changes/protect-install-transactions/tasks.md#4-fix-i1-02-record-which-writes-the-installer-owns)

**P1** · Hold standalone delivery · Critical review · Proposed lead coder_pro

## Outcome

The installer must distinguish unstarted, in-progress and completed operations and retain enough evidence to identify its own writes across interruption.

## Dependencies

- Requires — [FIX-I1-01](FIX-I1-01.md), [FIX-I2-01](FIX-I2-01.md).
- Direct dependents — [FIX-I1-03](FIX-I1-03.md).
- Earliest stage — 2.

## Work boundary

Persist operation intent and ownership before each destination change, then record completion. Include removals and any staged replacement. Keep a durable reservation visible across state directories until the operation is resolved.

**Affected paths at review time**

- [installer/install.sh.in](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in)
- [tests/test_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#requirement-fix-i1-02-record-which-writes-the-installer-owns) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Never started](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#scenario-fix-i1-02-never-started) | a competing installer encounters a conflict before its first destination write | its journal attributes no completed write to that path even if the current bytes equal its planned output |
| [Interrupted replacement](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#scenario-fix-i1-02-interrupted-replacement) | the process stops after recording intent and before or after the atomic file change | a subsequent process can establish ownership or sees an explicit unresolved state before it may touch the path |
| [Commit boundary](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#scenario-fix-i1-02-commit-boundary) | all destination checks pass and the head update succeeds | the committed identity is durable before reservations are released and a retry cannot apply the same write twice |

## Evidence to retain

Save an ordered history for failures before the first operation, during a replacement and after the final write. Verify no settings bytes appear in diagnostic output.
