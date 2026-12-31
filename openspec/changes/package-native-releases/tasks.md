# C12 · Ship one native executable per platform

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/native-distribution/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C07](../govern-lesson-reuse/proposal.md), [C08](../migrate-native-installation/proposal.md), [C09](../provide-offline-diagnostics/proposal.md), [C10](../port-evaluation-workflows/proposal.md), [C11](../remove-bundled-python-runtime/proposal.md)

**Order of work** · Complete 1 and 2, then 4 and 5. Use their outputs for 6 before testing platform selection in 3. Finish with 7. Actual publication requires the C15 check.

## 1. AC-12-01 Assemble the embedded installation payload

[Story](../../evaluations-and-failure-prevention/stories/AC-12-01.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-01-assemble-the-embedded-installation-payload) · No earlier story in this change

- [ ] 1.1 Produce actual client data against the [C08 payload contract](../../evaluations-and-failure-prevention/stories/AC-08-07.md) before compilation. Render roles, skill metadata, settings, supported helpers and notices. Exclude the executable itself, protected checks, user state and answers.
- [ ] 1.2 Compare real inventories with the shared reader, installed preview and C09 diagnostic outputs. Check reproducible modes and hashes. Inject forbidden markers, missing roles, stale defaults and recursive binaries.

## 2. AC-12-02 Build and measure four native targets

[Story](../../evaluations-and-failure-prevention/stories/AC-12-02.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-02-build-and-measure-four-native-targets) · After AC-12-01

- [ ] 2.1 Build one CGO-disabled executable per proposed Darwin and Linux target on amd64 and arm64. Pin build flags, source, toolchain and driver. Measure final binary and archive sizes, modes and hashes.
- [ ] 2.2 Rebuild twice from clean inputs and run startup, doctor, install, rollback and a temporary SQLite round trip on each native target. Record any missing host separately.

## 3. AC-12-03 Verify platform selection and downloads

[Story](../../evaluations-and-failure-prevention/stories/AC-12-03.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-03-verify-platform-selection-and-downloads) · After AC-12-02, AC-12-06

- [ ] 3.1 Select the verified target from pinned release metadata and permit fetching only for online install or explicit update. Reject unsupported modes, platform mismatch and digest mismatch before execution. Keep offline paths local.
- [ ] 3.2 In disposable environments use the reviewed inventory and a fixture mirror for all targets. Simulate corrupt bytes, mismatched version, wrong architecture and no local file for rollback. Inspect all requests and exit codes.

## 4. AC-12-04 Verify Claude specialist delivery

[Story](../../evaluations-and-failure-prevention/stories/AC-12-04.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-04-verify-claude-specialist-delivery) · After AC-12-02

- [ ] 4.1 Compare the shared catalog with assignments and generated Markdown for every profile. Check hyphenated and plugin-qualified names, effort, tools and model. Include the matching CLI only in executable distributions.
- [ ] 4.2 Inspect all 14 names in standalone, full, integrated where supported and lightweight outputs. Remove one role and insert one executable into the lightweight fixture. Verify both mismatches fail.

## 5. AC-12-05 Verify Codex roles and plugin installation

[Story](../../evaluations-and-failure-prevention/stories/AC-12-05.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-05-verify-codex-roles-and-plugin-installation) · After AC-12-02

- [ ] 5.1 Generate the portable Codex Git marketplace and directory ZIP from the same non-executable tree. Resolve the CLI from the verified local roles-only receipt for the host. Full target-specific archives carry that target’s verified executable. Validate 14 roles, profile pins and exact release compatibility separately.
- [ ] 5.2 Inspect the generated Git tree, ZIP and full packages. On all four hosts test the matching receipt, missing or mismatched binary, wrong architecture, executable mode and no office. Exercise upgrade from standalone and rollback. Keep package checks separate from observed client behavior.

## 6. AC-12-06 Version the release inventory

[Story](../../evaluations-and-failure-prevention/stories/AC-12-06.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-06-version-the-release-inventory) · After AC-12-02, AC-12-04, AC-12-05

- [ ] 6.1 Version the inventory for native binaries, launcher, client packages and separate public [evaluation inputs](../../evaluations-and-failure-prevention/stories/AC-10-08.md). Preserve legacy two-file checks. Record predecessor identity and exact pins for each format. Align builders, context readers, draft uploads and promotion checks.
- [ ] 6.2 Test valid and invalid legacy and native inventories, both transition types and reruns when the candidate is already latest. Reject unexpected files, excessive size, incorrect modes, mixed targets, missing pins and predecessor drift.

## 7. AC-12-07 Rehearse release readback and recovery

[Story](../../evaluations-and-failure-prevention/stories/AC-12-07.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-07-rehearse-release-readback-and-recovery) · After AC-12-03, AC-12-06

- [ ] 7.1 Use a local release mirror to rehearse both legacy-to-native and native-to-native transitions, partial draft recovery and reruns. Compare marketplace Git and ZIP output with approved manifests. Cover direct download, saved launcher, verified offline evaluation, custom settings, upgrade and rollback without Python.
- [ ] 7.2 Interrupt a draft between assets, resume, simulate publication and rerun with candidate latest. Reject a changed predecessor, extra file or wrong mode. Check default-off learning, receipts, roles and interpreter traps. Leave real promotion to [AC-15-02](../../evaluations-and-failure-prevention/stories/AC-15-02.md) and explicit release authority.
