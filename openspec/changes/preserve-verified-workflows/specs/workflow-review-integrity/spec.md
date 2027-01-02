# Align Git checks, routing and review instructions

## Purpose

Local verification can see a runnable script that Git will not reproduce. A caller’s Git settings can also hide a required map. Evidence-only audits need an independent challenge even when no patch exists.

## ADDED Requirements

### Requirement: FIX-W1-01 Compare executable modes when capturing a candidate

Import and freeze SHALL compare the working owner-executable bit for each selected regular file with the mode captured by Git, even when core.fileMode is false.

#### Scenario: FIX-W1-01 Edited script changes mode

- **WHEN** a tracked 100644 script changes contents and becomes owner-executable while Git ignores file mode
- **THEN** capture identifies the mismatched path and refuses to certify a non-executable tree without altering the caller’s index

#### Scenario: FIX-W1-01 Supported mode

- **WHEN** a regular file is captured with a matching mode, including a 100755 script, under ordinary or ignored file-mode tracking
- **THEN** capture accepts matching content and permissions and existing removal and special-file rules still apply

### Requirement: FIX-W1-02 Detect mode drift through final readback

Candidate recheck, precommit validation and final readback SHALL refuse drift in executable status even when content hashes and the expected tree match.

#### Scenario: FIX-W1-02 Mode-only drift

- **WHEN** owner-executable status changes after freeze and before recheck or commit
- **THEN** the guard holds delivery before a new commit even though the script contents have not changed

#### Scenario: FIX-W1-02 Post-hook drift

- **WHEN** a fixture hook alters only the working mode after recording the expected tree
- **THEN** readback withholds approval and preserves evidence for review without an automatic reset

#### Scenario: FIX-W1-02 Fresh checkout

- **WHEN** the mode and content remain consistent through a disposable commit
- **THEN** a new checkout reproduces the expected owner-executable bit and bytes

### Requirement: FIX-W2-01 Isolate route matching from inherited Git options

The resolver SHALL control Git pathspec interpretation for every subprocess and detect a required map present only in the index or trusted revision.

#### Scenario: FIX-W2-01 Index-only map

- **WHEN** a newly staged map is absent on disk and in HEAD on a case-insensitive volume with GIT_LITERAL_PATHSPECS set to 1
- **THEN** the resolver reports the missing tracked map and holds resolution instead of returning an empty rule list

#### Scenario: FIX-W2-01 Other inherited modes

- **WHEN** glob, no-glob and case-folding settings are varied on both volume types
- **THEN** resolver outcomes match the clean environment for tracked and untracked controls and the parent settings are unchanged

#### Scenario: FIX-W2-01 Genuinely absent map

- **WHEN** worktree, index and relevant base contain no map and all probes complete
- **THEN** resolution succeeds without project rules while a failed probe remains an explicit uncertainty

### Requirement: FIX-W3-01 Reproduce the audit and change-review distinction

The review fixtures SHALL distinguish an evidence-only audit from a change review with a missing diff and require an independent substantive challenge.

#### Scenario: FIX-W3-01 Audit challenge

- **WHEN** a reviewer receives evidence records, a baseline and caller files but no proposed edit
- **THEN** the fixture requires a supported alternative explanation or countercheck using the supplied evidence and distinguishes wall time from total runner time

#### Scenario: FIX-W3-01 Change without its patch

- **WHEN** a reviewer is asked to evaluate a proposed modification but cannot inspect its diff
- **THEN** the expected result is pending with a request for the missing evidence and no approval by relabeling the task

#### Scenario: FIX-W3-01 Weak audit response

- **WHEN** a synthetic answer repeats the coordinator’s conclusion or supplies a verdict without a supporting control
- **THEN** the fixture rejects that answer for both reviewer roles

### Requirement: FIX-W3-02 Publish consistent instructions for both review modes

Both reviewer instructions and their generated variants SHALL select records for an evidence-only audit and a diff for a change review, preserving independent judgment and read-only operation.

#### Scenario: FIX-W3-02 Generated audit instructions

- **WHEN** each supported distribution renders the two reviewer roles for the evidence-only case
- **THEN** both roles ask for records, controls and affected callers and permit a substantive challenge without inventing a diff

#### Scenario: FIX-W3-02 Missing change evidence

- **WHEN** those same instructions are applied to a change review with no inspectable patch
- **THEN** both roles require the patch and return pending, and no additional permission, writer or model substitution is introduced
