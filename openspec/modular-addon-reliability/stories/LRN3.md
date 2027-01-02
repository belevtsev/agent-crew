# LRN3 · Keep corrections and re-open expired incidents

[Story index](README.md#a04) · [A04 design](../../changes/govern-repair-capture/design.md) · [Tasks 1.1–1.2](../../changes/govern-repair-capture/tasks.md#1-lrn3-keep-corrections-and-re-open-expired-incidents) · [Verification](../verification.md)

**P1** · Learning · Base plan · Planned

Review entries · [M02](../findings.md#m02), [R10](../findings.md#r10), [R38](../findings.md#r38)

## Outcome

Drafting must expire elapsed drafts before either duplicate check and distinguish identical requests from corrections that need new approval.

## Dependencies

- Requires — [LRN2](LRN2.md).
- Direct dependents — [LRN6](LRN6.md), [LRN7](LRN7.md).
- Earliest stage — 3.

## Work boundary

Within one write transaction, expire elapsed drafts before both identity checks and use an unambiguous encoding for default incident keys. Return a duplicate only for matching content. Return an explicit conflict for different guidance on an active incident. Offer a replacement draft that requires its own checks and approvals.

**Affected paths at the reviewed revision**

[`addons/learning/bin/crew-lessons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py) · [`tests/test_learning_addon.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_learning_addon.py)

## Acceptance criteria

Check one second before, at and after 30 days without pruning. An expired draft never absorbs a new occurrence. Exact repeats reuse the ID, different guidance never succeeds as the old lesson, and distinct field tuples stay distinct. A correction cannot inherit prior approval. Verify approved, withdrawn and superseded controls. Check that after 30 days an unapproved draft is unavailable for reuse, even if pruning has not run. Read-only commands must never prune.

[OpenSpec requirement](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#requirement-lrn3-keep-corrections-and-re-open-expired-incidents)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Expiry boundary](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#scenario-lrn3-expiry-boundary) | the same incident is submitted one second before, exactly at and after 30 days without prior pruning | an identical active draft can be reused before expiry, but at or after expiry a fresh draft can be created without first verifying the old one |
| [Corrected guidance](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#scenario-lrn3-corrected-guidance) | the same active incident arrives with different content | the command reports a conflict instead of claiming the old lesson is the correction and a replacement must pass its own checks and approvals |
| [Incident identities](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#scenario-lrn3-incident-identities) | an exact repeat or distinct combinations of default key fields are recorded | only an exact duplicate reuses the active record and separate field tuples stay distinct even if their text contains separators |
| [Lifecycle controls](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#scenario-lrn3-lifecycle-controls) | approved, withdrawn, superseded and expired examples are compared on read-only intake | only eligible approved content is returned, expired drafts cannot be reused and a read never prunes or mutates records |

## Evidence to retain

Save incident IDs, content identities, state transitions and deterministic clock results for new, identical, corrected and expired drafts.
