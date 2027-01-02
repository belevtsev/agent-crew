# Require current authority for recording and deletion

## Purpose

An old cleanup request can coincide with a new generation, a different account home or an in-flight profile change. Each has a different owner and a different recovery action.

## ADDED Requirements

### Requirement: FIX-O2-01 Verify the storage home before claiming deletion

The service SHALL prove that the selected directory is the account recording location before deletion, cleanup retry or a confirmed Off result.

#### Scenario: FIX-O2-01 Different home

- **WHEN** the account has a recording and job in A and the process uses a different empty home B
- **THEN** status and deletion cannot claim confirmed Off, both roots and the job remain unchanged and the operator receives home-mismatch guidance

#### Scenario: FIX-O2-01 Equivalent spelling

- **WHEN** the selected path and the trusted account path denote the same allowed directory under different spellings
- **THEN** the identity check recognizes the same physical home without weakening path checks and explicit deletion can complete

#### Scenario: FIX-O2-01 Account lookup unavailable

- **WHEN** the account directory cannot be identified
- **THEN** the service gives an unconfirmed result without creating a replacement profile or silently choosing another path

### Requirement: FIX-O2-02 Surface unconfirmed cleanup in every control

The CLI, MCP status and both office controls SHALL reserve deletion success for a verified result covering the correct home, client data and cleanup job.

#### Scenario: FIX-O2-02 Misleading empty location

- **WHEN** the helper runs by absolute path from the wrong home with a deletion request
- **THEN** the CLI returns failure, native responses leave cleanup unconfirmed and neither office displays a deletion success message

#### Scenario: FIX-O2-02 Verified stop

- **WHEN** an explicit stop removes only the chosen client’s recordings and confirms removal of its job in the verified home
- **THEN** all surfaces agree on Off, the other client is unchanged and retry is harmless

#### Scenario: FIX-O2-02 Cleanup still pending

- **WHEN** recordings are gone but removing the scheduled job has not been verified
- **THEN** controls retain the pending state and offer the appropriate recovery action

### Requirement: FIX-O1-01 Distinguish a stop decision from a recoverable activation

Retrying cleanup SHALL require durable evidence of a stop decision for the affected client and generation before deleting any recording.

#### Scenario: FIX-O1-01 Active evidence without a stop

- **WHEN** the journal is missing while the active record, reserve and a saved session agree
- **THEN** retry leaves the data and job untouched, reports uncertainty and requires an explicit deletion decision

#### Scenario: FIX-O1-01 Recorded stop

- **WHEN** cleanup was explicitly authorized for the current generation and removal was interrupted
- **THEN** the caller can finish exactly the pending stop without fresh consent for the same operation

#### Scenario: FIX-O1-01 Empty interrupted setup

- **WHEN** setup left only a verified unused reservation and no active or retained recording
- **THEN** the empty setup can be reconciled without manufacturing consent to remove any future generation

### Requirement: FIX-O1-02 Keep a stale retry from deleting newer recordings

Cleanup retries SHALL recheck the pending operation under the switch lock, refuse a different generation and keep explicit deletion separate from retry.

#### Scenario: FIX-O1-02 Old window after reactivation

- **WHEN** an old retry arrives after a new generation records a session and loses its journal
- **THEN** the new recording, activation and job survive and the stale action cannot start a stop

#### Scenario: FIX-O1-02 Failure after local deletion

- **WHEN** a confirmed stop deletes locally but the job manager fails and is then available
- **THEN** retry finishes only that pending cleanup, reports the result and a second retry has no additional effect

#### Scenario: FIX-O1-02 Fresh explicit decision

- **WHEN** an owner explicitly confirms deletion of the verified current client after an ambiguous retry
- **THEN** only that client is cleared and success waits for job removal

### Requirement: FIX-O3-01 Give each recording handover a distinct identity

The service SHALL distinguish each authorized profile binding even when the recording generation is reused or the original profile returns.

#### Scenario: FIX-O3-01 Profile switch and return

- **WHEN** an owner resumes from A to B and later from B back to A
- **THEN** three binding identities are distinguishable, only the latest profile can record and previously saved sessions remain available to the authorized owner

#### Scenario: FIX-O3-01 Failed handover

- **WHEN** saving a replacement binding fails
- **THEN** no half-published profile is authorized and the original state remains recoverable without deleting recordings

### Requirement: FIX-O3-02 Recheck consent when committing delayed events

Every recording mutation SHALL verify its captured binding and generation against the current decision atomically with the write, including enrollment and plan confirmations.

#### Scenario: FIX-O3-02 Suspended hook

- **WHEN** A passes admission, waits for input and delivers activity after B takes over
- **THEN** the delayed event does not change stored activity, title, plan revision, retention or cursor and B’s new event can commit

#### Scenario: FIX-O3-02 Return to the first profile

- **WHEN** a plan or enrollment receipt issued under the first A binding arrives after A to B to A
- **THEN** the old receipt has no write effect while a fresh receipt for the newest A binding works

#### Scenario: FIX-O3-02 Disabled or stalled input

- **WHEN** recording is disabled or a previously admitted hook stalls while the owner switches profiles
- **THEN** disabled hooks do not decode the payload and a stalled read never prevents the switch or a subsequent authorized write
