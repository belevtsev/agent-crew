# A08 · Deliver Visualisation as a conditional Mac capability

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/visualisation-installation/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

## Context

Pixel Office is a locally built integrated plugin. The current installer accepts archive addons only. A separately installed standalone workflow would duplicate the coordinator already in the plugin.

## Goals / Non-Goals

Allow a supported Mac to install Visualisation from a matching prebuilt artifact and preserve one workflow per selected client. Conditional on a release offering Visualisation.

Keep the current installation format. Historical installer support, receipt import and legacy migration are outside this change. Use isolated profiles and synthetic evidence.

## Decisions

1. Offer a revision-matched Apple silicon package and checksum only on the Visualisation channel. Support both a local file and download. Build dependencies stay on the producer. Base releases never need this optional artifact.
2. Plan a reversible switch using a persistent marketplace source. Codex needs matching native roles and Claude already packages its roles. Retain client settings, previous sources and consent. Self-improving adds its companion independently.
3. Check the client, platform, prerequisites and package before writing Core. Read back registration and verify discovery in new disposable native sessions. Leave recording off for a fresh install and keep existing choices on updates.

## Risks / Trade-offs

A Core-only rerun cannot silently switch out an integrated provider. Explain any necessary coordinated update before mutation. An unavailable Mac release blocks only this offering and cannot qualify CLI2 or CLI3.

## Delivery sequence

| Story | Prerequisites |
| --- | --- |
| [VIS1](../../modular-addon-reliability/stories/VIS1.md) | [BLD1](../../modular-addon-reliability/stories/BLD1.md), [REL1](../../modular-addon-reliability/stories/REL1.md) |
| [VIS2](../../modular-addon-reliability/stories/VIS2.md) | [VIS1](../../modular-addon-reliability/stories/VIS1.md), [INS7](../../modular-addon-reliability/stories/INS7.md), [DX3](../../modular-addon-reliability/stories/DX3.md), [LRN1](../../modular-addon-reliability/stories/LRN1.md) |

## Evidence

- [VIS1](../../modular-addon-reliability/stories/VIS1.md) — Retain the source revision, package identity, supported client matrix and offline complete, partial and missing-artifact publication rehearsals.
- [VIS2](../../modular-addon-reliability/stories/VIS2.md) — Retain disposable native readback, role and companion inventories, recording and enrollment states and interruption recovery results for Codex and Claude on Apple silicon.

[Verification gate](../../modular-addon-reliability/verification.md) · [Source register](../../modular-addon-reliability/findings.md)
