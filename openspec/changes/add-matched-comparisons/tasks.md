# C05 · Run and check paired comparisons

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/matched-comparisons/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C02](../add-benchmark-cases/proposal.md), [C03](../isolate-client-configurations/proposal.md), [C04](../control-pilot-spending/proposal.md)

## 1. AC-05-01 Freeze an offline experiment

[Story](../../evaluations-and-failure-prevention/stories/AC-05-01.md) · [Scenarios](specs/matched-comparisons/spec.md#requirement-ac-05-01-freeze-an-offline-experiment) · No earlier story in this change

- [ ] 1.1 Fingerprint client, package, activation, cases, split, trees, test permissions, settings, network policy, grader, Go sources, locks, toolchain, flags, executable and policy. Define a versioned manifest with separate identities for corpus, relevance labels, failure signatures and scoring rules. Use synthetic scoring inputs here. Keep real pilot dispatch closed until AC-14-07.
- [ ] 1.2 Change one input at a time, including a permitted test path, protected control, build flag, lesson version, label, failure signature and denominator rule. Require a new identity even if every attempt trace stays fixed. Replaying unchanged inputs must preserve identity.

## 2. AC-05-02 Schedule matched repetitions

[Story](../../evaluations-and-failure-prevention/stories/AC-05-02.md) · [Scenarios](specs/matched-comparisons/spec.md#requirement-ac-05-02-schedule-matched-repetitions) · After AC-05-01

- [ ] 2.1 Generate two client schedules for each task with stock, prior and candidate configurations. Rotate the first configuration across tasks and reverse order for repetition two. Keep the retrieval slots distinct.
- [ ] 2.2 Check 12 unique Standard slots and 36 additional main slots. Prove each comparison reuses a single candidate observation per repetition and no trial inherits another workspace.

## 3. AC-05-03 Run a controlled comparison

[Story](../../evaluations-and-failure-prevention/stories/AC-05-03.md) · [Scenarios](specs/matched-comparisons/spec.md#requirement-ac-05-03-run-a-controlled-comparison) · After AC-05-02

- [ ] 3.1 Connect preflight, ledger reservation, isolated launch, timing, grading and reconciliation. Require the [pilot readiness decision](../../evaluations-and-failure-prevention/stories/AC-14-07.md) and separate explicit authorization before live pilot work. Default to refusal. Keep main trials isolated from lesson data.
- [ ] 3.2 Use fake clocks and adapters to test both clients, missing or expired readiness despite spending approval, readiness without approval, an interrupted run and separate setup, client and grading durations. No live session is needed to close C05.

## 4. AC-05-04 Check reports independently

[Story](../../evaluations-and-failure-prevention/stories/AC-05-04.md) · [Scenarios](specs/matched-comparisons/spec.md#requirement-ac-05-04-check-reports-independently) · After AC-05-03

- [ ] 4.1 Write crew-comparison/v1 JSON outside the checkout. Independently validate manifest identity, case permissions and source evidence. Reject duplicate keys, unknown fields and slot conflicts. Recompute outcomes, coverage, durations and costs. Provide a fixture-based scoring input check that C14 extends for actual retrieval metrics.
- [ ] 4.2 Mutate successes, settings, charges, time, slot IDs, test permissions and each scoring input digest. Accept an honest partial report as incomplete. Reject substituted labels, signatures, policies and historical formats. No real retrieval operation is needed here.

## 5. AC-05-05 Expose gains and regressions

[Story](../../evaluations-and-failure-prevention/stories/AC-05-05.md) · [Scenarios](specs/matched-comparisons/spec.md#requirement-ac-05-05-expose-gains-and-regressions) · After AC-05-04

- [ ] 5.1 Report both-pass, both-fail, gained, regressed and incomplete counts for each baseline by client, risk and source. Count verified timeouts as failures and exclude incomplete pairs only from paired estimates. Preserve coverage and first, either and both repetition outcomes.
- [ ] 5.2 Replay all five pair types. Compare a confirmed timeout with an instrument failure and check the change in denominators. Keep original pairs after a replacement. Reconcile spending independently even when a pair is excluded.

## 6. AC-05-06 Compute cost per success

[Story](../../evaluations-and-failure-prevention/stories/AC-05-06.md) · [Scenarios](specs/matched-comparisons/spec.md#requirement-ac-05-06-compute-cost-per-success) · After AC-05-04

- [ ] 6.1 Sum attributable spending across all attempts, children, failures and approved replacements per comparison group. Divide by confirmed successes. Keep native units and report time and usage coverage.
- [ ] 6.2 Use two successes costing two credits each and one failure costing one. Check 2.5 credits per success, no duplicate candidate spending, no estimate for missing cost or zero successes.

## 7. AC-05-07 Show limits of the sample

[Story](../../evaluations-and-failure-prevention/stories/AC-05-07.md) · [Scenarios](specs/matched-comparisons/spec.md#requirement-ac-05-07-show-limits-of-the-sample) · After AC-05-05, AC-05-06

- [ ] 7.1 Group paired differences by independent task family with repetitions kept together. Report family counts, uncertainty and minimum detectable change when estimable. Document the analysis method and assumptions.
- [ ] 7.2 Compare repeated variants of one family with independent synthetic families. Verify that more repeats alone never create more independent samples and sparse evidence remains inconclusive.
