# DX1 · Check installed addons against their receipts

[Story index](README.md#a05) · [A05 design](../../changes/diagnose-managed-addons/design.md) · [Tasks 1.1–1.2](../../changes/diagnose-managed-addons/tasks.md#1-dx1-check-installed-addons-against-their-receipts) · [Verification](../verification.md)

**P1** · Diagnostics · Base plan · Planned

Review entries · [R08](../findings.md#r08), [R09](../findings.md#r09), [R28](../findings.md#r28), [R34](../findings.md#r34)

## Outcome

Offline diagnostics must compare installed data, active receipts and the selected clients’ companion files and distinguish genuine absence from an incomplete installation.

## Dependencies

- Requires — [INS1](INS1.md), [INS5](INS5.md).
- Direct dependents — [V1](../verification.md).
- Earliest stage — 3.

## Work boundary

Pass the normalized state location, shared data root and selected profiles to offline diagnostics. Compare the union of installed data and active receipts. Check recorded files, modes, expected manifest and companion rows. Distinguish a version mismatch from missing or damaged data.

**Affected paths at the reviewed revision**

[`installer/install.sh.in`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in) · [`installer/doctor.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/doctor.py) · [`tests/test_addons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_addons.py)

## Acceptance criteria

Missing addon data with an active head and missing or changed client companions both return nonzero. A known older release gets a version-specific result. Unmanaged leftovers are identified separately. Only genuine absence yields `ADDONS_NONE`. Evaluate the requested profiles without running clients or addon commands and without writing state.

[OpenSpec requirement](../../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md#requirement-dx1-check-installed-addons-against-their-receipts)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Missing payload](../../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md#scenario-dx1-missing-payload) | a valid active head remains but the addon directory disappears | doctor reports the missing managed addon with nonzero status rather than claiming no optional addons are installed |
| [Companion drift](../../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md#scenario-dx1-companion-drift) | a selected client companion is missing, has different contents or lacks a required mode | doctor identifies the affected component and fails even if the shared payload is intact |
| [Inventory mismatch](../../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md#scenario-dx1-inventory-mismatch) | manifest membership, recorded release or data without an active receipt differs from the selected build | the result distinguishes an inventory mismatch, a known older version and unmanaged leftovers without assuming the local manifest alone proves health |
| [Genuine absence](../../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md#scenario-dx1-genuine-absence) | there are no active addon receipts or managed data | doctor reports no installed addons without creating state or executing any client or addon command |

## Evidence to retain

Retain the synthetic state and data inventories, client selections, diagnostic codes and a no-process and no-write check.
