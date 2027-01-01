# C04 · Reserve sessions and account for cost

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Preserve the accounting examples in `tools/accounting.py` and checkpoint behavior in `tools/report_output.py`. Output directories are disposable.

## Goals / Non-Goals

Give operators a durable count of every started session and a reconciled per-client spending record across restarts. Keep reporting and the learning database separate. No reservation or planning action grants permission to spend.

## Decisions

Use a dedicated SQLite ledger keyed by pilot, schedule version, slot and launch ID. For pilot starts, check a current readiness decision and separate stage approval against that identity. C04 exercises this contract with simulated decisions. Real pilot dispatch stays closed until [AC-14-07](../../evaluations-and-failure-prevention/stories/AC-14-07.md) supplies the evidence. Reserve under a short transaction before spawning. Reconcile ambiguous dispatches explicitly. If a cost cannot be recovered, keep it unknown and end the pilot with a partial report.

Keep the ledger, its backups, sidecar files and folders owner-only, with the same owner, mode and symbolic link checks as the [lesson store](../store-project-lessons/design.md#decisions). A failed check stops dispatch.

Stage approval is an owner confirmation. An agent running as the same operating system user is outside its protection boundary.

Use exact arithmetic, a pinned price table and monotonic elapsed time. Keep Codex credits separate from estimated Claude API dollars. Treat provider enforcement separately from local launch controls.

## Risks / Trade-offs

A killed process can leave a reservation unresolved. Stop further launches, reconcile receipts and rebuild exports from the ledger without erasing the original attempt.

## Migration Plan

Use a temporary ledger with a fake clock and provider. Simulate crashes before and after dispatch. Verify recovery on a separate process before routing a launch through it.

## Exit evidence

Two simulated workers cannot cross a checkpoint or overspend a reservation. Crash recovery keeps both the charge and the original slot visible.
