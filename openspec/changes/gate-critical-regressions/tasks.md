# C15 · Block confirmed Critical defects and calibrate other gates

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/release-evaluation-policy/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C14](../evaluate-lesson-retrieval/proposal.md)

## 1. AC-15-01 Add deterministic offline validation

[Story](../../evaluations-and-failure-prevention/stories/AC-15-01.md) · [Scenarios](specs/release-evaluation-policy/spec.md#requirement-ac-15-01-add-deterministic-offline-validation) · No earlier story in this change

- [ ] 1.1 Add Go tests, vet and native race jobs alongside the current compatibility selection and independent release checks. Include isolation, unauthorized lesson access, privacy, report and distribution controls. Keep all model access disabled.
- [ ] 1.2 Run the gate with no trial report or credentials. Break a required compatibility check despite a good mock comparison. Confirm publication remains blocked independently.

## 2. AC-15-02 Block confirmed Critical defects

[Story](../../evaluations-and-failure-prevention/stories/AC-15-02.md) · [Scenarios](specs/release-evaluation-policy/spec.md#requirement-ac-15-02-block-confirmed-critical-defects) · After AC-15-01

- [ ] 2.1 Record candidate, severity, independent reproducer, baseline applicability and repair evidence. Distinguish new Critical defects from regressions and unconfirmed alerts. Add offline controls for draft leakage and cross-project disclosure.
- [ ] 2.2 Replay a reproducible regression, a first-release access failure, a single disputed trial and a repaired candidate. Ensure only verified repair of the affected build clears a confirmed blocker.

## 3. AC-15-03 Calibrate risk-based numerical gates

[Story](../../evaluations-and-failure-prevention/stories/AC-15-03.md) · [Scenarios](specs/release-evaluation-policy/spec.md#requirement-ac-15-03-calibrate-risk-based-numerical-gates) · After AC-15-02

- [ ] 3.1 Keep pilot aggregates advisory. Specify per-risk primary outcomes, permissible loss, minimum useful gain, target power, analysis method, family count and cost before a fresh holdout. Version and approve any move to enforcement.
- [ ] 3.2 Simulate unchanged totals with churn, lower cost with poorer quality, missing evidence and a sufficiently powered independent result. Reject a threshold chosen after seeing its holdout.

## 4. AC-15-04 Publish the operator migration guide

[Story](../../evaluations-and-failure-prevention/stories/AC-15-04.md) · [Scenarios](specs/release-evaluation-policy/spec.md#requirement-ac-15-04-publish-the-operator-migration-guide) · After AC-15-01

- [ ] 4.1 Document native command mapping, prebuilt assets, direct doctor, launcher limits, custom settings, roles, rollback, learning privacy, prompt exposure, review, expiry, deletion, spend stops and recovery. Separate contributor-only Python checks and publish measured prompt counts.
- [ ] 4.2 Follow the examples on clean supported systems with Python absent and with traps. Include a custom install, a private synthetic lesson round trip, review refusal, partial report and a broken helper.

## 5. AC-15-05 Rehearse staged rollout and rollback

[Story](../../evaluations-and-failure-prevention/stories/AC-15-05.md) · [Scenarios](specs/release-evaluation-policy/spec.md#requirement-ac-15-05-rehearse-staged-rollout-and-rollback) · After AC-15-03, AC-15-04

- [ ] 5.1 Prepare an offline decision record covering pinned builds and inputs, private clearance, provider limits, observed settings, evidence completeness and explicit stage authorization. Rehearse disabling learning, withdrawal, restoration and resumption.
- [ ] 5.2 Use a fake ledger through 0, 12, 48 and 72. Simulate a mismatched client, revoked advice and a newer database after rollback. Verify no live launch, database downgrade or publication occurs.
