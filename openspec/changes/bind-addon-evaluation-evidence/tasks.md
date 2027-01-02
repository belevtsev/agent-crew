# A06 · Match evaluation evidence to the selected installation

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/addon-evaluation-contract/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

Base work. Native integrated checks apply only when the release offers Visualisation. Each pair covers the change and the evidence needed before marking the story complete.

## 1. EV1 Use one addon identity map for evaluation

[EV1](../../modular-addon-reliability/stories/EV1.md) · [Acceptance](specs/addon-evaluation-contract/spec.md#requirement-ev1-use-one-addon-identity-map-for-evaluation) · P1 · Evaluation · Requires [INS5](../../modular-addon-reliability/stories/INS5.md)

- [ ] 1.1 Use the same public-name mapping as the installer. Read archive identities once and require an exact one-to-one match with requested IDs. Stage canonical names or reject unsupported naming consistently. Pass one resolved mapping through setup, check, every balanced run and reporting. Keep native plugin verification in VIS2, separate from archive-only evaluation.
- [ ] 1.2 Retain the selected IDs, independent fixture hashes and preflight and simulated case reports for both argument orders.

## 2. EV2 Measure the companion catalog actually exposed by each client

[EV2](../../modular-addon-reliability/stories/EV2.md) · [Acceptance](specs/addon-evaluation-contract/spec.md#requirement-ev2-measure-the-companion-catalog-actually-exposed-by-each-client) · P1 · Evaluation · Requires [EV1](../../modular-addon-reliability/stories/EV1.md)

- [ ] 2.1 Derive the expected catalog per client and variant. Record installed files separately from native observations. Preserve the expected companion and duplicate observations while excluding unrelated personal skills.
- [ ] 2.2 Retain paired synthetic client catalogs, installed inventories and verdicts from preflight through simulated native observations.

## 3. EV3 Separate Core evidence from addon evaluations

[EV3](../../modular-addon-reliability/stories/EV3.md) · [Acceptance](specs/addon-evaluation-contract/spec.md#requirement-ev3-separate-core-evidence-from-addon-evaluations) · P1 · Evaluation and release · Requires [EV2](../../modular-addon-reliability/stories/EV2.md)

- [ ] 3.1 Define the expected evaluation mode and variant inputs at collection. Keep Core evidence Core-only. For an addon run, compare the reported IDs, artifacts and catalogs with the selected build, including at final validation. Keep exploratory reports separate until the complete path supports them.
- [ ] 3.2 Keep the collector output, validator decision and gate decision for each synthetic report without paid calls or live release operations.
