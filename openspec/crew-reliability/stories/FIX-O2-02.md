# FIX-O2-02 · Surface unconfirmed cleanup in every control

[Story index](README.md#f03) · [Finding O2](../findings.md#o2) · [F03 design](../../changes/guard-office-recording-ownership/design.md) · [Tasks 2.1–2.2](../../changes/guard-office-recording-ownership/tasks.md#2-fix-o2-02-surface-unconfirmed-cleanup-in-every-control)

**P1** · Hold integrated Mac delivery · Critical review · Proposed lead coder_pro

## Outcome

The CLI, MCP status and both office controls must reserve deletion success for a verified result covering the correct home, client data and cleanup job.

## Dependencies

- Requires — [FIX-O2-01](FIX-O2-01.md).
- Direct dependents — [FIX-O1-02](FIX-O1-02.md).
- Earliest stage — 2.

## Work boundary

Map home mismatch, incomplete job cleanup and unknown results to actionable wording. Correct the guide’s alternate-home statement. Retain explicit deletion confirmation and keep the other client independent.

**Affected paths at review time**

- [visualizer/cmd/crew/main.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/cmd/crew/main.go)
- [visualizer/cmd/crew/disable_test.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/cmd/crew/disable_test.go)
- [visualizer/internal/mcp/office.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/mcp/office.go)
- [visualizer/internal/claudemod/register.js](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/claudemod/register.js)
- [visualizer/internal/viewer/web/app.js](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/viewer/web/app.js)
- [docs/visualizer.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/visualizer.md)

## Acceptance criteria

[OpenSpec requirement](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#requirement-fix-o2-02-surface-unconfirmed-cleanup-in-every-control) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Misleading empty location](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#scenario-fix-o2-02-misleading-empty-location) | the helper runs by absolute path from the wrong home with a deletion request | the CLI returns failure, native responses leave cleanup unconfirmed and neither office displays a deletion success message |
| [Verified stop](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#scenario-fix-o2-02-verified-stop) | an explicit stop removes only the chosen client’s recordings and confirms removal of its job in the verified home | all surfaces agree on Off, the other client is unchanged and retry is harmless |
| [Cleanup still pending](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#scenario-fix-o2-02-cleanup-still-pending) | recordings are gone but removing the scheduled job has not been verified | controls retain the pending state and offer the appropriate recovery action |

## Evidence to retain

Capture CLI exit, native status fields, Codex and Claude messages for each result without displaying recorded titles.
