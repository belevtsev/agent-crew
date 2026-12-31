# C14 · Test whether retrieval prevents repeat mistakes

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Use only the last 24 proposed launch slots. The first 48 and historical suites remain isolated from all lesson data.

## Goals / Non-Goals

Compare no guidance, supplied guidance and automatic lookup on the same candidate with controlled access to a frozen collection. Use secondary metrics to diagnose receipt and application. Six task families cannot establish general reliability.

## Decisions

Freeze eligible versions before the pilot. The direct and automatic conditions draw from the same approved collection. Only the automatic condition can invoke a restricted lookup.

Separate request, selection, verified delivery and observed use. Test an applicable case and a near miss. Evaluate recurrence and harm independently of final task success.

## Risks / Trade-offs

A client may lack sufficiently narrow permissions or observable delivery. Report the gap and hold the affected trial. Withdrawn guidance invalidates affected future runs even if frozen.

## Migration Plan

Construct the frozen corpus before stage one. Rehearse all three conditions offline before requesting stage three. Stop on contamination and keep partial evidence for diagnosis.

## Exit evidence

Stub clients and the actual lookup helper demonstrate both controls, successful retrieval, abstention and an unverified delivery without spending quota.
