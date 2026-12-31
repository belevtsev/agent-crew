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

#### Scenario: Production catalog parity

- **WHEN** the final payload is opened by installation and diagnostics on each supported client and profile
- **THEN** both read the same release and expected files using the C08 contract and neither accepts a stale catalog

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

Codex standalone and full platform packages SHALL pair the matching native executable with 14 roles. The portable public marketplace and directory ZIP SHALL use the matching host executable installed with roles-only setup. Missing or incompatible local tools SHALL disable learning without downloads or a false coverage claim.

#### Scenario: Matched plugin installation

- **WHEN** the Codex plugin and corresponding roles-only payload have the same release identity
- **THEN** the expected roster is available without replacing unrelated skills

#### Scenario: Missing native roles

- **WHEN** plugin files are present but role setup is absent or mismatched
- **THEN** verification reports the gap and never claims the plugin alone established native coverage

#### Scenario: Portable marketplace across hosts

- **WHEN** the same marketplace revision or directory ZIP is installed on different supported systems
- **THEN** the portable files stay identical and non-executable, and each host resolves only its own verified local executable and matching roles

#### Scenario: Unsupported local executable

- **WHEN** the receipt or CLI is missing, for a different version or platform, lacks execute permission or fails verification
- **THEN** no incompatible file runs, the tool reports the precise setup gap without fetching anything and learning stays unavailable

#### Scenario: Platform archive

- **WHEN** a full platform-specific plugin is unpacked
- **THEN** only the matching reviewed native CLI has the permitted binary mode and the lightweight Claude directory stays free of executable content

### Requirement: AC-12-06 Version the release inventory

Release validation SHALL select an exact inventory for both candidate and predecessor, preserve legacy asset checks and unrelated bounds, and bind the candidate to the verified predecessor across interrupted publication and reruns.

#### Scenario: Legacy release

- **WHEN** the validated release uses the historical two-asset format
- **THEN** only the original installer and matching archive are accepted under their original checks

#### Scenario: New release

- **WHEN** all declared native assets, launcher, client packages and separate redistributable evaluation inputs match reviewed metadata
- **THEN** the new inventory passes without granting larger limits to unrelated files

#### Scenario: Unexpected asset

- **WHEN** a name, mode, size, target or digest falls outside the selected inventory
- **THEN** publication preflight fails

#### Scenario: First native release

- **WHEN** a verified historical two-file release precedes the native candidate
- **THEN** the predecessor retains its original two digest checks and the candidate uses its own full inventory without changing the earlier tag

#### Scenario: Native successor

- **WHEN** both versions use native inventories
- **THEN** the candidate records the predecessor tag and an immutable digest covering its complete inventory, and drift of any required predecessor member blocks promotion

#### Scenario: Rerun after promotion

- **WHEN** the candidate is already latest when the verification workflow restarts
- **THEN** the reader recovers the recorded predecessor and checks both exact inventories, refusing missing or inconsistent history instead of using the candidate as its own predecessor

### Requirement: AC-12-07 Rehearse release readback and recovery

A staged release rehearsal SHALL verify distribution bytes, interrupted draft recovery, public directory contents and installed behavior independently. Packaging success SHALL confer no authority to publish. Actual promotion SHALL require a fresh final release check.

#### Scenario: Verified mirror

- **WHEN** staged assets match the recorded build on all supported targets
- **THEN** operators can complete the documented workflow including offline grading without Python or a checkout and learning starts disabled

#### Scenario: Mismatched readback

- **WHEN** a fetched or staged asset differs from the reviewed version
- **THEN** the release cannot be declared verified and prior working artifacts remain available

#### Scenario: Partial draft recovery

- **WHEN** the staged workflow restarts after uploading only part of the approved inventory
- **THEN** matching assets are retained, missing ones are completed without duplication and any conflicting bytes or unexpected name keep the draft unpublished

#### Scenario: Directory readback

- **WHEN** the simulated marketplace Git tree or directory ZIP differs in path, bytes, release, host selection or mode from its approved output
- **THEN** the rehearsal fails and neither distribution is marked verified

#### Scenario: Packaging has no release authority

- **WHEN** a candidate passes all staged distribution and recovery checks
- **THEN** the result records rehearsal evidence only and makes no real release, marketplace or tag change
