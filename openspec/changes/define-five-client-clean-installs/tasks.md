# F08 · Keep all five clients in the clean-install contract

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/five-client-installation-contract/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

Findings · [M1](../../crew-reliability/findings.md#m1)
Review · Critical · Proposed lead `coder_pro`

## Prerequisites

- [FIX-M1-02](../../crew-reliability/stories/FIX-M1-02.md) needs [FIX-I6-02](../../crew-reliability/stories/FIX-I6-02.md).
- [FIX-M1-03](../../crew-reliability/stories/FIX-M1-03.md) needs [FIX-I3-02](../../crew-reliability/stories/FIX-I3-02.md), [FIX-I4-01](../../crew-reliability/stories/FIX-I4-01.md), [FIX-I5-01](../../crew-reliability/stories/FIX-I5-01.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

Each pair covers one story. Start with the failing control or record why a characterization or measurement is appropriate. Keep both tasks open until the [required evidence and review](../../crew-reliability/verification.md) exist.

## 1. FIX-M1-01 Specify the five-client installation matrix

[Story](../../crew-reliability/stories/FIX-M1-01.md) · [Acceptance](specs/five-client-installation-contract/spec.md#requirement-fix-m1-01-specify-the-five-client-installation-matrix) · P3 · Depends on no earlier story

- [ ] 1.1 Define hand-checked fixtures for native role filenames and settings, shared readers and configuration overrides. Name the resolver’s expected targets before rendering any product output. Preserve documented host limitations.
- [ ] 1.2 Keep a versioned fixture table, owners of shared paths and expected exit classes for every selection. Compare the table with the published current-client contracts.

## 2. FIX-M1-02 Exercise fresh setup and diagnostics for all current clients

[Story](../../crew-reliability/stories/FIX-M1-02.md) · [Acceptance](specs/five-client-installation-contract/spec.md#requirement-fix-m1-02-exercise-fresh-setup-and-diagnostics-for-all-current-clients) · P3 · Depends on [FIX-M1-01](../../crew-reliability/stories/FIX-M1-01.md), [FIX-I6-02](../../crew-reliability/stories/FIX-I6-02.md)

- [ ] 2.1 Exercise default roots, overrides and mixed lists on disposable homes. Include Codex roles-only, supported Claude packaging, shared reader conflicts and personal settings. Distinguish generated-file checks from native UI behavior.
- [ ] 2.2 Keep per-target paths, role counts, setting deltas, exits and receipt stability for the two hosts. Include interpreter and client traps for the documented clean setup path.

## 3. FIX-M1-03 Verify selective undo across the five-client matrix

[Story](../../crew-reliability/stories/FIX-M1-03.md) · [Acceptance](specs/five-client-installation-contract/spec.md#requirement-fix-m1-03-verify-selective-undo-across-the-five-client-matrix) · P3 · Depends on [FIX-M1-02](../../crew-reliability/stories/FIX-M1-02.md), [FIX-I3-02](../../crew-reliability/stories/FIX-I3-02.md), [FIX-I4-01](../../crew-reliability/stories/FIX-I4-01.md), [FIX-I5-01](../../crew-reliability/stories/FIX-I5-01.md)

- [ ] 3.1 Exercise each applicable shared-folder dependency and an independent profile with its own state directory. Distinguish managed resources still needed by another target from a shared copy that now requires a warning. Replace the old skill-retirement setup with same-build standalone to roles-only and back.
- [ ] 3.2 Save pre-install and post-undo inventories by target, preview IDs and the check or diagnostic result for every affected reader.

## 4. FIX-M1-04 Carry the clean-install contract into the native plan

[Story](../../crew-reliability/stories/FIX-M1-04.md) · [Acceptance](specs/five-client-installation-contract/spec.md#requirement-fix-m1-04-carry-the-clean-install-contract-into-the-native-plan) · P3 · Depends on [FIX-M1-03](../../crew-reliability/stories/FIX-M1-03.md)

- [ ] 4.1 Reconcile the named OpenSpec proposals, story cards, scenarios and checklists with the scope crosswalk. Define a future matrix for one native Go executable per platform without Python. Keep the integrated ZIP conditional and any learning expansion separately scoped.
- [ ] 4.2 Keep the requirement-to-fixture mapping, dependency check and strict OpenSpec validation. Mark future native execution pending until a real native build exists.
