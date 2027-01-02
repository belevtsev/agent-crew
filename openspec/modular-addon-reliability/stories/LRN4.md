# LRN4 · Define the supported lesson scope syntax

[Story index](README.md#a04) · [A04 design](../../changes/govern-repair-capture/design.md) · [Tasks 2.1–2.2](../../changes/govern-repair-capture/tasks.md#2-lrn4-define-the-supported-lesson-scope-syntax) · [Verification](../verification.md)

**P1** · Learning · Base plan · Planned

Review entries · [R36](../findings.md#r36), [R37](../findings.md#r37), [R39](../findings.md#r39), [R40](../findings.md#r40)

## Outcome

Learning must support an explicit global star and stable repository-relative file or directory scopes with a single interpretation throughout the lesson lifecycle.

## Dependencies

- Requires — [LRN2](LRN2.md).
- Direct dependents — [LRN7](LRN7.md).
- Earliest stage — 3.

## Work boundary

Support explicit global `*` and canonical repository-relative file or directory prefixes. Reject ambiguous whitespace, empty paths, dot-only paths and unsupported glob patterns at entry. Keep Core prompts immutable. Document the existing reserved trees until the product can reliably distinguish ordinary project content.

**Affected paths at the reviewed revision**

[`addons/learning/bin/crew-lessons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py) · [`addons/learning/references/learning.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/references/learning.md)

## Acceptance criteria

Every accepted scope round-trips through draft, verification, doctor and retrieval. A prefix matches itself and descendants, never a sibling sharing only the text prefix. Empty paths cannot become global. Rejected input writes nothing. Include fixtures for both reserved trees, ordinary project directories and the explicit global scope.

[OpenSpec requirement](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#requirement-lrn4-define-the-supported-lesson-scope-syntax)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Directory boundaries](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#scenario-lrn4-directory-boundaries) | a lesson scoped to src/order is retrieved for that path, a child and a sibling named src/orders | only the exact path and its descendants match and the stored scope survives draft, verification and doctor unchanged |
| [Global selection](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#scenario-lrn4-global-selection) | a user enters an explicit star, an empty value, a dot-only path, ambiguous whitespace or an unsupported glob | only the explicit star requests global reach and invalid values return a useful error before any write |
| [Reserved trees](../../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md#scenario-lrn4-reserved-trees) | a user chooses a reserved skills or roles tree and an ordinary project directory as a control | the documented reserved paths stay protected, ordinary scopes remain usable and no lesson edits Core prompts |

## Evidence to retain

Retain accepted and rejected scope examples with round-trip and matching results from draft through retrieval.
