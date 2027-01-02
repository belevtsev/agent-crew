# Preserve consent and lesson data per checkout

## Purpose

Separate installation from explicit enrollment, keep local data recoverable and return reliable read-only results.

## ADDED Requirements

### Requirement: LRN1 Require local consent for this checkout

Learning SHALL require an explicit local enrollment for each checkout before a project can use, modify or erase its private lessons.

#### Scenario: LRN1 Installation without consent

- **WHEN** a user installs Self-improving alone or with Visualisation, or opens a fresh project
- **THEN** the companion is available but the project stays disabled with no marker, private database, lesson draft or recorded outcome

#### Scenario: LRN1 Separate checkout

- **WHEN** two projects share a name, or a different clone or worktree contains a copied marker
- **THEN** retrieval supplies no lessons and creates no state until local enablement assigns a distinct enrollment, even under another state root

#### Scenario: LRN1 Same project

- **WHEN** the owner enables the same enrolled checkout again
- **THEN** its existing project identity and lessons remain available and instructions keep local settings out of version control

#### Scenario: LRN1 Move or disable

- **WHEN** the checkout moves or a user requests disablement or data deletion
- **THEN** a move requires an intentional reconnect with data recoverable, and only the matching local enrollment can disable or erase its own project

### Requirement: LRN2 Publish a complete enrollment and detect missing stores

Enrollment SHALL publish complete local settings only after initialization succeeds and distinguish missing project data from a healthy empty store.

#### Scenario: LRN2 Interrupted publication

- **WHEN** initialization or the marker replacement is interrupted during enable or disable
- **THEN** the visible state remains complete, no partial enrollment appears enabled and retry can finish without losing the previous project

#### Scenario: LRN2 Unavailable store

- **WHEN** a locally enrolled project has no database or the location is unreadable or not a regular file
- **THEN** doctor and retrieve report a clear failure and neither silently creates a replacement nor reports a healthy empty store

#### Scenario: LRN2 Empty or inactive

- **WHEN** a healthy empty database, disabled project and unenrolled checkout are examined separately
- **THEN** the empty enrolled store succeeds, inactive projects remain inactive and all diagnostic and read-only paths leave the filesystem untouched

### Requirement: LRN5 Read consistent lesson snapshots and return structured errors

Doctor and retrieve SHALL check lesson rows and outcome counts in a consistent read snapshot and report invalid data through a stable CLI error contract.

#### Scenario: LRN5 Concurrent outcome

- **WHEN** a valid writer records an outcome between a reader fetching the lesson and checking its counts
- **THEN** both read commands see a consistent earlier or later state without a spurious integrity error or a lost update

#### Scenario: LRN5 Inconsistent data

- **WHEN** a real inconsistency exists in the same snapshot
- **THEN** the operation reports failure rather than returning the affected lesson as a valid result

#### Scenario: LRN5 Storage error

- **WHEN** a marker, field type, text encoding or database cannot be read correctly
- **THEN** the command emits one structured error and a nonzero status without a traceback, private path, raw content or repair write

### Requirement: LRN8 Explain the Learning runtime prerequisite

The present Learning CLI SHALL report its Python 3.11 prerequisite clearly before loading version-specific modules and keep that prerequisite scoped to Learning.

#### Scenario: LRN8 Older interpreter

- **WHEN** a user invokes any Learning entry point with an older Python interpreter
- **THEN** the CLI gives a short prerequisite message and predictable failure without an import traceback

#### Scenario: LRN8 Supported interpreter

- **WHEN** a supported interpreter runs help, disabled retrieval and doctor
- **THEN** the documented commands succeed in their expected states and disabled retrieval remains read-only

#### Scenario: LRN8 Core isolation

- **WHEN** a user installs Core alone or runs ordinary offline addon diagnostics
- **THEN** the installer gains no dependency on the Learning CLI and diagnostics never launch the addon or a second interpreter to claim runtime success
