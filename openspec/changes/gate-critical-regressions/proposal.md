# C15 · Block confirmed Critical defects and calibrate other gates

[Roadmap](../../evaluations-and-failure-prevention/README.md) · [Design](design.md) · [Acceptance](specs/release-evaluation-policy/spec.md) · [Checklist](tasks.md)

## Why

A small pilot cannot establish a general performance threshold. Confirmed privacy, access and correctness failures still need immediate action.

## What Changes

- [Add deterministic offline validation](../../evaluations-and-failure-prevention/stories/AC-15-01.md).
- [Block confirmed Critical defects](../../evaluations-and-failure-prevention/stories/AC-15-02.md).
- [Calibrate risk-based numerical gates](../../evaluations-and-failure-prevention/stories/AC-15-03.md).
- [Publish the operator migration guide](../../evaluations-and-failure-prevention/stories/AC-15-04.md).
- [Rehearse staged rollout and rollback](../../evaluations-and-failure-prevention/stories/AC-15-05.md).

## Capabilities

### New Capabilities

- `release-evaluation-policy`: Keep release checks deterministic, block confirmed Critical defects and introduce numerical gates only after independent calibration.

## Impact

Coordinate `.github/workflows/ci.yml`, `.github/workflows/release.yml`, `tools/release_gate.py` and the operator guides. Existing publication requirements remain in force.

Milestone 6 · Depends on [C14](../evaluate-lesson-retrieval/proposal.md) · Proposed lead `coder_pro` · Review level Critical

An offline rehearsal blocks a known Critical defect, preserves the original release gate and leaves pilot-only numerical changes advisory.
