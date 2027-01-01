# Isolate both clients and all three configurations

## Purpose

Compare stock, prior Crew and candidate Crew under matched settings within Codex and within Claude Code.

## ADDED Requirements

### Requirement: AC-03-01 Prepare a fresh workspace

Every attempt SHALL receive a fresh pre-fix workspace and client state isolated from other attempts and evaluator-only material.

#### Scenario: Second repetition

- **WHEN** the first attempt changes a file and populates its cache
- **THEN** the second starts from the original digest with no first-attempt settings or outputs

#### Scenario: Contaminated workspace

- **WHEN** a protected check or earlier solution appears in the visible tree
- **THEN** startup stops before client invocation

### Requirement: AC-03-02 Select stock and pinned packages

Each client SHALL support clean stock, pinned prior Crew and pinned candidate Crew configurations with equivalent task inputs and version-specific activation.

#### Scenario: Different skill catalogs

- **WHEN** two reviewed packages use different supported invocation names
- **THEN** the correct activation is recorded separately and both receive the same neutral task

#### Scenario: Contaminated stock

- **WHEN** the stock home exposes a Crew skill, role or activation instruction
- **THEN** preflight refuses the configuration

#### Scenario: Invalid package

- **WHEN** an artifact digest or catalog does not match the selected release
- **THEN** no fallback to the current checkout or historical builder occurs

### Requirement: AC-03-03 Read Codex session evidence

The Codex adapter SHALL report observed root settings and distinguish the coordinator’s usage from each observed child thread.

#### Scenario: Solo Codex task

- **WHEN** a normal stock session completes with one root usage record
- **THEN** the adapter reports a complete root observation and zero children

#### Scenario: Unobserved effort

- **WHEN** a trace omits effective effort despite a configured value
- **THEN** the comparison marks the setting unverified

### Requirement: AC-03-04 Read Claude Code session evidence

The Claude Code adapter SHALL preserve observed settings, native agent identity and the final usage source without synthesizing missing values.

#### Scenario: Qualified specialist

- **WHEN** the trace identifies the plugin risk reviewer by a qualified name
- **THEN** the record retains the native name and the mapped catalog role

#### Scenario: Missing Claude receipt

- **WHEN** the trace ends before the final usage event
- **THEN** cost remains unknown even if partial stream counters exist

### Requirement: AC-03-05 Verify matched inputs before pairing

The runner SHALL reject mismatched or unverified common inputs from comparable results while preserving the original observations. Every measured session SHALL run with web tools and network access from commands disabled equally in all configurations, leaving only the approved model destination. The frozen manifest SHALL record the network policy used for each measured session, including sessions on public cases. A client that cannot apply it SHALL NOT start a measured session.

#### Scenario: Matched client setups

- **WHEN** only the selected Crew activation differs between reviewed profiles
- **THEN** the common inputs compare equal within that client

#### Scenario: Runtime drift

- **WHEN** the observed root model, effort or permissions differ from the frozen configuration
- **THEN** the affected comparison is incomplete and the mismatch is reported

#### Scenario: Network use during a measured run

- **WHEN** a client uses a web tool or one of its commands reaches a host other than the approved model destination
- **THEN** the attempt is incomplete in every comparison and the report names the network use

### Requirement: AC-03-06 Enforce the private execution boundary

Private startup SHALL require verified isolation and channel permissions before any task content leaves owner-controlled storage.

#### Scenario: Approved test environment

- **WHEN** a simulated policy authorizes the target client and resources
- **THEN** the marked request reaches only its intended input channel and stays out of arguments and shared reports

#### Scenario: Insufficient isolation

- **WHEN** the runner can isolate the home but cannot verify host service or network access
- **THEN** the private launch is held without consuming a started session
