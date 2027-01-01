# C15 · Block confirmed Critical defects and calibrate other gates

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Coordinate `.github/workflows/ci.yml`, `.github/workflows/release.yml`, `tools/release_gate.py` and the operator guides. Existing publication requirements remain in force.

## Goals / Non-Goals

Keep release checks deterministic, block confirmed Critical defects and introduce numerical gates only after independent calibration. Keep model calls out of ordinary CI. A release decision cannot authorize a trial or publication.

## Decisions

Run reproducible offline checks independently of paid trials. Link each confirmed Critical failure to a reproducer and verified repair. Keep suspected Critical findings under investigation. Retain measured outcomes, including verified timeouts, when the matched observations are complete.

Define tolerable loss, minimum useful gain, power and sample size by risk before fresh held-out measurements. Prefer quality and repeatability for high risk, then cost and speed for routine work at adequate quality.

### Final promotion decision

Keep the detailed reproducer private. Publish only the minimum approved decision metadata to the release check, bound to the candidate commit, version, complete inventory and predecessor. A confirmed Critical issue places that candidate on hold immediately. A new verified repair requires its own checks and approval. An inconclusive pilot alone cannot clear or create a confirmed finding.

After C13 and C14 change shipped inputs, rebuild and check the exact final artifacts for the reviewed release scope. Keep standalone macOS checks in both paths. Every release still needs the full Validate run on its commit, including the webkit job and the integrated plugin build checks. Only the integrated ZIP, its qualification and its readback are conditional. An ordinary release has no integrated listing. If the release includes the integrated Mac plugin, require [C12M](../package-integrated-mac-plugin/proposal.md) and reverify the final ZIP and both executable paths per client. Missing qualification blocks that release, including retries. Changing scope requires a new candidate and review. In the [publication workflow](../../../.github/workflows/release.yml), read the current decision immediately before draft promotion and before each marketplace update, including resumed attempts. Coordinate changes to the decision and promotion so stale authorizations cannot win a race. If confirmation fails or a hold appears, stop unpublished work, preserve the evidence and report any already public state. No pilot result can replace existing release requirements.

## Risks / Trade-offs

Small samples and missing evidence can hide harm. Keep noisy estimates advisory. Stop a faulty rollout, preserve receipts and restore a compatible executable and profiles.

## Migration Plan

Add deterministic checks first. Dry-run the release decision table against synthetic evidence. Introduce numerical enforcement only in a separately reviewed policy revision after a fresh study.

## Exit evidence

An offline rehearsal blocks a known Critical defect, preserves the original release gate and leaves pilot-only numerical changes advisory.
