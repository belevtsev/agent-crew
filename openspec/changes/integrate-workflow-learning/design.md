# C13 · Capture corrections and retrieve guidance automatically

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Connect `skills/agent-crew/SKILL.md` and scoped guidance to the installed CLI. The coordinator handles handoffs. The helper enforces eligibility and write boundaries.

## Goals / Non-Goals

Help participating Codex and Claude Code sessions recognize a previous mistake, record a new one and continue when learning is unavailable. Keep the coordinator unable to grant consent, approve its own advice or widen a role’s permissions.

## Decisions

Use the existing intake and verification checkpoints. Look up only after the goal and scope are known. Capture minimal observed facts, correlate later corrections and keep expected red tests separate.

Use the same approval rules on both clients. Evaluation drafts flow to a segregated queue outside the scored workspace. Give specialists relevant checks while preserving independent judgment.

## Risks / Trade-offs

Untrusted advice or a failed helper could interfere with the task. Treat suggestions as evidence to check. Disable capture and lookup independently of ordinary work.

## Migration Plan

Start with a disabled project and simulated events. Exercise opt-in, the first unexpected failure and a later correction. Disable learning and verify that normal work still completes.

## Exit evidence

An offline two-client replay produces one corrected incident, one appropriate suggestion and no write for a read-only task.
