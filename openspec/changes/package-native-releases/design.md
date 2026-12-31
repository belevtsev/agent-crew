# C12 · Ship one native executable per platform

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Review `tools/build.py`, `tools/release_context.py`, `tools/prepare_directories.py`, `tools/verify_public.sh` and `.github/workflows/release.yml` together.

## Goals / Non-Goals

Make each supported platform installable from a verified executable while preserving specialist coverage and earlier release checks. Keep the optional office separate. Do not turn the lightweight Claude package into a binary distribution.

## Decisions

Build reviewed client data and the catalog first, embed them in the executable, then assemble target-specific plugins. Avoid recursive embedding and exclude hidden answers and user state.

Package public task inputs as separate versioned data with a pinned digest. Resolve protected checks from authorized evaluator storage outside the client workspace. A user needs only the executable for installation and offline diagnosis. For an evaluation, preflight lists the exact input set and any toolchain required by the target project.

Select an exact inventory by release format. Pin each asset name, digest, target, size limit and mode. Verify native execution as well as reproducibility before claiming platform support.

## Risks / Trade-offs

An unsupported architecture or mismatched package can cause partial upgrades. Refuse it before writes, retain the prior version and block publication on missing readback evidence.

## Migration Plan

Measure builds before approving file limits. Rehearse distribution and readback against a local release mirror and a historical fixture. Publish only through the existing authorized release process.

## Exit evidence

All target artifacts reproduce, start natively and preserve the 14 roles for both clients. An old two-file release still validates.
