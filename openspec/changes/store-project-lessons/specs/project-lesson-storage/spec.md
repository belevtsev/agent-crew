# Keep incidents private to an enabled project

## Purpose

Let a project owner control learning, preserve one record per observed incident and expire unapproved drafts predictably.

## ADDED Requirements

### Requirement: AC-06-01 Enable learning for a verified project

Learning SHALL start off for every project. Only an explicit owner decision for the verified project and approved roots on this machine enables it in Codex and Claude Code. Installation, repository settings, a lesson approval or permission to run an evaluation SHALL NOT enable learning.

#### Scenario: Verified worktree

- **WHEN** the owner confirms a second worktree of the same repository
- **THEN** both approved roots can use the same project library across clients

#### Scenario: Lookalike project

- **WHEN** a clone has the same name and remote or carries an enable file
- **THEN** it cannot read or write the original library

#### Scenario: Moved root

- **WHEN** the verified checkout no longer matches its recorded identity
- **THEN** access stops until the owner reconfirms it

#### Scenario: Fresh installation and upgrade

- **WHEN** a previously unregistered project is opened through either client, installed, updated or restored
- **THEN** learning remains off, no lesson data is read or written and ordinary work continues

#### Scenario: Implicit activation refused

- **WHEN** a coordinator, checked-in preference, inherited environment flag or approved benchmark asks to enable learning
- **THEN** the request cannot stand in for the owner’s explicit choice and no project registration is created

### Requirement: AC-06-02 Isolate and migrate local state

Recovery SHALL keep private project records outside Git, preserve the latest owner consent and enforce all later withdrawals, suspensions and supersessions. The lesson store, including project databases, the shared catalog and owner settings, its backups, sidecar files and their folders SHALL be owned by the owner’s account and accessible only to that account. A wrong owner, looser mode or symbolic link SHALL make learning unavailable. A backup SHALL NOT confer authority. When current decisions cannot be reconciled, the restored store SHALL remain unavailable for lookup, delivery and ordinary writes.

#### Scenario: Compatible upgrade

- **WHEN** a supported earlier project database is upgraded
- **THEN** the original incidents and decisions remain attributable to the same project

#### Scenario: Unsafe migration

- **WHEN** a migration fails or the installed executable encounters a newer schema
- **THEN** the library reports unavailable, preserves the original and refuses incompatible writes

#### Scenario: Older backup after a decision change

- **WHEN** the snapshot contains an approved revision that current records mark withdrawn, superseded or suspended for harm
- **THEN** the restored copy cannot make it eligible, and no lookup, cached response or pending handoff can serve it

#### Scenario: Recovery after disable or deletion

- **WHEN** the backup predates an owner’s opt-out or confirmed project removal
- **THEN** recovery cannot re-enable the project, recreate a deleted project from the stale copy or resume prior operations

#### Scenario: Recovery authority unavailable

- **WHEN** the latest owner decision or review revision cannot be established after restore
- **THEN** the store stays unavailable before any guidance or ordinary write, and ordinary project work continues without learning

#### Scenario: Reconciled recovery

- **WHEN** the current records confirm enrollment and the restored version is still approved and applicable
- **THEN** only reconciled versions are eligible and the original draft deadlines remain unchanged

#### Scenario: Owner-only files

- **WHEN** the store, a backup or a sidecar file is created under a umask that would allow group or other access
- **THEN** every such file and folder is owned by the owner’s account with no group or other access

#### Scenario: Unsafe owner, mode or link

- **WHEN** a store file, backup, sidecar file or folder has another owner, grants group or other access or is a symbolic link
- **THEN** learning reports unavailable without using its contents, changing it or repairing it, and ordinary work continues

### Requirement: AC-06-03 Make lookup genuinely read-only

Inspecting learning state SHALL leave persistent state unchanged and distinguish an empty eligible result from unavailable storage.

#### Scenario: No store yet

- **WHEN** status is requested for a project that never opted in
- **THEN** it reports disabled without creating any file or directory

#### Scenario: Store cannot be read

- **WHEN** a lock, incompatible format or missing enabled store prevents a reliable query
- **THEN** the reader returns unavailable within a bounded wait and performs no repair

#### Scenario: Empty eligible collection

- **WHEN** the approved library is accessible but contains no matching advice
- **THEN** the reader reports no match

### Requirement: AC-06-04 Commit each incident once

The library SHALL acknowledge a save only after commit and treat repeated delivery of the same event as one observation.

#### Scenario: Lost acknowledgement

- **WHEN** a committed event is submitted again with the original ID and content
- **THEN** the original incident and version are returned without adding another observation

#### Scenario: Conflicting save

- **WHEN** two writers use the same event ID with different content or an obsolete draft version
- **THEN** the conflict requires rereading and neither update silently replaces the other

#### Scenario: Commit failure

- **WHEN** the transaction fails before durability is established
- **THEN** no saved receipt is issued

### Requirement: AC-06-05 Expire unapproved drafts after 30 days

An unapproved draft in a project or evaluation queue SHALL expire 30 elapsed days after its last substantive update. Reads, duplicates and reviews SHALL NOT extend it. An expired version SHALL never become eligible again, even before cleanup.

#### Scenario: Exact deadline

- **WHEN** 30 days have elapsed since the last substantive edit and cleanup has not run
- **THEN** review, approval and retrieval are already denied

#### Scenario: Substantive edit

- **WHEN** the correction changes on day 20 before expiry
- **THEN** a new version needs fresh review and its own 30-day window

#### Scenario: Approved record

- **WHEN** an approved current lesson is older than 30 days
- **THEN** draft cleanup preserves it and normal validity rules still apply

#### Scenario: Late repair cannot restart the clock

- **WHEN** a correction is committed at or after the deadline, even if it was produced earlier or cleanup has not run
- **THEN** the expired version cannot change or start another window and replay cannot recreate it

#### Scenario: Delayed duplicate before expiry

- **WHEN** a duplicate or older observation arrives before the cutoff
- **THEN** the original deadline and latest substantive revision stay unchanged

### Requirement: AC-06-06 Disable and delete independently

Disabling SHALL stop capture, feedback, lookup and pending lesson deliveries across both clients without erasing history. Deletion SHALL require separate owner confirmation and remove only that project’s private learning records, queued drafts and managed copies. The disable message SHALL say that expired drafts are blocked from use but stay on disk until cleanup or deletion.

#### Scenario: Disabled during work

- **WHEN** the owner turns off learning while an observation is in flight
- **THEN** no further lookup or capture succeeds and existing history is retained

#### Scenario: Scoped removal

- **WHEN** the owner confirms deletion for one of two registered projects
- **THEN** its private records and managed backups are removed while unrelated records and installed files remain unchanged

#### Scenario: Disable during selection

- **WHEN** the owner disables a project after selection but before the recipient sees a lesson
- **THEN** neither client delivers the queued text and no pending feedback or draft commits

#### Scenario: Consent restored later

- **WHEN** the owner explicitly re-enables the same project
- **THEN** only new authorized operations proceed and prior in-flight requests stay invalid

#### Scenario: Deletion while disabled

- **WHEN** the owner confirms removal after inspecting the affected project and any independently shared copies
- **THEN** private data, pending items and managed backups are removed, enrollment returns to off and unrelated records remain intact

#### Scenario: Disable message states what remains

- **WHEN** the owner disables learning while unapproved drafts exist
- **THEN** the message says that expired drafts are blocked from use but stay on disk until cleanup or deletion

### Requirement: AC-06-07 Confirm project learning before first use

Before enrollment, the owner SHALL see the project, approved roots, participating clients, data stored, possible model exposure, retention, sharing and disable/delete options. The consent message SHALL say that expired drafts are blocked from use but stay on disk until cleanup or deletion. Only explicit confirmation for that unchanged scope SHALL enable automatic learning. An agent running as the same operating system user is outside the protection boundary of this confirmation. If the owner gives no answer, learning SHALL remain off.

#### Scenario: Informed owner consent

- **WHEN** the owner confirms the disclosed project and checkout after seeing the 30-day draft rule, that expired drafts are blocked but stay on disk until cleanup or deletion, approved retention and human review for sharing
- **THEN** status shows enabled for the selected roots in both local clients and no other project changes

#### Scenario: Decline or cancel enrollment

- **WHEN** the owner declines, cancels, provides no answer or starts an unattended setup without explicit consent
- **THEN** no enrollment, library, draft or background lookup is created and ordinary tasks still work

#### Scenario: Enrollment target changes

- **WHEN** the checkout identity or approved roots change between disclosure and confirmation
- **THEN** the old confirmation is rejected and the owner must inspect the new scope before opting in

#### Scenario: Independent permissions

- **WHEN** an owner enables learning locally
- **THEN** the decision grants no permission to share advice, launch a paid evaluation, publish data or start office recording

#### Scenario: Agent command without an owner session

- **WHEN** a coordinator or specialist runs the enable command through its command tool without an interactive terminal, including with piped input, a confirmation flag or an inherited environment value
- **THEN** the helper refuses, creates no consent record and leaves learning off
