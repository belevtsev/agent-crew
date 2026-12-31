# Ship one native executable per platform

## Purpose

Make each supported platform installable from a verified executable while preserving specialist coverage and earlier release checks.

## ADDED Requirements

### Requirement: AC-12-01 Assemble the embedded installation payload

The standalone executable SHALL contain the matching client data and catalog needed for offline installation and diagnosis while excluding private state and protected materials.

#### Scenario: Offline payload complete

- **WHEN** a platform binary is inspected without a repository checkout
- **THEN** the required installation data, version and role catalog resolve locally

#### Scenario: Forbidden member

- **WHEN** a build includes another copy of the executable, a hidden answer, local record or private fixture
- **THEN** the package is rejected before release

### Requirement: AC-12-02 Build and measure four native targets

Support claims SHALL require a reproducible executable and successful native smoke evidence for each advertised operating system and architecture.

#### Scenario: Verified target

- **WHEN** two builds produce identical bytes and native checks pass for one target
- **THEN** the evidence records target, build inputs, size, executable mode and digest

#### Scenario: Cross-build only

- **WHEN** a binary was produced but has no matching execution host
- **THEN** that target remains unverified and cannot be advertised as supported

### Requirement: AC-12-03 Verify platform selection and downloads

The launcher SHALL verify the exact release and platform before execution and restrict downloads to authorized online installation or update operations.

#### Scenario: Online update

- **WHEN** a supported machine explicitly requests a matching update
- **THEN** only the verified executable for that target can be activated

#### Scenario: Invalid download

- **WHEN** the available file has the wrong architecture, version or digest
- **THEN** it is rejected without replacing any installed file

#### Scenario: Local recovery

- **WHEN** rollback or offline use is requested without a compatible local executable
- **THEN** the launcher reports what is missing without a network request

### Requirement: AC-12-04 Verify Claude specialist delivery

Every supported Claude distribution SHALL retain all 14 specialist definitions. The lightweight directory SHALL contain instructions only and may use a separately verified local CLI when configured.

#### Scenario: Complete Claude roster

- **WHEN** the shared risk_reviewer role is rendered for standalone and plugin use
- **THEN** the package exposes risk-reviewer and supports the appropriate qualified name alongside the other 13 roles

#### Scenario: Lightweight directory

- **WHEN** a user installs the instructions-only variant
- **THEN** all specialists remain present without a bundled executable, runtime archive or automatic download

#### Scenario: Catalog mismatch

- **WHEN** a generated specialist is missing or its required assignment differs
- **THEN** package verification fails before a coverage claim

### Requirement: AC-12-05 Verify Codex roles and plugin installation

Codex distributions SHALL provide the matching 14 native roles through standalone or verified roles-only installation and work independently of the optional office.

#### Scenario: Matched plugin installation

- **WHEN** the Codex plugin and corresponding roles-only payload have the same release identity
- **THEN** the expected roster is available without replacing unrelated skills

#### Scenario: Missing native roles

- **WHEN** plugin files are present but role setup is absent or mismatched
- **THEN** verification reports the gap and never claims the plugin alone established native coverage

### Requirement: AC-12-06 Version the release inventory

Release validation SHALL select an exact inventory by release format and preserve existing historical checks and unrelated file bounds.

#### Scenario: Legacy release

- **WHEN** the validated release uses the historical two-asset format
- **THEN** only the original installer and matching archive are accepted under their original checks

#### Scenario: New release

- **WHEN** all declared native assets, launcher, client packages and separate redistributable evaluation inputs match reviewed metadata
- **THEN** the new inventory passes without granting larger limits to unrelated files

#### Scenario: Unexpected asset

- **WHEN** a name, mode, size, target or digest falls outside the selected inventory
- **THEN** publication preflight fails

### Requirement: AC-12-07 Rehearse release readback and recovery

Release rehearsal SHALL verify the distributed bytes and installed behavior independently, with no publication or live model call required for offline validation.

#### Scenario: Verified mirror

- **WHEN** staged assets match the recorded build on all supported targets
- **THEN** operators can complete the documented workflow including offline grading without Python or a checkout and learning starts disabled

#### Scenario: Mismatched readback

- **WHEN** a fetched or staged asset differs from the reviewed version
- **THEN** the release cannot be declared verified and prior working artifacts remain available
