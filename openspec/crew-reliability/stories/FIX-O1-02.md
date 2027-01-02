# FIX-O1-02 · Keep a stale retry from deleting newer recordings

[Story index](README.md#f03) · [Finding O1](../findings.md#o1) · [F03 design](../../changes/guard-office-recording-ownership/design.md) · [Tasks 4.1–4.2](../../changes/guard-office-recording-ownership/tasks.md#4-fix-o1-02-keep-a-stale-retry-from-deleting-newer-recordings)

**P1** · Hold integrated Mac delivery · Critical review · Proposed lead coder_pro

## Outcome

Cleanup retries must recheck the pending operation under the switch lock, refuse a different generation and keep explicit deletion separate from retry.

## Dependencies

- Requires — [FIX-O1-01](FIX-O1-01.md), [FIX-O2-02](FIX-O2-02.md).
- Direct dependents — None.
- Earliest stage — 3.

## Work boundary

Carry or resolve the durable stop identity at the mutation boundary. Exercise stale controls against the service, the Codex tool and the Claude pane, including damaged lifecycle state.

**Affected paths at review time**

- [visualizer/internal/office/lifecycle.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/lifecycle.go)
- [visualizer/internal/office/service_test.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/service_test.go)
- [visualizer/internal/office/status_test.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/status_test.go)
- [visualizer/internal/mcp/office.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/mcp/office.go)
- [visualizer/cmd/crew/pane_ui_test.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/cmd/crew/pane_ui_test.go)
- [docs/release.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/release.md)

## Acceptance criteria

[OpenSpec requirement](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#requirement-fix-o1-02-keep-a-stale-retry-from-deleting-newer-recordings) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Old window after reactivation](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#scenario-fix-o1-02-old-window-after-reactivation) | an old retry arrives after a new generation records a session and loses its journal | the new recording, activation and job survive and the stale action cannot start a stop |
| [Failure after local deletion](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#scenario-fix-o1-02-failure-after-local-deletion) | a confirmed stop deletes locally but the job manager fails and is then available | retry finishes only that pending cleanup, reports the result and a second retry has no additional effect |
| [Fresh explicit decision](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#scenario-fix-o1-02-fresh-explicit-decision) | an owner explicitly confirms deletion of the verified current client after an ambiguous retry | only that client is cleared and success waits for job removal |

## Evidence to retain

Capture the generation transition, retry results, session counts and job calls through two attempts for both clients. Keep any separate native scheduler result or explicit unverified status with the affected visualizer revision.
