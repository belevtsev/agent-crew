# A04 · Capture verified repairs and review lessons

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/repair-lesson-lifecycle/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

Base work. Native integrated checks apply only when the release offers Visualisation. Each pair covers the change and the evidence needed before marking the story complete.

## 1. LRN3 Keep corrections and re-open expired incidents

[LRN3](../../modular-addon-reliability/stories/LRN3.md) · [Acceptance](specs/repair-lesson-lifecycle/spec.md#requirement-lrn3-keep-corrections-and-re-open-expired-incidents) · P1 · Learning · Requires [LRN2](../../modular-addon-reliability/stories/LRN2.md)

- [ ] 1.1 Within one write transaction, expire elapsed drafts before both identity checks and use an unambiguous encoding for default incident keys. Return a duplicate only for matching content. Return an explicit conflict for different guidance on an active incident. Offer a replacement draft that requires its own checks and approvals.
- [ ] 1.2 Save incident IDs, content identities, state transitions and deterministic clock results for new, identical, corrected and expired drafts.

## 2. LRN4 Define the supported lesson scope syntax

[LRN4](../../modular-addon-reliability/stories/LRN4.md) · [Acceptance](specs/repair-lesson-lifecycle/spec.md#requirement-lrn4-define-the-supported-lesson-scope-syntax) · P1 · Learning · Requires [LRN2](../../modular-addon-reliability/stories/LRN2.md)

- [ ] 2.1 Support explicit global `*` and canonical repository-relative file or directory prefixes. Reject ambiguous whitespace, empty paths, dot-only paths and unsupported glob patterns at entry. Keep Core prompts immutable. Document the existing reserved trees until the product can reliably distinguish ordinary project content.
- [ ] 2.2 Retain accepted and rejected scope examples with round-trip and matching results from draft through retrieval.

## 3. LRN6 Require review evidence and explicit human approval

[LRN6](../../modular-addon-reliability/stories/LRN6.md) · [Acceptance](specs/repair-lesson-lifecycle/spec.md#requirement-lrn6-require-review-evidence-and-explicit-human-approval) · P1 · Learning workflow · Requires [LRN3](../../modular-addon-reliability/stories/LRN3.md)

- [ ] 3.1 Ask the user to approve the exact Critical lesson after successful verification and two independent reviews. Record the affirmative decision against the reviewed version. Treat a typed actor name as attribution only. A workflow unable to obtain that decision keeps the lesson pending.
- [ ] 3.2 Keep a synthetic approval matrix showing decision source, version, author, reviewer separation and which lessons later become retrievable.

## 4. LRN7 Connect the opt-in workflow to real lesson capture

[LRN7](../../modular-addon-reliability/stories/LRN7.md) · [Acceptance](specs/repair-lesson-lifecycle/spec.md#requirement-lrn7-connect-the-opt-in-workflow-to-real-lesson-capture) · P1 · Learning workflow · Requires [LRN3](../../modular-addon-reliability/stories/LRN3.md), [LRN4](../../modular-addon-reliability/stories/LRN4.md), [LRN5](../../modular-addon-reliability/stories/LRN5.md), [LRN6](../../modular-addon-reliability/stories/LRN6.md)

- [ ] 4.1 Use an opt-in addon adapter at the workflow’s verification step to deliver a verified repair once and associate review evidence with the draft. Define the event owner, incident identifier and retry behavior. Use risk and path for read-only intake. Document where automation exists and where an explicit CLI action is required.
- [ ] 4.2 Retain an adapter-level trace of incident delivery, deduplication, review, approval, retrieval and withdrawal with synthetic identifiers.
