# Remove indirect Python calls from bundled tools

## Purpose

Keep supported bundled analysis and rendering functional without invoking a Python interpreter.

## ADDED Requirements

### Requirement: AC-11-01 Inventory packaged execution paths

Distribution checks SHALL identify executable Python dependencies throughout packaged runtime paths, including indirect helpers.

#### Scenario: Nested dependency

- **WHEN** a packaged analysis module starts an interpreter under a helper process
- **THEN** the audit identifies the originating command and marks the package ineligible

#### Scenario: Source example

- **WHEN** a code sample or file being analyzed is written in Python but no interpreter is invoked
- **THEN** the example alone does not count as a runtime dependency

### Requirement: AC-11-02 Preserve C and C++ extraction

Bundled C and C++ analysis SHALL preserve supported extraction behavior without invoking Python or silently returning empty results on errors. A change to the bundled archive SHALL update its pinned digests in the same story, so the repository build keeps passing.

#### Scenario: Valid compilation database

- **WHEN** a supported project with separate C and C++ source files and known dependencies is analyzed with the package from the repository build
- **THEN** analysis returns the expected symbols and dependency edges without any interpreter invocation

#### Scenario: Unavailable compilation input

- **WHEN** a required input cannot be resolved
- **THEN** the analysis reports the missing input and cannot claim complete extraction

### Requirement: AC-11-03 Verify rendering and provenance

Full packages SHALL retain verified bundled rendering and supported helpers with traceable runtime provenance. The lightweight Claude distribution SHALL retain its documented fallback.

#### Scenario: Reviewed runtime

- **WHEN** the pinned input is rendered to SVG and HTML with the supported Node.js tools
- **THEN** both outputs contain the expected diagram and no Python process is attempted

#### Scenario: Untrusted runtime change

- **WHEN** the nested archive differs from its reviewed digest or required notices are absent
- **THEN** packaging or verification fails before distribution
