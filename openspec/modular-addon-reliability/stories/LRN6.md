# LRN6 · Require review evidence and explicit human approval

[Story index](README.md#a04) · [A04 design](../../changes/govern-repair-capture/design.md) · [Tasks 3.1–3.2](../../changes/govern-repair-capture/tasks.md#3-lrn6-require-review-evidence-and-explicit-human-approval) · [Verification](../verification.md)

**P1** · Learning workflow · Base plan · Planned

Review entries · [R35](../findings.md#r35)

## Outcome

The workflow must require passing verification and independent reviews for the exact lesson version, plus an explicit human decision for Critical lessons.

## Dependencies

- Requires — [LRN3](LRN3.md).
- Direct dependents — [LRN7](LRN7.md).
- Earliest stage — 4.

## Work boundary

Ask the user to approve the exact Critical lesson after successful verification and two independent reviews. Record the affirmative decision against the reviewed version. Treat a typed actor name as attribution only. A workflow unable to obtain that decision keeps the lesson pending.

**Affected paths at the reviewed revision**

[`addons/learning/skills/agent-crew-learning/SKILL.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/skills/agent-crew-learning/SKILL.md) · [`addons/learning/bin/crew-lessons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py) · [`tests/test_learning_addon.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_learning_addon.py)

## Acceptance criteria

Routine requires one independent reviewer, Complex two and Critical two plus the human decision. Pending, refused, changed, expired or withdrawn lessons never enter retrieval. Reviewers must be distinct from the author and each other. The agent never answers for the user. Preserve per-project approval and require separate human approval for any later cross-project sharing.

[OpenSpec requirement](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#requirement-lrn6-require-review-evidence-and-explicit-human-approval)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Routine and Complex](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#scenario-lrn6-routine-and-complex) | a verified Routine draft has one independent review or a Complex draft has two | the corresponding threshold is satisfied only by reviewers distinct from the author and each other |
| [Critical consent](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#scenario-lrn6-critical-consent) | two independent reviews and passing verification exist for a Critical draft | the user is asked about that exact content and an affirmative decision is required, with a typed name alone or a missing response leaving it pending |
| [Unusable evidence](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#scenario-lrn6-unusable-evidence) | a draft changes, is refused or expires, verification fails or an approval is withdrawn | stale evidence cannot promote the new or inactive version and that version does not appear in retrieval |
| [Project boundary](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#scenario-lrn6-project-boundary) | a lesson is approved for one project | it remains local, with no automatic sharing and no substitute for separate human approval of any future sharing |

## Evidence to retain

Keep a synthetic approval matrix showing decision source, version, author, reviewer separation and which lessons later become retrievable.
