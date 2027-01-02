# DX3 · Distinguish plugin management from archive installation

[Story index](README.md#a05) · [A05 design](../../changes/diagnose-managed-addons/design.md) · [Tasks 3.1–3.2](../../changes/diagnose-managed-addons/tasks.md#3-dx3-distinguish-plugin-management-from-archive-installation) · [Verification](../verification.md)

**P2** · Diagnostics · Base plan · Planned

Review entries · [L01](../findings.md#l01) · [CLI cases](../README.md#installer-contract) · CLI2, CLI3

## Outcome

The addon inventory must identify client-managed Visualisation separately from archive addons and distinguish installation, availability and activation.

## Dependencies

- Requires — None.
- Direct dependents — [VIS2](VIS2.md), [V1](../verification.md).
- Earliest stage — 1.

## Work boundary

Show public addon names with supported targets and platforms. Read the integrated plugin’s local receipt separately from archive receipts. Report plugin-managed or unknown when the native state cannot be established offline. Distinguish installed software from recording or project enrollment.

**Affected paths at the reviewed revision**

[`installer/install.sh.in`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in) · [`addons/pixel-office/addon.toml`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/pixel-office/addon.toml) · [`tests/test_addons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_addons.py)

## Acceptance criteria

List addons with no archive, with each archive present and with a plugin-style fixture. Pixel Office never appears absent solely because a shared archive directory is missing. Listing is offline and read-only. An installed but inactive addon is distinguishable from one unavailable on the host.

[OpenSpec requirement](../../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md#requirement-dx3-distinguish-plugin-management-from-archive-installation)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Archive inventory](../../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md#scenario-dx3-archive-inventory) | no archive, Archify alone or Learning alone is present | listing shows each public name and its supported clients and platforms with status from the applicable receipts |
| [Plugin inventory](../../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md#scenario-dx3-plugin-inventory) | the integrated plugin is present without an archive directory or native state cannot be established | listing uses the local plugin evidence or reports plugin-managed or unknown and never concludes absence from the shared directory alone |
| [Activation](../../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md#scenario-dx3-activation) | software is installed with recording or project enrollment off | the status distinguishes inactivity from package unavailability without starting clients, changing consent or writing state |

## Evidence to retain

Retain the offline catalog output for empty, archive-only, plugin-managed and unavailable fixtures.
