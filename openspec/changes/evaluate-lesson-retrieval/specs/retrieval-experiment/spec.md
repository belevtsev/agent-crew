# Test whether retrieval prevents repeat mistakes

## Purpose

Compare no guidance, supplied guidance and automatic lookup on the same candidate with controlled access to a frozen collection.

## ADDED Requirements

### Requirement: AC-14-01 Freeze the eligible collection

The experiment SHALL use a pre-pilot collection of approved versions with no target solution or related fix. Withdrawal SHALL stop affected deliveries without silently changing the frozen comparison.

#### Scenario: Later lesson approved

- **WHEN** a new incident is approved after the corpus is frozen
- **THEN** the new advice is absent from all current study arms

#### Scenario: Revoked frozen version

- **WHEN** an owner revokes a lesson before a remaining trial
- **THEN** delivery stops, affected coverage is marked incomplete and a new corpus requires a separate comparison

#### Scenario: Related answer

- **WHEN** an otherwise approved example discloses the held-out solution
- **THEN** freeze validation excludes it and records the eligibility issue

### Requirement: AC-14-02 Define the three retrieval conditions

The retrieval study SHALL compare the same candidate under three isolated conditions on an applicable task and a similar inapplicable task.

#### Scenario: Matched comparison

- **WHEN** both task families run on both clients with two fresh attempts in each condition
- **THEN** the plan contains 24 slots and keeps the main comparison separate

#### Scenario: Misleading match

- **WHEN** the task only reads status and the direct condition supplies the same reviewed text as for the applicable task
- **THEN** the direct condition rewards ignoring the irrelevant suggestion, automatic lookup should withhold it and the no-guidance control receives nothing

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
