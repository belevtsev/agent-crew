# F03 · Require current authority for recording and deletion

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/office-recording-ownership/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

## Context

An old cleanup request can coincide with a new generation, a different account home or an in-flight profile change. Each has a different owner and a different recovery action.

## Goals / Non-Goals

Apply to the Codex and Claude Code recording services, the CLI helper, native tools and both controls. Recording remains off on a fresh installation. The integrated Mac release alone needs external qualification of the ZIP.

## Decisions

1. Resolve the storage location once and compare physical identity with the account home before destructive work or reporting a verified off state. A mismatch needs operator action. Do not redirect deletion automatically.

2. An explicit stop records deletion authority for one client and one generation. A cleanup retry only consumes an existing decision. The generation number and a revocation reserve identify state but do not prove that deletion was requested.

3. Track an installation binding revision independently of the recording generation. Capture that revision at admission and compare it again under the same synchronization boundary as the write. Invalidate work on every profile transition, including a return to the first profile.

4. Keep reads from a hook stream and calls to macOS outside the database lock. Define a single lock order for switching, state validation and storage. Cancelled operations must release their locks without losing retirement evidence.

## Delivery order

- [FIX-O2-01 · Verify the storage home before claiming deletion](../../crew-reliability/stories/FIX-O2-01.md) — ready independently.
- [FIX-O2-02 · Surface unconfirmed cleanup in every control](../../crew-reliability/stories/FIX-O2-02.md) — after [FIX-O2-01](../../crew-reliability/stories/FIX-O2-01.md).
- [FIX-O1-01 · Distinguish a stop decision from a recoverable activation](../../crew-reliability/stories/FIX-O1-01.md) — after [FIX-O2-01](../../crew-reliability/stories/FIX-O2-01.md).
- [FIX-O1-02 · Keep a stale retry from deleting newer recordings](../../crew-reliability/stories/FIX-O1-02.md) — after [FIX-O1-01](../../crew-reliability/stories/FIX-O1-01.md), [FIX-O2-02](../../crew-reliability/stories/FIX-O2-02.md).
- [FIX-O3-01 · Give each recording handover a distinct identity](../../crew-reliability/stories/FIX-O3-01.md) — ready independently.
- [FIX-O3-02 · Recheck consent when committing delayed events](../../crew-reliability/stories/FIX-O3-02.md) — after [FIX-O3-01](../../crew-reliability/stories/FIX-O3-01.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

## Risks / Trade-offs

Misidentifying a directory or recording generation can cause irreversible loss. Preserve state on doubt. A stuck scheduler or partial cleanup must remain visible and retryable.

## Verification

- [FIX-O2-01](../../crew-reliability/stories/FIX-O2-01.md) — Save a service result and both directory inventories using two distinct synthetic homes and a fake scheduler for each client.
- [FIX-O2-02](../../crew-reliability/stories/FIX-O2-02.md) — Capture CLI exit, native status fields, Codex and Claude messages for each result without displaying recorded titles.
- [FIX-O1-01](../../crew-reliability/stories/FIX-O1-01.md) — Retain the state table, error codes and before and after recording and scheduler inventories using only simulated records.
- [FIX-O1-02](../../crew-reliability/stories/FIX-O1-02.md) — Capture the generation transition, retry results, session counts and job calls through two attempts for both clients. Keep any separate native scheduler result or explicit unverified status with the affected visualizer revision.
- [FIX-O3-01](../../crew-reliability/stories/FIX-O3-01.md) — Record the sequence of binding identities, state transitions and session inventory without exposing raw home paths.
- [FIX-O3-02](../../crew-reliability/stories/FIX-O3-02.md) — Keep blocking-reader and receipt traces, before and after cursor, plan revision, session count and race-check results for A to B and A to B to A.

Use [the verification guide](../../crew-reliability/verification.md) for evidence handling, independent review and release boundaries. [The fresh-install decision](../../crew-reliability/scope.md) governs any older rollout examples.
