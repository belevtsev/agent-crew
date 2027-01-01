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

Only a separately human-approved generalized lesson and synthetic example SHALL cross project boundaries. Sharing SHALL grant no source access or publication authority. The owner SHALL have a command that shows the exact version and audience and records the approval.

#### Scenario: Approved generalization

- **WHEN** an enabled receiving project is in the approved audience
- **THEN** it can receive the general rule and synthetic example without private identifiers or source evidence

#### Scenario: Private detail retained

- **WHEN** a proposed copy contains an issue reference, path, code excerpt or private evidence link
- **THEN** it cannot be distributed even when the original project approved local use

#### Scenario: Shared revision changed

- **WHEN** someone edits approved shared text or its destination
- **THEN** the changed version remains unavailable until a fresh human decision

#### Scenario: Recipient has not opted in

- **WHEN** a human-approved general lesson names a destination whose owner has not enabled learning
- **THEN** no guidance is delivered and the shared approval cannot enable the receiving project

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

Rejected, expired, revoked, stale or superseded advice SHALL be withheld even after selection. A harmful-source withdrawal SHALL also block all affected derivatives and pending deliveries. Revalidation SHALL require current evidence and fresh decisions for each intended use. The owner SHALL have a command that withdraws a local lesson or a shared version at once.

#### Scenario: Withdrawal during handoff

- **WHEN** the owner withdraws an approved shared copy after selection
- **THEN** the coordinator receives no usable copy and later queries omit it

#### Scenario: Stale cached match

- **WHEN** the current approval or contract cannot be verified
- **THEN** the old result is withheld until authority and applicability are re-established

#### Scenario: Source found harmful

- **WHEN** a maintainer withdraws a harmful local rule after two general versions have been approved for other projects
- **THEN** the affected versions, cached advice and pending deliveries are blocked before reuse, with no disclosure of the source or impact on unrelated rules

#### Scenario: Private deletion is a separate action

- **WHEN** an owner deletes private records without reporting harm
- **THEN** the owner is shown independently approved shared copies and their separate withdrawal control, private links are erased and no previous harm hold is undone

#### Scenario: Reconsider a withdrawn rule

- **WHEN** corrected wording or new evidence is available
- **THEN** earlier approvals do not restore a withdrawn version and each replacement requires the applicable fresh review

#### Scenario: Restore before a harmful withdrawal

- **WHEN** a local backup from before withdrawal or an older shared catalog is restored after the source was withdrawn for harm
- **THEN** the current hold still blocks the source, affected derivatives, cached results and pending deliveries on both clients, while unrelated current advice can resume after reconciliation

### Requirement: AC-07-08 Review pending lessons across sessions

Authorized reviewers SHALL be able to inspect pending lessons and record decisions for the current version under the existing risk policy. Review SHALL preserve the original evidence, deadline and independence requirements. No pending item SHALL enter ordinary guidance.

#### Scenario: Resume a pending review

- **WHEN** an owner opens an enabled project’s queue in a later session
- **THEN** only authorized records for that project appear, with their current version, risk, conditions, permitted evidence, missing decisions and expiry time

#### Scenario: Route decisions by risk

- **WHEN** a routine, Complex or Critical draft is submitted for review
- **THEN** the queue requires an independent executable check, two distinct independent agents, or an explicit human decision respectively, without scheduling unauthorized inference

#### Scenario: Resolve conflicting decisions

- **WHEN** the two Complex reviewers disagree on the same version
- **THEN** the draft remains withheld until an authorized person records a resolution with complete evidence and a reason

#### Scenario: Reject or edit a proposal

- **WHEN** a reviewer rejects a revision or the author changes its substance
- **THEN** the rejected revision stays unavailable and any replacement requires a fresh review without inheriting votes

#### Scenario: Decision arrives too late

- **WHEN** consent changes, the draft expires or the active version changes after inspection
- **THEN** the submitted decision cannot approve the stale view or extend the deadline

### Requirement: AC-07-09 Track whether a lesson helped or caused harm

In an enabled project, feedback SHALL attribute relevance, observed application and outcome separately to a lesson version. Unknown evidence SHALL stay unknown. Harm reports SHALL trigger review without changing approval or audience automatically. Scored pilot activity SHALL remain separate.

#### Scenario: Verified helpful action

- **WHEN** a delivered check is observed and independent evidence shows it caught the targeted mistake
- **THEN** the receiving project records the version, relevance, observed use and supported outcome once, even after replay

#### Scenario: Ignored or unobserved suggestion

- **WHEN** a task passes after delivery without observable use or the agent correctly ignores an irrelevant rule
- **THEN** the result distinguishes unknown use from deliberate abstention and credits neither as a prevented error

#### Scenario: Harm prompts reassessment

- **WHEN** evidence indicates that using a lesson introduced a new defect
- **THEN** the receiving project withholds that version pending review, records the reason privately and requires an authorized decision before wider withdrawal or renewed use

#### Scenario: No implicit feedback channel

- **WHEN** learning is off, the task is read-only or a scored trial completes
- **THEN** no project feedback is written, and trial observations stay confined to authorized evaluation evidence

#### Scenario: Restore during local reassessment

- **WHEN** a recipient restores a backup in which a subsequently suspended lesson was eligible
- **THEN** the current suspension takes precedence before the next lookup or handoff and only a fresh authorized decision can resume use
