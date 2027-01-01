# Curate independent benchmark cases

## Purpose

Let maintainers reproduce a task from an identified source and check the grader before results enter a comparison.

## ADDED Requirements

### Requirement: AC-02-01 Describe one reproducible case

Every eligible case SHALL identify a reproducible baseline, independent controls and permitted changes. Its test policy SHALL distinguish immutable checks, allowed new regression files and explicitly editable tests. Undeclared test edits SHALL be denied. No path permission may weaken a protected expectation. The visible request SHALL state the allowed source paths and permitted test locations in the same neutral words for every configuration. Protected checks SHALL stay hidden.

#### Scenario: Complete record

- **WHEN** a valid manifest resolves to the expected pre-fix tree
- **THEN** the case has a stable identity and separate visible and protected inputs

#### Scenario: Ambiguous record

- **WHEN** an input repeats a field or the resolved tree differs from its declared digest
- **THEN** preflight rejects the case before any session is reserved

#### Scenario: Explicit test policy

- **WHEN** the case allows a source directory and one named regression file
- **THEN** only the named test addition is permitted, and the same scope applies across stock, prior and candidate configurations

#### Scenario: Contradictory scope

- **WHEN** a writable test declaration overlaps a protected check or would permit weakening an original assertion
- **THEN** preflight rejects the case before reserving an attempt

#### Scenario: Test policy missing from the request

- **WHEN** the manifest limits source paths or test locations and the visible request does not state the same limits
- **THEN** preflight rejects the case before reserving an attempt, and the message reveals no protected check

### Requirement: AC-02-02 Keep related fixes together

Each issue family SHALL belong to a single partition. A task previously used as a worked example, grader rehearsal or tuning case and its variants SHALL be excluded from measured comparisons. Visible inputs SHALL exclude solution material.

#### Scenario: Related variant

- **WHEN** a renamed retry case and the original bug are assigned to different partitions
- **THEN** the register refuses the split and identifies the family conflict

#### Scenario: Unseen holdout

- **WHEN** an independent family has a neutral request and a clean pre-fix snapshot
- **THEN** the case is eligible for measurement without revealing grading inputs

#### Scenario: Answer leakage

- **WHEN** a reference patch, target answer or solution history is reachable from the task
- **THEN** the case remains ineligible until a clean snapshot is supplied

#### Scenario: New inputs do not create independence

- **WHEN** a calibration fixture is reworded, supplied new data or assigned a new case ID
- **THEN** it remains in its original family and cannot fill a measured slot or support a transfer claim

### Requirement: AC-02-03 Add synthetic counting and retry controls

Synthetic cases SHALL exercise both the intended fix and an unaffected behavior with independently checked outcomes. Besides the calibration fixtures, this story SHALL supply one measured Standard case and one measured Critical case, each from an issue family independent of the counting and retry fixtures.

#### Scenario: Retry after another write

- **WHEN** a saved request is repeated with a changed amount after a different order succeeded
- **THEN** the original ID and amount are retained and the other order still exists

#### Scenario: Overbroad retry suppression

- **WHEN** a repair returns the first order for every request key
- **THEN** the distinct-key control fails even if same-key retries pass

#### Scenario: Counting regression

- **WHEN** a solution returns the number of groups
- **THEN** the case catches mixed group sizes and still checks the empty input

#### Scenario: Calibration evidence stays separate

- **WHEN** a rehearsed correction is replayed for regression coverage
- **THEN** it contributes to grader validation only and adds no measured attempts or independent families

#### Scenario: Measured synthetic cases

- **WHEN** the register is checked for the measured Standard and Critical slots
- **THEN** each slot has its own synthetic case with a failing baseline, a correct alternative, a plausible bad repair, an unaffected control and recorded provenance, and neither case derives from a calibration fixture

### Requirement: AC-02-04 Qualify a public historical task

A public case SHALL have verifiable origin, reuse permission, a reproducible pre-fix tree, a protected check that fails on that tree and an unaffected control. The pilot’s public case SHALL be a documentation-only correction, with a separate valid reference or example as its control.

#### Scenario: Public replay

- **WHEN** the request and allowed revision are independently reconstructed
- **THEN** both trees match and a valid alternative patch passes the protected checks

#### Scenario: Incomplete public repair

- **WHEN** a documentation patch corrects the reported passage but breaks a separate valid reference or example
- **THEN** the unaffected control rejects the patch

### Requirement: AC-02-05 Register a cleared private replay

Private tasks SHALL require explicit clearance for the selected client and environment and keep all private materials outside public Git, CI and shared outputs.

#### Scenario: Permitted private run

- **WHEN** a verified local registration matches the approved client and environment
- **THEN** only the private runner can resolve its inputs and evidence

#### Scenario: Placeholder or denied access

- **WHEN** a private slot contains a demonstration fixture or lacks permission
- **THEN** the slot remains uncovered and the pilot cannot claim a real private trial

### Requirement: AC-02-06 Calibrate grader errors

Grader evidence SHALL report false acceptance and false rejection separately against independent labels and reveal missing or disputed controls.

#### Scenario: Known errors

- **WHEN** one of four known bad patches passes and one of five correct patches fails
- **THEN** the report gives one false acceptance out of four and one false rejection out of five

#### Scenario: Insufficient reference

- **WHEN** a subjective judge has no independent human label or a control is disputed
- **THEN** the case is marked uncalibrated and cannot qualify that grader

### Requirement: AC-02-07 Check pilot coverage by risk and source

The pilot register SHALL distinguish all four risk levels and public, private and synthetic sources. It SHALL identify every unmet source or risk requirement.

#### Scenario: Complete main register

- **WHEN** the four main slots include all risk levels and cleared examples of the three sources
- **THEN** the plan assigns each case once at its actual risk and source

#### Scenario: Wrong risk for a real task

- **WHEN** a proposed Simple edit changes executable behavior
- **THEN** the maintainer must reclassify or replace it before freezing that slot

#### Scenario: Missing independent family

- **WHEN** the only candidate for a measured slot is related to a worked example
- **THEN** the slot is held, its gap is reported and no paid attempt can use it as a substitute
