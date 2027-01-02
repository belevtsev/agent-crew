# FIX-O6-01 · Measure full replay during concurrent recording

[Story index](README.md#f04) · [Finding O6](../findings.md#o6) · [F04 design](../../changes/clarify-office-replay-and-retention/design.md) · [Tasks 4.1–4.2](../../changes/clarify-office-replay-and-retention/tasks.md#4-fix-o6-01-measure-full-replay-during-concurrent-recording)

**P3** · Measurement and decision · Complex review · Proposed lead coder_pro

## Outcome

The measurement must compare 500, 5,000 and 50,000 synthetic rows under a repeatable concurrent reader and writer workload.

## Dependencies

- Requires — [FIX-O3-02](FIX-O3-02.md).
- Direct dependents — [FIX-O6-02](FIX-O6-02.md).
- Earliest stage — 3.

## Work boundary

Record a fixed seed, build, host, sample count, warm-up, event mix and reader and writer schedules. Measure lock wait and hold separately from response size, latency, peak memory and allocations.

**Affected paths at review time**

- [visualizer/internal/recording/store.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/store.go)
- [visualizer/internal/recording/projection.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/projection.go)
- [visualizer/internal/recording/model_usage.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/model_usage.go)
- [visualizer/internal/viewer/native.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/viewer/native.go)
- [visualizer/internal/state/state.go](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/state/state.go)

## Acceptance criteria

[OpenSpec requirement](../../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md#requirement-fix-o6-01-measure-full-replay-during-concurrent-recording) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Scaling series](../../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md#scenario-fix-o6-01-scaling-series) | each size is replayed with the same reader and writer schedule | the evidence reports median and tail timings including slow or failed operations, writer delay, memory use and event loss for each size |
| [Bounded response](../../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md#scenario-fix-o6-01-bounded-response) | a changing live session contains far more than 500 visible rows | the evidence records the number of rows processed separately from the returned suffix and includes the no-reader control |

## Evidence to retain

Publish the method and per-size latency distribution, hook delay, expected and observed event counts, failures, timeouts and allocation data with an idle-reader control.
