# Approve, find and withdraw lessons

## Purpose

Limit task guidance to applicable, independently reviewed lessons and separately approved, generalized examples.

## ADDED Requirements

### Requirement: AC-07-01 Bind review to an immutable lesson version

Review decisions SHALL bind to the exact current lesson version, permitted use and independently observed authority. An edit SHALL require new approval.

#### Scenario: Changed wording

- **WHEN** an approved lesson is substantively edited or broadened
- **THEN** the new version is pending and the superseded version cannot appear in guidance

#### Scenario: Invalid actor

- **WHEN** the author claims a reviewer role or offers an unrelated code approval
- **THEN** the library rejects the decision and records no reusable approval

#### Scenario: Stale concurrent decision

- **WHEN** a second process edits the lesson before a reviewer commits
- **THEN** the older decision cannot approve the newer content

### Requirement: AC-07-02 Verify routine lessons with executable evidence

A Simple or Standard local lesson SHALL require an independent agent’s decision backed by executable evidence for that version.

#### Scenario: Complete routine evidence

- **WHEN** a distinct assigned agent reproduces the mistake, verifies the repair and confirms the control
- **THEN** the lesson becomes eligible within its approved local scope

#### Scenario: Assertion without evidence

- **WHEN** a reviewer agrees in prose but supplies no check result
- **THEN** the lesson remains pending and unavailable to future tasks

### Requirement: AC-07-03 Require two independent Complex decisions

Complex local advice SHALL require two independent agents assessing the same version. A human SHALL resolve disagreements. Missing proof SHALL stay pending.

#### Scenario: Independent agreement

- **WHEN** the verifier checks the failed and corrected candidates and a different reviewer tests applicability and a counterexample
- **THEN** two affirmative decisions make the exact version locally eligible

#### Scenario: Duplicate reviewer

- **WHEN** one actor submits both roles or a decision covers another revision
- **THEN** the two-agent requirement remains unsatisfied

#### Scenario: Disagreement

- **WHEN** the verifier approves and the reviewer identifies a counterexample
- **THEN** automatic promotion stops until a human resolves the conflict on complete evidence

### Requirement: AC-07-04 Require human authority for Critical use

Any Critical use SHALL require explicit human approval of the lesson and scope, including when lower-risk advice is considered for a higher-risk task.

#### Scenario: Human approval for retry safety

- **WHEN** a person approves a verified retry lesson for the specified Critical contract
- **THEN** the approved version is eligible only for that contract

#### Scenario: Risk escalation

- **WHEN** a Standard lesson appears relevant after a task becomes Critical
- **THEN** the earlier agent decision cannot authorize retrieval for Critical work

### Requirement: AC-07-05 Share a reviewed general example

Only a separately human-approved generalized lesson and synthetic example SHALL cross project boundaries. Sharing SHALL grant no source access or publication authority.

#### Scenario: Approved generalization

- **WHEN** an enabled receiving project is in the approved audience
- **THEN** it can receive the general rule and synthetic example without private identifiers or source evidence

#### Scenario: Private detail retained

- **WHEN** a proposed copy contains an issue reference, path, code excerpt or private evidence link
- **THEN** it cannot be distributed even when the original project approved local use

#### Scenario: Shared revision changed

- **WHEN** someone edits approved shared text or its destination
- **THEN** the changed version remains unavailable until a fresh human decision

### Requirement: AC-07-06 Rank eligible local matches

Lookup SHALL return only current, authorized, applicable advice within a bounded result and abstain on incompatible or conflicting evidence.

#### Scenario: Matching operation

- **WHEN** a verified write retry matches an eligible version and scope
- **THEN** the result identifies the condition, suggested check and reviewed version

#### Scenario: Misleading similarity

- **WHEN** an otherwise similar request reads status or uses an incompatible contract
- **THEN** the retry lesson is withheld despite matching terms

#### Scenario: Conflicting guidance

- **WHEN** eligible advice makes inconsistent recommendations with no safe resolution
- **THEN** the result surfaces the conflict without prescribing either action

### Requirement: AC-07-07 Withdraw or supersede advice

Revoked, rejected, expired, stale and superseded advice SHALL be withheld even after prior selection. Revalidation SHALL require current evidence.

#### Scenario: Withdrawal during handoff

- **WHEN** the owner withdraws an approved shared copy after selection
- **THEN** the coordinator receives no usable copy and later queries omit it

#### Scenario: Stale cached match

- **WHEN** the current approval or contract cannot be verified
- **THEN** the old result is withheld until authority and applicability are re-established
