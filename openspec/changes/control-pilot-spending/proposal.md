# C04 · Reserve sessions and account for cost

[Roadmap](../../evaluations-and-failure-prevention/README.md) · [Design](design.md) · [Acceptance](specs/pilot-accounting/spec.md) · [Checklist](tasks.md)

## Why

A crash, retry or second process could exceed the pilot budget or make a failed session disappear.

## What Changes

- [Bind approval to a pilot schedule](../../evaluations-and-failure-prevention/stories/AC-04-01.md).
- [Reserve the last slot once](../../evaluations-and-failure-prevention/stories/AC-04-02.md).
- [Reconcile interrupted attempts](../../evaluations-and-failure-prevention/stories/AC-04-03.md).
- [Price observed Codex threads](../../evaluations-and-failure-prevention/stories/AC-04-04.md).
- [Price the Claude final receipt](../../evaluations-and-failure-prevention/stories/AC-04-05.md).
- [Stop at the approved boundary](../../evaluations-and-failure-prevention/stories/AC-04-06.md).

## Capabilities

### New Capabilities

- `pilot-accounting`: Give operators a durable count of every started session and a reconciled per-client spending record across restarts.

## Impact

Preserve the accounting examples in `tools/accounting.py` and checkpoint behavior in `tools/report_output.py`. Output directories are disposable.

Milestone 2 · Depends on [C01](../add-outcome-scoring/proposal.md) · Proposed lead `coder_pro` · Review level Critical

Two simulated workers cannot cross a checkpoint or overspend a reservation. Crash recovery keeps both the charge and the original slot visible.
