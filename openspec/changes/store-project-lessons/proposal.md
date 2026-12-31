# C06 · Keep incidents private to an enabled project

[Roadmap](../../evaluations-and-failure-prevention/README.md) · [Design](design.md) · [Acceptance](specs/project-lesson-storage/spec.md) · [Checklist](tasks.md)

## Why

A repository name is insufficient proof of consent. A local failure record may contain sensitive facts and must survive concurrent work.

## What Changes

- [Enable learning for a verified project](../../evaluations-and-failure-prevention/stories/AC-06-01.md).
- [Isolate and migrate local state](../../evaluations-and-failure-prevention/stories/AC-06-02.md).
- [Make lookup genuinely read-only](../../evaluations-and-failure-prevention/stories/AC-06-03.md).
- [Commit each incident once](../../evaluations-and-failure-prevention/stories/AC-06-04.md).
- [Expire unapproved drafts after 30 days](../../evaluations-and-failure-prevention/stories/AC-06-05.md).
- [Disable and delete independently](../../evaluations-and-failure-prevention/stories/AC-06-06.md).
- [Confirm project learning before first use](../../evaluations-and-failure-prevention/stories/AC-06-07.md).

## Capabilities

### New Capabilities

- `project-lesson-storage`: Let a project owner control learning, preserve one record per observed incident and expire unapproved drafts predictably.

## Impact

Use `agent-crew learn` in the same Go module. Borrow SQLite experience from `visualizer/go.mod` while keeping the recording process and data independent.

Milestone 3 · Depends on [C01](../add-outcome-scoring/proposal.md) · Proposed lead `coder_pro` · Review level Critical

Two clients can record the same incident once. An unrelated clone has no access. Boundary-clock tests demonstrate expiry, disabling and deletion.
