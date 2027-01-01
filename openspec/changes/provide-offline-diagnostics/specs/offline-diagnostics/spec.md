# Diagnose a machine before installation

## Purpose

Provide offline diagnosis from a single file and keep optional native MCP probes separate and bounded.

## ADDED Requirements

### Requirement: AC-09-01 Run the downloaded doctor offline

The default doctor SHALL operate from the native executable alone without network, client processes, installation, writable state or a separate archive.

#### Scenario: Before installation

- **WHEN** a user runs the downloaded binary with doctor and a selected target
- **THEN** the report describes that profile even when the installer has never run

#### Scenario: Conflicting operation

- **WHEN** doctor is combined with installation, bundle, check or rollback flags
- **THEN** the command exits with a usage finding and takes no action

#### Scenario: Catalog unavailable before installation

- **WHEN** the embedded catalog is incomplete or incompatible
- **THEN** the scan reports a nonzero incomplete result without fetching a replacement, starting a client or writing installer state

#### Scenario: Doctor consumes the shared fixture

- **WHEN** the doctor scans profiles matching the reference catalog and a second set with one altered assignment
- **THEN** the clean set has the expected release, defaults and 14 roles, the changed set reports the specific mismatch and neither scan mutates a profile

### Requirement: AC-09-02 Preserve profile findings and exit codes

Diagnostics SHALL preserve meaningful findings and distinguish configured values from actual session behavior. Clean scans SHALL exit zero and findings, incomplete checks or invalid flags SHALL exit one.

#### Scenario: Healthy configuration

- **WHEN** selected profiles match the embedded catalog and selected defaults
- **THEN** the scan exits zero without claiming a running model was observed

#### Scenario: Conflicting roles

- **WHEN** a custom linked role duplicates a managed name or settings cannot be parsed
- **THEN** the report identifies the conflict or incomplete check, redacts private values and exits one

#### Scenario: Custom coordinator

- **WHEN** a user has an intentional main model override
- **THEN** the ordinary scan treats it as information and balanced mode checks the selected defaults

### Requirement: AC-09-03 Keep native MCP probes explicit

Only an explicit MCP probe SHALL start selected clients for status. The probe SHALL bound execution, redact output and report unavailable checks honestly.

#### Scenario: Probe requested

- **WHEN** a user explicitly selects a valid client and MCP status
- **THEN** the command requests only status and distinguishes unverified authentication from success

#### Scenario: Probe timeout

- **WHEN** a stub client hangs past 20 seconds
- **THEN** its process group is stopped and the report contains a bounded warning without raw output

#### Scenario: Invalid selected profile

- **WHEN** one requested client has malformed settings
- **THEN** the probe skips that client and reports the limitation

### Requirement: AC-09-04 Handle the shell launcher without downloads

A diagnostic request through the shell launcher SHALL never fetch a missing executable. It SHALL run only a verified local executable or its own embedded doctor. Until a release includes the native executables, the launcher SHALL keep its embedded doctor and run it when no verified local executable is found.

#### Scenario: Local binary present

- **WHEN** a saved launcher has a compatible verified executable
- **THEN** the same findings and exit code are returned as direct execution

#### Scenario: Launcher only

- **WHEN** a piped or saved launcher from a release that includes the native executables cannot find a verified one
- **THEN** it explains how to obtain the matching file and makes no network request

#### Scenario: Launcher before native executables are published

- **WHEN** no release includes the native executables yet and the launcher finds no verified local one
- **THEN** it runs its embedded doctor offline as before and makes no network request
