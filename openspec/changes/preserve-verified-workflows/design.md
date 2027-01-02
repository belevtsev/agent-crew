# F07 · Align Git checks, routing and review instructions

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/workflow-review-integrity/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

## Context

Local verification can see a runnable script that Git will not reproduce. A caller’s Git settings can also hide a required map. Evidence-only audits need an independent challenge even when no patch exists.

## Goals / Non-Goals

Include both Git workflows, the routing helper and both reviewer roles. The existing requirement to justify changed instructions and check generated client outputs applies.

## Decisions

1. Confirm the owner-executable bit of each selected regular file against the authoritative index entry or tree alongside the existing byte comparison. Do not change the real index or file permissions during checks.

2. Use a child-process environment for Git matching rules. Keep explicit resolver patterns, repository scope and trusted-base checks independent of caller pathspec preferences.

3. Make evidence review an explicit assignment with records and controls. Keep the patch requirement for code changes. The distinction concerns the evidence to inspect, so the published role text and the behavioral fixture must agree.

## Delivery order

- [FIX-W1-01 · Compare executable modes when capturing a candidate](../../crew-reliability/stories/FIX-W1-01.md) — ready independently.
- [FIX-W1-02 · Detect mode drift through final readback](../../crew-reliability/stories/FIX-W1-02.md) — after [FIX-W1-01](../../crew-reliability/stories/FIX-W1-01.md).
- [FIX-W2-01 · Isolate route matching from inherited Git options](../../crew-reliability/stories/FIX-W2-01.md) — ready independently.
- [FIX-W3-01 · Reproduce the audit and change-review distinction](../../crew-reliability/stories/FIX-W3-01.md) — ready independently.
- [FIX-W3-02 · Publish consistent instructions for both review modes](../../crew-reliability/stories/FIX-W3-02.md) — after [FIX-W3-01](../../crew-reliability/stories/FIX-W3-01.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

## Risks / Trade-offs

A permissive audit exception must never allow a missing patch to be treated as an audit. An unrepresentable file mode or uncertain route holds the affected step.

## Verification

- [FIX-W1-01](../../crew-reliability/stories/FIX-W1-01.md) — Keep index and tree mode snapshots and before and after worktree fingerprints for direct and isolated paths.
- [FIX-W1-02](../../crew-reliability/stories/FIX-W1-02.md) — Keep fixture commit, tree and clean-checkout mode readbacks for both file-mode settings. Restrict commit exercises to generated disposable repositories.
- [FIX-W2-01](../../crew-reliability/stories/FIX-W2-01.md) — Capture the resolver exit, diagnostic and parent environment under both filesystem case modes. Identify any unavailable filesystem coverage explicitly.
- [FIX-W3-01](../../crew-reliability/stories/FIX-W3-01.md) — Retain fixture prompts, source facts, expected decisions and negative examples, with any local rule or session override recorded. No inference is needed to validate the fixture.
- [FIX-W3-02](../../crew-reliability/stories/FIX-W3-02.md) — Retain generated-text comparison, required wording checks and the offline case results. Report client behavior separately if it has not been observed.

Use [the verification guide](../../crew-reliability/verification.md) for evidence handling, independent review and release boundaries. [The fresh-install decision](../../crew-reliability/scope.md) governs any older rollout examples.
