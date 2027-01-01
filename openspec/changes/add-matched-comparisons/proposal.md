# C05 · Run and check paired comparisons

[Roadmap](../../evaluations-and-failure-prevention/README.md) · [Design](design.md) · [Acceptance](specs/matched-comparisons/spec.md) · [Checklist](tasks.md)

## Why

An unchanged average can hide equally many newly broken and repaired tasks. Reports also need to reveal incomplete attempts.

## What Changes

- [Freeze an offline experiment](../../evaluations-and-failure-prevention/stories/AC-05-01.md).
- [Schedule matched repetitions](../../evaluations-and-failure-prevention/stories/AC-05-02.md).
- [Run a controlled comparison](../../evaluations-and-failure-prevention/stories/AC-05-03.md).
- [Check reports independently](../../evaluations-and-failure-prevention/stories/AC-05-04.md).
- [Expose gains and regressions](../../evaluations-and-failure-prevention/stories/AC-05-05.md).
- [Compute cost per success](../../evaluations-and-failure-prevention/stories/AC-05-06.md).
- [Show limits of the sample](../../evaluations-and-failure-prevention/stories/AC-05-07.md).

## Capabilities

### New Capabilities

- `matched-comparisons`: Let maintainers compare the candidate with stock and with prior Crew on the same inputs and independently verify every reported result.

## Impact

Add the proposed `agent-crew eval` entry point. Keep the existing role and policy qualifications distinct from comparative evidence.

Milestone 2 · Depends on [C02](../add-benchmark-cases/proposal.md), [C03](../isolate-client-configurations/proposal.md), [C04](../control-pilot-spending/proposal.md) · Proposed lead `coder_pro` · Review level Critical

An offline run yields independently checked JSON and Markdown showing gains, losses, missing evidence and attributable cost by client.
