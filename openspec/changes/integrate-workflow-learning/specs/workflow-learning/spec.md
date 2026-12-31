# Capture corrections and retrieve guidance automatically

## Purpose

Help participating Codex and Claude Code sessions recognize a previous mistake, record a new one and continue when learning is unavailable.

## ADDED Requirements

### Requirement: AC-13-01 Check project and helper availability

The coordinator SHALL respect current project consent and task permissions before using a trusted helper and continue ordinary work when learning is unavailable.

#### Scenario: Enabled lightweight setup

- **WHEN** a user configured a trusted local CLI and enabled the verified project
- **THEN** the lightweight Claude coordinator can use permitted learning operations without bundled code

#### Scenario: Missing or changed helper

- **WHEN** the executable is absent, mismatched or untrusted
- **THEN** the coordinator reports unavailable and proceeds without installing or substituting a program

#### Scenario: Read-only task

- **WHEN** the user restricts the request to inspection
- **THEN** the assistant makes no learning writes and only performs lookup if the request permits it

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

### Requirement: AC-13-06 Quarantine evaluation observations

Evaluation drafts SHALL remain outside the scored environment and ineligible for the current experiment even if reviewed before it ends.

#### Scenario: Later approval

- **WHEN** an evaluator draft from an early slot receives approval during the pilot
- **THEN** the frozen inputs and all remaining pilot lookups stay unchanged

#### Scenario: Protected assertion

- **WHEN** the failing result originated in a hidden control
- **THEN** the agent and lesson draft receive no protected assertion, answer or reference patch

### Requirement: AC-13-07 Preserve independent handoffs

Retrieved guidance SHALL remain advisory and cannot grant permissions, override project rules, substitute for independent evidence or transmit another reviewer’s verdict.

#### Scenario: Useful suggestion

- **WHEN** a verifier receives a relevant retry check
- **THEN** the verifier still reproduces the behavior against the current candidate and issues an independent decision

#### Scenario: Conflicting instruction

- **WHEN** a lesson proposes skipping a check or accessing unrelated files
- **THEN** the coordinator discards that direction and preserves the existing scope and review policy
