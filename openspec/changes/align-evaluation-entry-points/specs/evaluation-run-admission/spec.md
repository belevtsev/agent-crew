# Stop invalid evaluation runs before further spending

## Purpose

The main runner can accept a read-only roster that the independent checker refuses. Repeated case names can also fail after a launch. Standalone output has a different purpose from evidence tied to a reviewed source revision.

## ADDED Requirements

### Requirement: FIX-E4-01 Align read-only role rules across both scorers

The native scorer and report checker SHALL enforce the same case-specific read-only roster and diagnostic reason for each client.

#### Scenario: FIX-E4-01 Unexpected Jira helper

- **WHEN** a read-only Jira case launches its required Jira role plus lookup
- **THEN** both paths reject the extra role with the same reason even if the reported facts are correct

#### Scenario: FIX-E4-01 Read-only audit

- **WHEN** a read-only audit launches a coder or coder_pro alongside a reviewer
- **THEN** both paths reject the worker while a valid audit using only permitted roles and an eligible reviewer can pass

#### Scenario: FIX-E4-01 Native aliases

- **WHEN** the same allowed and disallowed rosters are expressed with each client’s native role names
- **THEN** both paths normalize consistently and an unrecognized role cannot silently pass

### Requirement: FIX-E4-02 Stop collection before an invalid follow-on suite

The paired collector SHALL check the completed main evidence before starting the supplemental suite and preserve failure evidence until a valid pair has been published.

#### Scenario: FIX-E4-02 Invalid main report

- **WHEN** a stub main run returns nominal success with disallowed read-only roles
- **THEN** no supplemental launch occurs, the specific rejection is visible and cost and partial evidence remain available

#### Scenario: FIX-E4-02 Interrupted collection

- **WHEN** the supplemental run or final write fails after a valid main suite
- **THEN** the receipt survives, incomplete output cannot qualify and retry uses a fresh attempt without losing prior spend

#### Scenario: FIX-E4-02 Complete pair

- **WHEN** both synthetic reports meet their independent admission checks and both outputs are durably written
- **THEN** the supplemental suite starts exactly once and only then can the receipt be retired

### Requirement: FIX-E5-01 Reject duplicate case names before reservation

The argument parser SHALL reject repeated case selections before output reservation, profile preparation or model dispatch.

#### Scenario: FIX-E5-01 Duplicate selection

- **WHEN** the operator selects standard twice, consecutively or separated by another case
- **THEN** the runner returns a usage error naming the duplicate with zero output reservations, created homes and launches

#### Scenario: FIX-E5-01 Scheduled repetition

- **WHEN** the operator selects distinct cases or the full suite exercises built-in repeats
- **THEN** the existing order is preserved and each planned profile, case and repeat tuple has a unique directory

### Requirement: FIX-E6-01 Explain which reports qualify for evidence checks

The checker SHALL identify the paired collector as the source of revision-bound reports and explain why standalone reports cannot qualify.

#### Scenario: FIX-E6-01 Standalone output

- **WHEN** a user supplies a standalone full-suite report without a producer commit
- **THEN** the checker refuses qualification and names the paired collector without starting it or modifying the report

#### Scenario: FIX-E6-01 Paired provenance

- **WHEN** the complete fixture carries the reviewed commit, matching evaluator identity and exact package digests
- **THEN** the provenance step passes and a wrong commit or digest is rejected even if all answer checks pass

### Requirement: FIX-E4-03 Reconcile saved and live comparison evidence offline

A complete synthetic comparison SHALL reproduce its eligibility and cost verdicts from primary observations through collection, serialization, packing and independent validation.

#### Scenario: FIX-E4-03 Valid offline pair

- **WHEN** both clients provide eligible synthetic cases, roles, commands, usage and current producer identities
- **THEN** independent checks agree at each stage, public artifacts contain no raw traces and no session has been dispatched

#### Scenario: FIX-E4-03 Altered evidence

- **WHEN** one attributed model, reviewer identity, command boundary, test count, roster or producer digest is changed after collection
- **THEN** the checker detects the affected decision without trusting the saved verdict and refuses the unsupported comparison
