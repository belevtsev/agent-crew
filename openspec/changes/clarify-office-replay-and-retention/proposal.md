# F04 · Explain stale views and measure replay costs

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/office-replay-evidence/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

Findings · [O4](../../crew-reliability/findings.md#o4), [O5](../../crew-reliability/findings.md#o5), [O6](../../crew-reliability/findings.md#o6)
Review · Complex · Proposed lead `coder_pro`

## Why

A Claude pane can keep an old plan on screen after a failed read. Expired links can be ineligible before their rows disappear. The visible history limit also hides the cost of scanning earlier events.

## What Changes

- [FIX-O4-01 · Return distinct outcomes for Claude frame reads](../../crew-reliability/stories/FIX-O4-01.md).
- [FIX-O4-02 · Redraw the Claude pane on failure and recovery](../../crew-reliability/stories/FIX-O4-02.md).
- [FIX-O5-01 · State when call links expire and when rows disappear](../../crew-reliability/stories/FIX-O5-01.md).
- [FIX-O6-01 · Measure full replay during concurrent recording](../../crew-reliability/stories/FIX-O6-01.md).
- [FIX-O6-02 · Decide whether replay needs optimization](../../crew-reliability/stories/FIX-O6-02.md).

## Capabilities

### New Capabilities

- `office-replay-evidence`: No performance rewrite is assumed. O6 is complete when the measurements, controls and decision are reproducible. Any later optimization requires separate scope.

## Impact

Instrumentation can distort lock timing. Use the same dataset, host and build for compared runs, report warm-up and misses, and keep synthetic inputs out of actual profiles.

### Dependencies

- [FIX-O6-01](../../crew-reliability/stories/FIX-O6-01.md) needs [FIX-O3-02](../../crew-reliability/stories/FIX-O3-02.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

[Scope decisions](../../crew-reliability/scope.md) · [Verification and release decisions](../../crew-reliability/verification.md)
