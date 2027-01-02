# A06 · Match evaluation evidence to the selected installation

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/addon-evaluation-contract/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

## Context

Positional argument pairing can swap the names on two valid archive digests. An installation can contain the Learning companion while the runtime trace records only the Core skill.

## Goals / Non-Goals

Bind every evaluation to the artifacts actually used and distinguish installed files from native discovery. Base work. Native integrated checks apply only when the release offers Visualisation.

Keep the current installation format. Historical installer support, receipt import and legacy migration are outside this change. Use isolated profiles and synthetic evidence.

## Decisions

1. Resolve each public name and archive identity once. Use that mapping through staging, checking, trial setup, collection and final reporting. Keep the premium control Core-only.
2. Derive the required managed catalog per client and variant. Keep observed multiplicity, ignore unrelated personal skills and preserve unverified status when a client supplies no observation.
3. Keep archive comparisons, native plugin checks and Core-only qualification distinct. Validate the comparison actually declared throughout collection and gating. Use synthetic reports for this work.

## Risks / Trade-offs

Evidence can be incomplete even when setup succeeds. Report an exploratory result or refuse qualification instead of treating a missing observation as success.

## Delivery sequence

| Story | Prerequisites |
| --- | --- |
| [EV1](../../modular-addon-reliability/stories/EV1.md) | [INS5](../../modular-addon-reliability/stories/INS5.md) |
| [EV2](../../modular-addon-reliability/stories/EV2.md) | [EV1](../../modular-addon-reliability/stories/EV1.md) |
| [EV3](../../modular-addon-reliability/stories/EV3.md) | [EV2](../../modular-addon-reliability/stories/EV2.md) |

## Evidence

- [EV1](../../modular-addon-reliability/stories/EV1.md) — Retain the selected IDs, independent fixture hashes and preflight and simulated case reports for both argument orders.
- [EV2](../../modular-addon-reliability/stories/EV2.md) — Retain paired synthetic client catalogs, installed inventories and verdicts from preflight through simulated native observations.
- [EV3](../../modular-addon-reliability/stories/EV3.md) — Keep the collector output, validator decision and gate decision for each synthetic report without paid calls or live release operations.

[Verification gate](../../modular-addon-reliability/verification.md) · [Source register](../../modular-addon-reliability/findings.md)
