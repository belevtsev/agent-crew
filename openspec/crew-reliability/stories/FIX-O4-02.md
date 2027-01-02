# FIX-O4-02 · Redraw the Claude pane on failure and recovery

[Story index](README.md#f04) · [Finding O4](../findings.md#o4) · [F04 design](../../changes/clarify-office-replay-and-retention/design.md) · [Tasks 2.1–2.2](../../changes/clarify-office-replay-and-retention/tasks.md#2-fix-o4-02-redraw-the-claude-pane-on-failure-and-recovery)

**P2** · Claude pane readiness · Complex review · Proposed lead coder

## Outcome

The Claude pane must show an unavailable or visibly stale state on frame failure and restore fresh content without reopening the pane.

## Dependencies

- Requires — [FIX-O4-01](FIX-O4-01.md).
- Direct dependents — None.
- Earliest stage — 2.

## Work boundary

Make read outcome part of the redraw decision. Keep cache reuse for confirmed unchanged reads only. Prevent late responses from restoring a deleted view and keep controls operable in short panes.

**Affected paths at review time**

- [visualizer/internal/claudemod/register.js](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/claudemod/register.js)
- [visualizer/cmd/crew/pane_ui_test.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/cmd/crew/pane_ui_test.go)
- [visualizer/internal/claudemod/register_test.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/claudemod/register_test.go)

## Acceptance criteria

[OpenSpec requirement](../../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md#requirement-fix-o4-02-redraw-the-claude-pane-on-failure-and-recovery) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Repeated failures](../../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md#scenario-fix-o4-02-repeated-failures) | the pane shows A, receives an unchanged reply, then receives two failed reads while recording remains on | the cache hit preserves A, the first failure removes its live claim, the second stays visibly unavailable and controls remain usable |
| [Recovery without reopening](../../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md#scenario-fix-o4-02-recovery-without-reopening) | a successful read follows failure with either the same token or a new frame B | the pane restores a verified current display, clears the warning and never labels an unverified cached frame as live |
| [Deletion while reading](../../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md#scenario-fix-o4-02-deletion-while-reading) | an old response returns after recording has been turned off | neither the image nor plan steps reappear |

## Evidence to retain

Retain the rendered line and control sequence for graphics and text-only fixtures with no real session data.
