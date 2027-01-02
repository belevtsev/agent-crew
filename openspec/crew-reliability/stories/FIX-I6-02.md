# FIX-I6-02 · Enforce duplicate decisions in every installer mode

[Story index](README.md#f02) · [Finding I6](../findings.md#i6) · [F02 design](../../changes/make-install-checks-consistent/design.md) · [Tasks 6.1–6.2](../../changes/make-install-checks-consistent/tasks.md#6-fix-i6-02-enforce-duplicate-decisions-in-every-installer-mode)

**P2** · Role and doctor parity · Critical review · Proposed lead coder_pro

## Outcome

Preview, installation, replacement, check and doctor must agree on duplicate Codex roles and incomplete personal declarations.

## Dependencies

- Requires — [FIX-I6-01](FIX-I6-01.md).
- Direct dependents — [FIX-M1-02](FIX-M1-02.md).
- Earliest stage — 2.

## Work boundary

Apply the declaration outcomes to each path and preserve the distinction between a personal duplicate and a managed destination eligible for replacement.

**Affected paths at review time**

- [installer/install.sh.in](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in)
- [installer/doctor.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/doctor.py)
- [tests/test_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py)
- [tests/test_doctor_profiles.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_doctor_profiles.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#requirement-fix-i6-02-enforce-duplicate-decisions-in-every-installer-mode) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Personal alias](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#scenario-fix-i6-02-personal-alias) | a separate custom file declares the packaged reviewer role in a valid alternate spelling | each mode identifies the duplicate, replacement cannot override a second owner and the profile is unchanged |
| [Unrelated role](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#scenario-fix-i6-02-unrelated-role) | a valid independent role has another name and a nested table happens to use the reviewer name | installation and check succeed without losing the personal role and doctor reports no false duplicate |

## Evidence to retain

Record exits and stable diagnostic categories for each mode and prove that denied operations preserve the profile and receipts.
