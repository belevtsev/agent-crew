# C13 · Capture corrections and retrieve guidance automatically

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Connect `skills/agent-crew/SKILL.md` and scoped guidance to the installed CLI. C13 depends on C05 and the seven core C12 stories. Exercise both ordinary client distributions with [C12M](../package-integrated-mac-plugin/proposal.md) pending. The coordinator handles handoffs. The helper enforces eligibility and write boundaries.

## Goals / Non-Goals

Help participating Codex and Claude Code sessions recognize a previous mistake, record a new one and continue when learning is unavailable. Keep the coordinator unable to grant consent, approve its own advice or widen a role’s permissions. The scope is Codex and Claude Code. Other clients need their own stories.

## Decisions

Use the existing intake and verification checkpoints. Look up only after the goal and scope are known. Capture minimal observed facts, correlate later corrections and keep expected red tests separate. A read-only request keeps the read-only lookup unless the user forbids it. Trust a separately installed helper only when the current receipt records it.

Use the same explicit project opt-in and approval rules on both clients. Give specialists relevant checks while preserving independent judgment. Write permitted feedback only in enabled, writable sessions. A regression proposal needs a verified repair and unaffected control. It grants no permission to change the checkout. Keep open proposals in the private project store for at most 30 days.

After grading, the evaluator can send sanitized observations to an isolated queue only if the original project is identified, explicitly enabled and permitted to retain that data. Apply [the project draft deadline](../../evaluations-and-failure-prevention/stories/AC-06-05.md) without altering reports or receipts. Verify storage isolation here. [AC-14-03](../../evaluations-and-failure-prevention/stories/AC-14-03.md) owns the later cross-condition replay.

## Risks / Trade-offs

Untrusted advice or a failed helper could interfere with the task. Treat suggestions as evidence to check. Disable capture and lookup independently of ordinary work.

## Migration Plan

Start with a disabled project and simulated events. Exercise opt-in, the first unexpected failure and a later correction. Disable learning and verify that normal work still completes.

## Exit evidence

An offline two-client replay produces one corrected incident, one appropriate suggestion and no write for a read-only task.
