# INS3 · Make one rollback safe to retry and keep cancellation working

[Story index](README.md#a02) · [A02 design](../../changes/recover-addon-commands/design.md) · [Tasks 1.1–1.2](../../changes/recover-addon-commands/tasks.md#1-ins3-make-one-rollback-safe-to-retry-and-keep-cancellation-working) · [Verification](../verification.md)

**P0** · Installer · Base plan · Planned

Review entries · [B01](../findings.md#b01), [H02](../findings.md#h02), [R04](../findings.md#r04), [R05](../findings.md#r05)

## Outcome

The installer must make a committed rollback recognizable on retry and restore cancellation handlers when work continues after protected cleanup.

## Dependencies

- Requires — None.
- Direct dependents — [INS7](INS7.md).
- Earliest stage — 1.

## Work boundary

Retain committed rollback evidence during signal cleanup until a matching retry consumes it. Keep Core’s final cleanup protected. Restore handlers at the transition to more work, including the first addon after Core. Bound download waits and report cancellation.

**Affected paths at the reviewed revision**

[`installer/install.sh.in`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in) · [`tests/test_addons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_addons.py) · [`tests/test_installer.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_installer.py)

## Acceptance criteria

Pause immediately before and after head publication, including removal of the last head. Exercise HUP, INT, TERM and a hard stop. A retry returns to the intended head exactly once, including after a second interrupt. During repeated cleanup only interrupt the next unit once prior progress is durable. Terminating an addon after a real Core commit cancels it. Existing Core-only rollback retry tests remain green.

[OpenSpec requirement](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#requirement-ins3-make-one-rollback-safe-to-retry-and-keep-cancellation-working)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Before publication](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins3-before-publication) | an interruption occurs before rollback publishes its head | recovery restores a consistent starting point and retry reaches exactly the requested previous installation |
| [After publication](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins3-after-publication) | HUP, INT, TERM or a hard stop follows publication, including deletion of the last head | committed evidence survives until a matching retry consumes it without undoing another version, even after a second interruption |
| [Next component](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins3-next-component) | a real Core commit completes and a signal arrives while the next addon is being applied | the addon reports cancellation and recovers through its journal while Core-only rollback retains its protected cleanup behavior |
| [Download wait](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins3-download-wait) | an addon download stalls or the user cancels during staging | the wait is bounded, cancellation is honored and no partial payload is committed |

## Evidence to retain

Retain the pause point, process exit, heads, journal and exact retry result for both addon and Core-only cases.
