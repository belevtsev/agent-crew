# C15 · Block confirmed Critical defects and calibrate other gates

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/release-evaluation-policy/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C14](../evaluate-lesson-retrieval/proposal.md)

## 1. AC-15-01 Add deterministic offline validation

[Story](../../evaluations-and-failure-prevention/stories/AC-15-01.md) · [Scenarios](specs/release-evaluation-policy/spec.md#requirement-ac-15-01-add-deterministic-offline-validation) · No earlier story in this change

- [ ] 1.1 Keep existing compatibility and publication checks. Add Go tests, vet, native race jobs and offline checks for isolation, opt-in, privacy, evidence and distributions. Validate OpenSpec deltas, links and dependencies. Exercise both scopes with fixture inventories and model access disabled. Require the full Validate run, including webkit and the integrated plugin build checks, for every release. Only integrated releases require the integrated ZIP’s qualification and readback.
- [ ] 1.2 Run without credentials or trial reports. With AC-12-08 unavailable, verify that every story outside the optional Mac change stays reachable. Block an integrated release missing qualification. Reject a broken compatibility check even with a good comparison, a stale prerequisite, a dangling link or a cycle in either scope.

## 2. AC-15-02 Block confirmed Critical defects

[Story](../../evaluations-and-failure-prevention/stories/AC-15-02.md) · [Scenarios](specs/release-evaluation-policy/spec.md#requirement-ac-15-02-block-confirmed-critical-defects) · After AC-15-01

- [ ] 2.1 Record the candidate, severity, private reproducer reference, baseline applicability, resolution and verified repair. Expose the current decision without copying private evidence. Bind the decision to the reviewed channel selection and artifact identities. Recheck current holds and the evidence for every selected channel immediately before publication or marketplace promotion, including retries. Serialize decisions with promotion. Call the decision from `.github/workflows/release.yml` before the draft becomes public and before the marketplace branches are pushed.
- [ ] 2.2 Rehearse both scopes. Introduce a Critical hold or withdraw qualification after green CI, after staging and before resumed promotion. Block missing authority, mismatched builds, stale decisions and changed scope. Require fresh independent evidence and explicit approval for a repaired candidate. Confirm an ordinary release needs no integrated ZIP. Check that `.github/workflows/release.yml` calls the release decision before the draft is published and before the marketplace push, and stops on a hold at each.

## 3. AC-15-03 Calibrate risk-based numerical gates

[Story](../../evaluations-and-failure-prevention/stories/AC-15-03.md) · [Scenarios](specs/release-evaluation-policy/spec.md#requirement-ac-15-03-calibrate-risk-based-numerical-gates) · After AC-15-02

- [ ] 3.1 Keep pilot aggregates advisory. Specify per-risk primary outcomes, permissible loss, minimum useful gain, target power, analysis method, family count and cost before a fresh holdout. Version and approve any move to enforcement.
- [ ] 3.2 Simulate unchanged totals with churn, lower cost with poorer quality, missing evidence and a sufficiently powered independent result. Reject a threshold chosen after seeing its holdout. Include a candidate without a current measurement under an enforced limit.

## 4. AC-15-04 Publish the operator migration guide

[Story](../../evaluations-and-failure-prevention/stories/AC-15-04.md) · [Scenarios](specs/release-evaluation-policy/spec.md#requirement-ac-15-04-publish-the-operator-migration-guide) · After AC-15-01

- [ ] 4.1 Document ordinary commands, verified prebuilt packages, roles-only migration, learning controls and recovery independently of the office. Describe only the reviewed release channels as available. For an integrated release, also document Mac verification, client selection, recording consent, cleanup and rollback. Give the macOS download route and the step for a quarantined file.
- [ ] 4.2 Follow the ordinary guide without Python, with interpreter traps and no office artifacts. Check enrollment, receipts, review, quarantine, withdrawal, partial results and promotion holds. When integrated support is declared, also verify the published Apple silicon instructions for both clients without Go.

## 5. AC-15-05 Rehearse staged rollout and rollback

[Story](../../evaluations-and-failure-prevention/stories/AC-15-05.md) · [Scenarios](specs/release-evaluation-policy/spec.md#requirement-ac-15-05-rehearse-staged-rollout-and-rollback) · After AC-15-03, AC-15-04

- [ ] 5.1 Exercise [pilot readiness](../../evaluations-and-failure-prevention/stories/AC-14-07.md) with a fake ledger. Independently rehearse final release checks and rollback on the declared channels after workflow changes. Keep the core path runnable without the integrated ZIP, keep the full Validate run mandatory and require all integrated checks for an integrated candidate.
- [ ] 5.2 Rehearse 0, 12, 48 and 72 starts using stubs. Simulate withdrawn consent, a newer store and a late Critical finding. Verify core recovery without the optional artifact and use a fixture to reject stale integrated claims. For an included plugin, recheck actual final Mac bytes. No real launches, downgrade, tags or publication.
