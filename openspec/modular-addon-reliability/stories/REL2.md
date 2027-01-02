# REL2 · Exercise uploads and document the release checks

[Story index](README.md#a07) · [A07 design](../../changes/verify-modular-release-assets/design.md) · [Tasks 4.1–4.2](../../changes/verify-modular-release-assets/tasks.md#4-rel2-exercise-uploads-and-document-the-release-checks) · [Verification](../verification.md)

**P1** · Release · Base plan · Planned

Review entries · [L02](../findings.md#l02), [R27](../findings.md#r27)

## Outcome

The publication rehearsal must cover missing uploads and resumable drafts offline and the release guide must match artifact and CI selection rules.

## Dependencies

- Requires — [REL1](REL1.md).
- Direct dependents — [V1](../verification.md).
- Earliest stage — 2.

## Work boundary

Promote the mock upload rehearsal into a regression test. Document which assets each step checks and when WebKit runs. Keep model evaluation separate from the offline release workflow.

**Affected paths at the reviewed revision**

[`tests/test_release_workflows.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_release_workflows.py) · [`.github/workflows/ci.yml`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/.github/workflows/ci.yml) · [`docs/release.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/release.md)

## Acceptance criteria

Start with empty and partially filled drafts, then a complete rerun. Assert only missing files upload, notes list every required checksum and promotion waits for complete readback. Verify restricted PATH and empty-array behavior. Check CI selection for empty input, changed builder and unrelated addon paths. No network publication.

[OpenSpec requirement](../../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md#requirement-rel2-exercise-uploads-and-document-the-release-checks)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Fresh draft](../../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md#scenario-rel2-fresh-draft) | the release workflow runs against an empty local service double | each required asset is uploaded once, notes contain every selected checksum and promotion waits for complete readback |
| [Partial or complete draft](../../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md#scenario-rel2-partial-or-complete-draft) | the rehearsal starts with some assets or reruns after all assets are present | only missing files upload and a complete rerun makes no duplicate upload |
| [Minimal environment](../../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md#scenario-rel2-minimal-environment) | the published shell step runs with the test PATH and a deliberately empty addon inventory | no unavailable utility or unbound empty array breaks the valid case and the release guide distinguishes the current and predecessor sets |
| [Conditional checks](../../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md#scenario-rel2-conditional-checks) | CI receives ambiguous input, a builder change or a documented unrelated addon change | the first two retain the required checks and the unrelated case follows the documented WebKit skip rule, without invoking paid evaluation |

## Evidence to retain

Retain the stubbed upload order, draft and published inventories, notes and CI decisions. Keep real services outside the rehearsal.
