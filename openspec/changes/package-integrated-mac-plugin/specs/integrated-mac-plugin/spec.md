# Deliver a prebuilt integrated Mac plugin

## Purpose

Provide an independently verifiable Apple silicon plugin for releases that explicitly include the optional office.

## ADDED Requirements

### Requirement: AC-12-08 Deliver a prebuilt integrated Mac plugin

When a release declares integrated Mac support, its Apple silicon package SHALL install from verified prebuilt artifacts in either or both clients without Python, a Go toolchain or a source checkout. It SHALL keep the optional office helper distinct from the verified Agent Crew CLI and preserve independent office controls and explicit project learning consent. Scenarios that turn on office recording SHALL run in a separate macOS test account, or on a clean CI runner, whose HOME is the account’s home folder and that has a logged-in GUI session. They SHALL NOT run in the owner’s own account.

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
- **THEN** the affected profiles recover matching hooks, viewer, executables, roles and receipts with custom settings and current project consent intact, without reviving deleted recordings, turning on recording that was off or resuming paused recording without the owner’s choice

#### Scenario: Reproducible integrated archive

- **WHEN** two clean builds use the same reviewed inputs
- **THEN** archive bytes match, only the declared CLI and office helper in each client subtree have executable mode and the archive contains no private data or evaluator answers

#### Scenario: Keep existing recordings

- **WHEN** a selected client with saved recordings has its integrated plugin replaced or rolled back and the owner declines deletion or gives no answer
- **THEN** the replacement may proceed with the recordings and cleanup job kept, the operation explains that turning off recording would delete them, and recording either continues or stays paused until the owner chooses Resume

#### Scenario: Cleanup cannot be confirmed

- **WHEN** the owner has chosen deletion but removal of the selected client’s recordings or scheduled cleanup job is pending or unverified
- **THEN** the existing plugin remains available for cleanup retry, replacement is blocked and the other client and project learning state remain unchanged

#### Scenario: Confirmed per-client cleanup

- **WHEN** the owner chooses deletion, confirms it for each affected client and cleanup of those recordings and scheduled jobs is verified
- **THEN** the verified replacement proceeds, with recording for those clients left off until separately enabled and any unaffected client unchanged

#### Scenario: Quarantined archive

- **WHEN** the ZIP and both extracted executables carry the `com.apple.quarantine` attribute, as after a browser download and a Finder extraction
- **THEN** the evidence records what macOS blocks, and after the ZIP digest check and the documented step for both executables, the office hooks, MCP and the CLI start
