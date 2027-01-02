# A07 · Build and publish the declared release inventory

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/modular-release-inventory/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

## Context

The release now has optional archive assets. Finding files in a staging directory cannot establish whether the reviewed set is complete. The build also compacts two languages and loads a second module named build.

## Goals / Non-Goals

Make the expected artifacts explicit and preserve the behavior and size of the rendered installer. Base work. Native integrated checks apply only when the release offers Visualisation.

Keep the current installation format. Historical installer support, receipt import and legacy migration are outside this change. Use isolated profiles and synthetic evidence.

## Decisions

1. Load the intended release module deterministically. Test both entry points using the same fixture. Protect literal shell and Python content during compaction and enforce the byte budget while installer work is in progress.
2. Derive expected archive membership from the reviewed catalog. Check it through local validation, draft uploads, readback and public installation. Test predecessor metadata independently without running a legacy installer.
3. Use upload doubles for empty, partial and complete drafts. Keep the five local base outputs distinct from four current public assets. The optional integrated package has its own additional requirement.

## Risks / Trade-offs

An intentionally empty archive catalog must still work. If a declared archive is missing, stop before promotion. Rehearse only with offline fixtures, without publishing a release or calling a paid client.

## Delivery sequence

| Story | Prerequisites |
| --- | --- |
| [BLD1](../../modular-addon-reliability/stories/BLD1.md) | None |
| [BLD2](../../modular-addon-reliability/stories/BLD2.md) | None |
| [REL1](../../modular-addon-reliability/stories/REL1.md) | None |
| [REL2](../../modular-addon-reliability/stories/REL2.md) | [REL1](../../modular-addon-reliability/stories/REL1.md) |

## Evidence

- [BLD1](../../modular-addon-reliability/stories/BLD1.md) — Retain direct and wrapper invocation results, the repository caller inventory and matching package member lists from the same binary fixture.
- [BLD2](../../modular-addon-reliability/stories/BLD2.md) — Retain original and compacted sample results, syntax-tree comparisons, byte counts and syntax and ShellCheck outcomes for both profiles.
- [REL1](../../modular-addon-reliability/stories/REL1.md) — Retain the reviewed inventory, fixture files and comparison results for candidate, predecessor, draft and public-readback cases.
- [REL2](../../modular-addon-reliability/stories/REL2.md) — Retain the stubbed upload order, draft and published inventories, notes and CI decisions. Keep real services outside the rehearsal.

[Verification gate](../../modular-addon-reliability/verification.md) · [Source register](../../modular-addon-reliability/findings.md)
