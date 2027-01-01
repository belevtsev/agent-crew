# Capture corrections and retrieve guidance automatically

## Purpose

Help participating Codex and Claude Code sessions recognize a previous mistake, record a new one and continue when learning is unavailable.

## ADDED Requirements

### Requirement: AC-13-01 Check project and helper availability

The coordinator SHALL check explicit project enrollment and current task permissions before using learning operations. Disabled or unavailable learning SHALL leave ordinary work usable. A trusted helper alone SHALL NOT authorize learning. In an enabled project a read-only request SHALL still allow the read-only lookup unless the user forbids it, and SHALL make no learning writes. A separately installed helper SHALL be trusted only when the client’s current Agent Crew receipt records it and its path, version and digest still match.

#### Scenario: Enabled lightweight setup

- **WHEN** a user installed the CLI with the Claude CLI-only setup and enabled the verified project
- **THEN** the lightweight Claude coordinator can use permitted learning operations without bundled code

#### Scenario: Missing or changed helper

- **WHEN** the executable is absent, mismatched or untrusted
- **THEN** the coordinator reports unavailable and proceeds without installing or substituting a program

#### Scenario: Read-only task

- **WHEN** the user restricts a request in an enabled project to inspection and does not mention lookup
- **THEN** the coordinator runs the read-only lookup and makes no learning writes, and if the user forbids lookup it runs none

#### Scenario: Ordinary work while disabled

- **WHEN** a supported repair fails in a project that has never opted in or was disabled
- **THEN** both clients continue the task without querying a lesson library, attaching advice, saving an incident or sending feedback

#### Scenario: Core workflow without an integrated build

- **WHEN** the standalone CLI and ordinary client packages are verified but the optional integrated plugin is unavailable
- **THEN** both clients may use the authorized learning workflow for enabled projects, disabled projects remain off and no office installation or qualification is required

### Requirement: AC-13-02 Retrieve at intake by risk

Enabled tasks SHALL retrieve automatically after intake and before planning or edits. Search depth and eligible approvals SHALL follow current risk.

#### Scenario: Simple and Standard tasks

- **WHEN** the paths and goal identify a local area
- **THEN** Simple receives a quick local match and Standard can also receive a directly relevant corrective check

#### Scenario: Complex and Critical tasks

- **WHEN** the work spans dependent modules or consequential writes
- **THEN** dependency matches are considered and Critical advice requires explicit human clearance for that use

#### Scenario: No approved match

- **WHEN** the collection has no appropriate version
- **THEN** normal execution continues without inserting a lesson

### Requirement: AC-13-03 Refresh advice only on new evidence

The coordinator SHALL re-evaluate guidance when scope, risk or unexpected evidence changes and avoid redundant searches for expected failures.

#### Scenario: Scope expands

- **WHEN** a local edit now changes a shared persistent write
- **THEN** earlier suggestions are rechecked under the new scope and risk before continued use

#### Scenario: Expected failure

- **WHEN** a test fails as intended on the unchanged baseline
- **THEN** the planned failure causes neither an additional search nor a mistake draft

#### Scenario: Unexpected symptom

- **WHEN** an independent check exposes a new behavior after a repair
- **THEN** one targeted search can use the sanitized observation

### Requirement: AC-13-04 Draft a genuine failure automatically

Automatic capture SHALL create a private pending incident only for a supported failure and state when its cause is unknown.

#### Scenario: Faulty first repair

- **WHEN** a writer’s check passes but independent verification exposes a broken control
- **THEN** one pending draft records the failed candidate, observed behavior and supported explanation

#### Scenario: Insufficient evidence

- **WHEN** a setup error or unavailable reviewer prevents verification
- **THEN** the task records an evidence gap without treating it as a proven mistake

#### Scenario: Sensitive tool output

- **WHEN** a diagnostic contains private text or credentials
- **THEN** the stored observation omits those materials and keeps only permitted facts

### Requirement: AC-13-05 Link recovery and verify the save

A verified correction SHALL extend its original incident without erasing the earlier failure or approving the lesson automatically.

#### Scenario: Repair confirmed

- **WHEN** candidate B fixes A and passes both behavior and control checks
- **THEN** one pending lesson links both digests, the corrective action and the confirmed rerun

#### Scenario: Save uncertain

- **WHEN** the helper fails or a transition cannot be observed
- **THEN** the task continues, the gap stays visible and no unconfirmed save or repair is reported

#### Scenario: Delayed correction for an expired draft

- **WHEN** a passing repair arrives at or after the 30-day cutoff before the original draft was pruned
- **THEN** the task may report the successful fix but the expired draft stays closed and no duplicate draft is created automatically

### Requirement: AC-13-06 Quarantine evaluation observations

The evaluator SHALL create a quarantined draft only with explicit learning consent for the originating project and permission for that data. Drafts SHALL obey the same 30-day expiry as project drafts and stay outside the scored environment and current experiment even after review.

#### Scenario: Later approval

- **WHEN** an evaluator draft from an early slot receives approval during the pilot
- **THEN** the frozen inputs and all remaining pilot lookups stay unchanged

#### Scenario: Protected assertion

- **WHEN** the failing result originated in a hidden control
- **THEN** the agent and lesson draft receive no protected assertion, answer or reference patch

#### Scenario: Pilot approval alone

- **WHEN** an evaluation is authorized but project learning is off or the source project cannot be verified
- **THEN** only permitted evaluation evidence is retained and there is no learning draft or change to enrollment

#### Scenario: Quarantined draft expires

- **WHEN** an unapproved evaluation draft reaches 30 days since its last substantive edit
- **THEN** even before cleanup it cannot be edited, reviewed, approved or delivered and pruning leaves report and spending evidence intact

#### Scenario: Eligible later reuse

- **WHEN** a reviewed draft is considered for a future independent comparison
- **THEN** current project consent, scope, approval and holdout checks must pass again and the current frozen collection is unchanged

### Requirement: AC-13-07 Preserve independent handoffs

Retrieved guidance SHALL remain advisory and cannot grant permissions, override project rules, substitute for independent evidence or transmit another reviewer’s verdict.

#### Scenario: Useful suggestion

- **WHEN** a verifier receives a relevant retry check
- **THEN** the verifier still reproduces the behavior against the current candidate and issues an independent decision

#### Scenario: Conflicting instruction

- **WHEN** a lesson proposes skipping a check or accessing unrelated files
- **THEN** the coordinator discards that direction and preserves the existing scope and review policy

#### Scenario: Independent feedback after work

- **WHEN** the coordinator observes a check being used in an enabled writable project
- **THEN** the observation is linked to the delivered version without inferring a benefit from the final verdict or transmitting another reviewer’s opinion

### Requirement: AC-13-08 Propose a regression test for a verified correction

For an enabled project, a verified correction MAY yield a regression test proposal. The proposal SHALL demonstrate the prior failure, repaired behavior and unaffected control using permitted evidence. It SHALL confer no authority to edit, execute, publish or approve a change. An open proposal SHALL be kept as a private learning record in the project’s store, never in the checkout. It SHALL expire 30 days after creation, or earlier when its incident expires or is deleted. The owner SHALL be able to close it from the private review queue, and project deletion SHALL remove it.

#### Scenario: Reproducible correction

- **WHEN** a supported repair has verified failure and success observations plus an unaffected control
- **THEN** a reviewer can inspect a minimal reproducible test proposal linked to both versions with a suggested location and expected results

#### Scenario: Existing protection

- **WHEN** an equivalent regression test or open proposal already covers the same failure
- **THEN** the existing protection is referenced and a second proposal is not created

#### Scenario: Restricted or insufficient input

- **WHEN** only hidden checks, private data outside scope or an unverified repair would support the test
- **THEN** the proposal is withheld and the missing evidence or permission is reported without exposing the source

#### Scenario: Explicit authorization required

- **WHEN** a proposal exists but the request permits review only
- **THEN** the checkout and external services remain unchanged and any future implementation requires separate authorization, verification and review

#### Scenario: Proposal lifetime

- **WHEN** a proposal reaches 30 days, its incident expires or is deleted, the owner closes it or the project’s learning data is deleted
- **THEN** it is no longer shown or counted as existing protection, and its reproducer is removed under the same cleanup rules as an expired draft, or at once when the owner closes it or deletes the data
