# A08 · Deliver Visualisation as a conditional Mac capability

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/visualisation-installation/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

## Why

Pixel Office is a locally built integrated plugin. The current installer accepts archive addons only. A separately installed standalone workflow would duplicate the coordinator already in the plugin.

## What Changes

- [VIS1 · Deliver the optional Apple silicon package with its release](../../modular-addon-reliability/stories/VIS1.md)
- [VIS2 · Install Visualisation with a single Core workflow](../../modular-addon-reliability/stories/VIS2.md)

## Capabilities

### New Capabilities

- `visualisation-installation` — Allow a supported Mac to install Visualisation from a matching prebuilt artifact and preserve one workflow per selected client.

## Impact

Conditional on a release offering Visualisation. A Core-only rerun cannot silently switch out an integrated provider. Explain any necessary coordinated update before mutation. An unavailable Mac release blocks only this offering and cannot qualify CLI2 or CLI3.

Review entries · [L01](../../modular-addon-reliability/findings.md#l01), [H05](../../modular-addon-reliability/findings.md#h05), [R07](../../modular-addon-reliability/findings.md#r07), [R13](../../modular-addon-reliability/findings.md#r13)

## Dependencies

| Story | Prerequisites |
| --- | --- |
| [VIS1](../../modular-addon-reliability/stories/VIS1.md) | [BLD1](../../modular-addon-reliability/stories/BLD1.md), [REL1](../../modular-addon-reliability/stories/REL1.md) |
| [VIS2](../../modular-addon-reliability/stories/VIS2.md) | [VIS1](../../modular-addon-reliability/stories/VIS1.md), [INS7](../../modular-addon-reliability/stories/INS7.md), [DX3](../../modular-addon-reliability/stories/DX3.md), [LRN1](../../modular-addon-reliability/stories/LRN1.md) |

Only the named prerequisites constrain each story. This proposal records future work. All implementation and verification tasks remain open.
