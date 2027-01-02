# FIX-I3-01 · Validate restore sources during preview

[Story index](README.md#f02) · [Finding I3](../findings.md#i3) · [F02 design](../../changes/make-install-checks-consistent/design.md) · [Tasks 1.1–1.2](../../changes/make-install-checks-consistent/tasks.md#1-fix-i3-01-validate-restore-sources-during-preview)

**P2** · Undo readiness · Critical review · Proposed lead coder_pro

## Outcome

Both preview and apply must verify every required role, skill, rule and preference backup before preparing the restore transaction.

## Dependencies

- Requires — [FIX-I2-02](FIX-I2-02.md).
- Direct dependents — [FIX-I3-02](FIX-I3-02.md).
- Earliest stage — 3.

## Work boundary

Use a fresh profile with an authorized replacement of a personal file. Resolve the expected backup path and compare its digest while planning. Exempt files the transaction created and files already in their desired state.

**Affected paths at review time**

- [installer/install.sh.in](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in)
- [tests/test_balanced_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_balanced_installer.py)
- [tests/test_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#requirement-fix-i3-01-validate-restore-sources-during-preview) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Missing and corrupt backup](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#scenario-fix-i3-01-missing-and-corrupt-backup) | a needed role, skill, rule or preferences backup is missing or its bytes differ | both commands name the same affected path, refuse the restore and create no transaction |
| [Created file](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#scenario-fix-i3-01-created-file) | the current transaction originally created a file and no prior copy exists | the preview correctly proposes removal and apply succeeds without inventing a backup |
| [Previously replaced personal file](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#scenario-fix-i3-01-previously-replaced-personal-file) | the owner approved replacement on clean setup and the saved original is intact | the restore returns the original bytes and mode while keeping unrelated additions |

## Evidence to retain

Compare diagnostics and unchanged profiles, transaction inventory and heads for preview and apply on each file type.
