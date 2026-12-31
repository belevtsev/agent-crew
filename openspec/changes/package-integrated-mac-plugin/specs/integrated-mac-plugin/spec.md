# Deliver a prebuilt integrated Mac plugin

## Purpose

Provide an independently verifiable Apple silicon plugin for releases that explicitly include the optional office.

## ADDED Requirements

### Requirement: AC-12-08 Deliver a prebuilt integrated Mac plugin

When a release declares integrated Mac support, its Apple silicon package SHALL install from verified prebuilt artifacts in either or both clients without Python, a Go toolchain or a source checkout. It SHALL keep the optional office helper distinct from the verified Agent Crew CLI and preserve independent office controls and explicit project learning consent.

#### Scenario: Install from prebuilt artifacts

- **WHEN** a user installs the staged ZIP and matching role assets into fresh Codex, Claude Code or combined profiles on an Apple silicon Mac
- **THEN** each selected client has its 14 matching specialists and usable native CLI without a source build, interpreter or compiler, and unselected profiles remain intact

#### Scenario: Relocatable office and learning commands

- **WHEN** the extracted package is registered from a different persistent directory
- **THEN** each client’s hooks and MCP resolve its bundled bin/crew, viewer assets load locally and learning commands resolve the verified bin/agent-crew for that release without falling back to PATH

#### Scenario: Independent controls on a clean Mac

- **WHEN** the user starts with both features off, enables office recording in Codex alone and later explicitly enrolls one verified project
- **THEN** recording alone creates no learning state, enrollment applies to that project across both clients, Claude recording stays off and no other project is enrolled

#### Scenario: Learning without recording

- **WHEN** the owner enables project learning with both office controls off and later disables learning
- **THEN** the local CLI works with the office stopped and changing learning leaves recording settings unchanged

#### Scenario: Invalid integrated artifact

- **WHEN** the ZIP is unverified, the host is unsupported, a helper is missing or has the wrong digest, mode, target or version, or a hook resolves outside the package
- **THEN** verification refuses activation before executing the mismatched component or replacing either working installation

#### Scenario: Integrated upgrade and rollback

- **WHEN** a verified upgrade is interrupted or the operator restores the prior release for one or both clients
- **THEN** the affected profiles recover matching hooks, viewer, executables, roles and receipts with custom settings and current project consent intact, without reviving deleted recordings or automatically enabling recording

#### Scenario: Reproducible integrated archive

- **WHEN** two clean builds use the same reviewed inputs
- **THEN** archive bytes match, only the declared CLI and office helper in each client subtree have executable mode and the archive contains no private data or evaluator answers

#### Scenario: Keep existing recordings

- **WHEN** a selected client is recording when its integrated plugin is to be replaced or rolled back and the user declines deletion or gives no answer
- **THEN** the operation explains that disabling recording deletes that client’s recordings, then stops without changing the installation or recording state

#### Scenario: Cleanup cannot be confirmed

- **WHEN** recording shutdown has been authorized but removal of the selected client’s recordings or scheduled cleanup job is pending or unverified
- **THEN** the existing plugin remains available for cleanup retry, replacement is blocked and the other client and project learning state remain unchanged

#### Scenario: Confirmed per-client cleanup

- **WHEN** the owner explicitly authorizes deletion for each affected recording client and cleanup of the recordings and scheduled jobs is confirmed
- **THEN** only then may the verified replacement proceed, with recording left off until separately enabled and any unaffected client unchanged
