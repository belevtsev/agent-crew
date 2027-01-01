# Block confirmed Critical defects and calibrate other gates

## Purpose

Keep release checks deterministic, block confirmed Critical defects and introduce numerical gates only after independent calibration.

## ADDED Requirements

### Requirement: AC-15-01 Add deterministic offline validation

Release validation SHALL retain all established prerequisites and run deterministic evaluation and learning controls without model calls or a required live report. Every release SHALL require a successful full Validate run on its commit, including the webkit job and the integrated plugin build checks, whether or not it includes the integrated ZIP.

#### Scenario: No live data

- **WHEN** a reviewed build has complete required offline evidence and no paid report
- **THEN** validation can proceed without requesting model access

#### Scenario: Required check failed

- **WHEN** an earlier release prerequisite fails while the comparison looks favorable
- **THEN** the favorable comparison cannot override the release failure

#### Scenario: Broken planning inventory

- **WHEN** a changed requirement has invalid OpenSpec syntax, a story link fails or a prerequisite is missing or cyclic
- **THEN** offline validation identifies the affected story or change and fails without launching a client

#### Scenario: Independent story scheduling

- **WHEN** the integrated Mac change and office source are unavailable while the other changes are scheduled
- **THEN** every story outside the optional Mac change stays reachable, with no substitute qualification or completion credit for AC-12-08

#### Scenario: Validate job fails on a core release

- **WHEN** a release that excludes the integrated plugin has a failed webkit job or integrated plugin build check on its commit
- **THEN** the release is blocked, because the exclusion covers only the integrated ZIP, its qualification and its readback

### Requirement: AC-15-02 Block confirmed Critical defects

A confirmed Critical defect SHALL immediately block its candidate. Before every promotion and retry the publisher SHALL verify a fresh decision for the exact commit, version, reviewed channels, inventory, predecessor and required checks. Integrated qualification SHALL be mandatory only when declared. Missing, stale, conflicting or blocked decisions SHALL prevent promotion.

#### Scenario: Critical regression

- **WHEN** the protected check repeatedly passes on the prior version and fails on the candidate
- **THEN** release is blocked until a verified repair is available

#### Scenario: New capability violation

- **WHEN** an offline reproducer shows an unapproved lesson or private cross-project content being returned
- **THEN** release is blocked even without a prior version offering learning

#### Scenario: Unconfirmed observation

- **WHEN** a failed trial has no reliable reproducer
- **THEN** the Critical finding stays unconfirmed pending investigation, and the pair is incomplete only when essential comparison evidence is missing or mismatched

#### Scenario: Critical finding after green CI

- **WHEN** a confirmed disclosure or critical regression is recorded after validation but before the draft is made public
- **THEN** a fresh check for that exact candidate blocks promotion, preserves the draft and records the hold without leaking private evidence

#### Scenario: Unavailable or stale decision

- **WHEN** promotion is retried with an unavailable decision source, unmatched inventory, stale result or changed predecessor
- **THEN** the operation stays on hold even if the prior CI run passed and the staged files are intact

#### Scenario: Blocked marketplace update

- **WHEN** a confirmed hold arrives after release publication but before a marketplace promotion
- **THEN** the remaining promotion stops, the existing public release is reported accurately and the owner is directed to recovery without rewriting history

#### Scenario: Verified replacement

- **WHEN** a new candidate fixes the confirmed issue and has a verified reproducer, current required checks, reviewed inventory, matching predecessor and explicit release authority
- **THEN** only that replacement can pass the final check and the blocked build cannot reuse its evidence

#### Scenario: Measured timeout without a reproducer

- **WHEN** the baseline passes and the candidate reaches the verified client deadline on matched inputs without a repeatable cause
- **THEN** the regression count includes this paired loss while the Critical release finding remains unconfirmed

#### Scenario: Ordinary promotion with the Mac story pending

- **WHEN** a candidate explicitly excludes the integrated plugin, passes all required core checks, has no active hold and has explicit release authorization
- **THEN** its remaining release steps are eligible without the optional artifact and no integrated listing or download is promoted

#### Scenario: Integrated promotion loses qualification

- **WHEN** a candidate includes the plugin and its qualification is missing, stale, failed or for different bytes at the final check
- **THEN** the candidate stays on hold before promotion even on retry, with no fallback to a smaller release or use of earlier core-only approval

### Requirement: AC-15-03 Calibrate risk-based numerical gates

Numerical gates SHALL stay advisory until calibrated and approved before an independent measurement. Quality and repeatability SHALL take priority for Complex and Critical work. An enforced limit SHALL apply only to a candidate that has a current measurement.

#### Scenario: Routine optimization

- **WHEN** Simple or Standard runs are cheaper and faster but quality is below the agreed floor
- **THEN** the cost improvement alone cannot establish an acceptable improvement

#### Scenario: Small or incomplete sample

- **WHEN** pilot data lack the independent families needed for the chosen effect
- **THEN** the output reports uncertainty and cannot automatically enforce or certify a numerical result

#### Scenario: Independent calibration

- **WHEN** a versioned rule and enough unseen families were fixed in advance
- **THEN** the approved policy may enforce that specific measured limit while other metrics remain advisory

#### Scenario: Candidate without a current measurement

- **WHEN** a limit is enforced and the candidate has no current measurement
- **THEN** the limit stays advisory for that candidate, the report says “not measured” and validation proceeds without a live report as AC-15-01 requires

### Requirement: AC-15-04 Publish the operator migration guide

The public guides SHALL provide complete Python-free user workflows and explain project consent, data exposure, costs, recovery and platform limits.

#### Scenario: New user follows the guide

- **WHEN** the user starts with the matching executable on a supported host
- **THEN** diagnosis, setup, local checks, report verification, opt-in and recovery require no source build, pip or Python tooling

#### Scenario: Troubleshooting a failure

- **WHEN** the store is unavailable or the run has unknown spend
- **THEN** the guide explains how to continue ordinary work or pause spending, preserve evidence and recover locally

#### Scenario: Owner controls are discoverable

- **WHEN** an owner follows the first-use guide from a clean profile
- **THEN** the owner can inspect status without enrollment, decline, enable one project, review a pending draft, disable learning and separately request deletion

#### Scenario: Documented integrated path

- **WHEN** an Apple silicon user follows the installation, update and rollback guide for a release declaring the optional office
- **THEN** the user can obtain the verified prebuilt package, select either or both clients, and operate recording and learning separately without building the project or enabling learning implicitly

#### Scenario: Ordinary guide without integrated support

- **WHEN** the selected release excludes the integrated plugin
- **THEN** the guide presents complete ordinary setup, learning and recovery steps including standalone macOS support without requiring or advertising an integrated archive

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

#### Scenario: Final build after workflow integration

- **WHEN** client instructions or packaged inputs change after the C12 rehearsal
- **THEN** the resulting commit and inventory need fresh package, recovery and release checks and no prior readiness or release approval can be reused for changed bytes

#### Scenario: Release scope survives restart

- **WHEN** a staged operation resumes after the available artifacts or office build environment change
- **THEN** the original release scope stays fixed, the core path needs no integrated deliverable and an integrated candidate waits for its own verified evidence
