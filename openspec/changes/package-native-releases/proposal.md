# C12 · Ship one native executable per platform

[Roadmap](../../evaluations-and-failure-prevention/README.md) · [Design](design.md) · [Acceptance](specs/native-distribution/spec.md) · [Checklist](tasks.md)

## Why

Existing release checks allow a two-file inventory and ordinary archive modes. Native builds require verified sizes, permissions and client compatibility.

## What Changes

- [Assemble the embedded installation payload](../../evaluations-and-failure-prevention/stories/AC-12-01.md).
- [Build and measure four native targets](../../evaluations-and-failure-prevention/stories/AC-12-02.md).
- [Verify platform selection and downloads](../../evaluations-and-failure-prevention/stories/AC-12-03.md).
- [Verify Claude specialist delivery](../../evaluations-and-failure-prevention/stories/AC-12-04.md).
- [Verify Codex roles and plugin installation](../../evaluations-and-failure-prevention/stories/AC-12-05.md).
- [Version the release inventory](../../evaluations-and-failure-prevention/stories/AC-12-06.md).
- [Rehearse release readback and recovery](../../evaluations-and-failure-prevention/stories/AC-12-07.md).
- **BREAKING** New releases use a versioned asset inventory. Readers must select the right format before checking asset names and bounds.
- **BREAKING** The launcher loses its embedded doctor in the first release that includes the native executables.

## Capabilities

### New Capabilities

- `native-distribution`: Make each supported platform installable from a verified executable while preserving specialist coverage and earlier release checks.

## Impact

The seven core stories can close without the optional office. For releases that declare the plugin, also qualify [the separate integrated Mac change](../package-integrated-mac-plugin/proposal.md) before accepting its inventory and readback.

Review `tools/build.py`, `tools/release_context.py`, `tools/prepare_directories.py`, `tools/verify_public.sh` and `.github/workflows/release.yml` together.

Milestone 5 · Depends on [C07](../govern-lesson-reuse/proposal.md), [C08](../migrate-native-installation/proposal.md), [C09](../provide-offline-diagnostics/proposal.md), [C10](../port-evaluation-workflows/proposal.md), [C11](../remove-bundled-python-runtime/proposal.md) · Proposed lead `coder_pro` · Review level Critical

All target artifacts reproduce, start natively and preserve the 14 roles for both clients. The immediate pinned two-file predecessor of the first native release still validates.
