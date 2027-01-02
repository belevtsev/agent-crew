# F09 · Qualify current assets and independent publication channels

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/fresh-release-qualification/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

Findings · [R2](../../crew-reliability/findings.md#r2), [R1](../../crew-reliability/findings.md#r1), [R3](../../crew-reliability/findings.md#r3)
Review · Critical · Proposed lead `coder_pro`

## Prerequisites

- [FIX-R3-01](../../crew-reliability/stories/FIX-R3-01.md) needs [FIX-I3-02](../../crew-reliability/stories/FIX-I3-02.md), [FIX-I4-01](../../crew-reliability/stories/FIX-I4-01.md), [FIX-M1-02](../../crew-reliability/stories/FIX-M1-02.md).
- [FIX-R3-02](../../crew-reliability/stories/FIX-R3-02.md) needs [FIX-M1-03](../../crew-reliability/stories/FIX-M1-03.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

Each pair covers one story. Start with the failing control or record why a characterization or measurement is appropriate. Keep both tasks open until the [required evidence and review](../../crew-reliability/verification.md) exist.

## 1. FIX-R2-01 Bind every release preflight to a clean full commit

[Story](../../crew-reliability/stories/FIX-R2-01.md) · [Acceptance](specs/fresh-release-qualification/spec.md#requirement-fix-r2-01-bind-every-release-preflight-to-a-clean-full-commit) · P2 · Depends on no earlier story

- [ ] 1.1 Remove the unbound success path and update the test that currently grants it. Enforce checkout, path, identity and package checks before qualification. Retain an offline path without comparison reports.
- [ ] 1.2 Record CLI exits, producer identity, evaluator source digest and both rebuild comparisons. Verify the current CI and publication invocations provide the full commit.

## 2. FIX-R1-01 Separate standalone and served marketplace versions

[Story](../../crew-reliability/stories/FIX-R1-01.md) · [Acceptance](specs/fresh-release-qualification/spec.md#requirement-fix-r1-01-separate-standalone-and-served-marketplace-versions) · P2 · Depends on no earlier story

- [ ] 2.1 Keep PUBLISHED_VERSION tied to verified standalone downloads. Identify each served directory and role source from trusted readback. Use an explicit unavailable state if the served version cannot be established. Preserve publication pins and rerun checks.
- [ ] 2.2 Keep synthetic channel snapshots, tag and digest evidence and the resulting corrective release preflight inputs. Do not download or run an older package.

## 3. FIX-R1-02 Validate the role link where users actually install it

[Story](../../crew-reliability/stories/FIX-R1-02.md) · [Acceptance](specs/fresh-release-qualification/spec.md#requirement-fix-r1-02-validate-the-role-link-where-users-actually-install-it) · P2 · Depends on [FIX-R1-01](../../crew-reliability/stories/FIX-R1-01.md)

- [ ] 3.1 Scope assertions to the relevant guide sections and examples. Retain stable headings. Check the selection of the right tests for every edited publication marker or guide and preserve the full-suite fallback. Replace the previous marketplace rename rehearsal with clean setup from the current catalog and a metadata-only comparison.
- [ ] 3.2 Keep split, unknown and converged guide fixtures with matching and misleading tag links plus the selected CI modules.

## 4. FIX-R3-01 Rehearse a clean balanced install and undo

[Story](../../crew-reliability/stories/FIX-R3-01.md) · [Acceptance](specs/fresh-release-qualification/spec.md#requirement-fix-r3-01-rehearse-a-clean-balanced-install-and-undo) · P3 · Depends on [FIX-I3-02](../../crew-reliability/stories/FIX-I3-02.md), [FIX-I4-01](../../crew-reliability/stories/FIX-I4-01.md), [FIX-M1-02](../../crew-reliability/stories/FIX-M1-02.md), [FIX-R2-01](../../crew-reliability/stories/FIX-R2-01.md)

- [ ] 4.1 Build candidate-only fixtures for both and all. Capture inventories, settings, role files, Claude rule, permissions and initial heads. Check receipt stability after repeat and compare restored user-facing state after undo. Test authorized personal-file replacement separately.
- [ ] 4.2 Keep clean and personalized before, installed, repeated and restored inventories for both operating systems. Separate retained recovery records from user-facing files.

## 5. FIX-R3-02 Exercise current-build interruption and recovery

[Story](../../crew-reliability/stories/FIX-R3-02.md) · [Acceptance](specs/fresh-release-qualification/spec.md#requirement-fix-r3-02-exercise-current-build-interruption-and-recovery) · P3 · Depends on [FIX-R3-01](../../crew-reliability/stories/FIX-R3-01.md), [FIX-M1-03](../../crew-reliability/stories/FIX-M1-03.md)

- [ ] 5.1 Keep the missing-interpreter and failed head-publication controls using initial personal settings. Inject a stop before commit and another after committed undo. Track head identities and shared-folder notices.
- [ ] 5.2 Retain the fault sequence, selected heads, before and after content manifests, launcher trap counts and recovery diagnostics. Do not copy personal settings into a public result.

## 6. FIX-R3-03 Replace old package execution in both release workflow paths

[Story](../../crew-reliability/stories/FIX-R3-03.md) · [Acceptance](specs/fresh-release-qualification/spec.md#requirement-fix-r3-03-replace-old-package-execution-in-both-release-workflow-paths) · P3 · Depends on [FIX-R3-02](../../crew-reliability/stories/FIX-R3-02.md), [FIX-R1-02](../../crew-reliability/stories/FIX-R1-02.md)

- [ ] 6.1 Switch the local and public helper arguments, workflow fixtures, success messages and operator instructions together. Remove predecessor asset downloads and execution from the install rehearsal. Keep metadata checks at the publication boundary and preserve independent Mac and Linux readback. Check that a catalog rename uses the fresh setup decision from the channel guide and retains no old-plugin rehearsal.
- [ ] 6.2 Keep mock network and execution logs, workflow assertions and both-host mirror results. The trace must show zero old asset requests, no live publication and no claim that an upgrade was tested.
