# C14 · Test whether retrieval prevents repeat mistakes

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/retrieval-experiment/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C13](../integrate-workflow-learning/proposal.md)

## 1. AC-14-01 Freeze the eligible collection

[Story](../../evaluations-and-failure-prevention/stories/AC-14-01.md) · [Scenarios](specs/retrieval-experiment/spec.md#requirement-ac-14-01-freeze-the-eligible-collection) · No earlier story in this change

- [ ] 1.1 Freeze an owner-approved manifest with eligible versions, audience, scope, case families and digest before the first live start. Exclude solutions and related fixes. Recheck project consent, destination, current approval, source harm and scope immediately before either delivery outside the client workspace.
- [ ] 1.2 Compare stable snapshots. Try a target answer, a later approval, a revoked derivative, a disabled recipient and missing authority after selection. Verify both direct and automatic deliveries stop without replacing the frozen data or losing prior receipts.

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

- [ ] 5.1 Define the recurring failure signature and unrelated control before the trial. Compare same-task pairs for repeated mistakes, avoided repeats, new errors, false matches, elapsed time and cost by client. Separate known replay from unseen transfer.
- [ ] 5.2 Use synthetic pairs where direct help works and lookup misses, a near miss causes damage and outcomes are inconclusive. Check that no unobserved use is credited as prevention.

## 6. AC-14-06 Measure retrieval quality independently of task success

[Story](../../evaluations-and-failure-prevention/stories/AC-14-06.md) · [Scenarios](specs/retrieval-experiment/spec.md#requirement-ac-14-06-measure-retrieval-quality-independently-of-task-success) · After AC-14-05

- [ ] 6.1 Freeze independent relevance labels and eligible lesson versions before observation. Compute selection precision, recall, missed eligible items, false matches, correct abstentions and observation coverage for automatic lookup. Keep direct and no-guidance conditions separate.
- [ ] 6.2 Use a labeled offline set with hits, misses, irrelevant returns, empty eligible sets, missing receipts and denied lookups. Verify exact numerators, denominators, unknowns and isolation from task grade, application and costs.

## 7. AC-14-07 Verify readiness before any live pilot launch

[Story](../../evaluations-and-failure-prevention/stories/AC-14-07.md) · [Scenarios](specs/retrieval-experiment/spec.md#requirement-ac-14-07-verify-readiness-before-any-live-pilot-launch) · After AC-14-06

- [ ] 7.1 Bind the readiness decision to the exact manifest, independent families, grading controls, client and package identities, native target checks, corpus digest, approved data permissions, offline isolation results and tested ledger recovery. Check the current decision before reservation and dispatch alongside independent stage approval.
- [ ] 7.2 Rehearse the first start and the 12, 48 and 72 boundaries offline. Remove one input, change the corpus, withdraw permission or fail a control. Verify no launch on missing proof, no extra credit for retries and fresh authorization at each continuation.
