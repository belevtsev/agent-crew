# C14 · Test whether retrieval prevents repeat mistakes

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/retrieval-experiment/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C13](../integrate-workflow-learning/proposal.md)

## 1. AC-14-01 Freeze the eligible collection

[Story](../../evaluations-and-failure-prevention/stories/AC-14-01.md) · [Scenarios](specs/retrieval-experiment/spec.md#requirement-ac-14-01-freeze-the-eligible-collection) · No earlier story in this change

- [ ] 1.1 Use the [C05 manifest contract](../../evaluations-and-failure-prevention/stories/AC-05-01.md) to freeze eligible versions, audience, scope, case families and independent scoring inputs before any observation. Keep labels, signatures and policy versions in evaluator-only storage. Exclude related solutions. Recheck consent, version, audience and authority before either delivery.
- [ ] 1.2 Compare identical snapshots and vary the expected lessons, failure criteria and scoring rules independently. Try a leaked answer, later approval, revoked derivative, disabled recipient and missing authority after selection. Verify both delivery routes stop when required and earlier receipts remain intact.

## 2. AC-14-02 Define the three retrieval conditions

[Story](../../evaluations-and-failure-prevention/stories/AC-14-02.md) · [Scenarios](specs/retrieval-experiment/spec.md#requirement-ac-14-02-define-the-three-retrieval-conditions) · After AC-14-01

- [ ] 2.1 Set up independent held-out write and read-only tasks with three candidate-only conditions. Bind approval to show the labeled example to its exact text, both cases and the study audience. Recheck consent at delivery. Keep operational applicability and tool permissions unchanged.
- [ ] 2.2 Generate 24 slots with identical inputs except the assigned intervention. Test missing study approval and revoked opt-in. Verify identical direct text on both approved tasks, a read-only status task in every condition and automatic abstention on the near miss.

## 3. AC-14-03 Constrain lookup permissions

[Story](../../evaluations-and-failure-prevention/stories/AC-14-03.md) · [Scenarios](specs/retrieval-experiment/spec.md#requirement-ac-14-03-constrain-lookup-permissions) · After AC-14-02

- [ ] 3.1 Limit the automatic treatment to one read-only lookup against the frozen corpus through each adapter. Exclude shell access to other learning commands, live databases and the evaluator queue. Keep the direct and no-advice controls isolated.
- [ ] 3.2 Use a real helper, synthetic corpus and two stub clients. Test blocked controls, writes and alternate roots. Approve an AC-13-06 draft mid-replay and verify it reaches no current main, direct, automatic or historical trial. Rehearse withdrawal between selection and handoff.

## 4. AC-14-04 Trace retrieval from request to use

[Story](../../evaluations-and-failure-prevention/stories/AC-14-04.md) · [Scenarios](specs/retrieval-experiment/spec.md#requirement-ac-14-04-trace-retrieval-from-request-to-use) · After AC-14-03

- [ ] 4.1 Record bounded events for availability, request, selection, version, client-confirmed delivery, relevance and observable action. Keep direct prompt delivery distinct. Avoid capturing raw reasoning or private messages.
- [ ] 4.2 Replay a successful lookup, an empty result, a missing delivery receipt, an ignored suggestion and an injected direct prompt. Verify separate native evidence is required for each client.

## 5. AC-14-05 Measure recurrence and harm

[Story](../../evaluations-and-failure-prevention/stories/AC-14-05.md) · [Scenarios](specs/retrieval-experiment/spec.md#requirement-ac-14-05-measure-recurrence-and-harm) · After AC-14-04

- [ ] 5.1 Use the frozen signatures, independent controls and matching rules from AC-14-01. Compare observed same-task pairs for repeated mistakes, avoided repeats, new errors, false matches, elapsed time and cost by client. Keep known replays separate from unseen transfer.
- [ ] 5.2 Replay direct help, an automatic miss, harmful reuse and incomplete evidence. Independently derive recurrence and harm from observed checks and paired outcomes. Reject a changed signature or an unsupported prevention claim even when the reported totals are plausible.

## 6. AC-14-06 Measure retrieval quality independently of task success

[Story](../../evaluations-and-failure-prevention/stories/AC-14-06.md) · [Scenarios](specs/retrieval-experiment/spec.md#requirement-ac-14-06-measure-retrieval-quality-independently-of-task-success) · After AC-14-05

- [ ] 6.1 Extend the C05 checker with the C14 references and role-specific events. Independently derive precision, recall, misses, false matches, correct abstentions, coverage, repeat failures, prevention and harm. Validate condition, observation and version identity before aggregation. Derive rendered results only from checked values.
- [ ] 6.2 Recompute the labeled fixture without trusting submitted metrics. Change one label, signature, scoring rule, selected version, delivery claim or denominator independently. Test a missing scoring file versus an unobserved query, confirm controls earn no automatic credit and require exact replay from unchanged inputs.

## 7. AC-14-07 Verify readiness before any live pilot launch

[Story](../../evaluations-and-failure-prevention/stories/AC-14-07.md) · [Scenarios](specs/retrieval-experiment/spec.md#requirement-ac-14-07-verify-readiness-before-any-live-pilot-launch) · After AC-14-06

- [ ] 7.1 Bind readiness to the exact C05 manifest including test permissions, frozen corpus, relevance labels, failure signatures, scoring rules, case families, controls, native targets, clients, packages, clearance, offline isolation and ledger recovery. Require the independent C14 report replay. Recheck before reservation and dispatch with separate stage approval.
- [ ] 7.2 Rehearse the first start and all checkpoints offline. Remove a reference, relabel a case, change a signature, scoring policy or corpus, revoke permission and fail the report replay. Verify no dispatch on stale proof, no extra retry allowance and explicit continuation.
