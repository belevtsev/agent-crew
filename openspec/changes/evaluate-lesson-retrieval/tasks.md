# C14 · Test whether retrieval prevents repeat mistakes

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/retrieval-experiment/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C13](../integrate-workflow-learning/proposal.md)

## 1. AC-14-01 Freeze the eligible collection

[Story](../../evaluations-and-failure-prevention/stories/AC-14-01.md) · [Scenarios](specs/retrieval-experiment/spec.md#requirement-ac-14-01-freeze-the-eligible-collection) · No earlier story in this change

- [ ] 1.1 Build a private manifest of approved lesson versions, scopes, validity, corpus digest and allowed cases before the first pilot launch. Exclude related solutions, live records, drafts and holdout families. Recheck withdrawals before delivery.
- [ ] 1.2 Compare two snapshots from the same inputs. Introduce a related fix, approve a lesson mid-pilot and revoke a frozen version. Verify the first two cannot enter and affected runs stop on withdrawal.

## 2. AC-14-02 Define the three retrieval conditions

[Story](../../evaluations-and-failure-prevention/stories/AC-14-02.md) · [Scenarios](specs/retrieval-experiment/spec.md#requirement-ac-14-02-define-the-three-retrieval-conditions) · After AC-14-01

- [ ] 2.1 Create candidate-only conditions for no advice, direct approved text and automatic lookup. Use an analogous write retry and a misleading status read from independent held-out families. Match task inputs aside from the assigned intervention.
- [ ] 2.2 Generate the two-client, two-case, three-condition, two-repetition matrix offline. Verify 24 distinct slots. Supply the same approved text and version directly on both tasks. Allow only that added context or the restricted lookup permission to vary from the common setup.

## 3. AC-14-03 Constrain lookup permissions

[Story](../../evaluations-and-failure-prevention/stories/AC-14-03.md) · [Scenarios](specs/retrieval-experiment/spec.md#requirement-ac-14-03-constrain-lookup-permissions) · After AC-14-02

- [ ] 3.1 Expose only a fixed read-only lookup against the frozen corpus through each adapter. Restrict the operation, arguments and data root. Exclude general shell access to learning commands, live databases, review and write paths.
- [ ] 3.2 Use the real helper against a synthetic corpus with stub Codex and Claude clients. Attempt lookup from both controls and attempt approval, edits, alternate roots and arbitrary commands from the automatic condition.

## 4. AC-14-04 Trace retrieval from request to use

[Story](../../evaluations-and-failure-prevention/stories/AC-14-04.md) · [Scenarios](specs/retrieval-experiment/spec.md#requirement-ac-14-04-trace-retrieval-from-request-to-use) · After AC-14-03

- [ ] 4.1 Record bounded events for availability, request, selection, version, client-confirmed delivery, relevance and observable action. Keep direct prompt delivery distinct. Avoid capturing raw reasoning or private messages.
- [ ] 4.2 Replay a successful lookup, an empty result, a missing delivery receipt, an ignored suggestion and an injected direct prompt. Verify separate native evidence is required for each client.

## 5. AC-14-05 Measure recurrence and harm

[Story](../../evaluations-and-failure-prevention/stories/AC-14-05.md) · [Scenarios](specs/retrieval-experiment/spec.md#requirement-ac-14-05-measure-recurrence-and-harm) · After AC-14-04

- [ ] 5.1 Define the recurring failure signature and unrelated control before the trial. Compare same-task pairs for repeated mistakes, avoided repeats, new errors, false matches, elapsed time and cost by client. Separate known replay from unseen transfer.
- [ ] 5.2 Use synthetic pairs where direct help works and lookup misses, a near miss causes damage and outcomes are inconclusive. Check that no unobserved use is credited as prevention.
