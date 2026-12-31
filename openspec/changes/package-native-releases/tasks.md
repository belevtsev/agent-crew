# C12 · Ship one native executable per platform

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/native-distribution/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C07](../govern-lesson-reuse/proposal.md), [C08](../migrate-native-installation/proposal.md), [C09](../provide-offline-diagnostics/proposal.md), [C10](../port-evaluation-workflows/proposal.md), [C11](../remove-bundled-python-runtime/proposal.md)

## 1. AC-12-01 Assemble the embedded installation payload

[Story](../../evaluations-and-failure-prevention/stories/AC-12-01.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-01-assemble-the-embedded-installation-payload) · No earlier story in this change

- [ ] 1.1 Render the selected profiles, role catalog, settings templates, supported helpers and notices as data before compilation. Use Go embedding and inventory every member. Keep the executable itself, protected checks, user state and answers out.
- [ ] 1.2 Compare the embedded inventory with the reviewed inputs and inject forbidden fixture markers and recursive binary content. Verify reproducible digests and explicit rejection of unexpected members.

## 2. AC-12-02 Build and measure four native targets

[Story](../../evaluations-and-failure-prevention/stories/AC-12-02.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-02-build-and-measure-four-native-targets) · After AC-12-01

- [ ] 2.1 Build one CGO-disabled executable per proposed Darwin and Linux target on amd64 and arm64. Pin build flags, source, toolchain and driver. Measure final binary and archive sizes, modes and hashes.
- [ ] 2.2 Rebuild twice from clean inputs and run startup, doctor, install, rollback and a temporary SQLite round trip on each native target. Record any missing host separately.

## 3. AC-12-03 Verify platform selection and downloads

[Story](../../evaluations-and-failure-prevention/stories/AC-12-03.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-03-verify-platform-selection-and-downloads) · After AC-12-02

- [ ] 3.1 Select the verified target from pinned release metadata and permit fetching only for online install or explicit update. Reject unsupported modes, platform mismatch and digest mismatch before execution. Keep offline paths local.
- [ ] 3.2 In disposable environments use a fixture mirror for all targets. Simulate corrupt bytes, mismatched version, wrong architecture and no local file for rollback. Inspect all requests and exit codes.

## 4. AC-12-04 Verify Claude specialist delivery

[Story](../../evaluations-and-failure-prevention/stories/AC-12-04.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-04-verify-claude-specialist-delivery) · After AC-12-02

- [ ] 4.1 Compare the shared catalog with assignments and generated Markdown for every profile. Check hyphenated and plugin-qualified names, effort, tools and model. Include the matching CLI only in executable distributions.
- [ ] 4.2 Inspect all 14 names in standalone, full, integrated where supported and lightweight outputs. Remove one role and insert one executable into the lightweight fixture. Verify both mismatches fail.

## 5. AC-12-05 Verify Codex roles and plugin installation

[Story](../../evaluations-and-failure-prevention/stories/AC-12-05.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-05-verify-codex-roles-and-plugin-installation) · After AC-12-02

- [ ] 5.1 Generate and validate all 14 TOML roles and profile pins. Supply a matching roles-only installation alongside the plugin, include the correct CLI in full packages and keep office integration optional.
- [ ] 5.2 Test clean standalone and plugin fixtures for balanced and premium, missing roles, mixed releases and a machine without office support. Keep package inspection distinct from native observation.

## 6. AC-12-06 Version the release inventory

[Story](../../evaluations-and-failure-prevention/stories/AC-12-06.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-06-version-the-release-inventory) · After AC-12-02, AC-12-04, AC-12-05

- [ ] 6.1 Define exact per-format asset names, target, version, digest, reviewed size ceiling and mode using measured builds. Include the [verified evaluation inputs](../../evaluations-and-failure-prevention/stories/AC-10-08.md) as separate data, excluding private inputs and hidden checks. Keep the legacy two-file validator. Update package generation, directory preparation and publication checks together.
- [ ] 6.2 Use a valid historical pair, a candidate manifest, an extra file, an oversized ordinary member, a missing executable bit and a mixed-version archive. Verify each path enforces its own limits.

## 7. AC-12-07 Rehearse release readback and recovery

[Story](../../evaluations-and-failure-prevention/stories/AC-12-07.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-07-rehearse-release-readback-and-recovery) · After AC-12-03, AC-12-06

- [ ] 7.1 Compare the staged release mirror with the reviewed inventory. Exercise direct download, saved launcher, supported plugin paths, offline evaluation from verified inputs, custom settings, upgrade and rollback. Reverse the former missing-Python expectation for supported workflows.
- [ ] 7.2 Run success and corruption rehearsals offline with Python absent and trapped. Confirm consistent receipts, role coverage and disabled learning. Keep public readback as a separate authorized release check.
