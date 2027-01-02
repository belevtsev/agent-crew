# Build and publish the declared release inventory

## Purpose

Make the expected artifacts explicit and preserve the behavior and size of the rendered installer.

## ADDED Requirements

### Requirement: BLD1 Load the intended Pixel Office builder unambiguously

The canonical Pixel Office builder and its compatibility entry point SHALL load the intended release module consistently and produce equivalent packages for the same inputs.

#### Scenario: BLD1 Import order

- **WHEN** both entry points run help with the tools directory absent, present or later on PYTHONPATH
- **THEN** each resolves the intended builder and exits successfully without a circular import

#### Scenario: BLD1 Package equivalence

- **WHEN** both entry points package the same fixture executable and release input
- **THEN** repository-consumed exports remain usable and package contents match

#### Scenario: BLD1 Independent build

- **WHEN** ordinary Core artifacts are built without the integrated Mac deliverable
- **THEN** no native Mac build is required and Core contains no Pixel Office binary or recording hooks

### Requirement: BLD2 Preserve script semantics within the installer size budget

The build SHALL preserve shell behavior and embedded Python semantics and keep both rendered installers within 131072 bytes including the terminating byte.

#### Scenario: BLD2 Shell literals

- **WHEN** quoted and unquoted heredocs, continuations, indentation, blank lines and comments are compacted
- **THEN** arguments and output agree with the original or the build explicitly rejects the unsupported construct before publishing

#### Scenario: BLD2 Python tokens

- **WHEN** nested suites and multiline plain and formatted strings are compared with both shipped doctors on supported Python versions
- **THEN** accepted output has an equivalent parsed syntax tree and unsupported input cannot silently change meaning

#### Scenario: BLD2 Argument budget

- **WHEN** a balanced or premium installer is rendered after an installer change
- **THEN** size plus one byte fits the limit, syntax and ShellCheck pass and an oversized test candidate fails the size check

### Requirement: REL1 Make release inventory explicit and complete

Release validation SHALL derive the required inventory from the reviewed catalog and compare exact artifact names and nonempty digests throughout publication.

#### Scenario: REL1 Current catalog

- **WHEN** the reviewed catalog declares Archify and Learning archives
- **THEN** the base candidate contains install.sh, the Core bundle and both declared archives and is checked against the same inventory at each stage

#### Scenario: REL1 Missing or additional asset

- **WHEN** an expected file or digest is absent or an unexpected entry appears
- **THEN** readiness fails before promotion, even if a scan of the produced directory would otherwise report a complete set

#### Scenario: REL1 Empty catalog

- **WHEN** a fixture deliberately declares zero archive addons or a nonempty declaration yields zero files
- **THEN** only the declared empty case can qualify without archive addons

#### Scenario: REL1 Independent channels

- **WHEN** a valid two-asset or multi-asset predecessor and a candidate with or without optional Visualisation are checked
- **THEN** predecessor pins remain distinct from the candidate inventory and only the Visualisation offering needs the matching integrated Mac package

### Requirement: REL2 Exercise uploads and document the release checks

The publication rehearsal SHALL cover missing uploads and resumable drafts offline and the release guide SHALL match artifact and CI selection rules.

#### Scenario: REL2 Fresh draft

- **WHEN** the release workflow runs against an empty local service double
- **THEN** each required asset is uploaded once, notes contain every selected checksum and promotion waits for complete readback

#### Scenario: REL2 Partial or complete draft

- **WHEN** the rehearsal starts with some assets or reruns after all assets are present
- **THEN** only missing files upload and a complete rerun makes no duplicate upload

#### Scenario: REL2 Minimal environment

- **WHEN** the published shell step runs with the test PATH and a deliberately empty addon inventory
- **THEN** no unavailable utility or unbound empty array breaks the valid case and the release guide distinguishes the current and predecessor sets

#### Scenario: REL2 Conditional checks

- **WHEN** CI receives ambiguous input, a builder change or a documented unrelated addon change
- **THEN** the first two retain the required checks and the unrelated case follows the documented WebKit skip rule, without invoking paid evaluation
