# A09 · Explain installation, removal and optional rendering

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/modular-installation-guidance/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

## Why

Core removal leaves addon receipts and private lesson data behind. Current commands and generated plugin guidance disagree on what they install. Several references still describe Archify as bundled.

## What Changes

- [DOC1 · Remove the unsafe uninstall instruction first](../../modular-addon-reliability/stories/DOC1.md)
- [DOC2 · Publish commands that match each installation mode](../../modular-addon-reliability/stories/DOC2.md)
- [DOC3 · Remove stale Archify instructions and protect existing diagrams](../../modular-addon-reliability/stories/DOC3.md)

## Capabilities

### New Capabilities

- `modular-installation-guidance` — Give users accurate commands, distinguish activation from installation and protect data during removal.

## Impact

Base work. Native integrated checks apply only when the release offers Visualisation. Guidance can accidentally change what users install. Check generated instructions and every command in disposable profiles. A future skill or role edit still needs its own documented justification and wording checks.

Review entries · [R02](../../modular-addon-reliability/findings.md#r02), [R53](../../modular-addon-reliability/findings.md#r53), [H05](../../modular-addon-reliability/findings.md#h05), [R07](../../modular-addon-reliability/findings.md#r07), [R13](../../modular-addon-reliability/findings.md#r13), [R48](../../modular-addon-reliability/findings.md#r48), [R51](../../modular-addon-reliability/findings.md#r51), [L02](../../modular-addon-reliability/findings.md#l02), [R14](../../modular-addon-reliability/findings.md#r14), [R21](../../modular-addon-reliability/findings.md#r21), [R49](../../modular-addon-reliability/findings.md#r49), [R50](../../modular-addon-reliability/findings.md#r50), [R54](../../modular-addon-reliability/findings.md#r54)

## Dependencies

| Story | Prerequisites |
| --- | --- |
| [DOC1](../../modular-addon-reliability/stories/DOC1.md) | None |
| [DOC2](../../modular-addon-reliability/stories/DOC2.md) | [DOC1](../../modular-addon-reliability/stories/DOC1.md), [INS7](../../modular-addon-reliability/stories/INS7.md) |
| [DOC3](../../modular-addon-reliability/stories/DOC3.md) | [INS5](../../modular-addon-reliability/stories/INS5.md) |

Only the named prerequisites constrain each story. This proposal records future work. All implementation and verification tasks remain open.
