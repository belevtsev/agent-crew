# INS5 · Select Core with the target and add each requested capability

[Story index](README.md#a01) · [A01 design](../../changes/select-core-and-addons/design.md) · [Tasks 3.1–3.2](../../changes/select-core-and-addons/tasks.md#3-ins5-select-core-with-the-target-and-add-each-requested-capability) · [Verification](../verification.md)

**P0** · Installer · Base plan · Planned

Review entries · [H05](../findings.md#h05), [R07](../findings.md#r07), [R13](../findings.md#r13), [R48](../findings.md#r48) · [CLI cases](../README.md#installer-contract) · CLI1, CLI2, CLI3, CLI4

## Outcome

A named target must select one Core provider and every requested addon, independent of artifact source. Install and update must leave omitted addons unchanged.

## Dependencies

- Requires — [INS1](INS1.md).
- Direct dependents — [INS6](INS6.md), [DX1](DX1.md), [EV1](EV1.md), [DOC3](DOC3.md).
- Earliest stage — 2.

## Work boundary

Resolve `--target NAME` to Core for the named client. Collect each `--addon NAME` without dropping earlier choices. Normalize `visualisation` to `pixel-office` and `self-improving` to `learning` before validation, deduplication and receipt lookup. Keep `archify` optional. Choose the right Core provider for each client, independent of bundle source. No normal command needs `--roles-only`. Plan changes only to Core and explicitly named addons. Carry forward the installed provider and receipts of omitted addons. Never interpret omission as removal.

**Affected paths at the reviewed revision**

[`installer/install.sh.in`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in) · [`tools/build.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/build.py) · [`tools/prepare_directories.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/prepare_directories.py) · [`tests/test_addons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_addons.py) · [`tests/test_multi_client.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_multi_client.py)

## Acceptance criteria

Test CLI1, CLI2 and CLI3 on clean profiles using local and stubbed remote sources. Also test Self-improving alone, adding Archify to an existing plugin, reversed order, repeated names and any supported comma list. Show an actionable error for a missing or unknown addon name. Reject unsupported combinations before writes. The same selection drives preview and check. For CLI4, both a Core-only rerun and a partial addon selection leave every omitted addon unchanged. Preview and check never list an omitted addon for retirement. An explicit roles-only request still permits a requested companion.

[OpenSpec requirement](../../changes/select-core-and-addons/specs/addon-selection/spec.md#requirement-ins5-select-core-with-the-target-and-add-each-requested-capability)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Core only](../../changes/select-core-and-addons/specs/addon-selection/spec.md#scenario-ins5-core-only) | a clean profile receives only `--target` codex or `--target` claude | only that client gets Core and its matching roles, with no optional download, recording, enrollment or new plugin dependency |
| [Additive selection](../../changes/select-core-and-addons/specs/addon-selection/spec.md#scenario-ins5-additive-selection) | the user adds `--addon` visualisation, then also `--addon` self-improving, or selects Self-improving alone | the resolver maps to pixel-office and learning respectively, keeps one Core provider and installs only the requested capabilities for supported clients |
| [Equivalent inputs](../../changes/select-core-and-addons/specs/addon-selection/spec.md#scenario-ins5-equivalent-inputs) | the same selection uses local or downloaded inputs, reordered or repeated flags, or a supported comma list | normalization precedes deduplication, receipt lookup, preview and check, and each capability has one operation per intended scope |
| [Omitted addons](../../changes/select-core-and-addons/specs/addon-selection/spec.md#scenario-ins5-omitted-addons) | both addons are installed and a later run selects Core alone or only one addon | no omitted addon is retired, upgraded, disabled or reconfigured, including in the preview or check plan |
| [Plugin and roles](../../changes/select-core-and-addons/specs/addon-selection/spec.md#scenario-ins5-plugin-and-roles) | a managed plugin gains Archify, or Codex explicitly requests roles-only plus Self-improving | no extra standalone workflow appears and an explicitly requested Learning companion is installed and checked even in roles-only mode |
| [Invalid selection](../../changes/select-core-and-addons/specs/addon-selection/spec.md#scenario-ins5-invalid-selection) | an addon value is missing or unknown or the selected host or client cannot provide it | the installer explains the unsupported request before writing anything, including Core |

## Evidence to retain

Record the normalized selection, client-specific plan, before and after inventories, and absence of enrollment writes for CLI1 through CLI4.
