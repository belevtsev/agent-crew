# C12 · Ship one native executable per platform

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Review `tools/build.py`, `tools/release_context.py`, `tools/prepare_directories.py`, `tools/verify_public.sh` and `.github/workflows/release.yml` together.

## Goals / Non-Goals

Make each supported platform installable from a verified executable while preserving specialist coverage and earlier release checks. Keep the optional office separate. Do not turn the lightweight Claude package into a binary distribution. The scope is Codex and Claude Code. Other clients need their own stories.

## Decisions

AC-12-01 runs the existing preview and doctor consumers against generated client data before compilation. AC-12-02 verifies the same data inside the compiled native binaries. Then assemble target-specific plugins. Avoid recursive embedding and exclude hidden answers and user state.

Package public task inputs as separate versioned data with a pinned digest. The package includes the expected values of the existing synthetic cases. Resolve protected checks from authorized evaluator storage outside the client workspace. A user needs only the executable for installation and offline diagnosis. For an evaluation, preflight lists the exact input set and any toolchain required by the target project.

Select an exact inventory by release format. Pin each asset name, digest, target, size limit and mode. Verify native execution as well as reproducibility before claiming platform support.

The darwin executables are not notarized, because that needs a paid Apple developer account and a separate maintainer decision. The supported route is the launcher or a `curl` download. For a file downloaded in a browser, the guide gives one exact step. Check the published SHA-256 digest, then remove the `com.apple.quarantine` attribute from that file only. Native checks run both executables from copies that carry the attribute.

### Distribution channels

| Channel | Where the native command comes from | Failure behavior |
| --- | --- | --- |
| Direct install and full platform plugins | One verified executable for the selected OS and architecture. The runtime mode is checked after extraction. | Refuse mismatched version, platform, digest or mode before activation. |
| Integrated Apple silicon Mac archive | Each client has the verified Darwin arm64 CLI for Agent Crew and a distinct office helper for the viewer, hooks and MCP. | Refuse mismatched components before activation. Each feature stays off until separately enabled. |
| Public Codex marketplace and directory ZIP | Preserve the same portable, non-executable tree in both channels. The matching roles-only installation supplies the verified host CLI and 14 native roles. | Explain missing setup. Skip unavailable learning and never download during discovery or diagnostics. |
| Lightweight Claude directory | Keep all 14 specialists and no executable. Use the CLI from the Claude CLI-only setup, only with project consent. | Keep ordinary work available. |

Exercise the actual [directory generator](../../../tools/prepare_directories.py) and both generated representations. Verify files and modes on each host. A full plugin archive and a portable marketplace listing are separate deliverables with separate manifests.

### Conditional Mac release dependency

The maintainer explicitly includes or excludes the integrated plugin in the reviewed native release scope before staging. Bind the choice to the exact candidate and inventory. Never infer inclusion from the build host or archive availability. Unknown scope blocks the release. Changing scope requires a newly reviewed manifest and fresh evidence.

| Reviewed scope | Inventory and readback | Promotion |
| --- | --- | --- |
| Core only | Require the full ordinary inventory, including the supported standalone macOS builds. Exclude the integrated ZIP, its qualification and its readback. Reject an undeclared ZIP. | The full Validate run, including webkit and the integrated plugin build checks, and explicit authorization apply. No integrated download or support claim. |
| Includes the integrated Mac plugin | Require all core evidence plus [AC-12-08](../../evaluations-and-failure-prevention/stories/AC-12-08.md), the exact pinned ZIP, native qualification and successful mirror rehearsal. | Missing, failed or stale integrated evidence blocks the candidate, including retries. Never silently fall back to a core release. |

Separate development from release selection. Use fixtures to exercise both policy branches in C12 and C15. The seven core packaging stories, C13, C14 and C15 can finish independently while [C12M](../package-integrated-mac-plugin/proposal.md) stays open. A simulated archive cannot establish integrated support. Keep existing required CI checks and Critical holds in force. Every release still needs the full Validate run on its commit, including the webkit job and the integrated plugin build checks. Only the integrated ZIP, its qualification and its readback are conditional.

### Release history and recovery

Read the format of each release independently. For the first native release, support only the immediate pinned two-file predecessor, with its tag and two recorded digests. Keep no reader for older releases. For a native predecessor pin the tag and the immutable digest of a complete reviewed manifest covering every asset. Persist the predecessor identity with the candidate before promotion so reruns can recover it after the candidate becomes latest.

Rehearse both transitions with a local mirror. Resume only a matching draft and upload only missing members. Reject any unexpected bytes or metadata. Verify the exact predecessor before simulated promotion and then compare the latest release and directory outputs with the reviewed artifacts. Real publication waits for [C15](../gate-critical-regressions/proposal.md) and separate authority.

## Risks / Trade-offs

An unsupported architecture or mismatched package can cause partial upgrades. Refuse it before writes, retain the prior version and block publication on missing readback evidence.

## Migration Plan

Measure builds before approving file limits. Rehearse distribution and readback against a local release mirror and a fixture of the pinned predecessor. Publish only through the existing authorized release process.

## Exit evidence

All target artifacts reproduce, start natively and preserve the 14 roles for both clients. The immediate pinned two-file predecessor of the first native release still validates.
