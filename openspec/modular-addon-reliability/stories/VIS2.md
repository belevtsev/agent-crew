# VIS2 · Install Visualisation with a single Core workflow

[Story index](README.md#a08) · [A08 design](../../changes/deliver-optional-visualisation/design.md) · [Tasks 2.1–2.2](../../changes/deliver-optional-visualisation/tasks.md#2-vis2-install-visualisation-with-a-single-core-workflow) · [Verification](../verification.md)

**P1** · Installer and client integration · Visualisation only · Planned

Review entries · [H05](../findings.md#h05), [R07](../findings.md#r07), [R13](../findings.md#r13) · [CLI cases](../README.md#installer-contract) · CLI2, CLI3, CLI4

## Outcome

A supported Visualisation installation must deliver one integrated Core workflow per selected client, preserve existing opt-ins and support recovery without installing duplicate standalone workflows.

## Dependencies

- Requires — [VIS1](VIS1.md), [INS7](INS7.md), [DX3](DX3.md), [LRN1](LRN1.md).
- Direct dependents — [V1](../verification.md) when offering Visualisation.
- Earliest stage — 5.

## Work boundary

Before writing, confirm the selected client, Apple silicon macOS, required client tools, profile ownership and the matching integrated artifact. Keep the marketplace source at a persistent path. Register the plugin only for selected clients and verify its status. Supply native roles for Codex and use the roles already packaged for Claude. Journal a reversible switch from a managed standalone profile. Preserve client settings and previous sources.

**Affected paths at the reviewed revision**

[`installer/install.sh.in`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in) · [`addons/pixel-office/addon.toml`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/pixel-office/addon.toml) · [`docs/install.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/install.md) · [`docs/visualizer.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/visualizer.md) · [`tests/test_integrated_plugins.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_integrated_plugins.py) · [`tests/test_addons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_addons.py)

## Acceptance criteria

Run CLI2 and CLI3 on fresh Codex and Claude profiles, then run CLI1 → CLI2 → CLI3 → CLI4. Each client has one Core entry and 14 roles. Once installed, the Learning companion remains available through Core-only and Visualisation-only updates. An omitted Visualisation plugin keeps its registration and recording settings. If Core cannot be updated separately, fail before writing and explain the required coordinated update. Exercise both clients together, reversed flags, duplicates, reruns, dry-run, check, cancellation, retry and addon removal. Keep recordings and lessons intact. On an unsupported host, unavailable artifact or unresolved conflict, nothing changes. Verify fresh native discovery on Apple silicon before claiming support. Stub results alone are insufficient.

[OpenSpec requirement](../../changes/deliver-optional-visualisation/specs/visualisation-installation/spec.md#requirement-vis2-install-visualisation-with-a-single-core-workflow)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Fresh native profile](../../changes/deliver-optional-visualisation/specs/visualisation-installation/spec.md#scenario-vis2-fresh-native-profile) | CLI2 or CLI3 runs for Codex, Claude or both on supported Apple silicon | one integrated provider supplies each workflow, Codex gets matching native roles, Claude uses its bundled roles, each has 14 roles and only CLI3 adds the Learning companion |
| [Managed switch](../../changes/deliver-optional-visualisation/specs/visualisation-installation/spec.md#scenario-vis2-managed-switch) | a managed profile follows CLI1 then CLI2 then CLI3 | preview identifies the reversible switch, native registration uses a persistent source, one Core entry remains and fresh installs keep recording and per-project learning off |
| [Preserved addons](../../changes/deliver-optional-visualisation/specs/visualisation-installation/spec.md#scenario-vis2-preserved-addons) | CLI4 updates Core alone or just one requested capability after both were installed | the omitted companion, registration, preferences and data remain unchanged and a Core update requiring a coordinated plugin change stops before writing with guidance |
| [Failure and recovery](../../changes/deliver-optional-visualisation/specs/visualisation-installation/spec.md#scenario-vis2-failure-and-recovery) | a target, platform, artifact, required tool or profile is unavailable, or installation is interrupted after registration | preflight failures leave every client untouched and interrupted work can resume or be undone once without losing settings, lessons or recordings |
| [Native confirmation](../../changes/deliver-optional-visualisation/specs/visualisation-installation/spec.md#scenario-vis2-native-confirmation) | reordered selections, duplicates, reruns, check and explicit Visualisation removal are exercised in disposable profiles | the actual clients discover the expected single entry and roles, removal leaves usable Core and preserved data, and stub-only results cannot qualify the feature |

## Evidence to retain

Retain disposable native readback, role and companion inventories, recording and enrollment states and interruption recovery results for Codex and Claude on Apple silicon.
