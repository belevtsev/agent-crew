# FIX-O4-01 · Return distinct outcomes for Claude frame reads

[Story index](README.md#f04) · [Finding O4](../findings.md#o4) · [F04 design](../../changes/clarify-office-replay-and-retention/design.md) · [Tasks 1.1–1.2](../../changes/clarify-office-replay-and-retention/tasks.md#1-fix-o4-01-return-distinct-outcomes-for-claude-frame-reads)

**P2** · Claude pane readiness · Complex review · Proposed lead coder_pro

## Outcome

Each successful pane status response with recording on must distinguish a fresh frame, a verified unchanged frame and an unavailable frame.

## Dependencies

- Requires — None.
- Direct dependents — [FIX-O4-02](FIX-O4-02.md).
- Earliest stage — 1.

## Work boundary

Preserve switch status separately from the render result. Emit a bounded failure reason when listing, reading or rendering fails. Keep unchanged responses small.

**Affected paths at review time**

- [visualizer/cmd/crew/main.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/cmd/crew/main.go)
- [visualizer/internal/claudemod/frame.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/claudemod/frame.go)
- [visualizer/internal/claudemod/frame_test.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/claudemod/frame_test.go)
- [visualizer/cmd/crew/pane_ui_test.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/cmd/crew/pane_ui_test.go)

## Acceptance criteria

[OpenSpec requirement](../../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md#requirement-fix-o4-01-return-distinct-outcomes-for-claude-frame-reads) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Matching token](../../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md#scenario-fix-o4-01-matching-token) | a successful read resolves to the frame the caller has already seen | the reply marks unchanged, carries no redundant image and identifies the same view |
| [Read or render failure](../../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md#scenario-fix-o4-01-read-or-render-failure) | the switch is on but a session cannot be listed, read or rendered | the reply explicitly marks the frame unavailable without returning a success token or the prior plan |
| [New result](../../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md#scenario-fix-o4-01-new-result) | the active session or its cursor changes and rendering succeeds | a complete new frame and token are returned, including the legitimate empty-office view |

## Evidence to retain

Capture synthetic response shapes and byte counts for first display, unchanged, failed and recovered frames.
