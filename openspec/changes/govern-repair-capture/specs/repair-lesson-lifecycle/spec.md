# Capture verified repairs and review lessons

## Purpose

Convert one verified repair into one pending draft, then make only reviewed advice available in the enrolled project.

## ADDED Requirements

### Requirement: LRN3 Keep corrections and re-open expired incidents

Drafting SHALL expire elapsed drafts before either duplicate check and distinguish identical requests from corrections that need new approval.

#### Scenario: LRN3 Expiry boundary

- **WHEN** the same incident is submitted one second before, exactly at and after 30 days without prior pruning
- **THEN** an identical active draft can be reused before expiry, but at or after expiry a fresh draft can be created without first verifying the old one

#### Scenario: LRN3 Corrected guidance

- **WHEN** the same active incident arrives with different content
- **THEN** the command reports a conflict instead of claiming the old lesson is the correction and a replacement must pass its own checks and approvals

#### Scenario: LRN3 Incident identities

- **WHEN** an exact repeat or distinct combinations of default key fields are recorded
- **THEN** only an exact duplicate reuses the active record and separate field tuples stay distinct even if their text contains separators

#### Scenario: LRN3 Lifecycle controls

- **WHEN** approved, withdrawn, superseded and expired examples are compared on read-only intake
- **THEN** only eligible approved content is returned, expired drafts cannot be reused and a read never prunes or mutates records

### Requirement: LRN4 Define the supported lesson scope syntax

Learning SHALL support an explicit global star and stable repository-relative file or directory scopes with a single interpretation throughout the lesson lifecycle.

#### Scenario: LRN4 Directory boundaries

- **WHEN** a lesson scoped to src/order is retrieved for that path, a child and a sibling named src/orders
- **THEN** only the exact path and its descendants match and the stored scope survives draft, verification and doctor unchanged

#### Scenario: LRN4 Global selection

- **WHEN** a user enters an explicit star, an empty value, a dot-only path, ambiguous whitespace or an unsupported glob
- **THEN** only the explicit star requests global reach and invalid values return a useful error before any write

#### Scenario: LRN4 Reserved trees

- **WHEN** a user chooses a reserved skills or roles tree and an ordinary project directory as a control
- **THEN** the documented reserved paths stay protected, ordinary scopes remain usable and no lesson edits Core prompts

### Requirement: LRN6 Require review evidence and explicit human approval

The workflow SHALL require passing verification and independent reviews for the exact lesson version, plus an explicit human decision for Critical lessons.

#### Scenario: LRN6 Routine and Complex

- **WHEN** a verified Routine draft has one independent review or a Complex draft has two
- **THEN** the corresponding threshold is satisfied only by reviewers distinct from the author and each other

#### Scenario: LRN6 Critical consent

- **WHEN** two independent reviews and passing verification exist for a Critical draft
- **THEN** the user is asked about that exact content and an affirmative decision is required, with a typed name alone or a missing response leaving it pending

#### Scenario: LRN6 Unusable evidence

- **WHEN** a draft changes, is refused or expires, verification fails or an approval is withdrawn
- **THEN** stale evidence cannot promote the new or inactive version and that version does not appear in retrieval

#### Scenario: LRN6 Project boundary

- **WHEN** a lesson is approved for one project
- **THEN** it remains local, with no automatic sharing and no substitute for separate human approval of any future sharing

### Requirement: LRN7 Connect the opt-in workflow to real lesson capture

A supported opted-in workflow SHALL capture a verified repair once as a pending draft and use only approved matching lessons at subsequent intake.

#### Scenario: LRN7 Verified repair

- **WHEN** a supported adapter delivers a verified repair twice for the same incident and version
- **THEN** one pending draft exists, the delivery owner and incident identity are recorded and a review event alone never promotes it

#### Scenario: LRN7 Later intake

- **WHEN** an approved matching lesson and an unrelated lesson exist, then the matching lesson is withdrawn
- **THEN** risk and path select only the eligible advice while approved and later retrieval omits the withdrawn lesson without a write

#### Scenario: LRN7 Inactive workflow

- **WHEN** an audit, planning session, review-only workflow, disabled project or another checkout receives the same event
- **THEN** no draft, outcome or project state is written and no advice crosses projects

#### Scenario: LRN7 Unsupported integration

- **WHEN** a client lacks an event adapter
- **THEN** the documentation describes the explicit CLI route and does not claim automatic capture from a manifest declaration
