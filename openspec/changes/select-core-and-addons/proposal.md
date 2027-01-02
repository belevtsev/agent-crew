# A01 · Select Core and addons by client

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/addon-selection/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

## Why

The installer currently treats the source of a bundle as a scope decision. A plugin profile can gain a second workflow, while a fresh local setup can miss Core. The latest shared addon head can also refer to a different client.

## What Changes

- [INS1 · Validate receipts and bind managed paths to profiles](../../modular-addon-reliability/stories/INS1.md)
- [INS2 · Honor the clients named for rollback](../../modular-addon-reliability/stories/INS2.md)
- [INS5 · Select Core with the target and add each requested capability](../../modular-addon-reliability/stories/INS5.md)

## Capabilities

### New Capabilities

- `addon-selection` — Give each selected client one Core provider and change only explicitly requested capabilities.

## Impact

Base work. Native integrated checks apply only when the release offers Visualisation. A single addon transaction can cover several clients. Refuse a narrower undo and identify its required targets. Never split the transaction or treat an unchanged carried row as a changed client.

Review entries · [R18](../../modular-addon-reliability/findings.md#r18), [R19](../../modular-addon-reliability/findings.md#r19), [H01](../../modular-addon-reliability/findings.md#h01), [R06](../../modular-addon-reliability/findings.md#r06), [H05](../../modular-addon-reliability/findings.md#h05), [R07](../../modular-addon-reliability/findings.md#r07), [R13](../../modular-addon-reliability/findings.md#r13), [R48](../../modular-addon-reliability/findings.md#r48)

## Dependencies

| Story | Prerequisites |
| --- | --- |
| [INS1](../../modular-addon-reliability/stories/INS1.md) | None |
| [INS2](../../modular-addon-reliability/stories/INS2.md) | [INS1](../../modular-addon-reliability/stories/INS1.md) |
| [INS5](../../modular-addon-reliability/stories/INS5.md) | [INS1](../../modular-addon-reliability/stories/INS1.md) |

Only the named prerequisites constrain each story. This proposal records future work. All implementation and verification tasks remain open.
