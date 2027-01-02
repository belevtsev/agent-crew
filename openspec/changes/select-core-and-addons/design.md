# A01 · Select Core and addons by client

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/addon-selection/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

## Context

The installer currently treats the source of a bundle as a scope decision. A plugin profile can gain a second workflow, while a fresh local setup can miss Core. The latest shared addon head can also refer to a different client.

## Goals / Non-Goals

Give each selected client one Core provider and change only explicitly requested capabilities. Base work. Native integrated checks apply only when the release offers Visualisation.

Keep the current installation format. Historical installer support, receipt import and legacy migration are outside this change. Use isolated profiles and synthetic evidence.

## Decisions

1. Resolve client roots and the desired provider before planning files. A managed integrated plugin can supply the workflow. An unrelated standalone installation must not be added alongside it.
2. Normalize public addon names before reading receipts. The requested client set governs which files may change. For undo, derive affected clients from actual additions, replacements and retirements, including removed destinations.
3. An omitted addon remains installed, including its settings and enrollment. If an integrated package would have to change as part of a Core update, stop before writing and explain the coordinated update.

## Risks / Trade-offs

A single addon transaction can cover several clients. Refuse a narrower undo and identify its required targets. Never split the transaction or treat an unchanged carried row as a changed client.

## Delivery sequence

| Story | Prerequisites |
| --- | --- |
| [INS1](../../modular-addon-reliability/stories/INS1.md) | None |
| [INS2](../../modular-addon-reliability/stories/INS2.md) | [INS1](../../modular-addon-reliability/stories/INS1.md) |
| [INS5](../../modular-addon-reliability/stories/INS5.md) | [INS1](../../modular-addon-reliability/stories/INS1.md) |

## Evidence

- [INS1](../../modular-addon-reliability/stories/INS1.md) — Retain before and after inventories, resolved profile labels, selected owners and the read-only result for every receipt fixture.
- [INS2](../../modular-addon-reliability/stories/INS2.md) — Compare the requested and affected clients with each profile inventory, addon head and remaining shared runtime after each undo.
- [INS5](../../modular-addon-reliability/stories/INS5.md) — Record the normalized selection, client-specific plan, before and after inventories, and absence of enrollment writes for CLI1 through CLI4.

[Verification gate](../../modular-addon-reliability/verification.md) · [Source register](../../modular-addon-reliability/findings.md)
