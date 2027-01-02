# Protect shared writes and rollback records

## Purpose

Two Codex profiles can write the same skill through different state directories. A failed writer can erase a successful one. Separately, a short operation list can let rollback discard its only receipt.

## ADDED Requirements

### Requirement: FIX-I1-01 Serialize writers that share destinations

The installer SHALL coordinate all writers that touch the same physical destination even when their profile and state directories differ.

#### Scenario: FIX-I1-01 Shared skills

- **WHEN** two Codex profiles share HOME with separate CODEX_HOME and XDG_STATE_HOME values and compete for the same missing skill
- **THEN** only one can plan and commit the shared writes at a time, and the other waits or exits with a clear busy result before mutation

#### Scenario: FIX-I1-01 Overlapping target lists

- **WHEN** concurrent requests name overlapping clients in opposite orders
- **THEN** both use the same acquisition order and complete or fail cleanly without deadlock or stranded locks

#### Scenario: FIX-I1-01 Unrelated profiles

- **WHEN** two writers have disjoint destinations and state roots
- **THEN** neither acquires a lock on the other profile and both can finish independently

### Requirement: FIX-I2-01 Seal each transaction before activation

Each new transaction SHALL bind its build identity and target set to the full ordered operation inventory, backup identities and before and after heads before it can become pending.

#### Scenario: FIX-I2-01 Complete install

- **WHEN** a fresh install has staged operations and backups for several targets
- **THEN** the summary covers all target rows and heads before the pending pointer appears and identifies exactly one candidate build

#### Scenario: FIX-I2-01 No file changes

- **WHEN** an unchanged target participates in a joint change or an authorized adoption requires no bytes to move
- **THEN** the record distinguishes that intentional checkpoint from lost operations and a true repeated no-op creates no new transaction

#### Scenario: FIX-I2-01 Unknown state

- **WHEN** a destination contains an unsupported or unidentified managed receipt
- **THEN** the installer names the conflict before mutation, preserves the data and directs the owner to prepare a clean location

#### Scenario: FIX-I2-01 Historical fixture replacement

- **WHEN** a fixture presents an unsupported managed tree or receipt next to a personal skill, including with --replace
- **THEN** no old code is run, nothing is adopted or retired and all personal files and historical state remain unchanged

### Requirement: FIX-I2-02 Reject damaged records before restoring files

Rollback preview, apply and automatic recovery SHALL validate the complete transaction and selected history before changing any profile or advancing a head.

#### Scenario: FIX-I2-02 Truncated first install

- **WHEN** a transaction that created files has an empty operations file
- **THEN** preview, rollback and recovery refuse it and keep the original receipt reachable without claiming success

#### Scenario: FIX-I2-02 Partial multi-client journal

- **WHEN** the final row is missing, two rows have traded places or a target head disagrees with the summary
- **THEN** the entire operation stops before the first target changes and names the affected transaction

#### Scenario: FIX-I2-02 Verified checkpoint

- **WHEN** a zero-write checkpoint carries its valid target and predecessor evidence
- **THEN** undo advances only the selected receipt as planned and leaves all file contents untouched

### Requirement: FIX-I1-02 Record which writes the installer owns

The installer SHALL distinguish unstarted, in-progress and completed operations and retain enough evidence to identify its own writes across interruption.

#### Scenario: FIX-I1-02 Never started

- **WHEN** a competing installer encounters a conflict before its first destination write
- **THEN** its journal attributes no completed write to that path even if the current bytes equal its planned output

#### Scenario: FIX-I1-02 Interrupted replacement

- **WHEN** the process stops after recording intent and before or after the atomic file change
- **THEN** a subsequent process can establish ownership or sees an explicit unresolved state before it may touch the path

#### Scenario: FIX-I1-02 Commit boundary

- **WHEN** all destination checks pass and the head update succeeds
- **THEN** the committed identity is durable before reservations are released and a retry cannot apply the same write twice

### Requirement: FIX-I1-03 Recover only writes owned by the interrupted transaction

Recovery SHALL reconcile pending operations under the destination locks, undo only proven writes from that transaction and preserve other profiles and later user edits.

#### Scenario: FIX-I1-03 Equal bytes from a different writer

- **WHEN** a fixture pauses B with only its journal published and presents A’s independently committed matching skill before B recovers
- **THEN** B leaves A’s skill and successful receipt intact and never removes an unstarted operation

#### Scenario: FIX-I1-03 Owned partial install

- **WHEN** the current process writes only the first of several destinations and stops before committing the heads
- **THEN** recovery returns its proven changes to their prior bytes and modes, leaves untouched paths alone and a second retry is harmless

#### Scenario: FIX-I1-03 Ambiguous write

- **WHEN** a reserved path has later edits or an interrupted write cannot be attributed
- **THEN** recovery preserves that path and its evidence, reports manual resolution and never certifies the installation as restored
