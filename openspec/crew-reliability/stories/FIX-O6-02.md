# FIX-O6-02 · Decide whether replay needs optimization

[Story index](README.md#f04) · [Finding O6](../findings.md#o6) · [F04 design](../../changes/clarify-office-replay-and-retention/design.md) · [Tasks 5.1–5.2](../../changes/clarify-office-replay-and-retention/tasks.md#5-fix-o6-02-decide-whether-replay-needs-optimization)

**P3** · Measurement and decision · Complex review · Proposed lead coder_pro

## Outcome

The replay assessment must preserve a full-history correctness reference and record a measured reason to keep or revisit the current implementation.

## Dependencies

- Requires — [FIX-O6-01](FIX-O6-01.md).
- Direct dependents — None.
- Earliest stage — 4.

## Work boundary

Compare sampled positions, including hidden events, terminal states and truncation boundaries. Record any correctness discrepancy separately from the performance decision. Propose a separate change only if supported by data.

**Affected paths at review time**

- [visualizer/internal/viewer/native.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/viewer/native.go)
- [visualizer/internal/recording/projection.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/projection.go)
- [visualizer/internal/replay/replay.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/replay/replay.go)
- [docs/visualizer.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/visualizer.md)

## Acceptance criteria

[OpenSpec requirement](../../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md#requirement-fix-o6-02-decide-whether-replay-needs-optimization) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Sampled positions](../../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md#scenario-fix-o6-02-sampled-positions) | the same history is projected at early, boundary, middle and final positions | agent identities and states, order, latest plan, token totals and the visible suffix agree with full replay or an explicit discrepancy blocks equivalence |
| [Evidence reviewed](../../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md#scenario-fix-o6-02-evidence-reviewed) | the measurements show a bottleneck, no meaningful bottleneck or insufficient precision | the decision cites the observations and uncertainty without inventing a performance pass threshold or making optimization a prerequisite for the other corrections |

## Evidence to retain

Retain per-cursor equivalence results, reproduction metadata and a written decision with limitations and the next measurement if results are inconclusive.
