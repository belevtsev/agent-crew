# C09 · Diagnose a machine before installation

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Match `docs/install.md`, `tests/test_doctor.py` and `tests/test_doctor_profiles.py`. The launcher keeps its embedded diagnostic until the first release that includes the native executables.

## Goals / Non-Goals

Provide offline diagnosis from a single file and keep optional native MCP probes separate and bounded. Exclude profile repair, model turns, automatic downloads and claims about an active session. The scope is Codex and Claude Code. Other clients need their own stories.

## Decisions

Use the [C08 catalog contract and representative fixture](../../evaluations-and-failure-prevention/stories/AC-08-07.md) with a read-only profile reader. AC-09-01 owns the first check of actual diagnostic output against the expected records, including an invalid catalog. C12 later verifies the same behavior on every production artifact. Do not call installation, migration, recovery, network or client startup from the default scan.

Keep explicit probes in a separate path. Report known finding codes, redact sensitive data and distinguish an unverified result from a healthy configuration.

## Risks / Trade-offs

A probe may interact with user services. Require explicit selection, limit its duration and stop its process group. Fall back to the local scan when the probe is unavailable.

## Migration Plan

Compare the local scan with established fixture findings before [AC-12-03](../../evaluations-and-failure-prevention/stories/AC-12-03.md) removes the embedded doctor. Once it is removed, treat a missing binary as an actionable local error. Keep the direct executable usable throughout.

## Exit evidence

The downloaded executable works offline before installation. Saved and inline launchers handle a missing binary without fetching it.
