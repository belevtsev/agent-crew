# A05 · Report actual addon health offline

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/installed-addon-diagnostics/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

## Why

A missing directory or companion can still yield a clean result. The integrated plugin has a different installation layout and one unreadable entry can prevent later checks.

## What Changes

- [DX1 · Check installed addons against their receipts](../../modular-addon-reliability/stories/DX1.md)
- [DX2 · Keep offline diagnostics useful when one addon is unreadable](../../modular-addon-reliability/stories/DX2.md)
- [DX3 · Distinguish plugin management from archive installation](../../modular-addon-reliability/stories/DX3.md)
- [DX4 · Package declared doctor commands and normalize errors](../../modular-addon-reliability/stories/DX4.md)

## Capabilities

### New Capabilities

- `installed-addon-diagnostics` — Use local receipts and actual installed data to report per-client health, availability and activation separately.

## Impact

Base work. Native integrated checks apply only when the release offers Visualisation. Some plugin state cannot be proved offline. Report uncertainty without starting a client, running an addon or changing consent.

Review entries · [R08](../../modular-addon-reliability/findings.md#r08), [R09](../../modular-addon-reliability/findings.md#r09), [R28](../../modular-addon-reliability/findings.md#r28), [R34](../../modular-addon-reliability/findings.md#r34), [R20](../../modular-addon-reliability/findings.md#r20), [R29](../../modular-addon-reliability/findings.md#r29), [R30](../../modular-addon-reliability/findings.md#r30), [R31](../../modular-addon-reliability/findings.md#r31), [R32](../../modular-addon-reliability/findings.md#r32), [L01](../../modular-addon-reliability/findings.md#l01), [R24](../../modular-addon-reliability/findings.md#r24), [R33](../../modular-addon-reliability/findings.md#r33), [R15](../../modular-addon-reliability/findings.md#r15)

## Dependencies

| Story | Prerequisites |
| --- | --- |
| [DX1](../../modular-addon-reliability/stories/DX1.md) | [INS1](../../modular-addon-reliability/stories/INS1.md), [INS5](../../modular-addon-reliability/stories/INS5.md) |
| [DX2](../../modular-addon-reliability/stories/DX2.md) | [INS1](../../modular-addon-reliability/stories/INS1.md) |
| [DX3](../../modular-addon-reliability/stories/DX3.md) | None |
| [DX4](../../modular-addon-reliability/stories/DX4.md) | None |

Only the named prerequisites constrain each story. This proposal records future work. All implementation and verification tasks remain open.
