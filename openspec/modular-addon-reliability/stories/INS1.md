# INS1 · Validate receipts and bind managed paths to profiles

[Story index](README.md#a01) · [A01 design](../../changes/select-core-and-addons/design.md) · [Tasks 1.1–1.2](../../changes/select-core-and-addons/tasks.md#1-ins1-validate-receipts-and-bind-managed-paths-to-profiles) · [Verification](../verification.md)

**P0** · Installer · Base plan · Planned

Review entries · [R18](../findings.md#r18), [R19](../findings.md#r19)

## Outcome

The installer must validate the complete active receipt and its physical profile and shared roots before comparing, retiring, restoring or writing files.

## Dependencies

- Requires — None.
- Direct dependents — [INS2](INS2.md), [INS5](INS5.md), [INS4](INS4.md), [DX1](DX1.md), [DX2](DX2.md).
- Earliest stage — 1.

## Work boundary

Use one receipt reader for check, preview, install, rollback and recovery. Record the client, resolved profile root, shared data root and managed files. Keep a single owner for shared runtime files.

**Affected paths at the reviewed revision**

[`installer/install.sh.in`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in) · [`tests/test_addons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_addons.py)

## Acceptance criteria

A head with missing, malformed, duplicate or inconsistent managed rows cannot pass check or authorize writes. Changing Claude’s root under the same state directory refuses before retirement. Independently paired profile and state roots work without deleting each other’s files. Cover a shared runtime root and reject conflicting ownership until it can be managed safely.

[OpenSpec requirement](../../changes/select-core-and-addons/specs/addon-selection/spec.md#requirement-ins1-validate-receipts-and-bind-managed-paths-to-profiles)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Damaged history](../../changes/select-core-and-addons/specs/addon-selection/spec.md#scenario-ins1-damaged-history) | a recorded head names missing, malformed, duplicate or inconsistent managed rows | check reports an invalid receipt and preview, install, recovery and rollback make no managed changes |
| [Different profile](../../changes/select-core-and-addons/specs/addon-selection/spec.md#scenario-ins1-different-profile) | a second Claude configuration directory reuses the state assigned to the first | the installer names the pairing problem before retirement and preserves both profiles and the original head |
| [Independent histories](../../changes/select-core-and-addons/specs/addon-selection/spec.md#scenario-ins1-independent-histories) | two profiles have separate state and configuration roots | each can be managed without changing the other profile, and a shared runtime is either coordinated by one owner or rejected before conflicting writes |

## Evidence to retain

Retain before and after inventories, resolved profile labels, selected owners and the read-only result for every receipt fixture.
