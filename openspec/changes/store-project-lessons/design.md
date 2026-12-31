# C06 · Keep incidents private to an enabled project

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Use `agent-crew learn` in the same Go module. Borrow SQLite experience from `visualizer/go.mod` while keeping the recording process and data independent.

## Goals / Non-Goals

Let a project owner control learning, preserve one record per observed incident and expire unapproved drafts predictably. Keep review decisions, cross-project copies and ranking in C07. Leave the office database untouched.

## Decisions

Keep owner settings and one private database per project outside Git. Use `database/sql` with a pinned `modernc.org/sqlite`, bounded transactions, schema versions and unique event keys.

Separate read-only access from migrations and cleanup. Track an immutable event history, a current draft version and the last substantive edit. The launch ledger and shared catalog have distinct storage.

Only the owner can activate a project through [explicit enrollment](../../evaluations-and-failure-prevention/stories/AC-06-07.md). The shared local decision names the verified roots and its revision. Recheck that revision at write and delivery time. Disabling invalidates pending operations even if consent is later granted again.

Use the same expiry decision for the live library and isolated evaluation queue. Compare commit time with the last substantive update plus 30 elapsed days before accepting a correction. Reject replay after expiry, including after cleanup. Preserve only the minimum non-content deduplication information needed to reject stale events until project deletion.

### Recovery without reactivating advice

Restore content into a staging area. Obtain the current project registration, consent revision and latest decision history independently of the restored data. Check the original expiry timestamps, withdrawal and suspension records, superseded versions and shared copy status before enabling reads or ordinary writes. Invalidate any earlier cache entries and queued handoffs. A stale snapshot cannot recreate a removed project or override an opt-out.

If the latest authoritative state is missing, conflicting or older than the last confirmed decision, keep the library unavailable and allow ordinary work to continue. Only reconciled versions may return to search. Use fixture decisions here. [Withdrawal](../../evaluations-and-failure-prevention/stories/AC-07-07.md) and [local suspension](../../evaluations-and-failure-prevention/stories/AC-07-09.md) exercise real transitions against this recovery contract in C07.

## Risks / Trade-offs

A moved checkout or newer schema can invalidate access. Suspend learning until identity is verified or a compatible version is restored. Preserve backups and never downgrade in place.

## Migration Plan

Initialize consent only on an owner action. Upgrade a copy under a transaction, verify it and retain a protected recovery copy. Test restoration and refusal of newer data before enabling writes.

## Exit evidence

Two clients can record the same incident once. An unrelated clone has no access. Boundary-clock tests demonstrate expiry, disabling and deletion.
