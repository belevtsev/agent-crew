# FIX-O3-02 · Recheck consent when committing delayed events

[Story index](README.md#f03) · [Finding O3](../findings.md#o3) · [F03 design](../../changes/guard-office-recording-ownership/design.md) · [Tasks 6.1–6.2](../../changes/guard-office-recording-ownership/tasks.md#6-fix-o3-02-recheck-consent-when-committing-delayed-events)

**P1** · Hold integrated Mac delivery · Critical review · Proposed lead coder_pro

## Outcome

Every recording mutation must verify its captured binding and generation against the current decision atomically with the write, including enrollment and plan confirmations.

## Dependencies

- Requires — [FIX-O3-01](FIX-O3-01.md).
- Direct dependents — [FIX-O6-01](FIX-O6-01.md).
- Earliest stage — 2.

## Work boundary

Preserve the early refusal for disabled hooks. Decode input outside the lock. Coordinate the final decision with handovers, invalidate stale receipts and keep both acquisition paths in one lock order.

**Affected paths at review time**

- [visualizer/internal/office/service.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/service.go)
- [visualizer/internal/office/install_test.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/install_test.go)
- [visualizer/internal/recording/store.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/store.go)
- [visualizer/internal/recording/plan.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/plan.go)
- [visualizer/internal/recording/receipts.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/receipts.go)
- [visualizer/internal/state/state.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/state/state.go)

## Acceptance criteria

[OpenSpec requirement](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#requirement-fix-o3-02-recheck-consent-when-committing-delayed-events) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Suspended hook](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#scenario-fix-o3-02-suspended-hook) | A passes admission, waits for input and delivers activity after B takes over | the delayed event does not change stored activity, title, plan revision, retention or cursor and B’s new event can commit |
| [Return to the first profile](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#scenario-fix-o3-02-return-to-the-first-profile) | a plan or enrollment receipt issued under the first A binding arrives after A to B to A | the old receipt has no write effect while a fresh receipt for the newest A binding works |
| [Disabled or stalled input](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#scenario-fix-o3-02-disabled-or-stalled-input) | recording is disabled or a previously admitted hook stalls while the owner switches profiles | disabled hooks do not decode the payload and a stalled read never prevents the switch or a subsequent authorized write |

## Evidence to retain

Keep blocking-reader and receipt traces, before and after cursor, plan revision, session count and race-check results for A to B and A to B to A.
