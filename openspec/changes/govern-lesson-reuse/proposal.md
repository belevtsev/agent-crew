# C07 · Approve, find and withdraw lessons

[Roadmap](../../evaluations-and-failure-prevention/README.md) · [Design](design.md) · [Acceptance](specs/lesson-reuse/spec.md) · [Checklist](tasks.md)

## Why

An attractive but wrong lesson can turn one mistake into many. A code review alone establishes no permission to reuse advice.

## What Changes

- [Bind review to an immutable lesson version](../../evaluations-and-failure-prevention/stories/AC-07-01.md).
- [Verify routine lessons with executable evidence](../../evaluations-and-failure-prevention/stories/AC-07-02.md).
- [Require two independent Complex decisions](../../evaluations-and-failure-prevention/stories/AC-07-03.md).
- [Require human authority for Critical use](../../evaluations-and-failure-prevention/stories/AC-07-04.md).
- [Share a reviewed general example](../../evaluations-and-failure-prevention/stories/AC-07-05.md).
- [Rank eligible local matches](../../evaluations-and-failure-prevention/stories/AC-07-06.md).
- [Withdraw or supersede advice](../../evaluations-and-failure-prevention/stories/AC-07-07.md).
- [Review pending lessons across sessions](../../evaluations-and-failure-prevention/stories/AC-07-08.md).
- [Track whether a lesson helped or caused harm](../../evaluations-and-failure-prevention/stories/AC-07-09.md).

## Capabilities

### New Capabilities

- `lesson-reuse`: Limit task guidance to applicable, independently reviewed lessons and separately approved, generalized examples.

## Impact

Reuse the verifier and reviewer roles from `roles/catalog.toml`. Decisions about reusable guidance have their own evidence and authority.

Milestone 3 · Depends on [C06](../store-project-lessons/proposal.md) · Proposed lead `coder_pro` · Review level Critical

Review fixtures show eligible advice, refusal after a scope change, a human-approved synthetic example and immediate withdrawal.
