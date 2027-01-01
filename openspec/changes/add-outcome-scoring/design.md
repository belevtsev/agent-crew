# C01 · Grade the final change fairly

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Use one ordinary Standard counting task as the first offline test. Match the protected cases in `tools/live_cases.py` and preserve strict policy qualification in `tools/check_evidence.py`.

## Goals / Non-Goals

Give both clients a common behavioral grade and keep completion, workflow evidence and usage visible independently. Keep client startup, real payments and lesson approval outside this first change.

## Decisions

Keep the grader outside the candidate workspace. Bind its inputs to the complete final change. Compare behavior so alternative implementations can pass.

Use fixture permissions in AC-01-02 before the case manifest exists. Treat protected tests and existing assertions as immutable. Allow a declared new regression or additional assertions at an explicitly editable location. Reject deleted, relaxed, disabled or bypassed expectations and hold ambiguous edits for verification. Grade the allowed candidate against the original controls and its added tests. Record a failing allowed regression as a behavior failure.

Keep the event contract small enough for the ledger and the lesson store to consume without either owning the other. The first build probe checks whether a single Go executable is viable on four targets.

Treat a verified timeout at the agreed client deadline as a failed attempt. If the harness loses evidence of the outcome or the effective settings, the comparison is incomplete. Missing pricing alone affects the cost estimate and spending decision. It cannot change a verified behavioral outcome.

## Risks / Trade-offs

Changing the old checker could invalidate historical reports. Keep this scorer private to the new comparison and revert its entry point independently.

## Migration Plan

Pin the module and toolchain in a separate engine directory. Reproduce the defect, run control variants and record the independent matrix before connecting an adapter. Keep the legacy path active.

## Exit evidence

An offline fixture demonstrates fair scores, rejected scope changes and a recorded correction. The packaging probe reports measurements or explicit gaps.
