# FIX-R3-01 · Rehearse a clean balanced install and undo

[Story index](README.md#f09) · [Finding R3](../findings.md#r3) · [F09 design](../../changes/qualify-fresh-release-assets/design.md) · [Tasks 4.1–4.2](../../changes/qualify-fresh-release-assets/tasks.md#4-fix-r3-01-rehearse-a-clean-balanced-install-and-undo)

**P3** · Clean release rehearsal · Critical review · Proposed lead coder_pro

## Outcome

The local release rehearsal must install only the approved candidate into fresh disposable profiles, verify default and balanced setup, repeat without new history, then undo to the captured pre-install state.

## Dependencies

- Requires — [FIX-I3-02](FIX-I3-02.md), [FIX-I4-01](FIX-I4-01.md), [FIX-M1-02](FIX-M1-02.md), [FIX-R2-01](FIX-R2-01.md).
- Direct dependents — [FIX-R3-02](FIX-R3-02.md).
- Earliest stage — 5.

## Work boundary

Build candidate-only fixtures for both and all. Capture inventories, settings, role files, Claude rule, permissions and initial heads. Check receipt stability after repeat and compare restored user-facing state after undo. Test authorized personal-file replacement separately.

**Affected paths at review time**

- [tools/verify_public.sh](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/verify_public.sh)
- [tests/test_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py)
- [tests/test_balanced_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_balanced_installer.py)
- [tests/test_release_workflows.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_release_workflows.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#requirement-fix-r3-01-rehearse-a-clean-balanced-install-and-undo) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Recommended install](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r3-01-recommended-install) | a blank home receives the current package with --target both --balanced, then the same command repeats | both main settings, roles and Claude delegation rule match, the repeat is a no-op and one undo restores the initial managed inventory and heads |
| [All clients and default settings](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r3-01-all-clients-and-default-settings) | fresh all-target and default fixtures run independently using the candidate | the expected clients pass their current checks, omitted preferences stay unchanged and undo removes only newly managed files |
| [Existing personal preferences](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r3-01-existing-personal-preferences) | a home contains ordinary custom settings but no previous Agent Crew installation | the authorized current setup preserves unrelated values and undo restores original bytes, modes and absent files exactly |

## Evidence to retain

Keep clean and personalized before, installed, repeated and restored inventories for both operating systems. Separate retained recovery records from user-facing files.
