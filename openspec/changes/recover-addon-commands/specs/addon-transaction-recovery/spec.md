# Finish interrupted commands exactly once

## Purpose

Make failures predictable before the first managed write and recover the remaining work after an interruption.

## ADDED Requirements

### Requirement: INS3 Make one rollback safe to retry and keep cancellation working

The installer SHALL make a committed rollback recognizable on retry and restore cancellation handlers when work continues after protected cleanup.

#### Scenario: INS3 Before publication

- **WHEN** an interruption occurs before rollback publishes its head
- **THEN** recovery restores a consistent starting point and retry reaches exactly the requested previous installation

#### Scenario: INS3 After publication

- **WHEN** HUP, INT, TERM or a hard stop follows publication, including deletion of the last head
- **THEN** committed evidence survives until a matching retry consumes it without undoing another version, even after a second interruption

#### Scenario: INS3 Next component

- **WHEN** a real Core commit completes and a signal arrives while the next addon is being applied
- **THEN** the addon reports cancellation and recovers through its journal while Core-only rollback retains its protected cleanup behavior

#### Scenario: INS3 Download wait

- **WHEN** an addon download stalls or the user cancels during staging
- **THEN** the wait is bounded, cancellation is honored and no partial payload is committed

### Requirement: INS4 Restore permissions and clean up interrupted repairs

Addon undo and recovery SHALL distinguish file mode from content and remove transaction staging files even when content hashes agree.

#### Scenario: INS4 First undo

- **WHEN** the installer repairs a managed executable from 0644 to 0755 and the user rolls back once
- **THEN** the original 0644 permissions and content are restored immediately

#### Scenario: INS4 Earlier replacement

- **WHEN** a second rollback undoes the initial replacement of a personal file with mode 0700
- **THEN** its own backup supplies the original bytes and exact 0700 mode

#### Scenario: INS4 Interrupted mode repair

- **WHEN** execution stops before or after the staged move for an operation with equal content hashes
- **THEN** recovery restores the correct mode for the committed state and leaves no staging siblings

### Requirement: INS6 Plan every requested change before the first write

The installer SHALL stage and validate the entire requested operation before the first managed write and recheck the plan under consistently ordered locks.

#### Scenario: INS6 Invalid second package

- **WHEN** Core and two addons are requested and the second package is absent, unusable or mismatched
- **THEN** the command stops without changing Core settings, roles, addon files, transaction heads or existing backups

#### Scenario: INS6 Last component conflict

- **WHEN** a later companion has a local edit, a rollback lacks a backup or another addon has a conflict
- **THEN** the complete plan fails before the first component commits, in either selection order

#### Scenario: INS6 Changed plan

- **WHEN** a profile or head changes between initial planning and acquisition of the required locks
- **THEN** the stale plan is refused or recomputed before any managed file is replaced

#### Scenario: INS6 Read only modes

- **WHEN** check or preview encounters unfinished state
- **THEN** it reports the pending work without publishing a head, repairing it or creating managed state

### Requirement: INS7 Resume an interrupted multi-component command

A command spanning components SHALL retain enough progress to resume once per requested component, across failures between commits and during final cleanup.

#### Scenario: INS7 Interrupted batch

- **WHEN** the first of two addon undos commits and the process stops before the next, including when the first head was removed
- **THEN** the identical retry recognizes the completed component before requiring a live head and finishes only the unfinished undo

#### Scenario: INS7 Final cleanup

- **WHEN** the last intended head has been written and cleanup fails or is interrupted
- **THEN** a matching retry finalizes the same command once and a genuinely new command after completion can undo the next transaction

#### Scenario: INS7 Different request

- **WHEN** a retry names different targets, profiles or release inputs, or observes an unrelated head
- **THEN** the installer preserves unfinished work, refuses to silently consume it and identifies the necessary recovery action

#### Scenario: INS7 Equivalent batch

- **WHEN** Core plus addons or a multi-addon operation is retried with equivalent repeated, comma-separated or reordered selections
- **THEN** the canonical plan identifies the same components, resumes in its recorded application order and reports any partial progress

### Requirement: INS8 Prove upgrade, contention and recovery behavior

Isolated installer regressions SHALL cover actual transitions, failure boundaries and the preservation of omitted addons on macOS and Linux.

#### Scenario: INS8 Acquisition and contention

- **WHEN** a test records the requested release URL and exercises a mismatched download, a busy lock and a stale lock
- **THEN** the correct asset is selected, bad inputs and active contention leave files unchanged, and stale-lock recovery preserves live work

#### Scenario: INS8 Retire and restore

- **WHEN** two synthetic builds of the current format add and then drop a file, with a separate edited-file control
- **THEN** the obsolete managed file retires and returns on undo while local edits block reinstall or rollback without loss

#### Scenario: INS8 Failed write

- **WHEN** a controlled head move, I/O operation or cleanup fails during a real transaction
- **THEN** the test observes the failure and proves restoration or safe resumption by comparing contents, modes, heads, journals and temporary files

#### Scenario: INS8 Preservation matrix

- **WHEN** a clean install is followed by a repeat, Core update, individual addon updates and interrupted retries
- **THEN** CLI1 needs no addon download, and CLI4 preserves every omitted version, file, receipt, setting, recording preference and project enrollment

#### Scenario: INS8 Platform evidence

- **WHEN** the tests run on both hosts using archive fixtures and simulated integrated plans
- **THEN** Linux covers archive-only behavior and both hosts can verify the CLI2 and CLI3 plans without treating a stub as native activation
