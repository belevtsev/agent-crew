# Install and restore profiles with Go

## Purpose

Install, preview, check and restore a matching executable and client files without a Python dependency.

## ADDED Requirements

### Requirement: AC-08-01 Resolve the installation plan

The native command SHALL preserve supported installation choices and resolve every destination before changing a selected profile.

#### Scenario: Roles only

- **WHEN** a user requests roles-only setup without an explicit client
- **THEN** Codex roles are selected and no skills or Claude files are changed

#### Scenario: Invalid combination

- **WHEN** a request combines incompatible operations or resolves to an unsafe destination
- **THEN** the command identifies the conflict without creating a transaction

### Requirement: AC-08-02 Preserve customized Codex TOML

Codex settings updates SHALL preserve unrelated bytes and semantics and reject ambiguous managed values before modifying either profile.

#### Scenario: Customized valid settings

- **WHEN** the balanced defaults change while a custom profile overrides its own model
- **THEN** only the managed root values change and formatting elsewhere survives

#### Scenario: Invalid Codex settings

- **WHEN** a managed field is duplicated or has an incompatible type
- **THEN** the operation stops before any Codex or Claude file changes

### Requirement: AC-08-03 Preserve customized Claude JSON

Claude settings updates SHALL change only managed values and the selected delegation rule after full validation.

#### Scenario: Existing preferences

- **WHEN** a valid custom object includes additional keys and precise numeric values
- **THEN** the update preserves every unrelated byte and applies the selected defaults

#### Scenario: Ambiguous Claude settings

- **WHEN** two equivalent decoded keys identify the same property
- **THEN** the plan is rejected before changing either selected client

### Requirement: AC-08-04 Preview and check offline inputs

Preview, verification and role listing SHALL inspect matching local inputs without downloading, editing profiles or creating a backup transaction.

#### Scenario: Read-only preview

- **WHEN** a valid offline payload targets two customized profiles
- **THEN** the planned changes and conflicts are shown without writes

#### Scenario: Wrong local bundle

- **WHEN** the archive version or digest differs from the selected release
- **THEN** the operation fails before installation and performs no fallback download

#### Scenario: Already current

- **WHEN** all managed files and settings already match
- **THEN** another install creates no unnecessary backup or receipt

### Requirement: AC-08-05 Activate files and executable together

Installation SHALL activate the verified executable, selected client files and receipts as a recoverable unit.

#### Scenario: Complete upgrade

- **WHEN** both selected profiles accept the staged release
- **THEN** the installed CLI and managed files match their receipts and the prior version remains recoverable

#### Scenario: Interrupted replacement

- **WHEN** activation stops after one profile or the executable changes
- **THEN** recovery restores a consistent working set before accepting another update

### Requirement: AC-08-06 Restore selected clients safely

Rollback SHALL restore only the selected verified installation and preserve other clients, user edits and the last working executable offline.

#### Scenario: Shared CLI still needed

- **WHEN** Codex rolls back and Claude still references the newer version
- **THEN** Codex regains its compatible files and Claude keeps its working executable and settings

#### Scenario: User edited a managed file

- **WHEN** a post-install change or damaged backup conflicts with a two-client restore
- **THEN** rollback stops before either profile changes, even with replace selected

#### Scenario: Earlier receipt

- **WHEN** a supported pre-native receipt has verified backup data
- **THEN** the recorded prior files are restored without requiring that release to supply a Go executable
