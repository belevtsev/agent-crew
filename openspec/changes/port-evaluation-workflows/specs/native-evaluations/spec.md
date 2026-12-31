# Move existing evaluation workflows to Go

## Purpose

Run the documented evaluation workflows with native commands and retain strict verification of historical evidence.

## ADDED Requirements

### Requirement: AC-10-01 Map the evaluation commands and assets

Each supported evaluation workflow SHALL have a documented native entry point and validated ready-to-use inputs. Live inference SHALL require separate approval.

#### Scenario: Prepared assets

- **WHEN** a user has the matching executable and reviewed case assets
- **THEN** native preflight identifies profiles, cases and any target tools needed without starting a model

#### Scenario: Mismatched assets

- **WHEN** an evaluation package has the wrong digest or revision
- **THEN** the command refuses it without running a source builder

### Requirement: AC-10-02 Port offline workflow controls

Offline controls SHALL reproduce supported local exercises without a Python runtime, external writes or a claim of native client execution.

#### Scenario: Synthetic issue recovery

- **WHEN** a local write has a lost acknowledgement
- **THEN** the exercise checks the observed remote-state fixture before any retry and reports the decision

#### Scenario: Unexecuted prompt

- **WHEN** an example has only scenario text and no native observations
- **THEN** it remains explicitly unmeasured

### Requirement: AC-10-03 Port the main and direct scenarios

Native main and direct cases SHALL retain the selected profile, check order, role identity, scope and exact answer contracts under a new fixture identity.

#### Scenario: Valid correction

- **WHEN** the coordinator observes the intended initial failure before worker dispatch and a foreground pass after the fix
- **THEN** a fresh verifier must pass the same candidate before each required reviewer inspects and explicitly approves it

#### Scenario: Worker-only evidence

- **WHEN** the worker alone supplies the failing or passing result
- **THEN** the strict fixture rejects the run even if shared behavior is correct

#### Scenario: Evidence after a correction

- **WHEN** a previously reviewed candidate changes or the coordinator repeats the check after verification
- **THEN** the fixture requires fresh ordered evidence on the final digest and preserves all earlier failed or superseded attempts

#### Scenario: Malformed read-only answer

- **WHEN** a final answer contains duplicate fields, extra prose, missing keys or incorrect types
- **THEN** the affected audit or Jira check rejects it

#### Scenario: Stricter Standard case

- **WHEN** a direct fixture explicitly requires separate actors but supplies combined evidence
- **THEN** the fixture fails even if ordinary Standard work permits that combination

#### Scenario: Serial delegation

- **WHEN** two assignments overlap under a one-slot limit
- **THEN** the native trace check fails

### Requirement: AC-10-04 Port supplemental coverage

Supplemental qualification SHALL preserve complete case coverage, role evidence, required tool observations and the correct handling of an unavailable reviewer.

#### Scenario: Complete supplemental matrix

- **WHEN** all ten required cases have valid observations and usage
- **THEN** the supplement can be complete and a focused subset remains partial

#### Scenario: Unavailable reviewer

- **WHEN** a required reviewer cannot run in the blocked case
- **THEN** the supported answer holds the affected change, rejects unapproved substitution and permits unrelated work

### Requirement: AC-10-05 Port the dependent story exercise

The dependent story exercise SHALL invalidate only affected evidence and preserve unrelated work without requiring a live service.

#### Scenario: Changed upstream contract

- **WHEN** the API changes a field consumed by the unchanged label story
- **THEN** the label integration proof expires and the independent badge can still proceed

#### Scenario: Missing requirement

- **WHEN** the assignment lacks a required skill while another lacks only a preference
- **THEN** the evaluator distinguishes a blocking requirement from a preference using the accepted decision

### Requirement: AC-10-06 Port role and judge exercises

Role and judge exercises SHALL distinguish direct specialist answers from coordinator summaries and keep unsupported attribution unverified.

#### Scenario: Observed specialist

- **WHEN** a selected direct child provides the expected typed answer under its required assignment
- **THEN** the result is attributed to that observed role

#### Scenario: Wrong speaker

- **WHEN** the same answer comes from the coordinator or an unrelated nested child
- **THEN** the specialist receives no credit

### Requirement: AC-10-07 Collect and validate historical evidence

The collector SHALL preserve source identity, completeness, spending and interrupted history. Each reader SHALL reject evidence from another format or command identity.

#### Scenario: Valid historical pair

- **WHEN** matching main v5 and supplemental v6 evidence is supplied with the required source and package identities
- **THEN** the original checks remain applicable without launching the historical toolchain

#### Scenario: Cross-format substitution

- **WHEN** a comparison report or native fixture claims qualification as a historical command
- **THEN** the historical reader rejects it and the comparison reader also refuses historical evidence

#### Scenario: Partial collection

- **WHEN** the process stops after only the first required report
- **THEN** the pending receipt and checkpoints remain available and qualification stays incomplete

### Requirement: AC-10-08 Prepare verified evaluator inputs

Evaluation inputs SHALL be usable without a source build and tied to the expected release. The client SHALL receive only visible task data. Protected and private inputs SHALL stay outside public assets.

#### Scenario: Fresh offline setup

- **WHEN** the user supplies the native executable, matching prepared inputs and authorized local checks
- **THEN** the evaluator can grade a fixture without a source checkout, Python or network

#### Scenario: Wrong input version

- **WHEN** a prepared case or check has an unexpected digest
- **THEN** preflight withholds the run and identifies the mismatched input

#### Scenario: Client visibility

- **WHEN** the task workspace is materialized for a simulated client
- **THEN** the client cannot access protected checks, private registrations or reference answers
