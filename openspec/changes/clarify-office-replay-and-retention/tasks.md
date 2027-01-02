# F04 · Explain stale views and measure replay costs

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/office-replay-evidence/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

Findings · [O4](../../crew-reliability/findings.md#o4), [O5](../../crew-reliability/findings.md#o5), [O6](../../crew-reliability/findings.md#o6)
Review · Complex · Proposed lead `coder_pro`

## Prerequisites

- [FIX-O6-01](../../crew-reliability/stories/FIX-O6-01.md) needs [FIX-O3-02](../../crew-reliability/stories/FIX-O3-02.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

Each pair covers one story. Start with the failing control or record why a characterization or measurement is appropriate. Keep both tasks open until the [required evidence and review](../../crew-reliability/verification.md) exist.

## 1. FIX-O4-01 Return distinct outcomes for Claude frame reads

[Story](../../crew-reliability/stories/FIX-O4-01.md) · [Acceptance](specs/office-replay-evidence/spec.md#requirement-fix-o4-01-return-distinct-outcomes-for-claude-frame-reads) · P2 · Depends on no earlier story

- [ ] 1.1 Preserve switch status separately from the render result. Emit a bounded failure reason when listing, reading or rendering fails. Keep unchanged responses small.
- [ ] 1.2 Capture synthetic response shapes and byte counts for first display, unchanged, failed and recovered frames.

## 2. FIX-O4-02 Redraw the Claude pane on failure and recovery

[Story](../../crew-reliability/stories/FIX-O4-02.md) · [Acceptance](specs/office-replay-evidence/spec.md#requirement-fix-o4-02-redraw-the-claude-pane-on-failure-and-recovery) · P2 · Depends on [FIX-O4-01](../../crew-reliability/stories/FIX-O4-01.md)

- [ ] 2.1 Make read outcome part of the redraw decision. Keep cache reuse for confirmed unchanged reads only. Prevent late responses from restoring a deleted view and keep controls operable in short panes.
- [ ] 2.2 Retain the rendered line and control sequence for graphics and text-only fixtures with no real session data.

## 3. FIX-O5-01 State when call links expire and when rows disappear

[Story](../../crew-reliability/stories/FIX-O5-01.md) · [Acceptance](specs/office-replay-evidence/spec.md#requirement-fix-o5-01-state-when-call-links-expire-and-when-rows-disappear) · P3 · Depends on no earlier story

- [ ] 3.1 Prove the boundary with a fake clock. Preserve read-only inspection, describe maintenance-capable operations and hourly cleanup accurately, and distinguish call links from the 30-day recording policy.
- [ ] 3.2 Keep the clock sequence, lookup result and row count before expiry, at expiry, after a status read and after maintenance.

## 4. FIX-O6-01 Measure full replay during concurrent recording

[Story](../../crew-reliability/stories/FIX-O6-01.md) · [Acceptance](specs/office-replay-evidence/spec.md#requirement-fix-o6-01-measure-full-replay-during-concurrent-recording) · P3 · Depends on [FIX-O3-02](../../crew-reliability/stories/FIX-O3-02.md)

- [ ] 4.1 Record a fixed seed, build, host, sample count, warm-up, event mix and reader and writer schedules. Measure lock wait and hold separately from response size, latency, peak memory and allocations.
- [ ] 4.2 Publish the method and per-size latency distribution, hook delay, expected and observed event counts, failures, timeouts and allocation data with an idle-reader control.

## 5. FIX-O6-02 Decide whether replay needs optimization

[Story](../../crew-reliability/stories/FIX-O6-02.md) · [Acceptance](specs/office-replay-evidence/spec.md#requirement-fix-o6-02-decide-whether-replay-needs-optimization) · P3 · Depends on [FIX-O6-01](../../crew-reliability/stories/FIX-O6-01.md)

- [ ] 5.1 Compare sampled positions, including hidden events, terminal states and truncation boundaries. Record any correctness discrepancy separately from the performance decision. Propose a separate change only if supported by data.
- [ ] 5.2 Retain per-cursor equivalence results, reproduction metadata and a written decision with limitations and the next measurement if results are inconclusive.
