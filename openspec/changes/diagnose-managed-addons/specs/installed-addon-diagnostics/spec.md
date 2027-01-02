# Report actual addon health offline

## Purpose

Use local receipts and actual installed data to report per-client health, availability and activation separately.

## ADDED Requirements

### Requirement: DX1 Check installed addons against their receipts

Offline diagnostics SHALL compare installed data, active receipts and the selected clients’ companion files and distinguish genuine absence from an incomplete installation.

#### Scenario: DX1 Missing payload

- **WHEN** a valid active head remains but the addon directory disappears
- **THEN** doctor reports the missing managed addon with nonzero status rather than claiming no optional addons are installed

#### Scenario: DX1 Companion drift

- **WHEN** a selected client companion is missing, has different contents or lacks a required mode
- **THEN** doctor identifies the affected component and fails even if the shared payload is intact

#### Scenario: DX1 Inventory mismatch

- **WHEN** manifest membership, recorded release or data without an active receipt differs from the selected build
- **THEN** the result distinguishes an inventory mismatch, a known older version and unmanaged leftovers without assuming the local manifest alone proves health

#### Scenario: DX1 Genuine absence

- **WHEN** there are no active addon receipts or managed data
- **THEN** doctor reports no installed addons without creating state or executing any client or addon command

### Requirement: DX2 Keep offline diagnostics useful when one addon is unreadable

Offline checks SHALL use consistent data-root rules, isolate errors to one addon and give bounded diagnostics without private path disclosure.

#### Scenario: DX2 Path consistency

- **WHEN** fixtures model bare and nested macOS aliases and ordinary Linux locations
- **THEN** install, list, check and doctor agree on each normalized root without writing into system directories

#### Scenario: DX2 Invalid location

- **WHEN** a relative setting and an invalid absolute setting are inspected
- **THEN** each result identifies the appropriate cause without exposing the supplied location

#### Scenario: DX2 Residual metadata

- **WHEN** only incidental desktop metadata remains after rollback, with and without an active receipt
- **THEN** metadata alone causes no false corruption result while a live receipt still requires the managed data

#### Scenario: DX2 Isolated failure

- **WHEN** a parser or directory read fails for an addon followed by a healthy one
- **THEN** one bounded plain error is recorded for the failed component, later components are checked and the overall status reflects the error

### Requirement: DX3 Distinguish plugin management from archive installation

The addon inventory SHALL identify client-managed Visualisation separately from archive addons and distinguish installation, availability and activation.

#### Scenario: DX3 Archive inventory

- **WHEN** no archive, Archify alone or Learning alone is present
- **THEN** listing shows each public name and its supported clients and platforms with status from the applicable receipts

#### Scenario: DX3 Plugin inventory

- **WHEN** the integrated plugin is present without an archive directory or native state cannot be established
- **THEN** listing uses the local plugin evidence or reports plugin-managed or unknown and never concludes absence from the shared directory alone

#### Scenario: DX3 Activation

- **WHEN** software is installed with recording or project enrollment off
- **THEN** the status distinguishes inactivity from package unavailability without starting clients, changing consent or writing state

### Requirement: DX4 Package declared doctor commands and normalize errors

Archive builds SHALL include every declared offline doctor command. Standalone Archify diagnostics SHALL return predictable runtime and dependency results.

#### Scenario: DX4 Packaged command

- **WHEN** both shipped archives and a fixture declaring a command outside the packaged members are built
- **THEN** the shipped commands are present in the actual payloads and the unsupported declaration fails at build time

#### Scenario: DX4 Runtime read

- **WHEN** the runtime is healthy, missing or unreadable on a supported shell
- **THEN** a healthy runtime with supported Node passes and missing or unreadable data gives a consistent runtime error without private absolute paths

#### Scenario: DX4 Node availability

- **WHEN** Node is missing or unsupported on the test host
- **THEN** the standalone checker reports a dependency warning distinct from a runtime error while Core limits its offline check to availability on PATH
