# FIX-M1-02 · Exercise fresh setup and diagnostics for all current clients

[Story index](README.md#f08) · [Finding M1](../findings.md#m1) · [F08 design](../../changes/define-five-client-clean-installs/design.md) · [Tasks 2.1–2.2](../../changes/define-five-client-clean-installs/tasks.md#2-fix-m1-02-exercise-fresh-setup-and-diagnostics-for-all-current-clients)

**P3** · Five-client coverage · Critical review · Proposed lead coder_pro

## Outcome

Each supported client must pass fresh preview, install, check, offline diagnosis and repeated setup against the independent expectations using only this candidate.

## Dependencies

- Requires — [FIX-M1-01](FIX-M1-01.md), [FIX-I6-02](FIX-I6-02.md).
- Direct dependents — [FIX-M1-03](FIX-M1-03.md), [FIX-R3-01](FIX-R3-01.md).
- Earliest stage — 3.

## Work boundary

Exercise default roots, overrides and mixed lists on disposable homes. Include Codex roles-only, supported Claude packaging, shared reader conflicts and personal settings. Distinguish generated-file checks from native UI behavior.

**Affected paths at review time**

- [tests/test_multi_client.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_multi_client.py)
- [tests/test_doctor_profiles.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_doctor_profiles.py)
- [tests/test_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py)
- [installer/doctor.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/doctor.py)
- [tools/build.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/build.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md#requirement-fix-m1-02-exercise-fresh-setup-and-diagnostics-for-all-current-clients) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Individual clients](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md#scenario-fix-m1-02-individual-clients) | the same candidate is exercised independently for all five targets in empty configuration roots | each result matches its own fixtures, a repeat creates no extra head, offline checks agree and no recording, learning, lookup or model launch occurs |
| [Shared folder with a managed owner](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md#scenario-fix-m1-02-shared-folder-with-a-managed-owner) | a supported reader encounters conflicting shared references in a folder maintained by another selectable client | preview and apply stop, identify the owning client and propose a joint target list that can succeed on otherwise valid profiles |
| [Shared folder without a managed owner](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md#scenario-fix-m1-02-shared-folder-without-a-managed-owner) | Cursor reads a conflicting copy under ~/.codex/skills or Antigravity reads one under ~/.gemini/antigravity-cli/skills and no selected client can write there | the tools direct the owner to move the conflicting copy, refuse automatic replacement even with --replace and preserve the personal folder |
| [Overrides and mixed lists](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md#scenario-fix-m1-02-overrides-and-mixed-lists) | the fixture uses supported configuration overrides and reordered valid lists with an unchanged duplicate token | selected paths appear exactly once and no unselected client configuration is rewritten |

## Evidence to retain

Keep per-target paths, role counts, setting deltas, exits and receipt stability for the two hosts. Include interpreter and client traps for the documented clean setup path.
