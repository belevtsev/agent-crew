# C15 · Block confirmed Critical defects and calibrate other gates

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Coordinate `.github/workflows/ci.yml`, `.github/workflows/release.yml`, `tools/release_gate.py` and the operator guides. Existing publication requirements remain in force.

## Goals / Non-Goals

Keep release checks deterministic, block confirmed Critical defects and introduce numerical gates only after independent calibration. Keep model calls out of ordinary CI. A release decision cannot authorize a trial or publication.

## Decisions

Run reproducible offline checks independently of paid trials. Link each confirmed Critical failure to a reproducer and verified repair. Keep unconfirmed reports explicitly incomplete.

Define tolerable loss, minimum useful gain, power and sample size by risk before fresh held-out measurements. Prefer quality and repeatability for high risk, then cost and speed for routine work at adequate quality.

## Risks / Trade-offs

Small samples and missing evidence can hide harm. Keep noisy estimates advisory. Stop a faulty rollout, preserve receipts and restore a compatible executable and profiles.

## Migration Plan

Add deterministic checks first. Dry-run the release decision table against synthetic evidence. Introduce numerical enforcement only in a separately reviewed policy revision after a fresh study.

## Exit evidence

An offline rehearsal blocks a known Critical defect, preserves the original release gate and leaves pilot-only numerical changes advisory.
