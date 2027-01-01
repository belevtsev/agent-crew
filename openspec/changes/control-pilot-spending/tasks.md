# C04 · Reserve sessions and account for cost

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/pilot-accounting/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C01](../add-outcome-scoring/proposal.md)

## 1. AC-04-01 Bind approval to a pilot schedule

[Story](../../evaluations-and-failure-prevention/stories/AC-04-01.md) · [Scenarios](specs/pilot-accounting/spec.md#requirement-ac-04-01-bind-approval-to-a-pilot-schedule) · No earlier story in this change

- [ ] 1.1 Persist pilot ID, manifest digest, stage ceiling, per-client time and spending limits, authorized scope and stop rules outside the checkout and output tree. Separate planning from launch approval.
- [ ] 1.2 Reopen the same pilot under a new output path. Try a changed manifest, an unapproved client and a planning-only request. Confirm each leaves the launch count unchanged.

## 2. AC-04-02 Reserve the last slot once

[Story](../../evaluations-and-failure-prevention/stories/AC-04-02.md) · [Scenarios](specs/pilot-accounting/spec.md#requirement-ac-04-02-reserve-the-last-slot-once) · After AC-04-01

- [ ] 2.1 Atomically test current stage approval, client allowance, held reservations, spending headroom, unique slot and the pilot readiness decision for the approved manifest. Reject absent or stale readiness, and a ledger that is not owner-only or is reached through a symbolic link. Use synthetic decisions until C14 supplies the actual check.
- [ ] 2.2 Race workers for the last slot, interrupt one before commit, loosen the ledger’s mode or replace it with a link and change a required authorization before dispatch. Verify at most one start, no launch on a stale decision and audited reconciliation for unused reservations.

## 3. AC-04-03 Reconcile interrupted attempts

[Story](../../evaluations-and-failure-prevention/stories/AC-04-03.md) · [Scenarios](specs/pilot-accounting/spec.md#requirement-ac-04-03-reconcile-interrupted-attempts) · After AC-04-02

- [ ] 3.1 Record reserved, dispatched, terminal and unresolved states. Reconcile receipts by launch and event ID. Export durable JSON Lines checkpoints and rebuild missing exports from the ledger. Mark a cost as unrecoverable when the client has ended and its saved trace has no final usage. This ends the pilot with a partial report.
- [ ] 3.2 Inject a crash before spawn, after spawn and after receipt. Replay one receipt twice. Require proof of non-launch before releasing an unused reservation. Stop a client at its deadline with no receipt and confirm that the cost stays unknown and no new session starts.

## 4. AC-04-04 Price observed Codex threads

[Story](../../evaluations-and-failure-prevention/stories/AC-04-04.md) · [Scenarios](specs/pilot-accounting/spec.md#requirement-ac-04-04-price-observed-codex-threads) · After AC-04-01

- [ ] 4.1 Match root and child thread identities to final usage. Apply pinned uncached, cached and output rates with exact arithmetic and round the total once to seven decimals using half-even rounding.
- [ ] 4.2 Compare golden values from tools/accounting.py. Exercise repeated models, duplicate events, cached input above total, an unknown model and a missing child. Confirm that the missing child pauses new starts.

## 5. AC-04-05 Price the Claude final receipt

[Story](../../evaluations-and-failure-prevention/stories/AC-04-05.md) · [Scenarios](specs/pilot-accounting/spec.md#requirement-ac-04-05-price-the-claude-final-receipt) · After AC-04-01

- [ ] 5.1 Use the authoritative final estimated API dollar total exactly once. Preserve token and cache details for audit, distinguishing observed charges from estimates.
- [ ] 5.2 Replay incremental events, nested calls and duplicated final receipts. Check a missing or conflicting final amount and reject Codex units.

## 6. AC-04-06 Stop at the approved boundary

[Story](../../evaluations-and-failure-prevention/stories/AC-04-06.md) · [Scenarios](specs/pilot-accounting/spec.md#requirement-ac-04-06-stop-at-the-approved-boundary) · After AC-04-03, AC-04-04, AC-04-05

- [ ] 6.1 Apply the 0, 12, 48 and 72 stage limits, client time and spending checks and no automatic retries. Support an explicitly revised remaining schedule with a linked replacement and displaced slot.
- [ ] 6.2 Simulate attempts 13, 49 and 73 plus an earlier budget stop. Test an approved replacement inside the same cap and an unenforceable hard cost ceiling.
