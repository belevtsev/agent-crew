# A02 · Finish interrupted commands exactly once

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/addon-transaction-recovery/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

## Why

The first addon can commit before a second one fails. Retrying can then remove an extra installation. Core finalization can also leave cancellation disabled for the next component.

## What Changes

- [INS3 · Make one rollback safe to retry and keep cancellation working](../../modular-addon-reliability/stories/INS3.md)
- [INS4 · Restore permissions and clean up interrupted repairs](../../modular-addon-reliability/stories/INS4.md)
- [INS6 · Plan every requested change before the first write](../../modular-addon-reliability/stories/INS6.md)
- [INS7 · Resume an interrupted multi-component command](../../modular-addon-reliability/stories/INS7.md)
- [INS8 · Prove upgrade, contention and recovery behavior](../../modular-addon-reliability/stories/INS8.md)

## Capabilities

### New Capabilities

- `addon-transaction-recovery` — Make failures predictable before the first managed write and recover the remaining work after an interruption.

## Impact

Base work. Native integrated checks apply only when the release offers Visualisation. An interruption can expose a committed subset. Report completed components and preserve the remaining plan. Do not promise instantaneous rollback of every visible effect. A conflict in recovery must stop without overwriting a later edit.

Review entries · [B01](../../modular-addon-reliability/findings.md#b01), [H02](../../modular-addon-reliability/findings.md#h02), [R04](../../modular-addon-reliability/findings.md#r04), [R05](../../modular-addon-reliability/findings.md#r05), [M01](../../modular-addon-reliability/findings.md#m01), [R17](../../modular-addon-reliability/findings.md#r17), [B02](../../modular-addon-reliability/findings.md#b02), [R03](../../modular-addon-reliability/findings.md#r03), [R16](../../modular-addon-reliability/findings.md#r16), [R15](../../modular-addon-reliability/findings.md#r15)

## Dependencies

| Story | Prerequisites |
| --- | --- |
| [INS3](../../modular-addon-reliability/stories/INS3.md) | None |
| [INS4](../../modular-addon-reliability/stories/INS4.md) | [INS1](../../modular-addon-reliability/stories/INS1.md) |
| [INS6](../../modular-addon-reliability/stories/INS6.md) | [INS2](../../modular-addon-reliability/stories/INS2.md), [INS4](../../modular-addon-reliability/stories/INS4.md), [INS5](../../modular-addon-reliability/stories/INS5.md) |
| [INS7](../../modular-addon-reliability/stories/INS7.md) | [INS3](../../modular-addon-reliability/stories/INS3.md), [INS6](../../modular-addon-reliability/stories/INS6.md) |
| [INS8](../../modular-addon-reliability/stories/INS8.md) | [INS7](../../modular-addon-reliability/stories/INS7.md) |

Only the named prerequisites constrain each story. This proposal records future work. All implementation and verification tasks remain open.
