# C13 · Capture corrections and retrieve guidance automatically

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/workflow-learning/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C05](../add-matched-comparisons/proposal.md), [C12](../package-native-releases/proposal.md)

## 1. AC-13-01 Check project and helper availability

[Story](../../evaluations-and-failure-prevention/stories/AC-13-01.md) · [Scenarios](specs/workflow-learning/spec.md#requirement-ac-13-01-check-project-and-helper-availability) · No earlier story in this change

- [ ] 1.1 Resolve the owner-approved executable by identity, platform and version. Check project consent and task permissions before reading or writing. Handle a configured external CLI for lightweight Claude without installing one.
- [ ] 1.2 Replay disabled, mismatched, unavailable and trusted cases on each client. Check no downloads, scope changes, visualizer dependency or writes on a read-only request.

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

- [ ] 6.1 Route permitted evaluator observations to a separate private draft queue after grading. Filter protected answers and ensure the queue is outside the workspace, report, live project catalog and frozen experiment.
- [ ] 6.2 Save a synthetic evaluation failure, approve it during a replay and inspect subsequent main and retrieval attempts. Verify neither can see the newly approved advice.

## 7. AC-13-07 Preserve independent handoffs

[Story](../../evaluations-and-failure-prevention/stories/AC-13-07.md) · [Scenarios](specs/workflow-learning/spec.md#requirement-ac-13-07-preserve-independent-handoffs) · After AC-13-03, AC-13-05, AC-13-06

- [ ] 7.1 Keep the entry text short and put eligibility details in one reference. Pass only applicable checks, exclude prior verdicts and enforce existing role restrictions. Record why each shipped instruction is needed and what it replaces.
- [ ] 7.2 Render both clients and the lightweight variant. Check prompt budgets and the repository instruction suite. Replay a suggestion that conflicts with local guidance or asks for broader access.
