# FIX-M1-03 · Verify selective undo across the five-client matrix

[Story index](README.md#f08) · [Finding M1](../findings.md#m1) · [F08 design](../../changes/define-five-client-clean-installs/design.md) · [Tasks 3.1–3.2](../../changes/define-five-client-clean-installs/tasks.md#3-fix-m1-03-verify-selective-undo-across-the-five-client-matrix)

**P3** · Five-client coverage · Critical review · Proposed lead coder_pro

## Outcome

Undo of a selected current-build transaction must preserve other clients, their receipt identities, shared-resource ownership and unrelated user content.

## Dependencies

- Requires — [FIX-M1-02](FIX-M1-02.md), [FIX-I3-02](FIX-I3-02.md), [FIX-I4-01](FIX-I4-01.md), [FIX-I5-01](FIX-I5-01.md).
- Direct dependents — [FIX-M1-04](FIX-M1-04.md), [FIX-R3-02](FIX-R3-02.md).
- Earliest stage — 5.

## Work boundary

Exercise each applicable shared-folder dependency and an independent profile with its own state directory. Distinguish managed resources still needed by another target from a shared copy that now requires a warning. Replace the old skill-retirement setup with same-build standalone to roles-only and back.

**Affected paths at review time**

- [tests/test_multi_client.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_multi_client.py)
- [tests/test_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py)
- [tests/test_doctor_profiles.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_doctor_profiles.py)
- [docs/install.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/install.md)
- [tests/test_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md#requirement-fix-m1-03-verify-selective-undo-across-the-five-client-matrix) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [One client undone](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md#scenario-fix-m1-03-one-client-undone) | one target is undone after a multi-client current-build installation | each other target retains its files, settings and receipt head, and any affected shared reader is identified with its corrective choice |
| [New personal files](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md#scenario-fix-m1-03-new-personal-files) | a user adds an independent skill after a successful fresh install and then undoes the selected transaction | the added file remains and pre-existing authorized replacements are restored without removing unrelated folders |
| [Blocked undo](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md#scenario-fix-m1-03-blocked-undo) | a selected target lacks valid restore evidence or personal preferences have drifted | all selected targets remain unchanged and the failed precondition is visible before any partial restore |
| [Current roles-only transition](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md#scenario-fix-m1-03-current-roles-only-transition) | the owner starts with fresh Codex standalone setup, selects roles-only using the same build and later undoes it | only verified managed skills are retired, personal skills survive, the notice names the intended plugin source and undo restores the current-build originals without a previous package |

## Evidence to retain

Save pre-install and post-undo inventories by target, preview IDs and the check or diagnostic result for every affected reader.
