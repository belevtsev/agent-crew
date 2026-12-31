# C01 · Grade the final change fairly

[Roadmap](../../evaluations-and-failure-prevention/README.md) · [Design](design.md) · [Acceptance](specs/outcome-scoring/spec.md) · [Checklist](tasks.md)

## Why

The current evidence checker requires child activity. A stock client can solve an ordinary task alone, so that check cannot decide the common outcome.

## What Changes

- [Score the counting fix offline](../../evaluations-and-failure-prevention/stories/AC-01-01.md).
- [Protect the complete candidate](../../evaluations-and-failure-prevention/stories/AC-01-02.md).
- [Separate completion from behavior](../../evaluations-and-failure-prevention/stories/AC-01-03.md).
- [Score workflow obligations separately](../../evaluations-and-failure-prevention/stories/AC-01-04.md).
- [Link a failed candidate to its repair](../../evaluations-and-failure-prevention/stories/AC-01-05.md).
- [Measure an early native build](../../evaluations-and-failure-prevention/stories/AC-01-06.md).

## Capabilities

### New Capabilities

- `outcome-scoring`: Give both clients a common behavioral grade and keep completion, workflow evidence and usage visible independently.

## Impact

Use one ordinary Standard counting task as the first offline test. Match the protected cases in `tools/live_cases.py` and preserve strict policy qualification in `tools/check_evidence.py`.

Milestone 1 · Depends on the plan decision only · Proposed lead `coder_pro` · Review level Critical

An offline fixture demonstrates fair scores, rejected scope changes and a recorded correction. The packaging probe reports measurements or explicit gaps.
