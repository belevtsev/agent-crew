# Keep all five clients in the clean-install contract

## Purpose

The checkout supports five installation targets. The earlier Go plan covers two. A fresh start removes the need to import historical state but does not remove current clients, personal settings or the need to undo this build.

## ADDED Requirements

### Requirement: FIX-M1-01 Specify the five-client installation matrix

The expected client matrix SHALL enumerate Codex, Claude Code, Gemini CLI, Cursor and Antigravity and independently specify selection, destinations, roles, settings and diagnostics.

#### Scenario: FIX-M1-01 Selection modes

- **WHEN** the user chooses each client, both, all, reordered lists, repeated target tokens or no target
- **THEN** both means Codex and Claude, all includes all five, repeated names resolve once and automatic discovery selects only detected Codex and Claude installations

#### Scenario: FIX-M1-01 Invalid selection

- **WHEN** an empty token, unknown target, incompatible choice or overlapping destinations cannot be resolved safely
- **THEN** the operation gives a diagnostic before profile or receipt writes

#### Scenario: FIX-M1-01 Settings and boundaries

- **WHEN** the fixture lists the five default roots, supported overrides and role settings
- **THEN** each client has an independent expectation for settings, role names, skill paths and read-only diagnosis, and no setup changes consent

### Requirement: FIX-M1-02 Exercise fresh setup and diagnostics for all current clients

Each supported client SHALL pass fresh preview, install, check, offline diagnosis and repeated setup against the independent expectations using only this candidate.

#### Scenario: FIX-M1-02 Individual clients

- **WHEN** the same candidate is exercised independently for all five targets in empty configuration roots
- **THEN** each result matches its own fixtures, a repeat creates no extra head, offline checks agree and no recording, learning, lookup or model launch occurs

#### Scenario: FIX-M1-02 Shared folder with a managed owner

- **WHEN** a supported reader encounters conflicting shared references in a folder maintained by another selectable client
- **THEN** preview and apply stop, identify the owning client and propose a joint target list that can succeed on otherwise valid profiles

#### Scenario: FIX-M1-02 Shared folder without a managed owner

- **WHEN** Cursor reads a conflicting copy under ~/.codex/skills or Antigravity reads one under ~/.gemini/antigravity-cli/skills and no selected client can write there
- **THEN** the tools direct the owner to move the conflicting copy, refuse automatic replacement even with --replace and preserve the personal folder

#### Scenario: FIX-M1-02 Overrides and mixed lists

- **WHEN** the fixture uses supported configuration overrides and reordered valid lists with an unchanged duplicate token
- **THEN** selected paths appear exactly once and no unselected client configuration is rewritten

### Requirement: FIX-M1-03 Verify selective undo across the five-client matrix

Undo of a selected current-build transaction SHALL preserve other clients, their receipt identities, shared-resource ownership and unrelated user content.

#### Scenario: FIX-M1-03 One client undone

- **WHEN** one target is undone after a multi-client current-build installation
- **THEN** each other target retains its files, settings and receipt head, and any affected shared reader is identified with its corrective choice

#### Scenario: FIX-M1-03 New personal files

- **WHEN** a user adds an independent skill after a successful fresh install and then undoes the selected transaction
- **THEN** the added file remains and pre-existing authorized replacements are restored without removing unrelated folders

#### Scenario: FIX-M1-03 Blocked undo

- **WHEN** a selected target lacks valid restore evidence or personal preferences have drifted
- **THEN** all selected targets remain unchanged and the failed precondition is visible before any partial restore

#### Scenario: FIX-M1-03 Current roles-only transition

- **WHEN** the owner starts with fresh Codex standalone setup, selects roles-only using the same build and later undoes it
- **THEN** only verified managed skills are retired, personal skills survive, the notice names the intended plugin source and undo restores the current-build originals without a previous package

### Requirement: FIX-M1-04 Carry the clean-install contract into the native plan

The future native replacement decision SHALL require fresh-install and diagnostic parity for all five clients, without requiring older installers, earlier receipts or cross-version conversion.

#### Scenario: FIX-M1-04 Planning reconciliation

- **WHEN** the linked native proposals and cards are examined for older receipt import, version upgrades, downgrade or coexistence requirements
- **THEN** each obsolete criterion is explicitly replaced by fresh setup or same-build recovery, and no remaining prerequisite requires running a previous version

#### Scenario: FIX-M1-04 Replacement gate

- **WHEN** the future native candidate lacks evidence for one supported client, one promised target architecture or a Python-free user path
- **THEN** the proposed replacement remains blocked even if Codex and Claude checks pass, without blocking independent repairs of the current installer

#### Scenario: FIX-M1-04 Independent scopes

- **WHEN** the candidate excludes the integrated Mac ZIP or the project owner has not enabled learning
- **THEN** ordinary setup retains five-client coverage, no new learning or recording authority is inferred, and existing mandatory CI checks remain required
