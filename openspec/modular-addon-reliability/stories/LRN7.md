# LRN7 · Connect the opt-in workflow to real lesson capture

[Story index](README.md#a04) · [A04 design](../../changes/govern-repair-capture/design.md) · [Tasks 4.1–4.2](../../changes/govern-repair-capture/tasks.md#4-lrn7-connect-the-opt-in-workflow-to-real-lesson-capture) · [Verification](../verification.md)

**P1** · Learning workflow · Base plan · Planned

Review entries · [M03](../findings.md#m03), [R52](../findings.md#r52)

## Outcome

A supported opted-in workflow must capture a verified repair once as a pending draft and use only approved matching lessons at subsequent intake.

## Dependencies

- Requires — [LRN3](LRN3.md), [LRN4](LRN4.md), [LRN5](LRN5.md), [LRN6](LRN6.md).
- Direct dependents — [V1](../verification.md).
- Earliest stage — 5.

## Work boundary

Use an opt-in addon adapter at the workflow’s verification step to deliver a verified repair once and associate review evidence with the draft. Define the event owner, incident identifier and retry behavior. Use risk and path for read-only intake. Document where automation exists and where an explicit CLI action is required.

**Affected paths at the reviewed revision**

[`addons/learning/addon.toml`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/addon.toml) · [`addons/learning/skills/agent-crew-learning/SKILL.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/skills/agent-crew-learning/SKILL.md) · [`docs/addons.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/addons.md) · [`tests/test_learning_addon.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_learning_addon.py)

## Acceptance criteria

Trace intake, verified repair, duplicate event, review, approval, later retrieval and withdrawal in an isolated project. A repair produces one pending draft. Review alone never promotes it. No writes in disabled, review-only, planning or audit sessions. No cross-project reuse. Unsupported clients disclose the manual path. Do not claim automatic capture without adapter-level evidence.

[OpenSpec requirement](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#requirement-lrn7-connect-the-opt-in-workflow-to-real-lesson-capture)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Verified repair](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#scenario-lrn7-verified-repair) | a supported adapter delivers a verified repair twice for the same incident and version | one pending draft exists, the delivery owner and incident identity are recorded and a review event alone never promotes it |
| [Later intake](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#scenario-lrn7-later-intake) | an approved matching lesson and an unrelated lesson exist, then the matching lesson is withdrawn | risk and path select only the eligible advice while approved and later retrieval omits the withdrawn lesson without a write |
| [Inactive workflow](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#scenario-lrn7-inactive-workflow) | an audit, planning session, review-only workflow, disabled project or another checkout receives the same event | no draft, outcome or project state is written and no advice crosses projects |
| [Unsupported integration](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#scenario-lrn7-unsupported-integration) | a client lacks an event adapter | the documentation describes the explicit CLI route and does not claim automatic capture from a manifest declaration |

## Evidence to retain

Retain an adapter-level trace of incident delivery, deduplication, review, approval, retrieval and withdrawal with synthetic identifiers.
