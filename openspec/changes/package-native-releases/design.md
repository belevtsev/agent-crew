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

### Distribution channels

| Channel | Where the native command comes from | Failure behavior |
| --- | --- | --- |
| Direct install and full platform plugins | One verified executable for the selected OS and architecture. The runtime mode is checked after extraction. | Refuse mismatched version, platform, digest or mode before activation. |
| Public Codex marketplace and directory ZIP | Preserve the same portable, non-executable tree in both channels. The matching roles-only installation supplies the verified host CLI and 14 native roles. | Explain missing setup. Skip unavailable learning and never download during discovery or diagnostics. |
| Lightweight Claude directory | Keep all 14 specialists and no executable. Use a separately configured, trusted install only with project consent. | Keep ordinary work available. |

Exercise the actual [directory generator](../../../tools/prepare_directories.py) and both generated representations. Verify files and modes on each host. A full plugin archive and a portable marketplace listing are separate deliverables with separate manifests.

### Release history and recovery

Read the format of each release independently. Preserve the legacy tag and two recorded digests. For a native predecessor pin the tag and the immutable digest of a complete reviewed manifest covering every asset. Persist the predecessor identity with the candidate before promotion so reruns can recover it after the candidate becomes latest.

Rehearse both transitions with a local mirror. Resume only a matching draft and upload only missing members. Reject any unexpected bytes or metadata. Verify the exact predecessor before simulated promotion and then compare the latest release and directory outputs with the reviewed artifacts. Real publication waits for [C15](../gate-critical-regressions/proposal.md) and separate authority.

## Risks / Trade-offs

An unsupported architecture or mismatched package can cause partial upgrades. Refuse it before writes, retain the prior version and block publication on missing readback evidence.

## Migration Plan

Measure builds before approving file limits. Rehearse distribution and readback against a local release mirror and a historical fixture. Publish only through the existing authorized release process.

## Exit evidence

All target artifacts reproduce, start natively and preserve the 14 roles for both clients. An old two-file release still validates.
