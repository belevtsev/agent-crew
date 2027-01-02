# INS2 · Honor the clients named for rollback

[Story index](README.md#a01) · [A01 design](../../changes/select-core-and-addons/design.md) · [Tasks 2.1–2.2](../../changes/select-core-and-addons/tasks.md#2-ins2-honor-the-clients-named-for-rollback) · [Verification](../verification.md)

**P0** · Installer · Base plan · Planned

Review entries · [H01](../findings.md#h01), [R06](../findings.md#r06)

## Outcome

Rollback must restore a whole eligible transaction only when its affected clients are covered by the current selection, including during preview and recovery.

## Dependencies

- Requires — [INS1](INS1.md).
- Direct dependents — [INS6](INS6.md).
- Earliest stage — 2.

## Work boundary

Compute affected clients from actual additions, replacements and retirements on the before and after receipts. A carried-forward client entry alone does not make that client part of the change. Keep the head transaction indivisible.

**Affected paths at the reviewed revision**

[`installer/install.sh.in`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in) · [`tests/test_addons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_addons.py)

## Acceptance criteria

Install Claude then Codex, and repeat in reverse. A rollback naming only the wrong client exits nonzero, reports the required targets and changes no files or heads. A subset of a joint change also refuses. A matching request succeeds once. Preview, retry and recovery enforce the same rule, preserving a runtime still in use.

[OpenSpec requirement](../../changes/select-core-and-addons/specs/addon-selection/spec.md#requirement-ins2-honor-the-clients-named-for-rollback)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Wrong client](../../changes/select-core-and-addons/specs/addon-selection/spec.md#scenario-ins2-wrong-client) | Claude is installed first and Codex is added later, then only Claude is selected for undo, or the client order is reversed | the request fails before writing, identifies the required client and keeps both skills and heads intact |
| [Partial joint selection](../../changes/select-core-and-addons/specs/addon-selection/spec.md#scenario-ins2-partial-joint-selection) | a single change affected both clients and only one is selected | preview, execution and interrupted recovery all reject that subset without modifying either profile |
| [Carried client](../../changes/select-core-and-addons/specs/addon-selection/spec.md#scenario-ins2-carried-client) | the current head retains one unchanged client and adds or retires a file for the selected client | the carried row alone does not block the matching undo, which affects only the changed client and keeps all required shared files |

## Evidence to retain

Compare the requested and affected clients with each profile inventory, addon head and remaining shared runtime after each undo.
