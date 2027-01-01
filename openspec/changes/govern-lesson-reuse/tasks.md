# C07 · Approve, find and withdraw lessons

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/lesson-reuse/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C06](../store-project-lessons/proposal.md)

## 1. AC-07-01 Bind review to an immutable lesson version

[Story](../../evaluations-and-failure-prevention/stories/AC-07-01.md) · [Scenarios](specs/lesson-reuse/spec.md#requirement-ac-07-01-bind-review-to-an-immutable-lesson-version) · No earlier story in this change

- [ ] 1.1 Store a revision digest over text, conditions, evidence, risk and scope. Check authenticated assignment evidence and actor identity outside caller-supplied text. Reject stale decisions with an expected-version transaction.
- [ ] 1.2 Try an author’s self-approval, a role string in a prompt, a code approval, simultaneous edits and a decision for the prior revision. Confirm none authorizes the edited lesson.

## 2. AC-07-02 Verify routine lessons with executable evidence

[Story](../../evaluations-and-failure-prevention/stories/AC-07-02.md) · [Scenarios](specs/lesson-reuse/spec.md#requirement-ac-07-02-verify-routine-lessons-with-executable-evidence) · After AC-07-01

- [ ] 2.1 Require an independent agent to validate the failing example, corrective check and unaffected control for the exact proposed use. Keep incomplete or rejected evidence out of lookup.
- [ ] 2.2 Replay one genuine executable check and one unsupported assertion for both risk levels. Check approval remains local and cannot cover Critical work.

## 3. AC-07-03 Require two independent Complex decisions

[Story](../../evaluations-and-failure-prevention/stories/AC-07-03.md) · [Scenarios](specs/lesson-reuse/spec.md#requirement-ac-07-03-require-two-independent-complex-decisions) · After AC-07-01

- [ ] 3.1 Require distinct independent verifier and reviewer assignments on one revision. Store the reproduction and repair proof separately from the applicability and counterexample review. Route a disagreement to the owner.
- [ ] 3.2 Replay agreement, disagreement, repeated actors, different revisions, a missing control and an unavailable assignment. Inspect both decisions and eligibility after every transition.

## 4. AC-07-04 Require human authority for Critical use

[Story](../../evaluations-and-failure-prevention/stories/AC-07-04.md) · [Scenarios](specs/lesson-reuse/spec.md#requirement-ac-07-04-require-human-authority-for-critical-use) · After AC-07-02, AC-07-03

- [ ] 4.1 Use a separate human-controlled decision route for Critical advice, expanded Critical use and contested Complex reviews. Show the exact evidence, conditions and destination before recording approval.
- [ ] 4.2 Attempt escalation via a coordinator command, two agent approvals and an ordinary code review. Verify only an explicit human decision for that scope is sufficient.

## 5. AC-07-05 Share a reviewed general example

[Story](../../evaluations-and-failure-prevention/stories/AC-07-05.md) · [Scenarios](specs/lesson-reuse/spec.md#requirement-ac-07-05-share-a-reviewed-general-example) · After AC-07-04

- [ ] 5.1 Create a separate general version with conditions, a corrective check, synthetic example, audience and explicit human approval. Keep an owner-only mapping from the exact source revision to its derivatives. Exclude links, source IDs and private evidence from shared content and all recipients. Add the `learn share` command.
- [ ] 5.2 Inspect returned and stored shared data for private markers. Change the audience or wording. Exercise a disabled receiving project, an unapproved destination and a valid local opt-in. Check delivery rights without revealing source identity. Run the owner’s approval through the CLI and refuse a noninteractive call.

## 6. AC-07-06 Rank eligible local matches

[Story](../../evaluations-and-failure-prevention/stories/AC-07-06.md) · [Scenarios](specs/lesson-reuse/spec.md#requirement-ac-07-06-rank-eligible-local-matches) · After AC-07-02, AC-07-03, AC-07-04, AC-07-05

- [ ] 6.1 Filter current project, audience, approval, risk, expiry, version and applicability before ranking module, path, operation and symptom terms. Add bounded dependency search for higher risk and deterministic ties.
- [ ] 6.2 Compare a matching write retry, a read-only status query, a changed API, conflicting guidance and an empty result. Confirm the output contains only bounded conditions, checks and versions.

## 7. AC-07-07 Withdraw or supersede advice

[Story](../../evaluations-and-failure-prevention/stories/AC-07-07.md) · [Scenarios](specs/lesson-reuse/spec.md#requirement-ac-07-07-withdraw-or-supersede-advice) · After AC-07-06

- [ ] 7.1 Distinguish local retirement from withdrawal for harm. Propagate a harm decision through the private version mapping to affected copies. Invalidate caches and queued handoffs, then recheck eligibility at delivery. Hold unresolved copies when authority cannot be verified. Add the `learn withdraw` command.
- [ ] 7.2 Withdraw a source between selection and delivery in two enabled projects. Restore a pre-withdrawal copy through [AC-06-02](../../evaluations-and-failure-prevention/stories/AC-06-02.md). Check the source, derivatives, cached and pending advice, an unrelated version, unavailable authority and independent private deletion. Run the withdrawal through the CLI and refuse a noninteractive call.

## 8. AC-07-08 Review pending lessons across sessions

[Story](../../evaluations-and-failure-prevention/stories/AC-07-08.md) · [Scenarios](specs/lesson-reuse/spec.md#requirement-ac-07-08-review-pending-lessons-across-sessions) · After AC-07-07

- [ ] 8.1 Expose a private, project-scoped review queue. Allow inspection, independent assignment, acceptance, rejection, revision and documented human resolution. Validate actor and evidence against the exact revision. Request no model work from an inspection or without permission.
- [ ] 8.2 Reopen the queue after restart in both clients. Test evidence access, duplicate and stale decisions, unavailable reviewers, explicit rejection, human resolution and expiration while the detail view is open. Verify no cross-project visibility or automatic model calls.

## 9. AC-07-09 Track whether a lesson helped or caused harm

[Story](../../evaluations-and-failure-prevention/stories/AC-07-09.md) · [Scenarios](specs/lesson-reuse/spec.md#requirement-ac-07-09-track-whether-a-lesson-helped-or-caused-harm) · After AC-07-08

- [ ] 9.1 Accept bounded, idempotent observations for the delivered version with current project consent. Show relevance, application, helpful, harmful and unresolved outcomes separately. Flag disputed or misleading advice for reassessment and suspend it locally on credible harm pending review.
- [ ] 9.2 Replay a helpful use, a correctly ignored suggestion, an unknown result, a duplicate, a disabled project and harmful feedback. Restore older project data during reassessment. Verify the local hold survives until a fresh authorized decision and test wider withdrawal on confirmed harm.
