# FIX-O3-01 · Give each recording handover a distinct identity

[Story index](README.md#f03) · [Finding O3](../findings.md#o3) · [F03 design](../../changes/guard-office-recording-ownership/design.md) · [Tasks 5.1–5.2](../../changes/guard-office-recording-ownership/tasks.md#5-fix-o3-01-give-each-recording-handover-a-distinct-identity)

**P1** · Hold integrated Mac delivery · Critical review · Proposed lead coder_pro

## Outcome

The service must distinguish each authorized profile binding even when the recording generation is reused or the original profile returns.

## Dependencies

- Requires — None.
- Direct dependents — [FIX-O3-02](FIX-O3-02.md).
- Earliest stage — 1.

## Work boundary

Choose a binding revision tied to the client, installation and profile. Change it on handover and make its publication atomic with the switch. Keep existing recordings and the retention deadline intact.

**Affected paths at review time**

- [visualizer/internal/office/install.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/install.go)
- [visualizer/internal/office/lifecycle.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/lifecycle.go)
- [visualizer/internal/office/install_test.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/install_test.go)
- [visualizer/internal/state/state.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/state/state.go)

## Acceptance criteria

[OpenSpec requirement](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#requirement-fix-o3-01-give-each-recording-handover-a-distinct-identity) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Profile switch and return](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#scenario-fix-o3-01-profile-switch-and-return) | an owner resumes from A to B and later from B back to A | three binding identities are distinguishable, only the latest profile can record and previously saved sessions remain available to the authorized owner |
| [Failed handover](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md#scenario-fix-o3-01-failed-handover) | saving a replacement binding fails | no half-published profile is authorized and the original state remains recoverable without deleting recordings |

## Evidence to retain

Record the sequence of binding identities, state transitions and session inventory without exposing raw home paths.
