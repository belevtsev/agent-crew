# F09 · Qualify current assets and independent publication channels

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/fresh-release-qualification/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

## Context

Manual checks can succeed without an exact commit. Standalone and marketplace publication can diverge. The old upgrade rehearsal does not test the newly requested clean-install contract.

## Goals / Non-Goals

R3 replaces the old predecessor-installation request. Include default and balanced fresh setup, repeat, interruption, undo and verified readback on macOS and Linux. Preserve ordinary macOS, the full Validate matrix and existing publication safeguards.

## Decisions

1. Resolve one clean source revision, export it, rebuild both release profiles and compare the exact intended assets. No report or model session is required for release preflight.

2. The verified standalone release and the version actually served by each directory are separate observations. A historical tag and its digests may still be needed to check publication order, immutable history or a retry. Never execute another version to establish installer behavior.

3. The new verification path takes only the current candidate for installation. Use clean homes, plus homes with independent personal preferences. Compare stable inventories, exact settings, modes and current receipt heads. Keep post-publication checks free of client launches and Python execution in the installed path.

4. Develop the candidate-only rehearsal against local fixtures. Switch the local and public workflow callers, success messages and assertions atomically. Preserve final drift checks and both hosts. Real promotion remains a separate authorized operation.

## Delivery order

- [FIX-R2-01 · Bind every release preflight to a clean full commit](../../crew-reliability/stories/FIX-R2-01.md) — ready independently.
- [FIX-R1-01 · Separate standalone and served marketplace versions](../../crew-reliability/stories/FIX-R1-01.md) — ready independently.
- [FIX-R1-02 · Validate the role link where users actually install it](../../crew-reliability/stories/FIX-R1-02.md) — after [FIX-R1-01](../../crew-reliability/stories/FIX-R1-01.md).
- [FIX-R3-01 · Rehearse a clean balanced install and undo](../../crew-reliability/stories/FIX-R3-01.md) — after [FIX-I3-02](../../crew-reliability/stories/FIX-I3-02.md), [FIX-I4-01](../../crew-reliability/stories/FIX-I4-01.md), [FIX-M1-02](../../crew-reliability/stories/FIX-M1-02.md), [FIX-R2-01](../../crew-reliability/stories/FIX-R2-01.md).
- [FIX-R3-02 · Exercise current-build interruption and recovery](../../crew-reliability/stories/FIX-R3-02.md) — after [FIX-R3-01](../../crew-reliability/stories/FIX-R3-01.md), [FIX-M1-03](../../crew-reliability/stories/FIX-M1-03.md).
- [FIX-R3-03 · Replace old package execution in both release workflow paths](../../crew-reliability/stories/FIX-R3-03.md) — after [FIX-R3-02](../../crew-reliability/stories/FIX-R3-02.md), [FIX-R1-02](../../crew-reliability/stories/FIX-R1-02.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

## Risks / Trade-offs

A channel can fail after another has become public. Report the split accurately and prevent stale role instructions from being paired with an unrelated installer. Leave published tags immutable.

## Verification

- [FIX-R2-01](../../crew-reliability/stories/FIX-R2-01.md) — Record CLI exits, producer identity, evaluator source digest and both rebuild comparisons. Verify the current CI and publication invocations provide the full commit.
- [FIX-R1-01](../../crew-reliability/stories/FIX-R1-01.md) — Keep synthetic channel snapshots, tag and digest evidence and the resulting corrective release preflight inputs. Do not download or run an older package.
- [FIX-R1-02](../../crew-reliability/stories/FIX-R1-02.md) — Keep split, unknown and converged guide fixtures with matching and misleading tag links plus the selected CI modules.
- [FIX-R3-01](../../crew-reliability/stories/FIX-R3-01.md) — Keep clean and personalized before, installed, repeated and restored inventories for both operating systems. Separate retained recovery records from user-facing files.
- [FIX-R3-02](../../crew-reliability/stories/FIX-R3-02.md) — Retain the fault sequence, selected heads, before and after content manifests, launcher trap counts and recovery diagnostics. Do not copy personal settings into a public result.
- [FIX-R3-03](../../crew-reliability/stories/FIX-R3-03.md) — Keep mock network and execution logs, workflow assertions and both-host mirror results. The trace must show zero old asset requests, no live publication and no claim that an upgrade was tested.

Use [the verification guide](../../crew-reliability/verification.md) for evidence handling, independent review and release boundaries. [The fresh-install decision](../../crew-reliability/scope.md) governs any older rollout examples.
