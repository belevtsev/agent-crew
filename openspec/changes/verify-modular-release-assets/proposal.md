# A07 · Build and publish the declared release inventory

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/modular-release-inventory/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

## Why

The release now has optional archive assets. Finding files in a staging directory cannot establish whether the reviewed set is complete. The build also compacts two languages and loads a second module named build.

## What Changes

- [BLD1 · Load the intended Pixel Office builder unambiguously](../../modular-addon-reliability/stories/BLD1.md)
- [BLD2 · Preserve script semantics within the installer size budget](../../modular-addon-reliability/stories/BLD2.md)
- [REL1 · Make release inventory explicit and complete](../../modular-addon-reliability/stories/REL1.md)
- [REL2 · Exercise uploads and document the release checks](../../modular-addon-reliability/stories/REL2.md)

## Capabilities

### New Capabilities

- `modular-release-inventory` — Make the expected artifacts explicit and preserve the behavior and size of the rendered installer.

## Impact

Base work. Native integrated checks apply only when the release offers Visualisation. An intentionally empty archive catalog must still work. If a declared archive is missing, stop before promotion. Rehearse only with offline fixtures, without publishing a release or calling a paid client.

Review entries · [M04](../../modular-addon-reliability/findings.md#m04), [M05](../../modular-addon-reliability/findings.md#m05), [R22](../../modular-addon-reliability/findings.md#r22), [R23](../../modular-addon-reliability/findings.md#r23), [R25](../../modular-addon-reliability/findings.md#r25), [R26](../../modular-addon-reliability/findings.md#r26), [L02](../../modular-addon-reliability/findings.md#l02), [R27](../../modular-addon-reliability/findings.md#r27)

## Dependencies

| Story | Prerequisites |
| --- | --- |
| [BLD1](../../modular-addon-reliability/stories/BLD1.md) | None |
| [BLD2](../../modular-addon-reliability/stories/BLD2.md) | None |
| [REL1](../../modular-addon-reliability/stories/REL1.md) | None |
| [REL2](../../modular-addon-reliability/stories/REL2.md) | [REL1](../../modular-addon-reliability/stories/REL1.md) |

Only the named prerequisites constrain each story. This proposal records future work. All implementation and verification tasks remain open.
