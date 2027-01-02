# FIX-R3-02 · Exercise current-build interruption and recovery

[Story index](README.md#f09) · [Finding R3](../findings.md#r3) · [F09 design](../../changes/qualify-fresh-release-assets/design.md) · [Tasks 5.1–5.2](../../changes/qualify-fresh-release-assets/tasks.md#5-fix-r3-02-exercise-current-build-interruption-and-recovery)

**P3** · Clean release rehearsal · Critical review · Proposed lead coder_pro

## Outcome

The local rehearsal must verify failure recovery, retry and selective undo for only the current candidate under realistic disposable-home conditions.

## Dependencies

- Requires — [FIX-R3-01](FIX-R3-01.md), [FIX-M1-03](FIX-M1-03.md).
- Direct dependents — [FIX-R3-03](FIX-R3-03.md).
- Earliest stage — 6.

## Work boundary

Keep the missing-interpreter and failed head-publication controls using initial personal settings. Inject a stop before commit and another after committed undo. Track head identities and shared-folder notices.

**Affected paths at review time**

- [tools/verify_public.sh](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/verify_public.sh)
- [tests/test_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py)
- [tests/test_multi_client.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_multi_client.py)
- [tests/test_release_workflows.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_release_workflows.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#requirement-fix-r3-02-exercise-current-build-interruption-and-recovery) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Precommit failure](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r3-02-precommit-failure) | the final heads update is forced to fail during a fresh setup | recovery restores the original user-visible files and receipts, retry installs once and repeating does not add a new transaction |
| [Committed interruption](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r3-02-committed-interruption) | the current-build selective undo stops after publishing heads | retry preserves the restored heads, reports any affected shared readers and leaves other profiles intact |
| [Unavailable interpreter](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r3-02-unavailable-interpreter) | a clean candidate runs with interpreter traps and a separate current custom-merge fixture lacks its documented prerequisite | clean setup makes no Python call and any unsupported custom merge stops before mutation with a clear prerequisite, without introducing a Python dependency into the proposed Go distribution |

## Evidence to retain

Retain the fault sequence, selected heads, before and after content manifests, launcher trap counts and recovery diagnostics. Do not copy personal settings into a public result.
