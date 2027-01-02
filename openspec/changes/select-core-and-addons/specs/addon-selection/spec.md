# Select Core and addons by client

## Purpose

Give each selected client one Core provider and change only explicitly requested capabilities.

## ADDED Requirements

### Requirement: INS1 Validate receipts and bind managed paths to profiles

The installer SHALL validate the complete active receipt and its physical profile and shared roots before comparing, retiring, restoring or writing files.

#### Scenario: INS1 Damaged history

- **WHEN** a recorded head names missing, malformed, duplicate or inconsistent managed rows
- **THEN** check reports an invalid receipt and preview, install, recovery and rollback make no managed changes

#### Scenario: INS1 Different profile

- **WHEN** a second Claude configuration directory reuses the state assigned to the first
- **THEN** the installer names the pairing problem before retirement and preserves both profiles and the original head

#### Scenario: INS1 Independent histories

- **WHEN** two profiles have separate state and configuration roots
- **THEN** each can be managed without changing the other profile, and a shared runtime is either coordinated by one owner or rejected before conflicting writes

### Requirement: INS2 Honor the clients named for rollback

Rollback SHALL restore a whole eligible transaction only when its affected clients are covered by the current selection, including during preview and recovery.

#### Scenario: INS2 Wrong client

- **WHEN** Claude is installed first and Codex is added later, then only Claude is selected for undo, or the client order is reversed
- **THEN** the request fails before writing, identifies the required client and keeps both skills and heads intact

#### Scenario: INS2 Partial joint selection

- **WHEN** a single change affected both clients and only one is selected
- **THEN** preview, execution and interrupted recovery all reject that subset without modifying either profile

#### Scenario: INS2 Carried client

- **WHEN** the current head retains one unchanged client and adds or retires a file for the selected client
- **THEN** the carried row alone does not block the matching undo, which affects only the changed client and keeps all required shared files

### Requirement: INS5 Select Core with the target and add each requested capability

A named target SHALL select one Core provider and every requested addon, independent of artifact source. Install and update SHALL leave omitted addons unchanged.

#### Scenario: INS5 Core only

- **WHEN** a clean profile receives only `--target` codex or `--target` claude
- **THEN** only that client gets Core and its matching roles, with no optional download, recording, enrollment or new plugin dependency

#### Scenario: INS5 Additive selection

- **WHEN** the user adds `--addon` visualisation, then also `--addon` self-improving, or selects Self-improving alone
- **THEN** the resolver maps to pixel-office and learning respectively, keeps one Core provider and installs only the requested capabilities for supported clients

#### Scenario: INS5 Equivalent inputs

- **WHEN** the same selection uses local or downloaded inputs, reordered or repeated flags, or a supported comma list
- **THEN** normalization precedes deduplication, receipt lookup, preview and check, and each capability has one operation per intended scope

#### Scenario: INS5 Omitted addons

- **WHEN** both addons are installed and a later run selects Core alone or only one addon
- **THEN** no omitted addon is retired, upgraded, disabled or reconfigured, including in the preview or check plan

#### Scenario: INS5 Plugin and roles

- **WHEN** a managed plugin gains Archify, or Codex explicitly requests roles-only plus Self-improving
- **THEN** no extra standalone workflow appears and an explicitly requested Learning companion is installed and checked even in roles-only mode

#### Scenario: INS5 Invalid selection

- **WHEN** an addon value is missing or unknown or the selected host or client cannot provide it
- **THEN** the installer explains the unsupported request before writing anything, including Core
