# DX4 · Package declared doctor commands and normalize errors

[Story index](README.md#a05) · [A05 design](../../changes/diagnose-managed-addons/design.md) · [Tasks 4.1–4.2](../../changes/diagnose-managed-addons/tasks.md#4-dx4-package-declared-doctor-commands-and-normalize-errors) · [Verification](../verification.md)

**P2** · Build and diagnostics · Base plan · Planned

Review entries · [R24](../findings.md#r24), [R33](../findings.md#r33), [R15](../findings.md#r15)

## Outcome

Archive builds must include every declared offline doctor command. Standalone Archify diagnostics must return predictable runtime and dependency results.

## Dependencies

- Requires — None.
- Direct dependents — [V1](../verification.md).
- Earliest stage — 1.

## Work boundary

Require each declared archive doctor command to be in the final payload. Reject an unsupported command at build time. Give standalone Archify an explicit unreadable-runtime error and consistent exit codes.

**Affected paths at the reviewed revision**

[`tools/addons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/addons.py) · [`addons/archify/bin/doctor.sh`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/archify/bin/doctor.sh) · [`tests/test_addons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_addons.py) · [`tests/test_archify.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_archify.py)

## Acceptance criteria

Test both shipped archives and one declared command outside packaged directories. Confirm healthy, unreadable, missing runtime, missing Node and unsupported Node paths. Errors contain no absolute paths. Distinguish the standalone runtime test from Core’s offline PATH check.

[OpenSpec requirement](../../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md#requirement-dx4-package-declared-doctor-commands-and-normalize-errors)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Packaged command](../../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md#scenario-dx4-packaged-command) | both shipped archives and a fixture declaring a command outside the packaged members are built | the shipped commands are present in the actual payloads and the unsupported declaration fails at build time |
| [Runtime read](../../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md#scenario-dx4-runtime-read) | the runtime is healthy, missing or unreadable on a supported shell | a healthy runtime with supported Node passes and missing or unreadable data gives a consistent runtime error without private absolute paths |
| [Node availability](../../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md#scenario-dx4-node-availability) | Node is missing or unsupported on the test host | the standalone checker reports a dependency warning distinct from a runtime error while Core limits its offline check to availability on PATH |

## Evidence to retain

Retain the final member list, build rejection and exit-code matrix for standalone and offline diagnostic modes.
