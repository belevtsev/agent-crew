# C05 · Run and check paired comparisons

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/matched-comparisons/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C02](../add-benchmark-cases/proposal.md), [C03](../isolate-client-configurations/proposal.md), [C04](../control-pilot-spending/proposal.md)

## 1. AC-05-01 Freeze an offline experiment

[Story](../../evaluations-and-failure-prevention/stories/AC-05-01.md) · [Scenarios](specs/matched-comparisons/spec.md#requirement-ac-05-01-freeze-an-offline-experiment) · No earlier story in this change

- [ ] 1.1 Add plan and preflight commands. Fingerprint the client, packages, activation, task trees, scope, settings, protected grader, Go sources, module locks, toolchain, flags, executable and experiment policy.
- [ ] 1.2 Run without credentials or client binaries against recorded manifests. Change one Go file, tool flag and asset independently and confirm each identity mismatch is visible.

## 2. AC-05-02 Schedule matched repetitions

[Story](../../evaluations-and-failure-prevention/stories/AC-05-02.md) · [Scenarios](specs/matched-comparisons/spec.md#requirement-ac-05-02-schedule-matched-repetitions) · After AC-05-01

- [ ] 2.1 Generate two client schedules for each task with stock, prior and candidate configurations. Rotate the first configuration across tasks and reverse order for repetition two. Keep the retrieval slots distinct.
- [ ] 2.2 Check 12 unique Standard slots and 36 additional main slots. Prove each comparison reuses a single candidate observation per repetition and no trial inherits another workspace.

## 3. AC-05-03 Run a controlled comparison

[Story](../../evaluations-and-failure-prevention/stories/AC-05-03.md) · [Scenarios](specs/matched-comparisons/spec.md#requirement-ac-05-03-run-a-controlled-comparison) · After AC-05-02

- [ ] 3.1 Connect preflight, reservation, isolated launch, timing, protected grading and reconciliation. Make live execution explicit. Keep model-free replay and CI on stub adapters and deny all library access during the main comparison.
- [ ] 3.2 Replay both clients and an interrupted run using a fake clock. Attempt live dispatch without authorization. Confirm setup, client and external grading times remain separate.

## 4. AC-05-04 Check reports independently

[Story](../../evaluations-and-failure-prevention/stories/AC-05-04.md) · [Scenarios](specs/matched-comparisons/spec.md#requirement-ac-05-04-check-reports-independently) · After AC-05-03

- [ ] 4.1 Write crew-comparison/v1 JSON outside the checkout. Implement a distinct reader that rejects duplicate keys, unknown fields and conflicting slot identities. Recompute outcomes, coverage, times and prices from retained evidence.
- [ ] 4.2 Mutate a success, client setting, charge, duration and repeated slot. Accept an honest partial report as incomplete and reject a falsely complete one and historical schema inputs.

## 5. AC-05-05 Expose gains and regressions

[Story](../../evaluations-and-failure-prevention/stories/AC-05-05.md) · [Scenarios](specs/matched-comparisons/spec.md#requirement-ac-05-05-expose-gains-and-regressions) · After AC-05-04

- [ ] 5.1 Render Markdown and JSON with both-pass, both-fail, gain, loss and incomplete counts for candidate versus stock and candidate versus prior. Group by client, risk and source. Show first, either and both repetition success.
- [ ] 5.2 Use a balanced fixture with one gain, one loss, one shared pass, one shared failure and one incomplete pair. Check all denominators and keep original pairs after an approved retry.

## 6. AC-05-06 Compute cost per success

[Story](../../evaluations-and-failure-prevention/stories/AC-05-06.md) · [Scenarios](specs/matched-comparisons/spec.md#requirement-ac-05-06-compute-cost-per-success) · After AC-05-04

- [ ] 6.1 Sum attributable spending across all attempts, children, failures and approved replacements per comparison group. Divide by confirmed successes. Keep native units and report time and usage coverage.
- [ ] 6.2 Use two successes costing two credits each and one failure costing one. Check 2.5 credits per success, no duplicate candidate spending, no estimate for missing cost or zero successes.

## 7. AC-05-07 Show limits of the sample

[Story](../../evaluations-and-failure-prevention/stories/AC-05-07.md) · [Scenarios](specs/matched-comparisons/spec.md#requirement-ac-05-07-show-limits-of-the-sample) · After AC-05-05, AC-05-06

- [ ] 7.1 Group paired differences by independent task family with repetitions kept together. Report family counts, uncertainty and minimum detectable change when estimable. Document the analysis method and assumptions.
- [ ] 7.2 Compare repeated variants of one family with independent synthetic families. Verify that more repeats alone never create more independent samples and sparse evidence remains inconclusive.
