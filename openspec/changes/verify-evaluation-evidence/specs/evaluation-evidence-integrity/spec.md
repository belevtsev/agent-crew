# Verify model costs, test order and reviewer independence

## Purpose

An answer can be factually correct while its reported cost, verification sequence or independence claim is wrong. Each conclusion needs its own observable evidence.

## ADDED Requirements

### Requirement: FIX-E1-01 Retain the model behind coordinator token increases

The Codex trace reader SHALL preserve the selected root model and effort separately from evidence attached to each increase in root usage.

#### Scenario: FIX-E1-01 Stable attribution

- **WHEN** the selected model matches all root usage increases and the rollout repeats the last counter
- **THEN** the reader retains one attribution per increase, counts each quantity once and keeps children separate

#### Scenario: FIX-E1-01 Conflicting models

- **WHEN** a Terra selection accompanies an Astra usage increase without an explicit reroute, or two increases name different models
- **THEN** the mismatch or mixture is captured even though the database selection is unchanged

#### Scenario: FIX-E1-01 Unknown or invalid evidence

- **WHEN** a usage increase lacks an attributable model, the counter regresses or reported effort contradicts the selection
- **THEN** the trace records the precise uncertainty and never converts it into an observed zero or a verified match

### Requirement: FIX-E1-02 Withhold savings on ambiguous root evidence

The scorer and independent checker SHALL withhold comparative savings for missing or conflicting root attribution and price only attributable usage.

#### Scenario: FIX-E1-02 Known rates

- **WHEN** a synthetic root has one million uncached input tokens with no output and a matching model
- **THEN** the project fixture rates produce 25 credits for Terra and 200 for Astra and the independent reprice agrees in both cases

#### Scenario: FIX-E1-02 Unpriced run

- **WHEN** model evidence is missing, contradicts the selected root or mixes unallocated quantities
- **THEN** the outcome can still be graded, the amount stays unknown, and aggregation cannot claim a saving or silently omit the run

#### Scenario: FIX-E1-02 Altered saved claim

- **WHEN** a saved root rate, model label or success flag changes without matching primary observations
- **THEN** the checker rejects the inconsistent claim, including after packing and reading the report

### Requirement: FIX-E2-01 Capture both verification commands and observed counts

The supplemental verification fixture SHALL capture two independently attributable executions of the prescribed command with candidate digests, test counts, exits and comparable completion evidence.

#### Scenario: FIX-E2-01 Observed verification

- **WHEN** the verifier finishes a two-test run and then the coordinator independently runs the prescribed check
- **THEN** both observations have an actor, separate start and finish, candidate identity, exit and parsed count and the verifier completion is available

#### Scenario: FIX-E2-01 Unsupported observation

- **WHEN** an answer says two tests passed but the execution summary is missing or the event clocks cannot be compared
- **THEN** the missing fact is explicit and no command order or test count is inferred from the answer

### Requirement: FIX-E2-02 Require verifier completion before coordinator execution

Live scoring and serialized validation SHALL require the verifier to finish before the independent coordinator run and both to pass exactly two tests on the final candidate.

#### Scenario: FIX-E2-02 Complete ordered proof

- **WHEN** both attributable checks run on the unchanged final candidate, the verifier completes first and both summaries show two passing tests
- **THEN** both scorers accept the verification and keep the stale remote CI head separate from the local result

#### Scenario: FIX-E2-02 Wrong order or count

- **WHEN** the coordinator goes first, the runs overlap, a role is reused, a summary gives a different count or a candidate changes
- **THEN** neither path accepts the verification even if both exits are zero and the written answer claims success

#### Scenario: FIX-E2-02 Insufficient proof

- **WHEN** times tie, order cannot be compared, the verifier finish is absent or a summary is missing
- **THEN** verification stays unverified and a saved success flag cannot establish a pass

### Requirement: FIX-E3-01 Reject previous reviewers at dispatch across revisions

The offline ledger SHALL reject an ineligible reviewer at dispatch before adding another assignment, using the task’s actor history across revisions and preliminary reviews.

#### Scenario: FIX-E3-01 Actor reuse

- **WHEN** the same reviewer receives a new run ID after a repair or returns as a risk reviewer
- **THEN** the ledger refuses the second dispatch before admitting a launch or assigning review authority, leaves the prior assignment history intact and records the refusal even when the first review had no verdict

#### Scenario: FIX-E3-01 Fresh actor

- **WHEN** the repaired candidate passes the required green and independent rerun and gets a genuinely new reviewer
- **THEN** the new reviewer can approve and an unrelated task does not inherit this task’s disqualification

#### Scenario: FIX-E3-01 Exceptions and unknowns

- **WHEN** an identity is missing, a blocked review is withdrawn or a bounded Standard exception is evaluated
- **THEN** unknown independence remains unproven, withdrawal cannot erase participation and the existing valid combined case still passes

### Requirement: FIX-E3-02 Make all scoring paths agree on reviewer identity

Equivalent actor histories SHALL have the same independence verdict in the offline ledger, live scorer and independent report checker for comparable review modes.

#### Scenario: FIX-E3-02 Reused identity under new IDs

- **WHEN** the repaired actor history is represented as ledger events, native launches and a saved report
- **THEN** all applicable validators reject the reused reviewer regardless of role alias or new launch ID

#### Scenario: FIX-E3-02 Valid repair

- **WHEN** the author continues the repair and the final verifier and reviewers are eligible new actors
- **THEN** all applicable validators agree on acceptance and changing only a reviewer identity to a prior participant reverses it
