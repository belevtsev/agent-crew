# LRN5 · Read consistent lesson snapshots and return structured errors

[Story index](README.md#a03) · [A03 design](../../changes/bind-learning-to-checkouts/design.md) · [Tasks 3.1–3.2](../../changes/bind-learning-to-checkouts/tasks.md#3-lrn5-read-consistent-lesson-snapshots-and-return-structured-errors) · [Verification](../verification.md)

**P1** · Learning · Base plan · Planned

Review entries · [R41](../findings.md#r41), [R42](../findings.md#r42)

## Outcome

Doctor and retrieve must check lesson rows and outcome counts in a consistent read snapshot and report invalid data through a stable CLI error contract.

## Dependencies

- Requires — [LRN2](LRN2.md).
- Direct dependents — [LRN7](LRN7.md).
- Earliest stage — 3.

## Work boundary

Read lesson rows and outcome totals in one SQLite read transaction for retrieve and doctor. Handle invalid encodings, data types, markers and database errors with stable machine-readable messages. Keep reads side-effect free.

**Affected paths at the reviewed revision**

[`addons/learning/bin/crew-lessons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py) · [`tests/test_learning_addon.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_learning_addon.py)

## Acceptance criteria

Coordinate a reader and a valid outcome writer at a deterministic pause. Each read sees either the earlier or later consistent state. A real data error still fails. Input and storage failures return one error object, a nonzero exit and no traceback, private path or raw content.

[OpenSpec requirement](../../changes/bind-learning-to-checkouts/specs/learning-enrollment/spec.md#requirement-lrn5-read-consistent-lesson-snapshots-and-return-structured-errors)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Concurrent outcome](../../changes/bind-learning-to-checkouts/specs/learning-enrollment/spec.md#scenario-lrn5-concurrent-outcome) | a valid writer records an outcome between a reader fetching the lesson and checking its counts | both read commands see a consistent earlier or later state without a spurious integrity error or a lost update |
| [Inconsistent data](../../changes/bind-learning-to-checkouts/specs/learning-enrollment/spec.md#scenario-lrn5-inconsistent-data) | a real inconsistency exists in the same snapshot | the operation reports failure rather than returning the affected lesson as a valid result |
| [Storage error](../../changes/bind-learning-to-checkouts/specs/learning-enrollment/spec.md#scenario-lrn5-storage-error) | a marker, field type, text encoding or database cannot be read correctly | the command emits one structured error and a nonzero status without a traceback, private path, raw content or repair write |

## Evidence to retain

Keep the coordinated reader and writer schedule, redacted error objects, exit codes and read-only state comparison.
