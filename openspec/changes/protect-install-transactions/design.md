# F01 · Protect shared writes and rollback records

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/fresh-install-transactions/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

## Context

Two Codex profiles can write the same skill through different state directories. A failed writer can erase a successful one. Separately, a short operation list can let rollback discard its only receipt.

## Goals / Non-Goals

Include installation, interrupted recovery and undo for the candidate that created the state. Preserve the current generated installer and the no-Python clean path. Exclude import of any previous release or old transaction format.

## Decisions

1. Resolve affected destinations and take locks in a stable order before reading mutable inputs. A state lock protects the transaction history. A destination lock protects shared files across histories. Keep readers side-effect free. Revalidate observations under the locks before writing.

2. Record a current build identity, transaction ID, selected targets, prior heads, expected operations, backup identities and an explicit reason for a zero-write checkpoint. Seal the plan before exposing it as pending. Track progress separately so a crash cannot turn an intended write into evidence that it happened.

3. Recover only operations attributable to this writer. A crash between intent and acknowledgement is ambiguous without durable ownership evidence. If ownership cannot be proved, leave the files and records available for resolution. A matching digest alone never proves ownership.

## Delivery order

- [FIX-I1-01 · Serialize writers that share destinations](../../crew-reliability/stories/FIX-I1-01.md) — ready independently.
- [FIX-I2-01 · Seal each transaction before activation](../../crew-reliability/stories/FIX-I2-01.md) — ready independently.
- [FIX-I2-02 · Reject damaged records before restoring files](../../crew-reliability/stories/FIX-I2-02.md) — after [FIX-I2-01](../../crew-reliability/stories/FIX-I2-01.md).
- [FIX-I1-02 · Record which writes the installer owns](../../crew-reliability/stories/FIX-I1-02.md) — after [FIX-I1-01](../../crew-reliability/stories/FIX-I1-01.md), [FIX-I2-01](../../crew-reliability/stories/FIX-I2-01.md).
- [FIX-I1-03 · Recover only writes owned by the interrupted transaction](../../crew-reliability/stories/FIX-I1-03.md) — after [FIX-I1-02](../../crew-reliability/stories/FIX-I1-02.md), [FIX-I2-02](../../crew-reliability/stories/FIX-I2-02.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

## Risks / Trade-offs

Two writers may encounter abandoned reservations after a crash. Block only the affected work, identify its transaction, and never delete a reservation solely because a different installation produced identical bytes.

## Verification

- [FIX-I1-01](../../crew-reliability/stories/FIX-I1-01.md) — Keep the barrier trace, lock ordering and before and after inventories for both profiles on both operating systems.
- [FIX-I2-01](../../crew-reliability/stories/FIX-I2-01.md) — Retain the expected summary, transaction IDs and publication order for ordinary and zero-write transactions. Exclude preference contents.
- [FIX-I2-02](../../crew-reliability/stories/FIX-I2-02.md) — Compare all profile hashes, heads, pending marker and backup inventory after each rejected attempt. Include a valid checkpoint control.
- [FIX-I1-02](../../crew-reliability/stories/FIX-I1-02.md) — Save an ordered history for failures before the first operation, during a replacement and after the final write. Verify no settings bytes appear in diagnostic output.
- [FIX-I1-03](../../crew-reliability/stories/FIX-I1-03.md) — Show A still passes its own check and B has no phantom success receipt. Repeat with handled termination, forced process exit and an edit after interruption.

Use [the verification guide](../../crew-reliability/verification.md) for evidence handling, independent review and release boundaries. [The fresh-install decision](../../crew-reliability/scope.md) governs any older rollout examples.
