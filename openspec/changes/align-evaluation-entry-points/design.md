# F06 · Stop invalid evaluation runs before further spending

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/evaluation-run-admission/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

## Context

The main runner can accept a read-only roster that the independent checker refuses. Repeated case names can also fail after a launch. Standalone output has a different purpose from evidence tied to a reviewed source revision.

## Goals / Non-Goals

All proposed checks use stubs, synthetic reports and disabled model access. Coherent offline evidence is a prerequisite for relying on future comparisons. It never authorizes spending.

## Decisions

1. Keep one declarative role policy per client and case. Both scorers should evaluate the roles they actually observed. A successful answer cannot waive a routing restriction.

2. Check known arguments before creating files or starting a process. The paired collector owns transitions between suites and final evidence publication. A failed attempt stays available for reconciliation.

3. The paired collector binds a full source revision and evidence digest. The standalone runner remains available for development with an explicitly unqualified identity.

## Delivery order

- [FIX-E4-01 · Align read-only role rules across both scorers](../../crew-reliability/stories/FIX-E4-01.md) — ready independently.
- [FIX-E4-02 · Stop collection before an invalid follow-on suite](../../crew-reliability/stories/FIX-E4-02.md) — after [FIX-E4-01](../../crew-reliability/stories/FIX-E4-01.md).
- [FIX-E5-01 · Reject duplicate case names before reservation](../../crew-reliability/stories/FIX-E5-01.md) — ready independently.
- [FIX-E6-01 · Explain which reports qualify for evidence checks](../../crew-reliability/stories/FIX-E6-01.md) — ready independently.
- [FIX-E4-03 · Reconcile saved and live comparison evidence offline](../../crew-reliability/stories/FIX-E4-03.md) — after [FIX-E1-02](../../crew-reliability/stories/FIX-E1-02.md), [FIX-E2-02](../../crew-reliability/stories/FIX-E2-02.md), [FIX-E3-02](../../crew-reliability/stories/FIX-E3-02.md), [FIX-E4-02](../../crew-reliability/stories/FIX-E4-02.md), [FIX-E5-01](../../crew-reliability/stories/FIX-E5-01.md), [FIX-E6-01](../../crew-reliability/stories/FIX-E6-01.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

## Risks / Trade-offs

Failure after the first suite must not erase recorded cost or publish a complete pair. Test partial output and retry identity separately from case correctness.

## Verification

- [FIX-E4-01](../../crew-reliability/stories/FIX-E4-01.md) — Keep a client-by-case table showing the observed roster, live verdict and checker verdict with a correct answer and unchanged checkout in every negative case.
- [FIX-E4-02](../../crew-reliability/stories/FIX-E4-02.md) — Record stub launch counts, attempt files, checkpoint identities and publication state for main failure, partial second-suite failure and clean success.
- [FIX-E5-01](../../crew-reliability/stories/FIX-E5-01.md) — Keep parser results, output-directory snapshots and launch counters with inference and client binaries stubbed.
- [FIX-E6-01](../../crew-reliability/stories/FIX-E6-01.md) — Retain help output, a paired synthetic control and refusals for missing or mismatched producer identity. Use no real report or paid session.
- [FIX-E4-03](../../crew-reliability/stories/FIX-E4-03.md) — Keep a revision-bound discrepancy matrix with fixture IDs, live and saved verdicts, launch counters, price eligibility and retained failure receipts.

Use [the verification guide](../../crew-reliability/verification.md) for evidence handling, independent review and release boundaries. [The fresh-install decision](../../crew-reliability/scope.md) governs any older rollout examples.
