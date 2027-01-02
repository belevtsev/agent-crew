# Explain installation, removal and optional rendering

## Purpose

Give users accurate commands, distinguish activation from installation and protect data during removal.

## ADDED Requirements

### Requirement: DOC1 Remove the unsafe uninstall instruction first

Uninstall instructions SHALL distinguish removal of installed components, retention of user data and deliberate per-project erasure.

#### Scenario: DOC1 Normal removal

- **WHEN** a user follows the guide after a fresh install or two updates
- **THEN** the user inventories and previews each affected addon history, undoes it for its original clients and profiles, then removes Core without deleting the state tree or lesson database

#### Scenario: DOC1 Unfinished removal

- **WHEN** a conflict or interrupted transaction appears while following the guide
- **THEN** the user is directed to stop, keep backups and resolve the active operation before proceeding

#### Scenario: DOC1 Project data

- **WHEN** a user wants to disable learning, preserve records or intentionally erase one enrolled project
- **THEN** the privacy and uninstall guides explain local storage, retention, backups and distinct actions, with confirmed erasure while the CLI is available and other projects preserved

### Requirement: DOC2 Publish commands that match each installation mode

Published guides, generated plugin instructions and help SHALL describe the same additive installation, opt-in, update, check and recovery behavior.

#### Scenario: DOC2 Fresh examples

- **WHEN** a reader follows CLI1, CLI2 or CLI3 on a supported clean profile
- **THEN** the result matches the documented selection without extra user build steps or roles-only flags, even when a local addon bundle is supplied

#### Scenario: DOC2 Update examples

- **WHEN** a user with both addons runs only the target command or names a single addon
- **THEN** the guide states that CLI4 preserves omitted addons, and explicit removal leaves lessons intact

#### Scenario: DOC2 Plugin guidance

- **WHEN** a plugin user follows the generated README to add Archify or check an installed companion
- **THEN** only one Core workflow remains and the documented commands select exactly the intended clients and companions

#### Scenario: DOC2 Availability

- **WHEN** the local build lacks the Mac artifact or a client is unsupported
- **THEN** help, the option table and addon inventory agree on names, prerequisites and availability and explain preview, rollback and explicit activation

### Requirement: DOC3 Remove stale Archify instructions and protect existing diagrams

Current role descriptions, documentation and planning references SHALL describe Mermaid as the default and Archify as optional while preserving editable sources.

#### Scenario: DOC3 Current guidance

- **WHEN** a reader compares the catalog, guides, generated text and any existing retirement notice
- **THEN** each current instruction describes the optional renderer consistently and any historical statement is clearly scoped to its release

#### Scenario: DOC3 Path inventory

- **WHEN** a maintainer searches for the retired directory with and without its trailing slash
- **THEN** all five cited OpenSpec locations are accounted for and current references point to the addon without adding legacy migration work

#### Scenario: DOC3 Existing source

- **WHEN** an editable Archify source already exists and rendering is unavailable
- **THEN** the source stays intact, the user receives an editable draft with the unmet prerequisite and visual checks remain unverified
