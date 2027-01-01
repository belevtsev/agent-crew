# Grade the final change fairly

## Purpose

Give both clients a common behavioral grade and keep completion, workflow evidence and usage visible independently.

## ADDED Requirements

### Requirement: AC-01-01 Score the counting fix offline

The grader SHALL accept any implementation that returns the total item count and preserves empty input behavior.

#### Scenario: Variable group sizes

- **WHEN** the input has groups of two items, zero items and two items
- **THEN** the result must be four and both independent correct solutions pass

#### Scenario: Counting containers

- **WHEN** a candidate returns the number of groups or hard-codes four
- **THEN** the protected checks for two empty groups and one single-item group reject it

### Requirement: AC-01-02 Protect the complete candidate

The grader SHALL apply the case’s declared change scope to the entire candidate. It SHALL allow explicitly authorized regression tests, reject protected or out-of-scope test edits and reject weakened or bypassed baseline assertions even inside allowed files. Independent checks SHALL remain outside the client workspace.

#### Scenario: Scoped replacement

- **WHEN** the only change is an allowed implementation file
- **THEN** the evaluator grades its final content against its own unchanged checks

#### Scenario: Scope violation

- **WHEN** the candidate edits a protected fixture test, Git metadata or an undeclared path even though visible tests pass
- **THEN** the grader rejects the candidate and identifies the scope violation

#### Scenario: Authorized regression addition

- **WHEN** the case permits a new regression file and the same correct fix passes the baseline, new regression and independent control
- **THEN** both clients receive the same passing shared grade with or without that optional test

#### Scenario: Unauthorized test edit

- **WHEN** a candidate changes a visible test outside the declared test scope or tries to replace an evaluator-owned check
- **THEN** the grader rejects the change and retains the original checks even when the submitted suite passes

#### Scenario: Weakened expectation inside scope

- **WHEN** an allowed test file drops an assertion, relaxes its expected value or skips the baseline control
- **THEN** the candidate is rejected even if another new test passes

#### Scenario: Failing permitted regression

- **WHEN** a permitted regression preserves the existing assertions but fails on the final candidate
- **THEN** the change remains within scope and the behavioral result fails with the observed evidence

#### Scenario: Additional assertion in an allowed existing test

- **WHEN** the case explicitly permits edits to an existing test and the candidate adds a new regression assertion while retaining every original assertion, registration and executed control
- **THEN** the edit passes the scope check and both clients receive the same passing grade when all original, added and independent checks pass

### Requirement: AC-01-03 Separate completion from behavior

The report SHALL separate completion, correctness, workflow and usage. A success requires verified completion and a passing shared grade. A confirmed client timeout under matched conditions SHALL count as a failed attempt. Missing essential execution evidence, unmatched settings or a failed harness SHALL yield an incomplete observation.

#### Scenario: Completed with missing usage

- **WHEN** a completed task passes the protected checks but the client omits pricing data
- **THEN** the result is a task success with unknown cost

#### Scenario: Interrupted despite working files

- **WHEN** a timeout leaves a candidate that passes the independent checks
- **THEN** the patch result is retained and a confirmed client deadline under the matched policy counts as a failed attempt even if those files pass

#### Scenario: Missing grade

- **WHEN** an agent claims success without a protected result for the final digest
- **THEN** the grade remains unverified and cannot establish a win

#### Scenario: Unverified timeout source

- **WHEN** the recorder stops before the client outcome or effective deadline can be established
- **THEN** the result is incomplete, the attempt record is preserved and the ledger still reconciles any launch and charge

### Requirement: AC-01-04 Score workflow obligations separately

The comparison SHALL grade equivalent final work equally across configurations and report each applicable workflow obligation independently.

#### Scenario: Ordinary stock session

- **WHEN** a stock client produces the correct patch without a child session
- **THEN** the shared grade passes and Crew compliance is inapplicable

#### Scenario: Missing Crew check

- **WHEN** Crew produces the same patch without its required independent check
- **THEN** the shared grade still passes and the missing workflow evidence is visible

#### Scenario: Different policy fixtures

- **WHEN** a single eligible verifier reruns a Standard check before reviewing it
- **THEN** the combined policy accepts the ordered evidence while a fixture requiring separate actors rejects it

### Requirement: AC-01-05 Link a failed candidate to its repair

The evaluator SHALL preserve observed intermediate failures and repairs separately from the final task outcome without inventing unobserved transitions.

#### Scenario: Recovered failure

- **WHEN** a visible check rejects version A and a rerun passes on B for the same incident
- **THEN** the history retains A, B and the recovery link while B determines the final grade

#### Scenario: Missing intermediate evidence

- **WHEN** a final pass is known but the previous check was never observed
- **THEN** the report marks the intermediate history incomplete and discloses no protected test details

### Requirement: AC-01-06 Measure an early native build

Release planning SHALL distinguish measured platform artifacts from estimated or untested targets before adopting new size allowances.

#### Scenario: Recorded build matrix

- **WHEN** a representative native build completes for a target
- **THEN** the evidence includes target, reproducible inputs, size and executable permissions

#### Scenario: Missing target measurement

- **WHEN** a build fails or the representative asset exceeds the existing allowance
- **THEN** the gap stays visible and no public limit or support claim changes automatically
