# FIX-I6-01 · Define one interpretation of personal Codex role names

[Story index](README.md#f02) · [Finding I6](../findings.md#i6) · [F02 design](../../changes/make-install-checks-consistent/design.md) · [Tasks 5.1–5.2](../../changes/make-install-checks-consistent/tasks.md#5-fix-i6-01-define-one-interpretation-of-personal-codex-role-names)

**P2** · Role and doctor parity · Critical review · Proposed lead coder_pro

## Outcome

The declaration scan must resolve supported TOML spellings to the same role name or explicitly report an incomplete scan when it cannot establish the name.

## Dependencies

- Requires — None.
- Direct dependents — [FIX-I6-02](FIX-I6-02.md).
- Earliest stage — 1.

## Work boundary

Create a shared set of expected declarations, including quoted keys, multiline strings, escapes, comments, unrelated tables, malformed files and an empty agents directory. Check both readers against those expectations.

**Affected paths at review time**

- [installer/install.sh.in](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in)
- [installer/doctor.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/doctor.py)
- [tests/test_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py)
- [tests/test_doctor_profiles.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_doctor_profiles.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#requirement-fix-i6-01-define-one-interpretation-of-personal-codex-role-names) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Equivalent declarations](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#scenario-fix-i6-01-equivalent-declarations) | personal files use a bare key, a quoted key, triple-quoted reviewer text or an equivalent escaped string | every supported spelling resolves to reviewer and no ambiguous declaration is silently treated as absent |
| [A declaration cannot be read](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#scenario-fix-i6-01-a-declaration-cannot-be-read) | the file is truncated, unreadable or uses syntax the installer cannot safely interpret | the scan gives a specific incomplete result without printing the file or approving the installation |
| [Fresh config directory](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md#scenario-fix-i6-01-fresh-config-directory) | no personal role declaration requires interpretation and Python is absent | clean installation is still possible and no interpreter is launched |

## Evidence to retain

Retain the declaration matrix showing canonical names and explicit scan errors. Record whether an interpreter was started for the empty case.
