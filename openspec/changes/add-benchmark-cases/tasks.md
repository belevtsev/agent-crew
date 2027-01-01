# C02 · Curate independent benchmark cases

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/benchmark-cases/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C01](../add-outcome-scoring/proposal.md)

## 1. AC-02-01 Describe one reproducible case

[Story](../../evaluations-and-failure-prevention/stories/AC-02-01.md) · [Scenarios](specs/benchmark-cases/spec.md#requirement-ac-02-01-describe-one-reproducible-case) · No earlier story in this change

- [ ] 1.1 Encode source, revision and tree digest, family, risk, split, request, paths, tools, behavior, controls and protected check reference in the versioned case. Map its test permissions to the [grading rules](../../evaluations-and-failure-prevention/stories/AC-01-02.md) and freeze the policy with the case. State the allowed paths and test locations in the visible request.
- [ ] 1.2 Round-trip a valid record with an authorized test addition. Reject duplicate fields, absolute paths, missing controls, unknown versions, ambiguous test permissions, a visible request that omits them and unresolved revisions. Verify an undeclared test stays immutable even in a broadly allowed directory.

## 2. AC-02-02 Keep related fixes together

[Story](../../evaluations-and-failure-prevention/stories/AC-02-02.md) · [Scenarios](specs/benchmark-cases/spec.md#requirement-ac-02-02-keep-related-fixes-together) · After AC-02-01

- [ ] 2.1 Register calibration, rehearsal, demonstration and tuning families together. Trace issue lineage, common source patches and related variants before freezing independent measurement families. Screen prompt and visible files for answers.
- [ ] 2.2 Reject a renamed retry, the worked count example with different list sizes, a duplicate historical patch and an exposed answer. Admit an independent case with the same risk and broad topic.

## 3. AC-02-03 Add synthetic counting and retry controls

[Story](../../evaluations-and-failure-prevention/stories/AC-02-03.md) · [Scenarios](specs/benchmark-cases/spec.md#requirement-ac-02-03-add-synthetic-counting-and-retry-controls) · After AC-02-02

- [ ] 3.1 Register the nested count fixture and lost-reply order store as offline calibration only. Check changed amounts, intervening orders and independent keys. Write the measured Standard case, which counts distinct active records across pages, and the measured Critical case, a retry during a concurrent queue handoff, as the [pilot allocation](../../evaluations-and-failure-prevention/pilot.md#proposed-case-allocation) describes. Keep their protected checks and reference solutions with the evaluator-only inputs, outside public Git.
- [ ] 3.2 Confirm baseline failures, two valid repairs and plausible bad solutions for all four cases. Reject any schedule that treats either rehearsal or a derived variant as an independent measured task.

## 4. AC-02-04 Qualify a public historical task

[Story](../../evaluations-and-failure-prevention/stories/AC-02-04.md) · [Scenarios](specs/benchmark-cases/spec.md#requirement-ac-02-04-qualify-a-public-historical-task) · After AC-02-02

- [ ] 4.1 Select a licensed historical issue that needed only a documentation correction, preserve its neutral wording and pin the full pre-fix tree. Check that the protected check fails on that tree. Assign risk from the actual change. A change to executable selection rules needs a higher risk classification and therefore cannot fill the Simple public slot.
- [ ] 4.2 Recreate the snapshot twice. Exercise a correct alternative and a plausible narrow fix that breaks a separate valid reference or example. Reject post-fix history and unsupported redistribution.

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

- [ ] 7.1 Build the four-risk coverage matrix using independently sourced public, private and synthetic holdouts. Record verified family provenance and grader controls separately from the known counting and retry examples.
- [ ] 7.2 Reject reused rehearsal families and a behavior change mislabeled Simple. Omit each real source in turn and inspect the coverage gap. An offline placeholder cannot qualify a measured slot.
