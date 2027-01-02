# INS4 · Restore permissions and clean up interrupted repairs

[Story index](README.md#a02) · [A02 design](../../changes/recover-addon-commands/design.md) · [Tasks 2.1–2.2](../../changes/recover-addon-commands/tasks.md#2-ins4-restore-permissions-and-clean-up-interrupted-repairs) · [Verification](../verification.md)

**P0** · Installer · Base plan · Planned

Review entries · [M01](../findings.md#m01), [R17](../findings.md#r17)

## Outcome

Addon undo and recovery must distinguish file mode from content and remove transaction staging files even when content hashes agree.

## Dependencies

- Requires — [INS1](INS1.md).
- Direct dependents — [INS6](INS6.md).
- Earliest stage — 2.

## Work boundary

Journal original and resulting modes as well as contents. Clean staging before skipping an unchanged file. Preserve the prior mode from its own transaction.

**Affected paths at the reviewed revision**

[`installer/install.sh.in`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in) · [`tests/test_addons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_addons.py)

## Acceptance criteria

Change a managed executable from 0755 to 0644, repair it, then undo once. Assert 0644 immediately. Undo the earlier replacement separately and assert its original bytes and 0700 mode. Interrupt before and after the staged move and require correct restoration with no temporary siblings.

[OpenSpec requirement](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#requirement-ins4-restore-permissions-and-clean-up-interrupted-repairs)

| Scenario | When | Expected result |
| --- | --- | --- |
| [First undo](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins4-first-undo) | the installer repairs a managed executable from 0644 to 0755 and the user rolls back once | the original 0644 permissions and content are restored immediately |
| [Earlier replacement](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins4-earlier-replacement) | a second rollback undoes the initial replacement of a personal file with mode 0700 | its own backup supplies the original bytes and exact 0700 mode |
| [Interrupted mode repair](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins4-interrupted-mode-repair) | execution stops before or after the staged move for an operation with equal content hashes | recovery restores the correct mode for the committed state and leaves no staging siblings |

## Evidence to retain

Capture modes and hashes before repair, after each separate undo, and after recovery on both sides of the staged move.
