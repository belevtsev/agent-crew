# Match evaluation evidence to the selected installation

## Purpose

Bind every evaluation to the artifacts actually used and distinguish installed files from native discovery.

## ADDED Requirements

### Requirement: EV1 Use one addon identity map for evaluation

Evaluation SHALL resolve each public addon name to one matching archive and reuse that identity map for installation, checking, case execution and reporting.

#### Scenario: EV1 Reversed archive order

- **WHEN** the Archify and Learning bundle arguments are supplied in the reverse order to the addon names
- **THEN** each reported digest matches the archive actually installed under that identity, including self-improving mapped to learning

#### Scenario: EV1 Renamed archive

- **WHEN** a local file has a different name and valid manifest identity
- **THEN** the evaluator stages the canonical name or rejects unsupported naming before setup with a clear message, consistently across preflight and cases

#### Scenario: EV1 Invalid mapping

- **WHEN** metadata is missing, a bundle is duplicated or unmatched, or a native plugin is supplied to an archive check
- **THEN** the evaluator returns a structured failure without a traceback or partial setup and directs native plugin verification to its own path

#### Scenario: EV1 Control variant

- **WHEN** balanced trials request addons and the comparison includes premium
- **THEN** every balanced case receives the same mapping and the premium control remains Core-only

### Requirement: EV2 Measure the companion catalog actually exposed by each client

Evaluation SHALL keep installed and observed skills separate, with a per-client and per-variant expected catalog that includes each requested companion.

#### Scenario: EV2 Expected companion

- **WHEN** a balanced Learning setup for Claude or Codex exposes the coordinator and its companion
- **THEN** both appear in the installed inventory and both are recognized in the native observation independently of unrelated personal skills

#### Scenario: EV2 Missing or duplicate skill

- **WHEN** a native catalog omits the expected companion or includes it twice
- **THEN** the verdict fails and the observation preserves the discrepancy even if the installation inventory was correct

#### Scenario: EV2 Unavailable signal

- **WHEN** the client exposes no usable skill observation
- **THEN** the evidence stays unverified and installed files cannot substitute for the missing observation

#### Scenario: EV2 Core controls

- **WHEN** a Core-only, premium or Archify-only trial runs
- **THEN** the expected catalog contains only the Core entry and a separate addon trial cannot change its result

### Requirement: EV3 Separate Core evidence from addon evaluations

The release evidence path SHALL distinguish Core qualification from addon comparisons and validate each declared mode against the selected build and variant inputs.

#### Scenario: EV3 Core evidence

- **WHEN** an unchanged valid Core-only report passes through collection and final validation
- **THEN** it qualifies for the established Core comparison without acquiring an addon claim

#### Scenario: EV3 Declared comparison

- **WHEN** a complete addon report matches the selected archive identities, installed skills and observed variant catalogs
- **THEN** the result is associated only with its declared comparison and cannot qualify a different Core-only evaluation

#### Scenario: EV3 Incomplete evidence

- **WHEN** the comparison metadata, archive digest, variant inputs or catalog disagrees with the selected package
- **THEN** the report fails qualification or is explicitly exploratory throughout collection and gating
