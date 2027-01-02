# FIX-I4-01 · Show the exact transaction for each undo

[Story index](README.md#f02) · [Finding I4](../findings.md#i4) · [F02 design](../../changes/make-install-checks-consistent/design.md) · [Tasks 3.1–3.2](../../changes/make-install-checks-consistent/tasks.md#3-fix-i4-01-show-the-exact-transaction-for-each-undo)

**P2** · Undo readiness · Critical review · Proposed lead coder

## Outcome

An undo preview must identify the invoking build, each selected target, its actual current transaction and its destination transaction or pre-install state.

## Dependencies

- Requires — [FIX-I2-02](FIX-I2-02.md).
- Direct dependents — [FIX-M1-03](FIX-M1-03.md), [FIX-R3-01](FIX-R3-01.md).
- Earliest stage — 3.

## Work boundary

Render identities taken from the verified journal. Include IDs as well as versions, intended file operations and a separate line for a checkpoint with no file operations. Align both plugin removal instructions.

**Affected paths at review time**

- [installer/install.sh.in](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in)
- [docs/install.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/install.md)
- [tests/test_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#requirement-fix-i4-01-show-the-exact-transaction-for-each-undo) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Several transactions on one build](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#scenario-fix-i4-01-several-transactions-on-one-build) | the same package has been installed with changes to the selected clients and settings | the preview identifies distinct current and prior IDs per target even though all version labels are the same |
| [First installation](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#scenario-fix-i4-01-first-installation) | a client has no earlier transaction | the preview states that it will return to pre-install state, listing removals and restored originals separately |
| [Checkpoint without writes](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#scenario-fix-i4-01-checkpoint-without-writes) | a selected client was checkpointed while a different client changed | the preview identifies the checkpoint, shows zero file changes and predicts the correct next head |

## Evidence to retain

Keep two successive same-build previews, the matching applied head IDs and the no-mutation comparison for preview.
