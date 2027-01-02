# INS8 · Prove upgrade, contention and recovery behavior

[Story index](README.md#a02) · [A02 design](../../changes/recover-addon-commands/design.md) · [Tasks 5.1–5.2](../../changes/recover-addon-commands/tasks.md#5-ins8-prove-upgrade-contention-and-recovery-behavior) · [Verification](../verification.md)

**P1** · Installer tests · Base plan · Planned

Review entries · [R15](../findings.md#r15) · [CLI cases](../README.md#installer-contract) · CLI1, CLI2, CLI3, CLI4

## Outcome

Isolated installer regressions must cover actual transitions, failure boundaries and the preservation of omitted addons on macOS and Linux.

## Dependencies

- Requires — [INS7](INS7.md).
- Direct dependents — [V1](../verification.md).
- Earliest stage — 5.

## Work boundary

Add deterministic two-release fixtures and exercise real installer transitions in isolation. Extend the existing constructed journal test with controlled pauses. Keep the key assertions beside each repair.

**Affected paths at the reviewed revision**

[`tests/test_addons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_addons.py) · [`tests/test_installer.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_installer.py)

## Acceptance criteria

Verify correct release URL selection with a local stub, invalid archive rejection before writes, a busy lock, edits on reinstall and undo, retirement and restoration of a dropped file, a failed head move and interrupted cleanup. Exercise I/O failure and stale locks safely. Compare files, modes, heads, journals and cleanup. Run on Linux and macOS. Run CLI1 with no addon downloads or Mac dependency. For CLI4, install both addons and capture their files, versions, receipts, settings, recording state and project enrollment. Repeat the same release, upgrade Core alone, then update each addon separately. After each run compare every omitted addon with its prior snapshot, including after an interrupted retry. Use archive-only fixtures on Linux. Exercise the component plans for CLI2 and CLI3 using test fixtures. VIS2 owns native installation checks.

[OpenSpec requirement](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#requirement-ins8-prove-upgrade-contention-and-recovery-behavior)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Acquisition and contention](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins8-acquisition-and-contention) | a test records the requested release URL and exercises a mismatched download, a busy lock and a stale lock | the correct asset is selected, bad inputs and active contention leave files unchanged, and stale-lock recovery preserves live work |
| [Retire and restore](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins8-retire-and-restore) | two synthetic builds of the current format add and then drop a file, with a separate edited-file control | the obsolete managed file retires and returns on undo while local edits block reinstall or rollback without loss |
| [Failed write](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins8-failed-write) | a controlled head move, I/O operation or cleanup fails during a real transaction | the test observes the failure and proves restoration or safe resumption by comparing contents, modes, heads, journals and temporary files |
| [Preservation matrix](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins8-preservation-matrix) | a clean install is followed by a repeat, Core update, individual addon updates and interrupted retries | CLI1 needs no addon download, and CLI4 preserves every omitted version, file, receipt, setting, recording preference and project enrollment |
| [Platform evidence](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins8-platform-evidence) | the tests run on both hosts using archive fixtures and simulated integrated plans | Linux covers archive-only behavior and both hosts can verify the CLI2 and CLI3 plans without treating a stub as native activation |

## Evidence to retain

Retain deterministic fixture versions, controlled failure points and before and after snapshots. Keep native Mac evidence separate from simulated client checks.
