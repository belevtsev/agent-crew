# Qualify current assets and independent publication channels

## Purpose

Manual checks can succeed without an exact commit. Standalone and marketplace publication can diverge. The old upgrade rehearsal does not test the newly requested clean-install contract.

## ADDED Requirements

### Requirement: FIX-R2-01 Bind every release preflight to a clean full commit

Release preflight SHALL require the full approved commit for a clean repository root and rebuild both profiles from the exported revision before reporting success.

#### Scenario: FIX-R2-01 Missing identity

- **WHEN** the caller supplies no commit, a shortened ID, another full commit or a source copy outside the expected root
- **THEN** preflight refuses qualification and emits no successful identity

#### Scenario: FIX-R2-01 Dirty or mismatched source

- **WHEN** staging, worktree, relevant ignored inputs, hidden index flags, untracked files or package bytes disagree with the approved source
- **THEN** preflight refuses the candidate and identifies the class of mismatch

#### Scenario: FIX-R2-01 Verified export

- **WHEN** the clean commit and the balanced and premium packages match the independent export
- **THEN** preflight returns the exact source identity with both verified inventories and uses no credentials or live reports

### Requirement: FIX-R1-01 Separate standalone and served marketplace versions

Release records SHALL identify the verified standalone tag independently of the version actually served by the marketplace and the matching roles.

#### Scenario: FIX-R1-01 Partial publication

- **WHEN** the standalone checks pass for tag B while a directory push fails and the marketplace still serves A
- **THEN** the standalone marker may advance to B, the marketplace stays identified as A with its own role reference and no mixed package is recommended

#### Scenario: FIX-R1-01 Corrective release

- **WHEN** the next candidate is validated while the two channel identities differ
- **THEN** its predecessor check uses verified B metadata, leaves A and B immutable and refuses any drift of the recorded pins

#### Scenario: FIX-R1-01 Channel catches up

- **WHEN** readback proves the marketplace now serves B
- **THEN** the plugin reference, matching role instructions and advertised availability advance together

### Requirement: FIX-R1-02 Validate the role link where users actually install it

Documentation checks SHALL compare the actual role source and refresh instructions with the served marketplace, independently of unrelated links and the standalone tag.

#### Scenario: FIX-R1-02 Split versions

- **WHEN** the standalone section names B and the marketplace section truthfully records A or an explicitly unavailable channel
- **THEN** checks accept the accurate distinction without demanding a second unrelated B link or suggesting a cross-version install

#### Scenario: FIX-R1-02 Misleading link

- **WHEN** the actual role download or refresh wording names the wrong channel even though a correct link appears elsewhere
- **THEN** the targeted test fails on the offending instruction and the documentation selector includes that check

#### Scenario: FIX-R1-02 Convergence

- **WHEN** both channels are verified for the same candidate
- **THEN** the check accepts aligned instructions for the current package and rejects stale role setup text

#### Scenario: FIX-R1-02 Renamed marketplace

- **WHEN** the proposed catalog has a different marketplace name
- **THEN** a disposable clean profile resolves the current catalog name and matching role pins in the fixture, no earlier plugin is installed or upgraded and synthetic prior metadata is used only for publication checks

### Requirement: FIX-R3-01 Rehearse a clean balanced install and undo

The local release rehearsal SHALL install only the approved candidate into fresh disposable profiles, verify default and balanced setup, repeat without new history, then undo to the captured pre-install state.

#### Scenario: FIX-R3-01 Recommended install

- **WHEN** a blank home receives the current package with --target both --balanced, then the same command repeats
- **THEN** both main settings, roles and Claude delegation rule match, the repeat is a no-op and one undo restores the initial managed inventory and heads

#### Scenario: FIX-R3-01 All clients and default settings

- **WHEN** fresh all-target and default fixtures run independently using the candidate
- **THEN** the expected clients pass their current checks, omitted preferences stay unchanged and undo removes only newly managed files

#### Scenario: FIX-R3-01 Existing personal preferences

- **WHEN** a home contains ordinary custom settings but no previous Agent Crew installation
- **THEN** the authorized current setup preserves unrelated values and undo restores original bytes, modes and absent files exactly

### Requirement: FIX-R3-02 Exercise current-build interruption and recovery

The local rehearsal SHALL verify failure recovery, retry and selective undo for only the current candidate under realistic disposable-home conditions.

#### Scenario: FIX-R3-02 Precommit failure

- **WHEN** the final heads update is forced to fail during a fresh setup
- **THEN** recovery restores the original user-visible files and receipts, retry installs once and repeating does not add a new transaction

#### Scenario: FIX-R3-02 Committed interruption

- **WHEN** the current-build selective undo stops after publishing heads
- **THEN** retry preserves the restored heads, reports any affected shared readers and leaves other profiles intact

#### Scenario: FIX-R3-02 Unavailable interpreter

- **WHEN** a clean candidate runs with interpreter traps and a separate current custom-merge fixture lacks its documented prerequisite
- **THEN** clean setup makes no Python call and any unsupported custom merge stops before mutation with a clear prerequisite, without introducing a Python dependency into the proposed Go distribution

### Requirement: FIX-R3-03 Replace old package execution in both release workflow paths

Prepublication and public readback SHALL verify only the current installation candidate and retain immutable release metadata, current tag, digest, predecessor drift and retry checks.

#### Scenario: FIX-R3-03 Local and public verification

- **WHEN** the local candidate and a synthetic public mirror are each exercised on Linux and macOS
- **THEN** only the selected current asset bytes are installed, current latest and versioned URLs agree, both digests match and the public path launches no real client or Python

#### Scenario: FIX-R3-03 Publication history changes

- **WHEN** a recorded prior tag, expected digest, latest identity or immutable flag drifts before promotion or retry
- **THEN** the promotion fixture still stops even though the installation rehearsal needs no older package

#### Scenario: FIX-R3-03 Implementation cutover

- **WHEN** the candidate-only helper and its callers are reviewed together
- **THEN** both workflow paths, assertions, user commands and logs use fresh-install terminology, and no success depends on running an earlier version

#### Scenario: FIX-R3-03 Ordinary release with no integrated ZIP

- **WHEN** the candidate explicitly excludes the integrated ZIP and includes no visualizer change
- **THEN** the current build, ordinary macOS, WebKit and integrated CI checks remain required and no old package, Mac ZIP qualification or live office session is added to installer rehearsal
