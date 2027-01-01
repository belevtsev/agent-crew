# C02 · Curate independent benchmark cases

[Roadmap](../../evaluations-and-failure-prevention/README.md) · [Design](design.md) · [Acceptance](specs/benchmark-cases/spec.md) · [Checklist](tasks.md)

## Why

Synthetic workflows alone cannot say how Crew performs on real requests. Related tasks and visible answers can also inflate success.

## What Changes

- [Describe one reproducible case](../../evaluations-and-failure-prevention/stories/AC-02-01.md).
- [Keep related fixes together](../../evaluations-and-failure-prevention/stories/AC-02-02.md).
- [Add synthetic counting and retry controls](../../evaluations-and-failure-prevention/stories/AC-02-03.md).
- [Qualify a public historical task](../../evaluations-and-failure-prevention/stories/AC-02-04.md).
- [Register a cleared private replay](../../evaluations-and-failure-prevention/stories/AC-02-05.md).
- [Calibrate grader errors](../../evaluations-and-failure-prevention/stories/AC-02-06.md).
- [Check pilot coverage by risk and source](../../evaluations-and-failure-prevention/stories/AC-02-07.md).

## Capabilities

### New Capabilities

- `benchmark-cases`: Let maintainers reproduce a task from an identified source and check the grader before results enter a comparison.

## Impact

Start with `tools/live_cases.py` as a source of behaviors. Use neutral requests and new fixture identities. Public and private task owners control the right to use their inputs.

Milestone 1 · Depends on [C01](../add-outcome-scoring/proposal.md) · Proposed lead `coder_pro` · Critical review for the private access boundary. Complex for isolated case authoring.

The case register shows eligible sources, risk, control results, split and outstanding clearances without revealing protected material.
