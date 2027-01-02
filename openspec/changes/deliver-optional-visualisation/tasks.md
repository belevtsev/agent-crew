# A08 · Deliver Visualisation as a conditional Mac capability

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/visualisation-installation/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

Conditional on a release offering Visualisation. Each pair covers the change and the evidence needed before marking the story complete.

## 1. VIS1 Deliver the optional Apple silicon package with its release

[VIS1](../../modular-addon-reliability/stories/VIS1.md) · [Acceptance](specs/visualisation-installation/spec.md#requirement-vis1-deliver-the-optional-apple-silicon-package-with-its-release) · P1 · Build and release · Requires [BLD1](../../modular-addon-reliability/stories/BLD1.md), [REL1](../../modular-addon-reliability/stories/REL1.md)

- [ ] 1.1 Produce the integrated Mac ZIP and its checksum from the same revision as Core. Publish it as an optional, versioned artifact when Visualisation is offered. Support the matching local file for offline installs. The release catalog must distinguish this plugin from archive addons and the ordinary plugin ZIP. Keep Go and other build tools on the build host.
- [ ] 1.2 Retain the source revision, package identity, supported client matrix and offline complete, partial and missing-artifact publication rehearsals.

## 2. VIS2 Install Visualisation with a single Core workflow

[VIS2](../../modular-addon-reliability/stories/VIS2.md) · [Acceptance](specs/visualisation-installation/spec.md#requirement-vis2-install-visualisation-with-a-single-core-workflow) · P1 · Installer and client integration · Requires [VIS1](../../modular-addon-reliability/stories/VIS1.md), [INS7](../../modular-addon-reliability/stories/INS7.md), [DX3](../../modular-addon-reliability/stories/DX3.md), [LRN1](../../modular-addon-reliability/stories/LRN1.md)

- [ ] 2.1 Before writing, confirm the selected client, Apple silicon macOS, required client tools, profile ownership and the matching integrated artifact. Keep the marketplace source at a persistent path. Register the plugin only for selected clients and verify its status. Supply native roles for Codex and use the roles already packaged for Claude. Journal a reversible switch from a managed standalone profile. Preserve client settings and previous sources.
- [ ] 2.2 Retain disposable native readback, role and companion inventories, recording and enrollment states and interruption recovery results for Codex and Claude on Apple silicon.
