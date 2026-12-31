# Keep incidents private to an enabled project

## Purpose

Let a project owner control learning, preserve one record per observed incident and expire unapproved drafts predictably.

## ADDED Requirements

### Requirement: AC-06-01 Enable learning for a verified project

Learning SHALL default to off and require owner consent for a verified project and checkout. Both clients SHALL consult the same local decision.

#### Scenario: Verified worktree

- **WHEN** the owner confirms a second worktree of the same repository
- **THEN** both approved roots can use the same project library across clients

#### Scenario: Lookalike project

- **WHEN** a clone has the same name and remote or carries an enable file
- **THEN** it cannot read or write the original library

#### Scenario: Moved root

- **WHEN** the verified checkout no longer matches its recorded identity
- **THEN** access stops until the owner reconfirms it

### Requirement: AC-06-02 Isolate and migrate local state

Project records SHALL remain in private user storage outside the repository and survive interrupted migrations without destructive fallback.

#### Scenario: Compatible upgrade

- **WHEN** a supported earlier project database is upgraded
- **THEN** the original incidents and decisions remain attributable to the same project

#### Scenario: Unsafe migration

- **WHEN** a migration fails or the installed executable encounters a newer schema
- **THEN** the library reports unavailable, preserves the original and refuses incompatible writes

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

An unapproved draft SHALL expire 30 days after its last substantive update. Reads, duplicate events and review attempts SHALL leave the deadline unchanged.

#### Scenario: Exact deadline

- **WHEN** 30 days have elapsed since the last substantive edit and cleanup has not run
- **THEN** review, approval and retrieval are already denied

#### Scenario: Substantive edit

- **WHEN** the correction changes on day 20 before expiry
- **THEN** a new version needs fresh review and its own 30-day window

#### Scenario: Approved record

- **WHEN** an approved current lesson is older than 30 days
- **THEN** draft cleanup preserves it and normal validity rules still apply

### Requirement: AC-06-06 Disable and delete independently

Disabling SHALL stop lookup and capture while preserving stored records. A separate confirmed deletion SHALL affect only the specified project’s private data.

#### Scenario: Disabled during work

- **WHEN** the owner turns off learning while an observation is in flight
- **THEN** no further lookup or capture succeeds and existing history is retained

#### Scenario: Scoped removal

- **WHEN** the owner confirms deletion for one of two registered projects
- **THEN** its private records and managed backups are removed while unrelated records and installed files remain unchanged
