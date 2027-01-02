# FIX-I3-02 · Recheck backups and edits at the write boundary

[Story index](README.md#f02) · [Finding I3](../findings.md#i3) · [F02 design](../../changes/make-install-checks-consistent/design.md) · [Tasks 2.1–2.2](../../changes/make-install-checks-consistent/tasks.md#2-fix-i3-02-recheck-backups-and-edits-at-the-write-boundary)

**P2** · Undo readiness · Critical review · Proposed lead coder_pro

## Outcome

The installer must revalidate the selected sources and destination preconditions between planning and commit, including after an earlier successful preview.

## Dependencies

- Requires — [FIX-I3-01](FIX-I3-01.md), [FIX-I1-03](FIX-I1-03.md).
- Direct dependents — [FIX-M1-03](FIX-M1-03.md), [FIX-R3-01](FIX-R3-01.md).
- Earliest stage — 4.

## Work boundary

Retain staging and final validation, share the selected target snapshot with the recovery logic and preserve the existing preference edit protections.

**Affected paths at review time**

- [installer/install.sh.in](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in)
- [tests/test_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py)
- [tests/test_balanced_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_balanced_installer.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#requirement-fix-i3-02-recheck-backups-and-edits-at-the-write-boundary) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Backup changes after preview](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#scenario-fix-i3-02-backup-changes-after-preview) | a previously valid role backup changes after preview or during staging | apply reports the mismatch, publishes no new head and leaves a verified existing profile in place |
| [Settings drift](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#scenario-fix-i3-02-settings-drift) | a user changes a managed preference after installation and requests undo with replacement enabled | undo refuses the conflicting file without changing any selected client or losing the user edit |
| [Unchanged inputs](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#scenario-fix-i3-02-unchanged-inputs) | both profiles and backups still match the validated transaction | the planned restore completes and the final inventory matches the preview |

## Evidence to retain

Collect a deterministic race trace and compare before and after snapshots, including backup identities and pending state.
