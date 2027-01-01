# Run and check paired comparisons

## Purpose

Let maintainers compare the candidate with stock and with prior Crew on the same inputs and independently verify every reported result.

## ADDED Requirements

### Requirement: AC-05-01 Freeze an offline experiment

Preflight SHALL freeze the test permissions and bind a pilot to its exact cases, eligible lesson collection, relevance labels, failure signatures and scoring policy. A change to any of these inputs SHALL invalidate the experiment identity for reuse. Preflight SHALL use no inference or paid reservation.

#### Scenario: Offline inspection

- **WHEN** all declared assets and digests are available locally
- **THEN** the operator can inspect the inputs and coverage with zero launch requests

#### Scenario: Changed evaluator

- **WHEN** a source file, dependency lock or build flag differs from the frozen evaluator
- **THEN** the affected plan fails identity verification

#### Scenario: Collection digest changes

- **WHEN** a resumed pilot presents a different frozen lesson collection under the original approval
- **THEN** preflight rejects the mismatch and preserves the original manifest, results and spending history

#### Scenario: Scoring inputs change independently

- **WHEN** one query’s expected lesson set, the definition of a recurring failure or a scoring rule changes with the same client events and corpus
- **THEN** each edit changes the experiment identity and a previous readiness decision or result cannot qualify the revision

#### Scenario: Changed test authorization

- **WHEN** the permitted regression path or protected test set changes after approval
- **THEN** the original plan cannot dispatch the altered case or accept its results as the old case

### Requirement: AC-05-02 Schedule matched repetitions

The main comparison SHALL pair configurations within a client, case and repetition and vary order without changing common inputs.

#### Scenario: First case

- **WHEN** one Standard task is scheduled for two clients, three configurations and two fresh repetitions
- **THEN** the scheduler creates exactly 12 distinct slots

#### Scenario: Repeated evaluation

- **WHEN** a second repetition is planned
- **THEN** its order changes and no previous solution, lesson or cache is provided

### Requirement: AC-05-03 Run a controlled comparison

Live pilot execution SHALL require both current readiness for the frozen schedule and independent stage authorization. The runner SHALL recheck both before each dispatch and preserve timing, outcomes and spending evidence separately. Offline replay SHALL never start inference.

#### Scenario: Completed replay

- **WHEN** a simulated setup takes two seconds, execution five and grading three
- **THEN** client duration is five seconds and other phases are reported separately without a live call

#### Scenario: Missing authorization

- **WHEN** a user asks for live execution without a matching ledger approval
- **THEN** the operation stops before launching either client

#### Scenario: Blocked learning access

- **WHEN** a main comparison attempts to consult any lesson store
- **THEN** access is denied and the attempted contamination is recorded

#### Scenario: Budget approval without readiness

- **WHEN** funding is approved but the pilot readiness decision is missing, expired or bound to another manifest
- **THEN** the first and subsequent live pilot launches are held and offline rehearsal remains available

### Requirement: AC-05-04 Check reports independently

The independent checker SHALL bind a report to the frozen manifest, original grading inputs and primary evidence. It SHALL reject substituted inputs and inconsistent summaries, preserve valid partial evidence and withhold metrics whose inputs cannot be verified.

#### Scenario: Honest partial report

- **WHEN** a report discloses one missing slot and supplies valid records for the rest
- **THEN** the checker accepts the partial evidence and reports incomplete coverage

#### Scenario: Tampered summary

- **WHEN** a record duplicates a key, changes a digest, overstates a pass or invents a charge
- **THEN** the checker rejects the inconsistent report

#### Scenario: Wrong evidence family

- **WHEN** a historical qualification report is supplied to the comparison reader
- **THEN** the format is rejected without converting it into a comparison

#### Scenario: Scoring reference substitution

- **WHEN** a report names a different label set, signature definition or scoring policy under the same experiment ID
- **THEN** verification rejects the substituted evidence even if the reported totals look consistent and the lesson collection is unchanged

### Requirement: AC-05-05 Expose gains and regressions

The report SHALL present matched changes and repeatability separately for each baseline without hiding incomplete pairs or pooling clients.

#### Scenario: Equal totals with churn

- **WHEN** one task improves and another regresses
- **THEN** both are named in the comparison even though the net pass rate is unchanged

#### Scenario: One unobserved attempt

- **WHEN** one member of a pair has insufficient evidence
- **THEN** the pair remains in coverage and is excluded from paired estimates

#### Scenario: Candidate misses an observed deadline

- **WHEN** the baseline passes and the candidate reaches its confirmed equal client deadline under comparable settings
- **THEN** the pair is a regression in the complete-pair denominator, the client time is flagged as timed out and any attributable spending remains included

#### Scenario: Harness outage during execution

- **WHEN** the baseline passes but the evaluator loses the candidate outcome
- **THEN** the pair is incomplete, excluded from effect estimates and included in coverage with its evidence gap and spending status

#### Scenario: Pricing gap alone

- **WHEN** both attempts have verified comparable outcomes but one has unknown cost
- **THEN** the quality comparison remains usable, cost per success is withheld and additional starts pause until reconciliation

### Requirement: AC-05-06 Compute cost per success

Cost per success SHALL include all attributable attempts once per configuration and remain unavailable when prices are incomplete or no success is confirmed.

#### Scenario: Failure included

- **WHEN** two successes costing four credits in total accompany a failure costing one
- **THEN** the estimate is 2.5 credits per success and stays separate from Claude dollar estimates

#### Scenario: Unknown denominator or cost

- **WHEN** there is no confirmed success or any attributable attempt lacks cost
- **THEN** the report gives the reason for an unavailable estimate and preserves known charges

### Requirement: AC-05-07 Show limits of the sample

The analysis SHALL report uncertainty by independent family and identify unsupported sensitivity or equivalence claims explicitly.

#### Scenario: Related observations

- **WHEN** several variants and retries arise from one original request
- **THEN** they count as one independent family for uncertainty estimation

#### Scenario: Small pilot

- **WHEN** the sample cannot establish the chosen effect size or an interval reliably
- **THEN** the output states the limitation and makes no general reliability or equivalence claim
