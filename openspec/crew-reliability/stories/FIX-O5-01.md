# FIX-O5-01 · State when call links expire and when rows disappear

[Story index](README.md#f04) · [Finding O5](../findings.md#o5) · [F04 design](../../changes/clarify-office-replay-and-retention/design.md) · [Tasks 3.1–3.2](../../changes/clarify-office-replay-and-retention/tasks.md#3-fix-o5-01-state-when-call-links-expire-and-when-rows-disappear)

**P3** · Retention wording · Complex review · Proposed lead docs_writer with a separate test owner

## Outcome

The policy and office guide must distinguish the five-minute eligibility limit from physical deletion during the next successful maintenance operation.

## Dependencies

- Requires — None.
- Direct dependents — None.
- Earliest stage — 1.

## Work boundary

Prove the boundary with a fake clock. Preserve read-only inspection, describe maintenance-capable operations and hourly cleanup accurately, and distinguish call links from the 30-day recording policy.

**Affected paths at review time**

- [PRIVACY.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/PRIVACY.md)
- [docs/visualizer.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/visualizer.md)
- [visualizer/internal/recording/calls.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/calls.go)
- [visualizer/internal/recording/inspect.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/inspect.go)
- [visualizer/internal/recording/admission.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/admission.go)
- [visualizer/internal/recording/inspect_test.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/inspect_test.go)

## Acceptance criteria

[OpenSpec requirement](../../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md#requirement-fix-o5-01-state-when-call-links-expire-and-when-rows-disappear) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Eligibility ends](../../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md#scenario-fix-o5-01-eligibility-ends) | five minutes have elapsed since the link was created and only a status inspection follows | the expired link cannot bind a call, inspection does not delete the row and the public wording permits this interval |
| [Maintenance succeeds](../../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md#scenario-fix-o5-01-maintenance-succeeds) | the next eligible recording operation or hourly cleanup succeeds | the expired row is absent, current links remain and the policy makes no promise of physical removal during failed maintenance |

## Evidence to retain

Keep the clock sequence, lookup result and row count before expiry, at expiry, after a status read and after maintenance.
