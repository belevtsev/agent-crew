# F03 · Require current authority for recording and deletion

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/office-recording-ownership/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

Findings · [O2](../../crew-reliability/findings.md#o2), [O1](../../crew-reliability/findings.md#o1), [O3](../../crew-reliability/findings.md#o3)
Review · Critical · Proposed lead `coder_pro`

## Prerequisites

No other change supplies a prerequisite.

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

Each pair covers one story. Start with the failing control or record why a characterization or measurement is appropriate. Keep both tasks open until the [required evidence and review](../../crew-reliability/verification.md) exist.

## 1. FIX-O2-01 Verify the storage home before claiming deletion

[Story](../../crew-reliability/stories/FIX-O2-01.md) · [Acceptance](specs/office-recording-ownership/spec.md#requirement-fix-o2-01-verify-the-storage-home-before-claiming-deletion) · P1 · Depends on no earlier story

- [ ] 1.1 Inject account home lookup for tests and compare directory identities before the empty-root shortcut. Handle an unavailable lookup without retargeting either the recording store or scheduled job.
- [ ] 1.2 Save a service result and both directory inventories using two distinct synthetic homes and a fake scheduler for each client.

## 2. FIX-O2-02 Surface unconfirmed cleanup in every control

[Story](../../crew-reliability/stories/FIX-O2-02.md) · [Acceptance](specs/office-recording-ownership/spec.md#requirement-fix-o2-02-surface-unconfirmed-cleanup-in-every-control) · P1 · Depends on [FIX-O2-01](../../crew-reliability/stories/FIX-O2-01.md)

- [ ] 2.1 Map home mismatch, incomplete job cleanup and unknown results to actionable wording. Correct the guide’s alternate-home statement. Retain explicit deletion confirmation and keep the other client independent.
- [ ] 2.2 Capture CLI exit, native status fields, Codex and Claude messages for each result without displaying recorded titles.

## 3. FIX-O1-01 Distinguish a stop decision from a recoverable activation

[Story](../../crew-reliability/stories/FIX-O1-01.md) · [Acceptance](specs/office-recording-ownership/spec.md#requirement-fix-o1-01-distinguish-a-stop-decision-from-a-recoverable-activation) · P1 · Depends on [FIX-O2-01](../../crew-reliability/stories/FIX-O2-01.md)

- [ ] 3.1 Classify intact stopping state, proven revocation, an active generation with a missing journal and genuinely empty interrupted setup separately. Keep explicit deletion available for recoverable damaged state.
- [ ] 3.2 Retain the state table, error codes and before and after recording and scheduler inventories using only simulated records.

## 4. FIX-O1-02 Keep a stale retry from deleting newer recordings

[Story](../../crew-reliability/stories/FIX-O1-02.md) · [Acceptance](specs/office-recording-ownership/spec.md#requirement-fix-o1-02-keep-a-stale-retry-from-deleting-newer-recordings) · P1 · Depends on [FIX-O1-01](../../crew-reliability/stories/FIX-O1-01.md), [FIX-O2-02](../../crew-reliability/stories/FIX-O2-02.md)

- [ ] 4.1 Carry or resolve the durable stop identity at the mutation boundary. Exercise stale controls against the service, the Codex tool and the Claude pane, including damaged lifecycle state.
- [ ] 4.2 Capture the generation transition, retry results, session counts and job calls through two attempts for both clients. Keep any separate native scheduler result or explicit unverified status with the affected visualizer revision.

## 5. FIX-O3-01 Give each recording handover a distinct identity

[Story](../../crew-reliability/stories/FIX-O3-01.md) · [Acceptance](specs/office-recording-ownership/spec.md#requirement-fix-o3-01-give-each-recording-handover-a-distinct-identity) · P1 · Depends on no earlier story

- [ ] 5.1 Choose a binding revision tied to the client, installation and profile. Change it on handover and make its publication atomic with the switch. Keep existing recordings and the retention deadline intact.
- [ ] 5.2 Record the sequence of binding identities, state transitions and session inventory without exposing raw home paths.

## 6. FIX-O3-02 Recheck consent when committing delayed events

[Story](../../crew-reliability/stories/FIX-O3-02.md) · [Acceptance](specs/office-recording-ownership/spec.md#requirement-fix-o3-02-recheck-consent-when-committing-delayed-events) · P1 · Depends on [FIX-O3-01](../../crew-reliability/stories/FIX-O3-01.md)

- [ ] 6.1 Preserve the early refusal for disabled hooks. Decode input outside the lock. Coordinate the final decision with handovers, invalidate stale receipts and keep both acquisition paths in one lock order.
- [ ] 6.2 Keep blocking-reader and receipt traces, before and after cursor, plan revision, session count and race-check results for A to B and A to B to A.
