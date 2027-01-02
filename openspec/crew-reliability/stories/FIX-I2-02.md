# FIX-I2-02 · Reject damaged records before restoring files

[Story index](README.md#f01) · [Finding I2](../findings.md#i2) · [F01 design](../../changes/protect-install-transactions/design.md) · [Tasks 3.1–3.2](../../changes/protect-install-transactions/tasks.md#3-fix-i2-02-reject-damaged-records-before-restoring-files)

**P1** · Hold standalone delivery · Critical review · Proposed lead coder_pro

## Outcome

Rollback preview, apply and automatic recovery must validate the complete transaction and selected history before changing any profile or advancing a head.

## Dependencies

- Requires — [FIX-I2-01](FIX-I2-01.md).
- Direct dependents — [FIX-I1-03](FIX-I1-03.md), [FIX-I3-01](FIX-I3-01.md), [FIX-I4-01](FIX-I4-01.md).
- Earliest stage — 2.

## Work boundary

Use one validation path for missing, truncated, reordered, duplicated or inconsistent operations, invalid backup metadata and unverified head references. Treat an absent first-install predecessor explicitly.

**Affected paths at review time**

- [installer/install.sh.in](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in)
- [tests/test_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py)
- [tests/test_balanced_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_balanced_installer.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#requirement-fix-i2-02-reject-damaged-records-before-restoring-files) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Truncated first install](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#scenario-fix-i2-02-truncated-first-install) | a transaction that created files has an empty operations file | preview, rollback and recovery refuse it and keep the original receipt reachable without claiming success |
| [Partial multi-client journal](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#scenario-fix-i2-02-partial-multi-client-journal) | the final row is missing, two rows have traded places or a target head disagrees with the summary | the entire operation stops before the first target changes and names the affected transaction |
| [Verified checkpoint](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md#scenario-fix-i2-02-verified-checkpoint) | a zero-write checkpoint carries its valid target and predecessor evidence | undo advances only the selected receipt as planned and leaves all file contents untouched |

## Evidence to retain

Compare all profile hashes, heads, pending marker and backup inventory after each rejected attempt. Include a valid checkpoint control.
