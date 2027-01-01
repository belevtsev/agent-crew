# Ship one native executable per platform

## Purpose

Make each supported platform installable from a verified executable while preserving specialist coverage and earlier release checks.

## ADDED Requirements

### Requirement: AC-12-01 Assemble the embedded installation payload

The production installation payload SHALL contain complete versioned client data for offline installation and diagnostics. Preview and doctor SHALL agree on that generated data before compilation. The payload SHALL exclude executables, private state and protected materials.

#### Scenario: Offline payload complete

- **WHEN** the generated production payload is inspected in isolation before platform compilation
- **THEN** the required installation data, version and role catalog resolve locally

#### Scenario: Forbidden member

- **WHEN** a build includes another copy of the executable, a hidden answer, local record or private fixture
- **THEN** the package is rejected before release

#### Scenario: Production catalog parity

- **WHEN** the AC-08-04 preview and AC-09-01 doctor readers open the generated production data for each supported client and profile
- **THEN** both read the same release and expected files using the C08 contract and neither accepts a stale catalog

### Requirement: AC-12-02 Build and measure four native targets

Support claims SHALL require a reproducible executable and successful native smoke evidence for each advertised operating system and architecture. Native checks on darwin SHALL include a copy with the quarantine attribute of a browser download.

#### Scenario: Verified target

- **WHEN** two builds produce identical bytes and native checks pass for one target
- **THEN** the evidence records target, build inputs, size, executable mode and digest

#### Scenario: Cross-build only

- **WHEN** a binary was produced but has no matching execution host
- **THEN** that target remains unverified and cannot be advertised as supported

#### Scenario: Production bytes after compilation

- **WHEN** a target binary runs from a clean directory without a source checkout, external archive or network
- **THEN** its embedded inventory, actual preview and doctor expectations match the approved production payload for both clients and profiles

#### Scenario: Quarantined executable

- **WHEN** a darwin executable carries the `com.apple.quarantine` attribute on a Mac that enforces it
- **THEN** the evidence records whether macOS blocks it, and it starts after the documented step of checking its digest and removing the attribute from that file

### Requirement: AC-12-03 Verify platform selection and downloads

The launcher SHALL verify the exact release and platform before execution and restrict downloads to authorized online installation or update operations. The launcher SHALL lose its embedded doctor only in a release whose inventory includes the native executable for every supported platform.

#### Scenario: Online update

- **WHEN** a supported machine explicitly requests a matching update
- **THEN** only the verified executable for that target can be activated

#### Scenario: Invalid download

- **WHEN** the available file has the wrong architecture, version or digest
- **THEN** it is rejected without replacing any installed file

#### Scenario: Local recovery

- **WHEN** rollback or offline use is requested without a compatible local executable
- **THEN** the launcher reports what is missing without a network request

#### Scenario: Embedded doctor retired too early

- **WHEN** a launcher without the embedded doctor is staged with an inventory that lacks a native executable for a supported platform
- **THEN** release preflight refuses the candidate

### Requirement: AC-12-04 Verify Claude specialist delivery

Standalone, ordinary full and lightweight Claude distributions SHALL retain all 14 specialist definitions. The lightweight directory SHALL contain instructions only and may use the CLI installed by the Claude CLI-only setup.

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

Codex standalone and ordinary full platform packages SHALL pair the matching native executable with 14 roles. The portable public marketplace and directory ZIP SHALL use the matching host executable installed with roles-only setup. Missing or incompatible local tools SHALL disable learning without downloads or a false coverage claim.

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

- **WHEN** an ordinary full platform plugin without the office is unpacked
- **THEN** only the matching reviewed native CLI has the permitted binary mode and the lightweight Claude directory stays free of executable content

### Requirement: AC-12-06 Version the release inventory

Each native candidate SHALL explicitly declare whether it includes the integrated Mac plugin before staging. The exact inventory SHALL be bound to that reviewed choice. Core releases SHALL proceed without AC-12-08. A release declaring the plugin SHALL require its verified archive and native evidence. Each predecessor SHALL be checked against its own original inventory.

#### Scenario: Pinned two-file predecessor

- **WHEN** the first native release validates its immediate pinned predecessor in the two-asset format
- **THEN** only that release’s original installer and matching archive are accepted under their original checks, and any other two-file release is refused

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

#### Scenario: Integrated release inventory

- **WHEN** a release declares integrated Mac support
- **THEN** the exact reviewed ZIP, target, size bound, version, digest, member modes and both executable identities must match AC-12-08 evidence for this candidate, or the release is blocked

#### Scenario: Core inventory without the integrated plugin

- **WHEN** the approved native release excludes the integrated plugin and its native qualification is unavailable
- **THEN** the core inventory is valid with all required ordinary artifacts including standalone macOS builds, without the integrated ZIP or any claim of integrated support

#### Scenario: Unexpected integrated asset

- **WHEN** a release that excludes the plugin contains its ZIP or advertises the integrated channel
- **THEN** validation rejects the mismatch before publication

#### Scenario: Missing or changed declaration

- **WHEN** a native candidate lacks a clear channel choice or a retry changes that choice after staging
- **THEN** validation stops and a changed scope requires a newly reviewed manifest and fresh evidence, with no automatic downgrade

#### Scenario: Predecessor has a different scope

- **WHEN** an ordinary native release follows one with the integrated plugin, or the reverse
- **THEN** each inventory is verified against its own pins and declared scope, including historical integrated assets where applicable, without forcing the successor to repeat that selection

### Requirement: AC-12-07 Rehearse release readback and recovery

Staged readback SHALL verify every declared channel. The core rehearsal SHALL be complete without an integrated archive, integrated qualification or AC-12-08 evidence. Including the integrated Mac plugin SHALL additionally require the matching ZIP, native qualification and successful integrated readback. Rehearsal SHALL confer no publication authority.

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

#### Scenario: Integrated Mac download rehearsal

- **WHEN** the approved release declares integrated Mac support and the mirror serves the reviewed archive
- **THEN** the fetched bytes match the staged inventory, both client installations pass the AC-12-08 controls without Python or Go, and a corrupt copy fails before activation

#### Scenario: Rehearsal with office unavailable

- **WHEN** the candidate excludes the integrated plugin and the ordinary distribution and recovery checks pass
- **THEN** readback succeeds without running office-specific checks and the later learning, evaluation and release stories can proceed

#### Scenario: Declared plugin unavailable

- **WHEN** an integrated release has no matching staged ZIP, lacks native evidence or fails integrated readback
- **THEN** the release stays blocked even if every ordinary artifact passes and the scope cannot be narrowed automatically
