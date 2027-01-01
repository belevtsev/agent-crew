# C14 · Test whether retrieval prevents repeat mistakes

[Roadmap](../../evaluations-and-failure-prevention/README.md) · [Design](design.md) · [Acceptance](specs/retrieval-experiment/spec.md) · [Checklist](tasks.md)

## Why

A passing task cannot show whether a lesson arrived or helped. A related but inapplicable lesson can cause new mistakes.

## What Changes

- [Freeze the eligible collection](../../evaluations-and-failure-prevention/stories/AC-14-01.md).
- [Define the three retrieval conditions](../../evaluations-and-failure-prevention/stories/AC-14-02.md).
- [Constrain lookup permissions](../../evaluations-and-failure-prevention/stories/AC-14-03.md).
- [Trace retrieval from request to use](../../evaluations-and-failure-prevention/stories/AC-14-04.md).
- [Measure recurrence and harm](../../evaluations-and-failure-prevention/stories/AC-14-05.md).
- [Measure retrieval quality independently of task success](../../evaluations-and-failure-prevention/stories/AC-14-06.md).
- [Verify readiness before any live pilot launch](../../evaluations-and-failure-prevention/stories/AC-14-07.md).

## Capabilities

### New Capabilities

- `retrieval-experiment`: Compare no guidance, supplied guidance and automatic lookup on the same candidate with controlled access to a frozen collection.

## Impact

Use only the last 24 proposed launch slots for retrieval. Complete offline readiness before the first live start. The first 48 and historical suites remain isolated from all lesson data.

Milestone 6 · Depends on [C13](../integrate-workflow-learning/proposal.md) · Proposed lead `coder_pro` · Review level Critical

Stub clients and the actual lookup helper demonstrate both controls, successful retrieval, abstention and an unverified delivery without spending quota.
