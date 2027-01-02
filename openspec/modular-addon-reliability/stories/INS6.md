# INS6 · Plan every requested change before the first write

[Story index](README.md#a02) · [A02 design](../../changes/recover-addon-commands/design.md) · [Tasks 3.1–3.2](../../changes/recover-addon-commands/tasks.md#3-ins6-plan-every-requested-change-before-the-first-write) · [Verification](../verification.md)

**P0** · Installer · Base plan · Planned

Review entries · [B02](../findings.md#b02), [R03](../findings.md#r03), [R16](../findings.md#r16) · [CLI cases](../README.md#installer-contract) · CLI1, CLI2, CLI3

## Outcome

The installer must stage and validate the entire requested operation before the first managed write and recheck the plan under consistently ordered locks.

## Dependencies

- Requires — [INS2](INS2.md), [INS4](INS4.md), [INS5](INS5.md).
- Direct dependents — [INS7](INS7.md).
- Earliest stage — 3.

## Work boundary

Validate target and platform support, then stage the selected Core provider, all addon packages, receipts and per-client plans before writing. A missing plugin or an unsupported client cannot trigger a partial Core installation. Resolve conflicts, available backups and original heads for the whole command. Acquire locks in a fixed order and confirm the plan is still current before publishing any change.

**Affected paths at the reviewed revision**

[`installer/install.sh.in`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in) · [`tests/test_addons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_addons.py) · [`tests/test_balanced_installer.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_balanced_installer.py)

## Acceptance criteria

A missing, mismatched or unusable second archive, edited companion or rollback conflict on the last addon leaves Core settings, client files, heads and previous backups unchanged. Check and dry-run never publish state or repair interrupted work. Repeat with both addon orders.

[OpenSpec requirement](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#requirement-ins6-plan-every-requested-change-before-the-first-write)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Invalid second package](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins6-invalid-second-package) | Core and two addons are requested and the second package is absent, unusable or mismatched | the command stops without changing Core settings, roles, addon files, transaction heads or existing backups |
| [Last component conflict](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins6-last-component-conflict) | a later companion has a local edit, a rollback lacks a backup or another addon has a conflict | the complete plan fails before the first component commits, in either selection order |
| [Changed plan](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins6-changed-plan) | a profile or head changes between initial planning and acquisition of the required locks | the stale plan is refused or recomputed before any managed file is replaced |
| [Read only modes](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins6-read-only-modes) | check or preview encounters unfinished state | it reports the pending work without publishing a head, repairing it or creating managed state |

## Evidence to retain

Compare the complete client, settings, receipt and backup snapshots before and after a failed preflight with both addon orders.
