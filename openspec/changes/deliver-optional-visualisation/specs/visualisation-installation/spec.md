# Deliver Visualisation as a conditional Mac capability

## Purpose

Allow a supported Mac to install Visualisation from a matching prebuilt artifact and preserve one workflow per selected client.

## ADDED Requirements

### Requirement: VIS1 Deliver the optional Apple silicon package with its release

A release offering Visualisation SHALL provide a matching prebuilt Apple silicon package and checksum while ordinary Core and archive delivery remain independent.

#### Scenario: VIS1 Visualisation available

- **WHEN** a release advertises Visualisation
- **THEN** the integrated Mac ZIP, compatibility data and checksum match the reviewed Core revision and pass draft and public inventory checks

#### Scenario: VIS1 Incomplete artifact

- **WHEN** a required Mac package is absent, from another revision or has a mismatched digest
- **THEN** the Visualisation offering cannot qualify, and the ordinary plugin ZIP cannot stand in for the integrated package

#### Scenario: VIS1 Independent base

- **WHEN** a base-only release, CLI1 installation or independent Self-improving installation runs
- **THEN** no integrated Mac artifact is required or downloaded and no Mac build tools are required on the user machine

#### Scenario: VIS1 Local source

- **WHEN** a supported user selects the matching local integrated package
- **THEN** the same client and version checks apply as for the downloaded artifact and the user need not compile it

### Requirement: VIS2 Install Visualisation with a single Core workflow

A supported Visualisation installation SHALL deliver one integrated Core workflow per selected client, preserve existing opt-ins and support recovery without installing duplicate standalone workflows.

#### Scenario: VIS2 Fresh native profile

- **WHEN** CLI2 or CLI3 runs for Codex, Claude or both on supported Apple silicon
- **THEN** one integrated provider supplies each workflow, Codex gets matching native roles, Claude uses its bundled roles, each has 14 roles and only CLI3 adds the Learning companion

#### Scenario: VIS2 Managed switch

- **WHEN** a managed profile follows CLI1 then CLI2 then CLI3
- **THEN** preview identifies the reversible switch, native registration uses a persistent source, one Core entry remains and fresh installs keep recording and per-project learning off

#### Scenario: VIS2 Preserved addons

- **WHEN** CLI4 updates Core alone or just one requested capability after both were installed
- **THEN** the omitted companion, registration, preferences and data remain unchanged and a Core update requiring a coordinated plugin change stops before writing with guidance

#### Scenario: VIS2 Failure and recovery

- **WHEN** a target, platform, artifact, required tool or profile is unavailable, or installation is interrupted after registration
- **THEN** preflight failures leave every client untouched and interrupted work can resume or be undone once without losing settings, lessons or recordings

#### Scenario: VIS2 Native confirmation

- **WHEN** reordered selections, duplicates, reruns, check and explicit Visualisation removal are exercised in disposable profiles
- **THEN** the actual clients discover the expected single entry and roles, removal leaves usable Core and preserved data, and stub-only results cannot qualify the feature
