# FIX-O1-01 · Distinguish a stop decision from a recoverable activation

[Story index](README.md#f03) · [Finding O1](../findings.md#o1) · [F03 design](../../changes/guard-office-recording-ownership/design.md) · [Tasks 3.1–3.2](../../changes/guard-office-recording-ownership/tasks.md#3-fix-o1-01-distinguish-a-stop-decision-from-a-recoverable-activation)

**P1** · Hold integrated Mac delivery · Critical review · Proposed lead coder_pro

## Outcome

Retrying cleanup must require durable evidence of a stop decision for the affected client and generation before deleting any recording.

## Dependencies

- Requires — [FIX-O2-01](FIX-O2-01.md).
- Direct dependents — [FIX-O1-02](FIX-O1-02.md).
- Earliest stage — 2.

## Work boundary

Classify intact stopping state, proven revocation, an active generation with a missing journal and genuinely empty interrupted setup separately. Keep explicit deletion available for recoverable damaged state.

**Affected paths at review time**

- [visualizer/internal/office/status.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/status.go)
- [visualizer/internal/office/lifecycle.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/lifecycle.go)
- [visualizer/internal/state/cleanup.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/state/cleanup.go)
- [visualizer/internal/office/status_test.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/status_test.go)

## Acceptance criteria

[OpenSpec requirement](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#requirement-fix-o1-01-distinguish-a-stop-decision-from-a-recoverable-activation) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Active evidence without a stop](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#scenario-fix-o1-01-active-evidence-without-a-stop) | the journal is missing while the active record, reserve and a saved session agree | retry leaves the data and job untouched, reports uncertainty and requires an explicit deletion decision |
| [Recorded stop](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#scenario-fix-o1-01-recorded-stop) | cleanup was explicitly authorized for the current generation and removal was interrupted | the caller can finish exactly the pending stop without fresh consent for the same operation |
| [Empty interrupted setup](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#scenario-fix-o1-01-empty-interrupted-setup) | setup left only a verified unused reservation and no active or retained recording | the empty setup can be reconciled without manufacturing consent to remove any future generation |

## Evidence to retain

Retain the state table, error codes and before and after recording and scheduler inventories using only simulated records.
