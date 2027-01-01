# C12M · Deliver a prebuilt integrated Mac plugin

[Roadmap](../../evaluations-and-failure-prevention/README.md) · [Design](design.md) · [Acceptance](specs/integrated-mac-plugin/spec.md) · [Checklist](tasks.md)

## Why

This change is required only for a native release whose reviewed scope includes the integrated Apple silicon Mac plugin. A missing or unqualified integrated ZIP must leave ordinary Codex and Claude packages, standalone macOS binaries and project learning usable. Every release still needs the full Validate run on its commit, including the webkit job and the integrated plugin build checks. Only the integrated ZIP, its qualification and its readback are conditional.

## What Changes

- [Deliver a prebuilt integrated Mac plugin](../../evaluations-and-failure-prevention/stories/AC-12-08.md).
- Stage the verified archive and native evidence only for the selected channel. Keep this checklist open if the integration is unavailable.

## Capabilities

### New Capabilities

- `integrated-mac-plugin`: Install and recover the verified integrated Mac package with independent controls for recording and project learning.

## Impact

Milestone 5 · Depends on [C07](../govern-lesson-reuse/proposal.md), [C08](../migrate-native-installation/proposal.md), [C09](../provide-offline-diagnostics/proposal.md), [C10](../port-evaluation-workflows/proposal.md), [C11](../remove-bundled-python-runtime/proposal.md) · Proposed lead `coder_pro` · Review level Critical

Consume the ordinary build and role checks from [AC-12-02](../../evaluations-and-failure-prevention/stories/AC-12-02.md), [AC-12-04](../../evaluations-and-failure-prevention/stories/AC-12-04.md), [AC-12-05](../../evaluations-and-failure-prevention/stories/AC-12-05.md). The selected release must then pin and rehearse this archive in AC-12-06 and AC-12-07. No core change depends on completion of this checklist.
