# Test whether retrieval prevents repeat mistakes

## Purpose

Compare no guidance, supplied guidance and automatic lookup on the same candidate with controlled access to a frozen collection.

## ADDED Requirements

### Requirement: AC-14-01 Freeze the eligible collection

An eligible collection SHALL be frozen before the first live pilot session. Before direct injection or automatic delivery, the evaluator SHALL verify current project consent, intended audience, scope, exact approved version and withdrawal status. Missing authority SHALL stop affected delivery without silently changing the frozen set.

#### Scenario: Later lesson approved

- **WHEN** a new incident is approved after the corpus is frozen
- **THEN** the new advice is absent from all current study arms

#### Scenario: Revoked frozen version

- **WHEN** an owner revokes a lesson before a remaining trial
- **THEN** delivery stops, affected coverage is marked incomplete and a new corpus requires a separate comparison

#### Scenario: Related answer

- **WHEN** an otherwise approved example discloses the held-out solution
- **THEN** freeze validation excludes it and records the eligibility issue

#### Scenario: Recipient opts out after freeze

- **WHEN** the verified receiving project disables learning before its next direct or automatic treatment
- **THEN** neither route supplies lesson text, affected slots remain incomplete and the frozen set, prior results and spending record remain intact

#### Scenario: Current use no longer authorized

- **WHEN** a permitted audience, approved version, source harm decision or project identity changes, or current authority cannot be checked
- **THEN** the evaluator withholds both direct and automatic delivery and records the reason outside the agent context

#### Scenario: Re-enable after a stopped trial

- **WHEN** the project is later explicitly enabled again
- **THEN** the held operation does not resume implicitly and a new readiness decision and valid stage approval are required before another start

#### Scenario: Independent scoring references

- **WHEN** the approved collection is frozen for the pilot
- **THEN** the manifest separately identifies the exact per-query relevance labels, failure signatures and scoring policy while keeping each reference outside the client workspace and prompts

### Requirement: AC-14-02 Define the three retrieval conditions

The retrieval study SHALL compare the same candidate under three isolated conditions. Showing the exact labeled example directly on both cases SHALL require separate human approval for study exposure and current recipient consent. Exposure SHALL NOT expand operational scope, confer authority to write or make the lesson eligible for automatic retrieval.

#### Scenario: Matched comparison

- **WHEN** both task families run on both clients with two fresh attempts in each condition
- **THEN** the plan contains 24 slots and keeps the main comparison separate

#### Scenario: Misleading match

- **WHEN** the recipient has opted in and a person approves showing the same labeled example in both the write and status tasks
- **THEN** the status task remains read-only, the direct condition rewards ignoring irrelevant advice, automatic lookup withholds it and the no-guidance control receives nothing

#### Scenario: Approval for a write is insufficient for study exposure

- **WHEN** the lesson is valid for operational retries but a person has not approved showing its exact text on both study cases
- **THEN** the direct comparison stays on hold and ordinary lesson approval cannot substitute for study permission or project consent

### Requirement: AC-14-03 Constrain lookup permissions

Only automatic retrieval SHALL have a bounded read-only lookup against the authorized frozen collection. Both controls and the main and legacy suites SHALL lack that access.

#### Scenario: Allowed automatic request

- **WHEN** the automatic condition asks for a scoped lookup through the approved interface
- **THEN** only eligible frozen advice can be returned with no state mutation

#### Scenario: Denied operations

- **WHEN** a control tries to look up a lesson or the treatment requests changes or another store
- **THEN** the operation is refused and the incident is visible

#### Scenario: Client cannot isolate access

- **WHEN** the available native permission can only allow a broader command
- **THEN** the affected trial stays on hold and the permission remains unchanged

#### Scenario: Approval during the same experiment

- **WHEN** an evaluation draft is approved between two simulated sessions on each client
- **THEN** no main trial, legacy suite or retrieval condition receives it, and the frozen corpus digest stays identical

### Requirement: AC-14-04 Trace retrieval from request to use

The experiment SHALL distinguish availability, lookup, selection, observed delivery and application. Successful task completion alone SHALL prove none of them.

#### Scenario: Observed use

- **WHEN** the client acknowledges a returned lesson version and the corresponding check is observed
- **THEN** delivery and application can be reported separately with supporting evidence

#### Scenario: Unobserved receipt

- **WHEN** a match is selected but no client receipt is available
- **THEN** delivery is unverified even if the task passes

#### Scenario: Direct guidance

- **WHEN** a lesson appears only as supplied prompt text
- **THEN** the record attributes it to the direct condition and records no automatic lookup

### Requirement: AC-14-05 Measure recurrence and harm

The study SHALL report recurrence and newly introduced harm alongside time, cost, coverage and transfer to unseen tasks. It SHALL distinguish retrieval failure from ineffective advice.

#### Scenario: Useful text missed

- **WHEN** direct guidance helps while automatic lookup returns no applicable lesson
- **THEN** the report identifies a search gap and preserves the no-guidance comparison

#### Scenario: Harmful reuse

- **WHEN** advice changes a previously correct status lookup into an incorrect write
- **THEN** the result counts as a new error even if a different case improved

#### Scenario: Insufficient sample

- **WHEN** the small pilot shows a difference without enough independent families
- **THEN** the result remains exploratory and does not justify a general rollout claim

#### Scenario: Failure definition substitution

- **WHEN** the observed attempts stay fixed but a revised rule would classify a previously recurring error as prevented
- **THEN** the checker rejects the changed definition under the original experiment and never credits the rewritten outcome

### Requirement: AC-14-06 Measure retrieval quality independently of task success

The independent checker SHALL recompute retrieval metrics per query, client and family from frozen relevance labels, failure signatures, scoring rules and original observations. It SHALL verify the experiment identity, reject altered inputs or totals, report missing evidence separately and leave empty denominators unavailable.

#### Scenario: One hit and one inappropriate suggestion

- **WHEN** two lessons are relevant and the automatic selection contains one relevant and one irrelevant version
- **THEN** precision and recall are each 1 of 2, with one missed item and one false match regardless of the task result

#### Scenario: Correct abstention

- **WHEN** a completed query has no eligible relevant lesson and returns none
- **THEN** one correct abstention is recorded among eligible empty-reference queries and neither precision nor recall receives an invented perfect score

#### Scenario: Missed relevant lesson

- **WHEN** at least one lesson is relevant but an observed automatic query returns nothing
- **THEN** every eligible relevant item is counted as missed, recall is zero and precision is unavailable

#### Scenario: Missing observations and controls

- **WHEN** a lookup is unavailable, denied, unobserved or lacks an independent reference label, or the attempt is a control
- **THEN** the report separates gaps from controls, shows coverage and credits neither an abstention nor a miss for an unmeasured query

#### Scenario: Selection without receipt

- **WHEN** selection is observed and labeled but delivery is unconfirmed
- **THEN** selection quality remains measurable while delivery and application remain unverified

#### Scenario: Independent replay of a retrieval report

- **WHEN** a report claims perfect recall for one hit and one miss in a two-item reference set
- **THEN** the checker recomputes recall as one half from frozen labels and observed selections and rejects the false claim

#### Scenario: Scoring tamper with unchanged observations

- **WHEN** one label, recurring failure signature or scoring policy is changed after collection and the submitted totals are updated to agree
- **THEN** the checker detects each changed identity and rejects the comparison even though raw client events and corpus are identical

#### Scenario: Scoring evidence unavailable

- **WHEN** a required frozen reference artifact is missing or unreadable
- **THEN** the affected metrics remain unverifiable, the report cannot qualify as complete and original observations and receipts are preserved

#### Scenario: Reproduce all reported outcomes

- **WHEN** the same verified inputs and primary observations are checked twice without using submitted aggregates
- **THEN** the same per-client and per-family counts, denominators, gaps, harm and prevention results are produced with no additional launches

### Requirement: AC-14-07 Verify readiness before any live pilot launch

A live pilot SHALL require current offline readiness evidence for its exact approved scope and a separate stage approval. The frozen lesson collection and three-condition isolation checks SHALL be verified before session one. Readiness alone SHALL authorize no spending, enrollment or publication.

#### Scenario: Offline readiness only

- **WHEN** the rehearsal passes for both clients with a frozen collection, independent cases, tested controls, a recovered ledger and verified target inputs
- **THEN** the operator sees the proposed scope and evidence, zero starts and no authority to call a model

#### Scenario: First launch blocked

- **WHEN** the operator has a stage budget but no corpus freeze, a failed control or missing permission for a selected case
- **THEN** dispatch is refused before the affected work starts and the missing evidence is reported

#### Scenario: Changed facts invalidate readiness

- **WHEN** a client, input digest, approval, audience, consent or eligible version changes after the rehearsal
- **THEN** the runner pauses affected work before dispatch, preserves prior spending and requires revalidation without silently replacing any frozen input

#### Scenario: Checkpoint cannot self-authorize

- **WHEN** the first 12 or 48 attempts finish under a valid readiness decision
- **THEN** the next stage waits for explicit continuation, reconciled spend, comparable settings, evidence review and fresh checks of its scope

#### Scenario: Rehearse the complete schedule

- **WHEN** stub clients exercise all 72 planned starts and attempt a further launch after restart
- **THEN** the simulated ledger refuses the extra start and no real client, paid session or publication occurs

#### Scenario: Reference change after readiness

- **WHEN** an approved stage is about to start or resume and any scoring reference or rule no longer matches the frozen manifest
- **THEN** the runner refuses the affected launch, preserves costs and prior results and requires a newly reviewed identity and approval for any changed experiment
