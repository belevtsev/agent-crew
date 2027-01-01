# C13 · Capture corrections and retrieve guidance automatically

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/workflow-learning/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C05](../add-matched-comparisons/proposal.md), [C12](../package-native-releases/proposal.md)

## 1. AC-13-01 Check project and helper availability

[Story](../../evaluations-and-failure-prevention/stories/AC-13-01.md) · [Scenarios](specs/workflow-learning/spec.md#requirement-ac-13-01-check-project-and-helper-availability) · No earlier story in this change

- [ ] 1.1 Verify the ordinary CLI independently of office availability, including the Claude CLI-only setup. Resolve a separately installed helper from the receipt, never from PATH alone. Enforce current project consent and task permissions. Prevent the coordinator from enabling a project, broadening roots or authorizing its own reviews.
- [ ] 1.2 Use the ordinary C12 distributions while AC-12-08 is pending. Exercise disabled, unavailable, untrusted, read-only and explicitly enabled sessions on both clients. Confirm zero learning activity before enrollment, no automatic downloads and no implicit access after revocation. Cover a read-only request that does not mention lookup and one that forbids it.

## 2. AC-13-02 Retrieve at intake by risk

[Story](../../evaluations-and-failure-prevention/stories/AC-13-02.md) · [Scenarios](specs/workflow-learning/spec.md#requirement-ac-13-02-retrieve-at-intake-by-risk) · After AC-13-01

- [ ] 2.1 Form a bounded request after goal and paths are known and before planning or editing. Use local area for Simple, operation and corrective check for Standard, affected dependencies for Complex and human-approved safeguards for Critical.
- [ ] 2.2 Replay all four risk levels with one applicable, one irrelevant and one unapproved record. Inspect lookup order, scope, result size and the normal no-match path.

## 3. AC-13-03 Refresh advice only on new evidence

[Story](../../evaluations-and-failure-prevention/stories/AC-13-03.md) · [Scenarios](specs/workflow-learning/spec.md#requirement-ac-13-03-refresh-advice-only-on-new-evidence) · After AC-13-02

- [ ] 3.1 Track the bounded lookup context and trigger a fresh check on changed scope, increased risk or an unexpected observed failure. Drop advice invalidated by the new context.
- [ ] 3.2 Change a status read into a persistent write and add one unexpected symptom. Repeat the planned red check and a duplicated notification. Assert the exact lookup sequence.

## 4. AC-13-04 Draft a genuine failure automatically

[Story](../../evaluations-and-failure-prevention/stories/AC-13-04.md) · [Scenarios](specs/workflow-learning/spec.md#requirement-ac-13-04-draft-a-genuine-failure-automatically) · After AC-13-01

- [ ] 4.1 Classify expected baseline failures, environment gaps, unavailable reviewers and confirmed candidate defects. Persist only bounded expected and actual behavior, failed approach, supported cause or uncertainty, conditions, risk, revision and local evidence reference.
- [ ] 4.2 Use a genuine defect, setup failure, reviewer outage, expected red and a marked transcript. Verify one draft for the defect and no raw code, credential, private identifier or transcript.

## 5. AC-13-05 Link recovery and verify the save

[Story](../../evaluations-and-failure-prevention/stories/AC-13-05.md) · [Scenarios](specs/workflow-learning/spec.md#requirement-ac-13-05-link-recovery-and-verify-the-save) · After AC-13-04

- [ ] 5.1 Append the correction, successor digest, check and unaffected control to the original incident. Read the committed receipt before reporting success. Preserve unknown transitions and allow later review after task completion.
- [ ] 5.2 Replay failed A and passing B on both clients with duplicate events, missing intermediate evidence and an ambiguous save. Inspect one draft, ordered references and the user-visible save status.

## 6. AC-13-06 Quarantine evaluation observations

[Story](../../evaluations-and-failure-prevention/stories/AC-13-06.md) · [Scenarios](specs/workflow-learning/spec.md#requirement-ac-13-06-quarantine-evaluation-observations) · After AC-13-05

- [ ] 6.1 Route authorized, sanitized incidents to a separate owner-controlled queue after grading. Resolve consent from the registered source project outside the scored session. Require explicit permission to retain the case’s data. Apply the same consent, review, deletion and expiry rules without exposing hidden answers.
- [ ] 6.2 Inspect the queue and its isolation with simulated records only. Test no consent, mid-save disable, replay, day-30 expiry and cleanup without losing spending receipts. Keep the cross-condition replay in [AC-14-03](../../evaluations-and-failure-prevention/stories/AC-14-03.md).

## 7. AC-13-07 Preserve independent handoffs

[Story](../../evaluations-and-failure-prevention/stories/AC-13-07.md) · [Scenarios](specs/workflow-learning/spec.md#requirement-ac-13-07-preserve-independent-handoffs) · After AC-13-03, AC-13-05, AC-13-06

- [ ] 7.1 Pass relevant checks without reviewer verdicts. Wire permitted post-task observations to AC-07-09 and keep feedback outside read-only and scored sessions. Record why each shipped instruction is needed and what wording it replaces.
- [ ] 7.2 Render both clients and the lightweight variant. Check prompt budgets and repository instruction tests. Replay conflicting guidance, a harmful result, missing use evidence and disabled feedback on a read-only task.

## 8. AC-13-08 Propose a regression test for a verified correction

[Story](../../evaluations-and-failure-prevention/stories/AC-13-08.md) · [Scenarios](specs/workflow-learning/spec.md#requirement-ac-13-08-propose-a-regression-test-for-a-verified-correction) · After AC-13-05, AC-13-07

- [ ] 8.1 Offer a scoped proposal only for an eligible, verified repair. Describe the failing candidate, passing successor, minimal permitted reproducer, expected result, unaffected control and proposed test location. Deduplicate by failure and check identity. Keep protected material private. Keep the proposal in the private project store with its expiry and let the owner close it from the review queue.
- [ ] 8.2 Use a recorded failure and repair, then try an existing test, missing evidence, a protected-only input, a read-only task and disabled learning. Confirm the proposal creates no file in the checkout, ticket, commit, publication or new model call. Expire it, close it and delete its incident and project, and confirm that it no longer blocks a new proposal.
