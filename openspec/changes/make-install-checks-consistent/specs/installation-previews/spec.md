# Make installer previews and diagnostics trustworthy

## Purpose

An operator must be able to tell what will be undone and whether it can be restored. A success message can otherwise hide a broken backup, a missed shared-client warning or two role definitions for one name.

## ADDED Requirements

### Requirement: FIX-I3-01 Validate restore sources during preview

Both preview and apply SHALL verify every required role, skill, rule and preference backup before preparing the restore transaction.

#### Scenario: FIX-I3-01 Missing and corrupt backup

- **WHEN** a needed role, skill, rule or preferences backup is missing or its bytes differ
- **THEN** both commands name the same affected path, refuse the restore and create no transaction

#### Scenario: FIX-I3-01 Created file

- **WHEN** the current transaction originally created a file and no prior copy exists
- **THEN** the preview correctly proposes removal and apply succeeds without inventing a backup

#### Scenario: FIX-I3-01 Previously replaced personal file

- **WHEN** the owner approved replacement on clean setup and the saved original is intact
- **THEN** the restore returns the original bytes and mode while keeping unrelated additions

### Requirement: FIX-I3-02 Recheck backups and edits at the write boundary

The installer SHALL revalidate the selected sources and destination preconditions between planning and commit, including after an earlier successful preview.

#### Scenario: FIX-I3-02 Backup changes after preview

- **WHEN** a previously valid role backup changes after preview or during staging
- **THEN** apply reports the mismatch, publishes no new head and leaves a verified existing profile in place

#### Scenario: FIX-I3-02 Settings drift

- **WHEN** a user changes a managed preference after installation and requests undo with replacement enabled
- **THEN** undo refuses the conflicting file without changing any selected client or losing the user edit

#### Scenario: FIX-I3-02 Unchanged inputs

- **WHEN** both profiles and backups still match the validated transaction
- **THEN** the planned restore completes and the final inventory matches the preview

### Requirement: FIX-I4-01 Show the exact transaction for each undo

An undo preview SHALL identify the invoking build, each selected target, its actual current transaction and its destination transaction or pre-install state.

#### Scenario: FIX-I4-01 Several transactions on one build

- **WHEN** the same package has been installed with changes to the selected clients and settings
- **THEN** the preview identifies distinct current and prior IDs per target even though all version labels are the same

#### Scenario: FIX-I4-01 First installation

- **WHEN** a client has no earlier transaction
- **THEN** the preview states that it will return to pre-install state, listing removals and restored originals separately

#### Scenario: FIX-I4-01 Checkpoint without writes

- **WHEN** a selected client was checkpointed while a different client changed
- **THEN** the preview identifies the checkpoint, shows zero file changes and predicts the correct next head

### Requirement: FIX-I5-01 Report shared skill conflicts after committed recovery

Normal completion and recovery of a committed rollback SHALL report the same affected readers and corrective choices without a second undo.

#### Scenario: FIX-I5-01 Codex and Gemini share a skill

- **WHEN** one current build installs Codex, then Codex and Gemini together, and Codex undo stops after head publication
- **THEN** the retry reports Gemini’s affected folder and a corrective joint target list without undoing another transaction

#### Scenario: FIX-I5-01 Cursor reads two folders

- **WHEN** a committed undo leaves Cursor reading different shared references across Codex and Claude folders and a different invocation finishes recovery
- **THEN** the diagnostic identifies each affected folder using the recorded targets before the new request proceeds

#### Scenario: FIX-I5-01 No mismatch remains

- **WHEN** a committed retry restores compatible shared files
- **THEN** no spurious warning is printed and no committed file is written a second time

### Requirement: FIX-I6-01 Define one interpretation of personal Codex role names

The declaration scan SHALL resolve supported TOML spellings to the same role name or explicitly report an incomplete scan when it cannot establish the name.

#### Scenario: FIX-I6-01 Equivalent declarations

- **WHEN** personal files use a bare key, a quoted key, triple-quoted reviewer text or an equivalent escaped string
- **THEN** every supported spelling resolves to reviewer and no ambiguous declaration is silently treated as absent

#### Scenario: FIX-I6-01 A declaration cannot be read

- **WHEN** the file is truncated, unreadable or uses syntax the installer cannot safely interpret
- **THEN** the scan gives a specific incomplete result without printing the file or approving the installation

#### Scenario: FIX-I6-01 Fresh config directory

- **WHEN** no personal role declaration requires interpretation and Python is absent
- **THEN** clean installation is still possible and no interpreter is launched

### Requirement: FIX-I6-02 Enforce duplicate decisions in every installer mode

Preview, installation, replacement, check and doctor SHALL agree on duplicate Codex roles and incomplete personal declarations.

#### Scenario: FIX-I6-02 Personal alias

- **WHEN** a separate custom file declares the packaged reviewer role in a valid alternate spelling
- **THEN** each mode identifies the duplicate, replacement cannot override a second owner and the profile is unchanged

#### Scenario: FIX-I6-02 Unrelated role

- **WHEN** a valid independent role has another name and a nested table happens to use the reviewer name
- **THEN** installation and check succeed without losing the personal role and doctor reports no false duplicate
