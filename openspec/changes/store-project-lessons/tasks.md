# C06 · Keep incidents private to an enabled project

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/project-lesson-storage/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C01](../add-outcome-scoring/proposal.md)

## 1. AC-06-01 Enable learning for a verified project

[Story](../../evaluations-and-failure-prevention/stories/AC-06-01.md) · [Scenarios](specs/project-lesson-storage/spec.md#requirement-ac-06-01-enable-learning-for-a-verified-project) · No earlier story in this change

- [ ] 1.1 Add owner-controlled enable and read-only status operations. Bind an opaque local project ID to verified repository identity and approved physical roots outside the checkout.
- [ ] 1.2 Start with learning off in both clients. Enable one root, verify a related worktree explicitly, then try a namesake clone, changed root, redirected path and checked-in opt-in file.

## 2. AC-06-02 Isolate and migrate local state

[Story](../../evaluations-and-failure-prevention/stories/AC-06-02.md) · [Scenarios](specs/project-lesson-storage/spec.md#requirement-ac-06-02-isolate-and-migrate-local-state) · After AC-06-01

- [ ] 2.1 Create private per-project storage under the user state location on an authorized write. Version the database, migrate transactionally and keep a recoverable protected copy separate from installer receipts, office data and pilot spending.
- [ ] 2.2 Simulate migration failure, full storage, a newer schema and an interrupted restore. Check the old copy remains readable and other databases remain byte-identical.

## 3. AC-06-03 Make lookup genuinely read-only

[Story](../../evaluations-and-failure-prevention/stories/AC-06-03.md) · [Scenarios](specs/project-lesson-storage/spec.md#requirement-ac-06-03-make-lookup-genuinely-read-only) · After AC-06-02

- [ ] 3.1 Open status and lookup paths without database initialization, migration, pruning, access timestamp updates or new sidecar files. Bound lock waits and distinguish disabled, unavailable and no match.
- [ ] 3.2 Compare directory contents and file hashes before and after reads on missing, read-only, locked, empty and obsolete stores. Verify explicit unavailable results on unsafe reads.

## 4. AC-06-04 Commit each incident once

[Story](../../evaluations-and-failure-prevention/stories/AC-06-04.md) · [Scenarios](specs/project-lesson-storage/spec.md#requirement-ac-06-04-commit-each-incident-once) · After AC-06-02

- [ ] 4.1 Store bounded incident fields and append ordered observations using unique event IDs and expected versions. Resolve ambiguous commits by reading the event ID before retrying. Reject conflicting payloads for the same ID.
- [ ] 4.2 Race two connections, drop an acknowledgement and replay the event. Observe a single durable ID, distinguish duplicate from conflict and verify a failed commit never reports saved.

## 5. AC-06-05 Expire unapproved drafts after 30 days

[Story](../../evaluations-and-failure-prevention/stories/AC-06-05.md) · [Scenarios](specs/project-lesson-storage/spec.md#requirement-ac-06-05-expire-unapproved-drafts-after-30-days) · After AC-06-04

- [ ] 5.1 Track the last substantive edit in UTC. Enforce expiry on review, approval and lookup at 30 elapsed days. Prune only on a permitted write or explicit cleanup, including a dormant project.
- [ ] 5.2 Freeze time just before, exactly at and just after expiry. Repeat a save, read and review attempt, then change substantive content in a separate live draft. Verify approved lessons persist.

## 6. AC-06-06 Disable and delete independently

[Story](../../evaluations-and-failure-prevention/stories/AC-06-06.md) · [Scenarios](specs/project-lesson-storage/spec.md#requirement-ac-06-06-disable-and-delete-independently) · After AC-06-03, AC-06-05

- [ ] 6.1 Separate disable, explicit cleanup and owner-confirmed project deletion. Recheck consent before each read and commit. Remove the selected project’s drafts, records, local copies and managed backups on deletion.
- [ ] 6.2 Disable between lookup and save and verify the save fails. Restore consent and confirm retained history. Delete one test project and inspect the second project, shared catalog, installer, office and ledger.
