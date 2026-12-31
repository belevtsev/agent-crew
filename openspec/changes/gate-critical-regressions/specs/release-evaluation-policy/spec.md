# Block confirmed Critical defects and calibrate other gates

## Purpose

Keep release checks deterministic, block confirmed Critical defects and introduce numerical gates only after independent calibration.

## ADDED Requirements

### Requirement: AC-15-01 Add deterministic offline validation

Release validation SHALL retain all established prerequisites and run deterministic evaluation and learning controls without model calls or a required live report.

#### Scenario: No live data

- **WHEN** a reviewed build has complete required offline evidence and no paid report
- **THEN** validation can proceed without requesting model access

#### Scenario: Required check failed

- **WHEN** an earlier release prerequisite fails while the comparison looks favorable
- **THEN** the favorable comparison cannot override the release failure

### Requirement: AC-15-02 Block confirmed Critical defects

A confirmed Critical defect SHALL block release immediately. The evidence SHALL distinguish a regression from a new-feature defect and an unconfirmed signal.

#### Scenario: Critical regression

- **WHEN** the protected check repeatedly passes on the prior version and fails on the candidate
- **THEN** release is blocked until a verified repair is available

#### Scenario: New capability violation

- **WHEN** an offline reproducer shows an unapproved lesson or private cross-project content being returned
- **THEN** release is blocked even without a prior version offering learning

#### Scenario: Unconfirmed observation

- **WHEN** one trial fails without a reliable reproducer or complete evidence
- **THEN** the comparison stays incomplete and requires investigation without asserting a confirmed regression

### Requirement: AC-15-03 Calibrate risk-based numerical gates

Numerical gates SHALL stay advisory until calibrated and approved before an independent measurement. Quality and repeatability SHALL take priority for Complex and Critical work.

#### Scenario: Routine optimization

- **WHEN** Simple or Standard runs are cheaper and faster but quality is below the agreed floor
- **THEN** the cost improvement alone cannot establish an acceptable improvement

#### Scenario: Small or incomplete sample

- **WHEN** pilot data lack the independent families needed for the chosen effect
- **THEN** the output reports uncertainty and cannot automatically enforce or certify a numerical result

#### Scenario: Independent calibration

- **WHEN** a versioned rule and enough unseen families were fixed in advance
- **THEN** the approved policy may enforce that specific measured limit while other metrics remain advisory

### Requirement: AC-15-04 Publish the operator migration guide

The public guides SHALL provide complete Python-free user workflows and explain project consent, data exposure, costs, recovery and platform limits.

#### Scenario: New user follows the guide

- **WHEN** the user starts with the matching executable on a supported host
- **THEN** diagnosis, setup, local checks, report verification, opt-in and recovery require no source build, pip or Python tooling

#### Scenario: Troubleshooting a failure

- **WHEN** the store is unavailable or the run has unknown spend
- **THEN** the guide explains how to continue ordinary work or pause spending, preserve evidence and recover locally

### Requirement: AC-15-05 Rehearse staged rollout and rollback

The rollout SHALL require a separate authorized decision at each live stage and preserve the last working installation, local data and unresolved spending on recovery.

#### Scenario: Insufficient continuation evidence

- **WHEN** a checkpoint has missing usage, risk clearance, receipt or matched settings
- **THEN** the next stage remains paused with a partial report and preserved receipts

#### Scenario: Faulty release recovery

- **WHEN** the maintainer disables learning and restores the prior executable and client profiles
- **THEN** ordinary work can continue, unresolved costs remain recorded and newer databases are protected from incompatible writes

#### Scenario: Schedule complete

- **WHEN** all 72 top-level starts are consumed
- **THEN** the plan ends with a report and provides no authority for further launches or publication
