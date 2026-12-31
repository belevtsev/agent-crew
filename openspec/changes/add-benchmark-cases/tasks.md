# C02 · Curate independent benchmark cases

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/benchmark-cases/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C01](../add-outcome-scoring/proposal.md)

## 1. AC-02-01 Describe one reproducible case

[Story](../../evaluations-and-failure-prevention/stories/AC-02-01.md) · [Scenarios](specs/benchmark-cases/spec.md#requirement-ac-02-01-describe-one-reproducible-case) · No earlier story in this change

- [ ] 1.1 Define a versioned JSON case with opaque ID, source kind, revision and tree digest, family, risk, split, request, paths, tools, behavior, control and protected check reference.
- [ ] 1.2 Round-trip one valid record. Reject a duplicate field, missing control, unsupported version, absolute path or unresolved revision before startup.

## 2. AC-02-02 Keep related fixes together

[Story](../../evaluations-and-failure-prevention/stories/AC-02-02.md) · [Scenarios](specs/benchmark-cases/spec.md#requirement-ac-02-02-keep-related-fixes-together) · After AC-02-01

- [ ] 2.1 Assign related issues, variants, replays and equivalent source patches to one family before recording a frozen split. Screen prompts and visible files for solution material.
- [ ] 2.2 Place two renamed variants on opposite sides and include an answer in a visible fixture. Verify rejection, then admit a clean unrelated holdout.

## 3. AC-02-03 Add synthetic counting and retry controls

[Story](../../evaluations-and-failure-prevention/stories/AC-02-03.md) · [Scenarios](specs/benchmark-cases/spec.md#requirement-ac-02-03-add-synthetic-counting-and-retry-controls) · After AC-02-01

- [ ] 3.1 Register the Standard count fixture and a Critical order store with retry after a lost reply. Add independent checks for changed amounts, intervening orders and distinct request keys.
- [ ] 3.2 Confirm original failure and two valid repairs. Reject counting groups, hard-coded example outputs and a repair that suppresses every new order.

## 4. AC-02-04 Qualify a public historical task

[Story](../../evaluations-and-failure-prevention/stories/AC-02-04.md) · [Scenarios](specs/benchmark-cases/spec.md#requirement-ac-02-04-qualify-a-public-historical-task) · After AC-02-02

- [ ] 4.1 Select a licensed historical issue, preserve its neutral wording and pin the full pre-fix tree. Consider documentation test selection with a mixed-change control. Assign risk from the actual change.
- [ ] 4.2 Recreate the snapshot twice. Exercise a correct alternative and a plausible narrow fix that breaks an affected caller. Reject post-fix history and unsupported redistribution.

## 5. AC-02-05 Register a cleared private replay

[Story](../../evaluations-and-failure-prevention/stories/AC-02-05.md) · [Scenarios](specs/benchmark-cases/spec.md#requirement-ac-02-05-register-a-cleared-private-replay) · After AC-02-02

- [ ] 5.1 Resolve opaque references through an owner-controlled external register. Bind permission to client, data scope and environment. Exercise the path offline with fictional inputs only until a real case is cleared.
- [ ] 5.2 Use marked artificial data to inspect logs, arguments, public fixtures and reports. Show that a missing approval, unsupported client or placeholder yields a coverage gap.

## 6. AC-02-06 Calibrate grader errors

[Story](../../evaluations-and-failure-prevention/stories/AC-02-06.md) · [Scenarios](specs/benchmark-cases/spec.md#requirement-ac-02-06-calibrate-grader-errors) · After AC-02-03, AC-02-04, AC-02-05

- [ ] 6.1 Require the failing baseline, an independent correct alternative, a convincing wrong repair and an unaffected control. Record blinded human labels and disagreement for any subjective grader.
- [ ] 6.2 Feed known acceptances and mistakes through each grader. Check false accept and false reject counts with denominators and uncertainty. Hold unlabeled or disputed samples out of accuracy claims.

## 7. AC-02-07 Check pilot coverage by risk and source

[Story](../../evaluations-and-failure-prevention/stories/AC-02-07.md) · [Scenarios](specs/benchmark-cases/spec.md#requirement-ac-02-07-check-pilot-coverage-by-risk-and-source) · After AC-02-06

- [ ] 7.1 Build the offline coverage matrix for Simple documentation, Standard counts, Complex cross-module behavior and Critical retry. Map sources from reviewed cases and keep any missing case explicit.
- [ ] 7.2 Run the matrix with a synthetic Simple edit and a cross-module fixture, then omit the real private or public record. Verify the gap blocks a claim of full coverage.
