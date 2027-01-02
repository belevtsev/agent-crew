# F05 · Verify model costs, test order and reviewer independence

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/evaluation-evidence-integrity/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

## Context

An answer can be factually correct while its reported cost, verification sequence or independence claim is wrong. Each conclusion needs its own observable evidence.

## Goals / Non-Goals

Use synthetic client events for Codex and Claude Code. Root cost attribution applies to Codex. Correctness checks can finish without pricing. No live sessions, provider credentials or retrospective conversion of old reports are required.

## Decisions

1. Use recorded usage deltas and stable role identifiers. Selection in a database is an expected value, while a usage-bearing observation is evidence. Absence and contradiction must be visible separately from a known zero.

2. The main and supplemental reports have separate schema owners. Version each changed producer and its allowlist, packer and independent validator together. Use a shared set of fixture facts and distinct verdict calculations. A saved pass flag is insufficient.

3. Use comparable command boundaries and actor identities for the same candidate. Inability to compare two clocks leaves order unverified. Store counts, event positions and digests. Exclude command bodies, raw responses, prompts and hidden reasoning.

4. Keep task participation across revisions. Only the intended worker may continue a repair under the existing policy. Preserve the separately scoped Standard verification and review exception.

## Delivery order

- [FIX-E1-01 · Retain the model behind coordinator token increases](../../crew-reliability/stories/FIX-E1-01.md) — ready independently.
- [FIX-E1-02 · Withhold savings on ambiguous root evidence](../../crew-reliability/stories/FIX-E1-02.md) — after [FIX-E1-01](../../crew-reliability/stories/FIX-E1-01.md).
- [FIX-E2-01 · Capture both verification commands and observed counts](../../crew-reliability/stories/FIX-E2-01.md) — ready independently.
- [FIX-E2-02 · Require verifier completion before coordinator execution](../../crew-reliability/stories/FIX-E2-02.md) — after [FIX-E2-01](../../crew-reliability/stories/FIX-E2-01.md).
- [FIX-E3-01 · Reject previous reviewers at dispatch across revisions](../../crew-reliability/stories/FIX-E3-01.md) — ready independently.
- [FIX-E3-02 · Make all scoring paths agree on reviewer identity](../../crew-reliability/stories/FIX-E3-02.md) — after [FIX-E3-01](../../crew-reliability/stories/FIX-E3-01.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

## Risks / Trade-offs

Partial schema deployment could reject every new report. Stage internal parsers with fixtures first and switch each producer and its consumers together once they agree.

## Verification

- [FIX-E1-01](../../crew-reliability/stories/FIX-E1-01.md) — Keep a synthetic thread database and rollout matrix with known token deltas, expected model observations and the ambiguity reason.
- [FIX-E1-02](../../crew-reliability/stories/FIX-E1-02.md) — Keep matching and conflicting reports before and after serialization, recalculated fixed-rate rows and the reasons any result was withheld.
- [FIX-E2-01](../../crew-reliability/stories/FIX-E2-01.md) — Retain one normalized trace per client for a complete run, a missing count and incomparable clocks, identifying each actor and candidate.
- [FIX-E2-02](../../crew-reliability/stories/FIX-E2-02.md) — Retain a verdict table across both clients, both validation paths and a round trip through the report envelope with altered fields.
- [FIX-E3-01](../../crew-reliability/stories/FIX-E3-01.md) — Retain task histories with actor IDs, launch IDs, ordered decisions and expected rejection reasons across two revisions. Verify that the rejected actor adds no second accepted launch and the original record remains intact.
- [FIX-E3-02](../../crew-reliability/stories/FIX-E3-02.md) — Keep the three-column verdict comparison, negative mutations and a valid fresh-review control.

Use [the verification guide](../../crew-reliability/verification.md) for evidence handling, independent review and release boundaries. [The fresh-install decision](../../crew-reliability/scope.md) governs any older rollout examples.
