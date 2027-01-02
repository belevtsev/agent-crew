# A07 · Build and publish the declared release inventory

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/modular-release-inventory/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

Base work. Native integrated checks apply only when the release offers Visualisation. Each pair covers the change and the evidence needed before marking the story complete.

## 1. BLD1 Load the intended Pixel Office builder unambiguously

[BLD1](../../modular-addon-reliability/stories/BLD1.md) · [Acceptance](specs/modular-release-inventory/spec.md#requirement-bld1-load-the-intended-pixel-office-builder-unambiguously) · P2 · Build · Requires None

- [ ] 1.1 Choose an explicit module path or distinct module names. Retain the current wrapper entry point and any exports used by repository callers. Keep Pixel Office out of the Core payload and outside ordinary platform requirements.
- [ ] 1.2 Retain direct and wrapper invocation results, the repository caller inventory and matching package member lists from the same binary fixture.

## 2. BLD2 Preserve script semantics within the installer size budget

[BLD2](../../modular-addon-reliability/stories/BLD2.md) · [Acceptance](specs/modular-release-inventory/spec.md#requirement-bld2-preserve-script-semantics-within-the-installer-size-budget) · P1 · Build · Requires None

- [ ] 2.1 Protect shell literal and continuation lines or reject unsupported forms during the build. Preserve Python token boundaries and compare syntax trees. Run the size check on each installer change.
- [ ] 2.2 Retain original and compacted sample results, syntax-tree comparisons, byte counts and syntax and ShellCheck outcomes for both profiles.

## 3. REL1 Make release inventory explicit and complete

[REL1](../../modular-addon-reliability/stories/REL1.md) · [Acceptance](specs/modular-release-inventory/spec.md#requirement-rel1-make-release-inventory-explicit-and-complete) · P1 · Release · Requires None

- [ ] 3.1 Derive the expected archives from the reviewed addon catalog independently of the files found on disk. Compare the exact set and nonempty digests from build through draft, promotion checks and public verification. Keep predecessor validation separate.
- [ ] 3.2 Retain the reviewed inventory, fixture files and comparison results for candidate, predecessor, draft and public-readback cases.

## 4. REL2 Exercise uploads and document the release checks

[REL2](../../modular-addon-reliability/stories/REL2.md) · [Acceptance](specs/modular-release-inventory/spec.md#requirement-rel2-exercise-uploads-and-document-the-release-checks) · P1 · Release · Requires [REL1](../../modular-addon-reliability/stories/REL1.md)

- [ ] 4.1 Promote the mock upload rehearsal into a regression test. Document which assets each step checks and when WebKit runs. Keep model evaluation separate from the offline release workflow.
- [ ] 4.2 Retain the stubbed upload order, draft and published inventories, notes and CI decisions. Keep real services outside the rehearsal.
