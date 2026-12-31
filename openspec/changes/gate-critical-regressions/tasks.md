# C15 · Block confirmed Critical defects and calibrate other gates

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/release-evaluation-policy/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C14](../evaluate-lesson-retrieval/proposal.md)

## 1. AC-15-01 Add deterministic offline validation

[Story](../../evaluations-and-failure-prevention/stories/AC-15-01.md) · [Scenarios](specs/release-evaluation-policy/spec.md#requirement-ac-15-01-add-deterministic-offline-validation) · No earlier story in this change

- [ ] 1.1 Keep existing compatibility and publication checks. Add Go tests, vet, native race jobs and offline controls for isolation, opt-in, privacy, evidence and distributions. Validate OpenSpec deltas, story links and dependencies on plan changes. Keep all model access disabled.
- [ ] 1.2 Run without model credentials or trial reports. Break a required compatibility check despite a good comparison. Test a broken story link, stale prerequisite and dependency cycle against a known valid plan.

## 2. AC-15-02 Block confirmed Critical defects

[Story](../../evaluations-and-failure-prevention/stories/AC-15-02.md) · [Scenarios](specs/release-evaluation-policy/spec.md#requirement-ac-15-02-block-confirmed-critical-defects) · After AC-15-01

- [ ] 2.1 Record the candidate, severity, private reproducer reference, baseline applicability, resolution and verified repair. Make a current decision available without copying private evidence. Recheck the exact candidate before draft publication and each marketplace promotion, including retries. Serialize the final decision with approval changes.
- [ ] 2.2 Record a confirmed defect after green CI, after staging and before a resumed promotion. Simulate missing authority, a mismatched build, an unresolved hold and a repaired replacement. Confirm the stopped operation stays unpublished until new independent evidence and explicit release approval are valid.

## 3. AC-15-03 Calibrate risk-based numerical gates

[Story](../../evaluations-and-failure-prevention/stories/AC-15-03.md) · [Scenarios](specs/release-evaluation-policy/spec.md#requirement-ac-15-03-calibrate-risk-based-numerical-gates) · After AC-15-02

- [ ] 3.1 Keep pilot aggregates advisory. Specify per-risk primary outcomes, permissible loss, minimum useful gain, target power, analysis method, family count and cost before a fresh holdout. Version and approve any move to enforcement.
- [ ] 3.2 Simulate unchanged totals with churn, lower cost with poorer quality, missing evidence and a sufficiently powered independent result. Reject a threshold chosen after seeing its holdout.

## 4. AC-15-04 Publish the operator migration guide

[Story](../../evaluations-and-failure-prevention/stories/AC-15-04.md) · [Scenarios](specs/release-evaluation-policy/spec.md#requirement-ac-15-04-publish-the-operator-migration-guide) · After AC-15-01

- [ ] 4.1 Document native commands, prebuilt inputs, portable and full packages, roles-only migration and the integrated Mac download, verification, client selection, independent office controls, upgrade and recovery. Include enrollment, reviews, feedback, withdrawal, deletion, expiry, readiness and release holds. Keep Python build instructions contributor-only.
- [ ] 4.2 Follow the guide on clean machines without Python and with interpreter traps. Exercise the Apple silicon download on one client and both without Go. Cover the recording deletion decision and cleanup before replacement, enrollment, receipts, review, quarantine, withdrawal, partial results and blocked promotion.

## 5. AC-15-05 Rehearse staged rollout and rollback

[Story](../../evaluations-and-failure-prevention/stories/AC-15-05.md) · [Scenarios](specs/release-evaluation-policy/spec.md#requirement-ac-15-05-rehearse-staged-rollout-and-rollback) · After AC-15-03, AC-15-04

- [ ] 5.1 Use [the pilot readiness checks](../../evaluations-and-failure-prevention/stories/AC-14-07.md) and a fake ledger for stage decisions. Separately rehearse the final release gate on the complete post-integration build. Exercise consent withdrawal, restoration and recovery without conflating the two authorities.
- [ ] 5.2 Rehearse 0, 12, 48 and 72. Simulate a mismatched client, revoked consent, changed advice, a newer store and a late Critical finding. Rebuild and recheck both plugin outputs after workflow integration. Verify no real launches, downgrade, tag, release or marketplace changes.
