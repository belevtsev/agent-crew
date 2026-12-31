# C12 · Ship one native executable per platform

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/native-distribution/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C07](../govern-lesson-reuse/proposal.md), [C08](../migrate-native-installation/proposal.md), [C09](../provide-offline-diagnostics/proposal.md), [C10](../port-evaluation-workflows/proposal.md), [C11](../remove-bundled-python-runtime/proposal.md)

**Order of work** · Complete 1 and 2, then 4 and 5. Stage the integrated archive in 8 before setting the inventory in 6. Verify platform selection in 3 and finish with mirror readback in 7. Actual publication requires the C15 check.

## 1. AC-12-01 Assemble the embedded installation payload

[Story](../../evaluations-and-failure-prevention/stories/AC-12-01.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-01-assemble-the-embedded-installation-payload) · No earlier story in this change

- [ ] 1.1 Produce actual client data against the [C08 payload contract](../../evaluations-and-failure-prevention/stories/AC-08-07.md) before compilation. Render roles, skill metadata, settings, supported helpers and notices. Exclude the executable itself, protected checks, user state and answers.
- [ ] 1.2 Feed the generated production data to the existing preview and doctor consumers in a local harness. Compare their results with the reviewed inventory for both clients and profiles. Inject forbidden members, a missing role and stale defaults. The final binary check belongs to AC-12-02.

## 2. AC-12-02 Build and measure four native targets

[Story](../../evaluations-and-failure-prevention/stories/AC-12-02.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-02-build-and-measure-four-native-targets) · After AC-12-01

- [ ] 2.1 Build the CGO-disabled agent-crew executable from the verified payload for Darwin and Linux on amd64 and arm64. Pin source, toolchain, flags and driver. Measure the target binary and its embedded data. Record archive measurements when each package is assembled.
- [ ] 2.2 Rebuild twice and run startup, doctor, preview, install, rollback and a temporary SQLite round trip on each native target. Compare the embedded release, role assignments, paths and defaults with the reviewed AC-12-01 record. Report missing hosts.

## 3. AC-12-03 Verify platform selection and downloads

[Story](../../evaluations-and-failure-prevention/stories/AC-12-03.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-03-verify-platform-selection-and-downloads) · After AC-12-02, AC-12-06

- [ ] 3.1 Select the verified target from pinned release metadata and permit fetching only for online install or explicit update. Reject unsupported modes, platform mismatch and digest mismatch before execution. Keep offline paths local.
- [ ] 3.2 In disposable environments use the reviewed inventory and a fixture mirror for all targets. Simulate corrupt bytes, mismatched version, wrong architecture and no local file for rollback. Inspect all requests and exit codes.

## 4. AC-12-04 Verify Claude specialist delivery

[Story](../../evaluations-and-failure-prevention/stories/AC-12-04.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-04-verify-claude-specialist-delivery) · After AC-12-02

- [ ] 4.1 Compare the shared catalog with assignments and generated Markdown for every profile. Check hyphenated and plugin-qualified names, effort, tools and model. Include the matching CLI only in executable distributions.
- [ ] 4.2 Inspect all 14 names, settings and permissions in standalone, ordinary full and lightweight outputs. Remove one role and insert an executable into the lightweight fixture. Reuse the same roster expectations in AC-12-08 when the integrated archive exists.

## 5. AC-12-05 Verify Codex roles and plugin installation

[Story](../../evaluations-and-failure-prevention/stories/AC-12-05.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-05-verify-codex-roles-and-plugin-installation) · After AC-12-02

- [ ] 5.1 Generate the portable Codex Git marketplace and directory ZIP from the same non-executable tree. Resolve the CLI from the verified host roles-only receipt. Ordinary full target archives carry their matching executable. Validate the native roster and pins without the optional office. AC-12-08 checks the separate integrated package.
- [ ] 5.2 Inspect the generated Git tree, ZIP and full packages. On all four hosts test the matching receipt, missing or mismatched binary, wrong architecture, executable mode and no office. Exercise upgrade from standalone and rollback. Keep package checks separate from observed client behavior.

## 6. AC-12-06 Version the release inventory

[Story](../../evaluations-and-failure-prevention/stories/AC-12-06.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-06-version-the-release-inventory) · After AC-12-02, AC-12-04, AC-12-05, AC-12-08

- [ ] 6.1 Version the inventory for native binaries, launcher, client packages, the [integrated Mac archive](../../evaluations-and-failure-prevention/stories/AC-12-08.md) and separate public [evaluation inputs](../../evaluations-and-failure-prevention/stories/AC-10-08.md). Preserve legacy two-file checks. Pin predecessor metadata per format. Align builders, context readers, staging and promotion checks.
- [ ] 6.2 Test valid and invalid inventory transitions and reruns after promotion. Check the integrated ZIP and both executable identities against its staged record. Reject missing or unexpected files, excessive size, incorrect modes, mixed targets, missing pins and predecessor drift.

## 7. AC-12-07 Rehearse release readback and recovery

[Story](../../evaluations-and-failure-prevention/stories/AC-12-07.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-07-rehearse-release-readback-and-recovery) · After AC-12-03, AC-12-06, AC-12-08

- [ ] 7.1 Rehearse both inventory transitions, draft recovery and reruns in a local release mirror. Compare Git, portable ZIP and integrated Mac outputs with the staged manifests. Cover direct download, launcher, offline evaluation, customized upgrades and rollback without Python.
- [ ] 7.2 Interrupt staging and retry with the candidate latest. Reject drift, extra files, mode changes and a substituted integrated archive. Rehearse clean Mac installation and rollback from mirror bytes for each client with interpreter traps. Keep publication behind [AC-15-02](../../evaluations-and-failure-prevention/stories/AC-15-02.md) and separate authority.

## 8. AC-12-08 Deliver a prebuilt integrated Mac plugin

[Story](../../evaluations-and-failure-prevention/stories/AC-12-08.md) · [Scenarios](specs/native-distribution/spec.md#requirement-ac-12-08-deliver-a-prebuilt-integrated-mac-plugin) · After AC-12-02, AC-12-04, AC-12-05

- [ ] 8.1 Stage a deterministic Apple silicon marketplace archive for both clients. Include reviewed client metadata, roles or the matching Codex roles-only companion, office viewer assets, the existing office helper and the verified Darwin arm64 CLI. Record target, version, size, modes and digests independently of publication.
- [ ] 8.2 Rebuild twice. In disposable Mac profiles install on each client and both together without Python, Go or a checkout. Check hooks, roles, independent settings, bad artifacts, upgrade and rollback. Rehearse refusal to delete, pending cleanup, confirmed cleanup and interruption with synthetic recordings, no inference or publication.
