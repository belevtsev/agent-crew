# F04 · Explain stale views and measure replay costs

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/office-replay-evidence/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

## Context

A Claude pane can keep an old plan on screen after a failed read. Expired links can be ineligible before their rows disappear. The visible history limit also hides the cost of scanning earlier events.

## Goals / Non-Goals

No performance rewrite is assumed. O6 is complete when the measurements, controls and decision are reproducible. Any later optimization requires separate scope.

## Decisions

1. Separate the recording switch from the last frame outcome. Only a matching unchanged token can represent a successful cache hit. A failed frame read is visible, recoverable and independent of the switch state.

2. Use a controlled clock to distinguish eligibility at the expiry boundary from the first successful maintenance pass that removes a row. A status-only probe remains read-only.

3. Use deterministic fixtures and the existing full replay as the reference. Measure growing histories before deciding whether to change storage or replay. Keep overhead and correctness evidence separate.

## Delivery order

- [FIX-O4-01 · Return distinct outcomes for Claude frame reads](../../crew-reliability/stories/FIX-O4-01.md) — ready independently.
- [FIX-O4-02 · Redraw the Claude pane on failure and recovery](../../crew-reliability/stories/FIX-O4-02.md) — after [FIX-O4-01](../../crew-reliability/stories/FIX-O4-01.md).
- [FIX-O5-01 · State when call links expire and when rows disappear](../../crew-reliability/stories/FIX-O5-01.md) — ready independently.
- [FIX-O6-01 · Measure full replay during concurrent recording](../../crew-reliability/stories/FIX-O6-01.md) — after [FIX-O3-02](../../crew-reliability/stories/FIX-O3-02.md).
- [FIX-O6-02 · Decide whether replay needs optimization](../../crew-reliability/stories/FIX-O6-02.md) — after [FIX-O6-01](../../crew-reliability/stories/FIX-O6-01.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

## Risks / Trade-offs

Instrumentation can distort lock timing. Use the same dataset, host and build for compared runs, report warm-up and misses, and keep synthetic inputs out of actual profiles.

## Verification

- [FIX-O4-01](../../crew-reliability/stories/FIX-O4-01.md) — Capture synthetic response shapes and byte counts for first display, unchanged, failed and recovered frames.
- [FIX-O4-02](../../crew-reliability/stories/FIX-O4-02.md) — Retain the rendered line and control sequence for graphics and text-only fixtures with no real session data.
- [FIX-O5-01](../../crew-reliability/stories/FIX-O5-01.md) — Keep the clock sequence, lookup result and row count before expiry, at expiry, after a status read and after maintenance.
- [FIX-O6-01](../../crew-reliability/stories/FIX-O6-01.md) — Publish the method and per-size latency distribution, hook delay, expected and observed event counts, failures, timeouts and allocation data with an idle-reader control.
- [FIX-O6-02](../../crew-reliability/stories/FIX-O6-02.md) — Retain per-cursor equivalence results, reproduction metadata and a written decision with limitations and the next measurement if results are inconclusive.

Use [the verification guide](../../crew-reliability/verification.md) for evidence handling, independent review and release boundaries. [The fresh-install decision](../../crew-reliability/scope.md) governs any older rollout examples.
