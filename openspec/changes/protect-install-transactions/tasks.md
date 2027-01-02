# F01 · Protect shared writes and rollback records

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/fresh-install-transactions/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

Findings · [I1](../../crew-reliability/findings.md#i1), [I2](../../crew-reliability/findings.md#i2)
Review · Critical · Proposed lead `coder_pro`

## Prerequisites

No other change supplies a prerequisite.

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

Each pair covers one story. Start with the failing control or record why a characterization or measurement is appropriate. Keep both tasks open until the [required evidence and review](../../crew-reliability/verification.md) exist.

## 1. FIX-I1-01 Serialize writers that share destinations

[Story](../../crew-reliability/stories/FIX-I1-01.md) · [Acceptance](specs/fresh-install-transactions/spec.md#requirement-fix-i1-01-serialize-writers-that-share-destinations) · P1 · Depends on no earlier story

- [ ] 1.1 Identify shared paths before planning writes. Acquire the state and destination locks in one order and release them on every ordinary exit. Keep unrelated destinations independent.
- [ ] 1.2 Keep the barrier trace, lock ordering and before and after inventories for both profiles on both operating systems.

## 2. FIX-I2-01 Seal each transaction before activation

[Story](../../crew-reliability/stories/FIX-I2-01.md) · [Acceptance](specs/fresh-install-transactions/spec.md#requirement-fix-i2-01-seal-each-transaction-before-activation) · P1 · Depends on no earlier story

- [ ] 2.1 Define the transaction summary and commit point. Record counts, ordered content digests, target membership and checkpoint kinds. Refuse unsupported build or format state without importing or discarding it. Replace historical upgrade fixtures with static unsupported-state samples and current-build ownership controls. Keep the protections for files the user owns.
- [ ] 2.2 Retain the expected summary, transaction IDs and publication order for ordinary and zero-write transactions. Exclude preference contents.

## 3. FIX-I2-02 Reject damaged records before restoring files

[Story](../../crew-reliability/stories/FIX-I2-02.md) · [Acceptance](specs/fresh-install-transactions/spec.md#requirement-fix-i2-02-reject-damaged-records-before-restoring-files) · P1 · Depends on [FIX-I2-01](../../crew-reliability/stories/FIX-I2-01.md)

- [ ] 3.1 Use one validation path for missing, truncated, reordered, duplicated or inconsistent operations, invalid backup metadata and unverified head references. Treat an absent first-install predecessor explicitly.
- [ ] 3.2 Compare all profile hashes, heads, pending marker and backup inventory after each rejected attempt. Include a valid checkpoint control.

## 4. FIX-I1-02 Record which writes the installer owns

[Story](../../crew-reliability/stories/FIX-I1-02.md) · [Acceptance](specs/fresh-install-transactions/spec.md#requirement-fix-i1-02-record-which-writes-the-installer-owns) · P1 · Depends on [FIX-I1-01](../../crew-reliability/stories/FIX-I1-01.md), [FIX-I2-01](../../crew-reliability/stories/FIX-I2-01.md)

- [ ] 4.1 Persist operation intent and ownership before each destination change, then record completion. Include removals and any staged replacement. Keep a durable reservation visible across state directories until the operation is resolved.
- [ ] 4.2 Save an ordered history for failures before the first operation, during a replacement and after the final write. Verify no settings bytes appear in diagnostic output.

## 5. FIX-I1-03 Recover only writes owned by the interrupted transaction

[Story](../../crew-reliability/stories/FIX-I1-03.md) · [Acceptance](specs/fresh-install-transactions/spec.md#requirement-fix-i1-03-recover-only-writes-owned-by-the-interrupted-transaction) · P1 · Depends on [FIX-I1-02](../../crew-reliability/stories/FIX-I1-02.md), [FIX-I2-02](../../crew-reliability/stories/FIX-I2-02.md)

- [ ] 5.1 Use the recorded operation state during handled failure, hard-stop recovery and retry. Reconcile reservations before accepting another writer. Refuse ambiguity without advancing heads or destroying recovery data.
- [ ] 5.2 Show A still passes its own check and B has no phantom success receipt. Repeat with handled termination, forced process exit and an edit after interruption.
