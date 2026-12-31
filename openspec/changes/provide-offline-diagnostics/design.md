# C09 · Diagnose a machine before installation

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Match `docs/install.md`, `tests/test_doctor.py` and `tests/test_doctor_profiles.py`. The launcher alone loses its embedded diagnostic on a machine without a local executable.

## Goals / Non-Goals

Provide offline diagnosis from a single file and keep optional native MCP probes separate and bounded. Exclude profile repair, model turns, automatic downloads and claims about an active session.

## Decisions

Use the [C08 catalog contract and representative fixture](../../evaluations-and-failure-prevention/stories/AC-08-07.md) with a read-only profile reader. AC-09-01 owns the first check of actual diagnostic output against the expected records, including an invalid catalog. C12 later verifies the same behavior on every production artifact. Do not call installation, migration, recovery, network or client startup from the default scan.

Keep explicit probes in a separate path. Report known finding codes, redact sensitive data and distinguish an unverified result from a healthy configuration.

## Risks / Trade-offs

A probe may interact with user services. Require explicit selection, limit its duration and stop its process group. Fall back to the local scan when the probe is unavailable.

## Migration Plan

Compare the local scan with established fixture findings before replacing shell help. Treat a missing binary as an actionable local error and keep the direct executable usable.

## Exit evidence

The downloaded executable works offline before installation. Saved and inline launchers handle a missing binary without fetching it.
