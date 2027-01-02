# INS7 · Resume an interrupted multi-component command

[Story index](README.md#a02) · [A02 design](../../changes/recover-addon-commands/design.md) · [Tasks 4.1–4.2](../../changes/recover-addon-commands/tasks.md#4-ins7-resume-an-interrupted-multi-component-command) · [Verification](../verification.md)

**P0** · Installer · Base plan · Planned

Review entries · [B01](../findings.md#b01), [B02](../findings.md#b02), [R03](../findings.md#r03), [R04](../findings.md#r04)

## Outcome

A command spanning components must retain enough progress to resume once per requested component, across failures between commits and during final cleanup.

## Dependencies

- Requires — [INS3](INS3.md), [INS6](INS6.md).
- Direct dependents — [INS8](INS8.md), [VIS2](VIS2.md), [DOC2](DOC2.md).
- Earliest stage — 4.

## Work boundary

Persist the operation, release identity, canonical component set and application order, profiles, flags, original and intended heads before the first commit. On retry reconcile each real head with this record before asserting that every current head exists. Resume incomplete components only. Keep completion evidence until final cleanup is safe.

**Affected paths at the reviewed revision**

[`installer/install.sh.in`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in) · [`tests/test_addons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_addons.py)

## Acceptance criteria

Stop between components, after the last head change and during cleanup. Include a first component that removed its last head. A matching retry finishes once. A different command cannot silently consume the unfinished request. Changed targets, profiles or unrelated heads refuse with recovery guidance. A genuinely new command after success can roll back one more version. Cover repeated flags, comma lists, Core plus addons and both addon orders.

[OpenSpec requirement](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#requirement-ins7-resume-an-interrupted-multi-component-command)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Interrupted batch](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins7-interrupted-batch) | the first of two addon undos commits and the process stops before the next, including when the first head was removed | the identical retry recognizes the completed component before requiring a live head and finishes only the unfinished undo |
| [Final cleanup](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins7-final-cleanup) | the last intended head has been written and cleanup fails or is interrupted | a matching retry finalizes the same command once and a genuinely new command after completion can undo the next transaction |
| [Different request](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins7-different-request) | a retry names different targets, profiles or release inputs, or observes an unrelated head | the installer preserves unfinished work, refuses to silently consume it and identifies the necessary recovery action |
| [Equivalent batch](../../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md#scenario-ins7-equivalent-batch) | Core plus addons or a multi-addon operation is retried with equivalent repeated, comma-separated or reordered selections | the canonical plan identifies the same components, resumes in its recorded application order and reports any partial progress |

## Evidence to retain

Save the command identity, per-component original and intended heads, completion records and snapshots for every retry boundary.
