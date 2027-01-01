# Reserve sessions and account for cost

## Purpose

Give operators a durable count of every started session and a reconciled per-client spending record across restarts.

## ADDED Requirements

### Requirement: AC-04-01 Bind approval to a pilot schedule

Launch authority SHALL be tied to the approved pilot, schedule, clients, limits and stage across processes and restarts.

#### Scenario: Same pilot elsewhere

- **WHEN** an operator resumes the approved pilot using a different export directory
- **THEN** the original reservations and remaining allowance still apply

#### Scenario: Plan without authority

- **WHEN** a manifest exists but the requested client or stage has no budget approval
- **THEN** preflight can report the plan and no session can start

### Requirement: AC-04-02 Reserve the last slot once

The runner SHALL reserve a unique launch and its allowance durably before dispatch and reject competing claims that exceed any approved limit. The spending ledger, its backups, sidecar files and their folders SHALL be owned by the operator’s account and accessible only to that account. A wrong owner, looser mode or symbolic link SHALL make the ledger unavailable, so no session starts.

#### Scenario: Concurrent launch requests

- **WHEN** two workers request the last available session
- **THEN** one reservation succeeds and only its worker may dispatch

#### Scenario: Interrupted reservation

- **WHEN** the ledger cannot commit the reservation
- **THEN** no client starts and the error remains visible

#### Scenario: Readiness withdrawn before dispatch

- **WHEN** an approval or readiness assertion becomes invalid after reservation and before the client starts
- **THEN** the worker cannot dispatch, records the hold and releases the reservation only on proof of non-launch

#### Scenario: Ledger is not owner-only

- **WHEN** the ledger, a backup, a sidecar file or its folder has another owner, grants group or other access or is a symbolic link
- **THEN** no reservation is made, no client starts and the problem is reported without repairing it

### Requirement: AC-04-03 Reconcile interrupted attempts

Every started attempt SHALL permanently consume its original slot. Ambiguous dispatch or cost SHALL suspend new starts until reconciled. A cost that cannot be recovered SHALL stay unknown and end the pilot with a partial report. No estimate or budget limit SHALL replace it.

#### Scenario: Timeout with a late receipt

- **WHEN** an attempt times out and its receipt arrives twice after restart
- **THEN** the launch remains counted once with one charge and the timeout retained

#### Scenario: Uncertain dispatch

- **WHEN** a restart finds a reservation with no conclusive launch evidence
- **THEN** the allowance stays held and no automatic retry occurs

#### Scenario: Proven non-launch

- **WHEN** independent evidence shows the client never started
- **THEN** the reservation can be released with an audit entry

#### Scenario: Receipt never arrives

- **WHEN** an attempt reaches its deadline, the client is stopped and the operator confirms that no final usage receipt can be recovered
- **THEN** the attempt stays counted with its timeout and an unknown cost, no new session starts and the pilot ends with a partial report that names the gap

### Requirement: AC-04-04 Price observed Codex threads

A Codex credit estimate SHALL include the root and every observed child exactly once and remain unknown for incomplete or inconsistent usage.

#### Scenario: Two specialists on one model

- **WHEN** a root and two distinct children report valid final usage
- **THEN** all three threads contribute once to a single rounded credit estimate

#### Scenario: Incomplete thread evidence

- **WHEN** one observed child is absent or a token count is inconsistent
- **THEN** the cost is unknown and new starts pause until it is reconciled

### Requirement: AC-04-05 Price the Claude final receipt

A Claude estimate SHALL use its final attributable total once and keep the original unit and cost source.

#### Scenario: Repeated usage observations

- **WHEN** the final total already includes specialist and cache activity
- **THEN** the report uses that total once without adding intermediate observations

#### Scenario: Conflicting final totals

- **WHEN** the same launch has two different final estimates
- **THEN** the amount stays unresolved and further spending pauses

### Requirement: AC-04-06 Stop at the approved boundary

The pilot SHALL stop at each approved checkpoint, require explicit continuation and never start a seventy-third top-level session. Replacements SHALL preserve all earlier results.

#### Scenario: Checkpoint reached

- **WHEN** 12 or 48 sessions have started without approval for the next stage
- **THEN** the next dispatch is refused pending review of observed settings, evidence, cost and remaining budget

#### Scenario: Retry after a timeout

- **WHEN** a replacement is authorized under a revised schedule with a slot left
- **THEN** it consumes a new slot and discloses both the original timeout and the displaced trial

#### Scenario: Absolute ceiling

- **WHEN** the pilot has already started 72 sessions
- **THEN** every new launch is refused even after a restart or output change

#### Scenario: Hard limit unavailable

- **WHEN** a provider cannot enforce a required hard spending ceiling
- **THEN** the runner reports the limitation and withholds the launch
