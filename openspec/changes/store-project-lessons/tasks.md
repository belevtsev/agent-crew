# C06 · Keep incidents private to an enabled project

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/project-lesson-storage/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C01](../add-outcome-scoring/proposal.md)

## 1. AC-06-01 Enable learning for a verified project

[Story](../../evaluations-and-failure-prevention/stories/AC-06-01.md) · [Scenarios](specs/project-lesson-storage/spec.md#requirement-ac-06-01-enable-learning-for-a-verified-project) · No earlier story in this change

- [ ] 1.1 Define owner-controlled project registration and read-only status. Bind consent to an opaque project ID and verified physical roots outside Git. Keep public enrollment off until the disclosure and confirmation flow in AC-06-07 is present.
- [ ] 1.2 Check both clients before and after a simulated owner decision. Try setup, upgrade, a role prompt, pilot authorization, a namesake clone, redirected roots and checked-in consent. None can opt in. Confirm a second verified worktree separately.

## 2. AC-06-02 Isolate and migrate local state

[Story](../../evaluations-and-failure-prevention/stories/AC-06-02.md) · [Scenarios](specs/project-lesson-storage/spec.md#requirement-ac-06-02-isolate-and-migrate-local-state) · After AC-06-01

- [ ] 2.1 Migrate per-project data transactionally and keep a protected backup outside installer, office and spending state. Keep the store, backups, sidecar files and folders owner-only. Keep the latest consent and decision revisions independent of the restored copy. Reconcile recovery against current authority before exposing the store. Exercise these storage rules with fixture decisions in C06.
- [ ] 2.2 Simulate interrupted migration and restore, low storage, a permissive umask, wrong owner, looser mode, symbolic links, newer schema and restoration of an older approved copy after a consent or decision change. Test missing current authority, expired data and a fresh valid recovery. Verify unrelated databases stay unchanged.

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

- [ ] 5.1 Use elapsed UTC time and the last accepted substantive edit. Check expiry atomically before any revision, repair link, review or delivery. Apply the same check to all draft stores. Prune on a permitted write or explicit maintenance.
- [ ] 5.2 Race edits with expiry. Exercise late, duplicated and out-of-order corrections just before, exactly at and after day 30, including an expired record awaiting cleanup. Verify approved versions and separate accounting records survive.

## 6. AC-06-06 Disable and delete independently

[Story](../../evaluations-and-failure-prevention/stories/AC-06-06.md) · [Scenarios](specs/project-lesson-storage/spec.md#requirement-ac-06-06-disable-and-delete-independently) · After AC-06-03, AC-06-05

- [ ] 6.1 Keep owner controls available while disabled. Invalidate pending operations when consent changes. Recheck project identity and current consent before reading advice, delivering text or committing learning data. Delete the selected private library, queued records, caches and managed backups on separate confirmation. Say in the disable message that expired drafts are blocked but stay on disk until cleanup or deletion.
- [ ] 6.2 Check the disable message. Disable between selection and delivery and during a write. Re-enable explicitly and replay an older request. Delete one project and verify isolation of another project, separately approved shared versions, pilot receipts, installation state and office records.

## 7. AC-06-07 Confirm project learning before first use

[Story](../../evaluations-and-failure-prevention/stories/AC-06-07.md) · [Scenarios](specs/project-lesson-storage/spec.md#requirement-ac-06-07-confirm-project-learning-before-first-use) · After AC-06-06

- [ ] 7.1 Expose a separate owner action that previews the verified identity, roots, participating clients, stored fields and location, retention, automatic capture and lookup, that expired drafts are blocked but stay on disk until cleanup or deletion, that a same-user agent is outside the confirmation’s protection, possible prompt exposure, sharing safeguards and removal controls. Commit only an explicit confirmation of that exact scope.
- [ ] 7.2 Rehearse acceptance, decline, cancellation, noninteractive use without consent, an agent command with piped input or a confirmation flag, changed roots during confirmation and re-enrollment. Check both clients, a second project and all state paths for unintended effects.
