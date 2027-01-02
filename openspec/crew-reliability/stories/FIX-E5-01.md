# FIX-E5-01 · Reject duplicate case names before reservation

[Story index](README.md#f06) · [Finding E5](../findings.md#e5) · [F06 design](../../changes/align-evaluation-entry-points/design.md) · [Tasks 3.1–3.2](../../changes/align-evaluation-entry-points/tasks.md#3-fix-e5-01-reject-duplicate-case-names-before-reservation)

**P2** · Trial dispatch · Critical review · Proposed lead coder

## Outcome

The argument parser must reject repeated case selections before output reservation, profile preparation or model dispatch.

## Dependencies

- Requires — None.
- Direct dependents — [FIX-E4-03](FIX-E4-03.md).
- Earliest stage — 1.

## Work boundary

Check all selected names as a set while retaining the order of distinct selections and the runner’s built-in repetition and profile ordering.

**Affected paths at review time**

- [tools/live_eval.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_eval.py)
- [tools/live_coverage.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_coverage.py)
- [tests/test_live.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_live.py)
- [tests/test_live_coverage.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_live_coverage.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md#requirement-fix-e5-01-reject-duplicate-case-names-before-reservation) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Duplicate selection](../../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md#scenario-fix-e5-01-duplicate-selection) | the operator selects standard twice, consecutively or separated by another case | the runner returns a usage error naming the duplicate with zero output reservations, created homes and launches |
| [Scheduled repetition](../../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md#scenario-fix-e5-01-scheduled-repetition) | the operator selects distinct cases or the full suite exercises built-in repeats | the existing order is preserved and each planned profile, case and repeat tuple has a unique directory |

## Evidence to retain

Keep parser results, output-directory snapshots and launch counters with inference and client binaries stubbed.
