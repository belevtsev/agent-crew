# C10 · Move existing evaluation workflows to Go

[Roadmap](../../evaluations-and-failure-prevention/README.md) · [Design](design.md) · [Acceptance](specs/native-evaluations/spec.md) · [Checklist](tasks.md)

## Why

The comparison runner covers only new tasks. Existing live and offline exercises still rely on Python helpers and exact command evidence.

## What Changes

- [Map the evaluation commands and assets](../../evaluations-and-failure-prevention/stories/AC-10-01.md).
- [Port offline workflow controls](../../evaluations-and-failure-prevention/stories/AC-10-02.md).
- [Port the main and direct scenarios](../../evaluations-and-failure-prevention/stories/AC-10-03.md).
- [Port supplemental coverage](../../evaluations-and-failure-prevention/stories/AC-10-04.md).
- [Port the dependent story exercise](../../evaluations-and-failure-prevention/stories/AC-10-05.md).
- [Port role and judge exercises](../../evaluations-and-failure-prevention/stories/AC-10-06.md).
- [Collect and validate historical evidence](../../evaluations-and-failure-prevention/stories/AC-10-07.md).
- [Prepare verified evaluator inputs](../../evaluations-and-failure-prevention/stories/AC-10-08.md).
- **BREAKING** Replace public Python entry points with native commands and publish a migration table. Keep the schema 5 and 6 readers only until the native format passes parity, then remove them.

## Capabilities

### New Capabilities

- `native-evaluations`: Run the documented evaluation workflows with native commands and keep strict verification of schema 5 and 6 evidence until the native format passes parity.

## Impact

Use `docs/live-evaluation.md`, `evals/README.md` and `tools/check_evidence.py` as the migration inventory. Keep prior profile comparisons distinct from stock comparisons.

Milestone 4 · Depends on [C05](../add-matched-comparisons/proposal.md) · Proposed lead `coder_pro` · Review level Critical

Recorded traces from both clients reproduce the established qualification outcomes and reject invented evidence without a user Python runtime.
