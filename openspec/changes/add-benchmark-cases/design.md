# C02 · Curate independent benchmark cases

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Start with `tools/live_cases.py` as a source of behaviors. Use neutral requests and new fixture identities. Public and private task owners control the right to use their inputs.

## Goals / Non-Goals

Let maintainers reproduce a task from an identified source and check the grader before results enter a comparison. Keep solution trees and grading instructions out of the visible case. No private task is selected by this plan.

## Decisions

Use a versioned case manifest and separate protected controls. Group every variant of an issue into one family before splitting tuning from measurement. Reserve the worked count and order examples for calibration. Write the measured Standard and Critical cases as separate families. Fresh numbers or wording never turn those examples into independent measurement families. Validate the grader on labeled controls separately from checking that a frozen measurement fixture works.

Freeze allowed source paths and test permissions separately. Name permitted additions and explicitly editable locations. Never let a broad source directory authorize test edits or a test permission override a protected check. Record the original assertions and unaffected controls so each configuration faces the same expectations. State the allowed paths and test locations in the visible request, in the same words for every configuration. They are part of the task, not grading instructions.

Validate a known failure, an independent correct solution and a plausible bad repair. Use blinded human labels for judgment calls. Keep private records entirely outside Git and public CI.

## Risks / Trade-offs

A placeholder can make a suite look complete. Keep unavailable cases visible as gaps, withdraw questionable families and regenerate the manifest before scheduling.

## Migration Plan

Admit synthetic cases first, then verified public snapshots. Validate private registration with an artificial local fixture. Require real clearance before a private task can replace that fixture in a pilot.

## Exit evidence

The case register shows eligible sources, risk, control results, split and outstanding clearances without revealing protected material.
