# A06 · Match evaluation evidence to the selected installation

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/addon-evaluation-contract/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

## Why

Positional argument pairing can swap the names on two valid archive digests. An installation can contain the Learning companion while the runtime trace records only the Core skill.

## What Changes

- [EV1 · Use one addon identity map for evaluation](../../modular-addon-reliability/stories/EV1.md)
- [EV2 · Measure the companion catalog actually exposed by each client](../../modular-addon-reliability/stories/EV2.md)
- [EV3 · Separate Core evidence from addon evaluations](../../modular-addon-reliability/stories/EV3.md)

## Capabilities

### New Capabilities

- `addon-evaluation-contract` — Bind every evaluation to the artifacts actually used and distinguish installed files from native discovery.

## Impact

Base work. Native integrated checks apply only when the release offers Visualisation. Evidence can be incomplete even when setup succeeds. Report an exploratory result or refuse qualification instead of treating a missing observation as success.

Review entries · [H03](../../modular-addon-reliability/findings.md#h03), [R44](../../modular-addon-reliability/findings.md#r44), [R46](../../modular-addon-reliability/findings.md#r46), [H04](../../modular-addon-reliability/findings.md#h04), [R45](../../modular-addon-reliability/findings.md#r45), [R47](../../modular-addon-reliability/findings.md#r47)

## Dependencies

| Story | Prerequisites |
| --- | --- |
| [EV1](../../modular-addon-reliability/stories/EV1.md) | [INS5](../../modular-addon-reliability/stories/INS5.md) |
| [EV2](../../modular-addon-reliability/stories/EV2.md) | [EV1](../../modular-addon-reliability/stories/EV1.md) |
| [EV3](../../modular-addon-reliability/stories/EV3.md) | [EV2](../../modular-addon-reliability/stories/EV2.md) |

Only the named prerequisites constrain each story. This proposal records future work. All implementation and verification tasks remain open.
