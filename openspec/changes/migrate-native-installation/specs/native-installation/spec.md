# Install and restore profiles with Go

## Purpose

Install, preview, check and restore a matching executable and client files without a Python dependency.

## ADDED Requirements

### Requirement: AC-08-01 Resolve the installation plan

The planning step SHALL resolve supported installation choices and all affected destinations without writing. For Codex roles-only setup it SHALL distinguish a clean profile from migration, select only previously managed skills for retirement and preserve personal files and Claude settings. For Claude CLI-only setup it SHALL plan only the matching CLI and its receipt.

#### Scenario: Roles only

- **WHEN** a user requests roles-only setup on a clean profile without an explicit client
- **THEN** the plan selects Codex roles and the matching CLI, with no changes planned for skills or Claude files

#### Scenario: Invalid combination

- **WHEN** a request combines incompatible operations or resolves to an unsafe destination
- **THEN** the command identifies the conflict without creating a transaction

#### Scenario: Standalone to plugin plan

- **WHEN** a standalone profile with managed skills and personal additions is evaluated for roles-only setup with or without an explicit Codex target
- **THEN** both plans identify the same managed retirements and leave personal files, profiles and receipts unchanged

#### Scenario: Locally edited managed skill

- **WHEN** a managed skill has changed since the recorded installation
- **THEN** the plan flags a conflict unless replacement is authorized, in which case it requires a backup before retirement

#### Scenario: CLI only for Claude

- **WHEN** a user of the instructions-only Claude plugin requests CLI-only setup with the Claude target
- **THEN** the plan contains only the matching CLI and its receipt and leaves skills, roles and settings alone, and a Codex target, roles-only, balanced defaults or an existing standalone Claude installation is refused as a conflict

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
- **THEN** the preview reports no work and the read-only check creates neither a backup nor a receipt

#### Scenario: Preview reflects the validated catalog

- **WHEN** the CLI previews a fixture for either client and lists roles for each profile
- **THEN** the release, managed paths, defaults and 14 roles match the reader’s expected records and neither profile is modified

#### Scenario: Roles-only preview during migration

- **WHEN** a standalone Codex profile contains managed skills and personal files
- **THEN** explicit and inferred Codex previews show the same managed retirements and applicable conflicts without staging or changing the files

#### Scenario: Invalid catalog during preview

- **WHEN** the CLI receives an invalid AC-08-07 fixture
- **THEN** preview and verification fail before writes without presenting a clean result or downloading a replacement

### Requirement: AC-08-05 Activate files and executable together

Installation SHALL activate the verified executable, selected client files and receipts as a recoverable unit.

#### Scenario: Complete upgrade

- **WHEN** both selected profiles accept the staged release
- **THEN** the installed CLI and managed files match their receipts and the prior version remains recoverable

#### Scenario: Interrupted replacement

- **WHEN** activation stops after one profile or the executable changes
- **THEN** recovery restores a consistent working set before accepting another update

#### Scenario: Activate a roles-only migration

- **WHEN** the operator confirms the migration plan, explicitly authorizing any required replacement
- **THEN** the executable and roles match the preview, verified backups precede managed removals, personal and Claude files stay intact and an unchanged reinstall creates no new transaction

### Requirement: AC-08-06 Restore selected clients safely

Rollback SHALL restore only the selected verified installation and preserve other clients, user edits and the last working executable offline. A later edit to `config.toml`, `settings.json` or the Claude delegation rule, or a damaged backup, SHALL stop rollback even with replace selected. An edit to any other managed file SHALL stop rollback unless replace is selected, which SHALL back up the edit before restoring the previous version.

#### Scenario: Shared CLI still needed

- **WHEN** Codex rolls back and Claude still references the newer version
- **THEN** Codex regains its compatible files and Claude keeps its working executable and settings

#### Scenario: User edited a managed file

- **WHEN** the user edited an installed skill or role file after installation and requests a rollback
- **THEN** rollback stops before any profile changes and names the file, and with replace selected it backs up the edit and restores the previous version

#### Scenario: Earlier receipt

- **WHEN** a receipt from the immediate pinned pre-native release has verified backup data
- **THEN** the recorded prior files are restored without requiring that release to supply a Go executable

#### Scenario: Restore a standalone installation

- **WHEN** an implicit or explicit Codex roles-only migration removes previously managed standalone skills and the owner later requests a Codex rollback
- **THEN** the plugin setup had no duplicate managed skills, and rollback restores original bytes, modes, CLI references and receipts while preserving personal additions and the other client

#### Scenario: Edited settings or a damaged backup

- **WHEN** `config.toml`, `settings.json` or the Claude delegation rule changed after installation, or a needed backup is damaged
- **THEN** rollback stops before either selected profile changes, even with replace selected

### Requirement: AC-08-07 Define the shared installation payload and catalog

The shared reader SHALL validate a versioned, data-only fixture and return its release, managed paths, role assignments and profile defaults or a bounded error. Its acceptance SHALL be independent of the installer preview, doctor command and production packages. The manifest contract SHALL list the allowed path patterns and file kinds, and the reader SHALL refuse any other member.

#### Scenario: Standalone catalog reader

- **WHEN** the reader opens a known balanced or premium fixture for Codex or Claude Code
- **THEN** its release, defaults, managed paths, modes, digests and 14 role assignments match the independent expected records with no consumer command or network access

#### Scenario: Incomplete or conflicting metadata

- **WHEN** a catalog is missing an assignment, repeats a destination, has a broken digest or uses an unsupported schema
- **THEN** the reader returns the expected validation error without exposing partial records or falling back to another release

#### Scenario: Data only

- **WHEN** an input has a member outside the allowed paths and kinds, such as an answer file, an executable copy or local user state, even with a correct digest and mode
- **THEN** the reader refuses the fixture without exposing a usable catalog
