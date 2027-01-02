# F08 · Keep all five clients in the clean-install contract

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/five-client-installation-contract/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

## Context

The checkout supports five installation targets. The earlier Go plan covers two. A fresh start removes the need to import historical state but does not remove current clients, personal settings or the need to undo this build.

## Goals / Non-Goals

Close M1 with a reviewed five-client contract, an independent current-build matrix and updated future acceptance requirements. Executing the future native matrix is a replacement gate, outside the repairs to the present installer.

## Decisions

1. Use independent expected fixtures for target selection, folders, role metadata and settings. Deriving expectations from the same renderer under test would hide missing clients. Cover physical shared locations and client-specific configuration overrides.

2. The current installer remains the reference for active client behavior. The proposed native executable must prove these same fresh-install results before replacing it. No receipt import, coexistence bridge or paired installation of two versions is required.

3. Keep the evaluation and learning pilot scoped to Codex and Claude Code. Installation never enables recording or project learning. A single native Go executable per supported platform remains the proposed end state. The Mac office helper is conditional.

## Delivery order

- [FIX-M1-01 · Specify the five-client installation matrix](../../crew-reliability/stories/FIX-M1-01.md) — ready independently.
- [FIX-M1-02 · Exercise fresh setup and diagnostics for all current clients](../../crew-reliability/stories/FIX-M1-02.md) — after [FIX-M1-01](../../crew-reliability/stories/FIX-M1-01.md), [FIX-I6-02](../../crew-reliability/stories/FIX-I6-02.md).
- [FIX-M1-03 · Verify selective undo across the five-client matrix](../../crew-reliability/stories/FIX-M1-03.md) — after [FIX-M1-02](../../crew-reliability/stories/FIX-M1-02.md), [FIX-I3-02](../../crew-reliability/stories/FIX-I3-02.md), [FIX-I4-01](../../crew-reliability/stories/FIX-I4-01.md), [FIX-I5-01](../../crew-reliability/stories/FIX-I5-01.md).
- [FIX-M1-04 · Carry the clean-install contract into the native plan](../../crew-reliability/stories/FIX-M1-04.md) — after [FIX-M1-03](../../crew-reliability/stories/FIX-M1-03.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

## Risks / Trade-offs

The previous plan mentions old receipts and upgrade tests. A crosswalk must identify exactly which acceptance clauses are superseded and keep unrelated pilot and release controls in force.

## Verification

- [FIX-M1-01](../../crew-reliability/stories/FIX-M1-01.md) — Keep a versioned fixture table, owners of shared paths and expected exit classes for every selection. Compare the table with the published current-client contracts.
- [FIX-M1-02](../../crew-reliability/stories/FIX-M1-02.md) — Keep per-target paths, role counts, setting deltas, exits and receipt stability for the two hosts. Include interpreter and client traps for the documented clean setup path.
- [FIX-M1-03](../../crew-reliability/stories/FIX-M1-03.md) — Save pre-install and post-undo inventories by target, preview IDs and the check or diagnostic result for every affected reader.
- [FIX-M1-04](../../crew-reliability/stories/FIX-M1-04.md) — Keep the requirement-to-fixture mapping, dependency check and strict OpenSpec validation. Mark future native execution pending until a real native build exists.

Use [the verification guide](../../crew-reliability/verification.md) for evidence handling, independent review and release boundaries. [The fresh-install decision](../../crew-reliability/scope.md) governs any older rollout examples.
