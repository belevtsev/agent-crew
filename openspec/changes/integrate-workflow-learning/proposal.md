# C13 · Capture corrections and retrieve guidance automatically

[Roadmap](../../evaluations-and-failure-prevention/README.md) · [Design](design.md) · [Acceptance](specs/workflow-learning/spec.md) · [Checklist](tasks.md)

## Why

Useful failures can vanish after a successful repair. Agents need timely checks that respect the user’s project and the scope of the current task.

## What Changes

- [Check project and helper availability](../../evaluations-and-failure-prevention/stories/AC-13-01.md).
- [Retrieve at intake by risk](../../evaluations-and-failure-prevention/stories/AC-13-02.md).
- [Refresh advice only on new evidence](../../evaluations-and-failure-prevention/stories/AC-13-03.md).
- [Draft a genuine failure automatically](../../evaluations-and-failure-prevention/stories/AC-13-04.md).
- [Link recovery and verify the save](../../evaluations-and-failure-prevention/stories/AC-13-05.md).
- [Quarantine evaluation observations](../../evaluations-and-failure-prevention/stories/AC-13-06.md).
- [Preserve independent handoffs](../../evaluations-and-failure-prevention/stories/AC-13-07.md).
- [Propose a regression test for a verified correction](../../evaluations-and-failure-prevention/stories/AC-13-08.md).

## Capabilities

### New Capabilities

- `workflow-learning`: Help participating Codex and Claude Code sessions recognize a previous mistake, record a new one and continue when learning is unavailable.

## Impact

Connect `skills/agent-crew/SKILL.md` and scoped guidance to the installed CLI. The coordinator handles handoffs. The helper enforces eligibility and write boundaries.

Milestone 5 · Depends on [C05](../add-matched-comparisons/proposal.md), [C12](../package-native-releases/proposal.md) · Proposed lead `coder_pro` · Review level Critical

An offline two-client replay produces one corrected incident, one appropriate suggestion and no write for a read-only task.
