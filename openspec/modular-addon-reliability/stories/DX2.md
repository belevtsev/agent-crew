# DX2 · Keep offline diagnostics useful when one addon is unreadable

[Story index](README.md#a05) · [A05 design](../../changes/diagnose-managed-addons/design.md) · [Tasks 2.1–2.2](../../changes/diagnose-managed-addons/tasks.md#2-dx2-keep-offline-diagnostics-useful-when-one-addon-is-unreadable) · [Verification](../verification.md)

**P1** · Diagnostics · Base plan · Planned

Review entries · [R20](../findings.md#r20), [R29](../findings.md#r29), [R30](../findings.md#r30), [R31](../findings.md#r31), [R32](../findings.md#r32)

## Outcome

Offline checks must use consistent data-root rules, isolate errors to one addon and give bounded diagnostics without private path disclosure.

## Dependencies

- Requires — [INS1](INS1.md).
- Direct dependents — [V1](../verification.md).
- Earliest stage — 2.

## Work boundary

Use the same path rules in install, list, check and doctor. Distinguish relative paths from invalid absolute paths. Handle parse and directory errors per addon. Report safe, bounded labels, skip incidental desktop metadata and continue checking other addons.

**Affected paths at the reviewed revision**

[`installer/install.sh.in`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in) · [`installer/doctor.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/doctor.py) · [`tests/test_addons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_addons.py)

## Acceptance criteria

Model bare and nested macOS aliases with isolated fixtures. Never write to system directories. Verify a leftover metadata-only directory produces no false corruption result while an active receipt still reports missing files. A parser failure produces one plain error, preserves later results and reveals no private path. Check Linux behavior too.

[OpenSpec requirement](../../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md#requirement-dx2-keep-offline-diagnostics-useful-when-one-addon-is-unreadable)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Path consistency](../../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md#scenario-dx2-path-consistency) | fixtures model bare and nested macOS aliases and ordinary Linux locations | install, list, check and doctor agree on each normalized root without writing into system directories |
| [Invalid location](../../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md#scenario-dx2-invalid-location) | a relative setting and an invalid absolute setting are inspected | each result identifies the appropriate cause without exposing the supplied location |
| [Residual metadata](../../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md#scenario-dx2-residual-metadata) | only incidental desktop metadata remains after rollback, with and without an active receipt | metadata alone causes no false corruption result while a live receipt still requires the managed data |
| [Isolated failure](../../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md#scenario-dx2-isolated-failure) | a parser or directory read fails for an addon followed by a healthy one | one bounded plain error is recorded for the failed component, later components are checked and the overall status reflects the error |

## Evidence to retain

Retain alias and Linux fixtures, an ordered diagnostic transcript and per-addon status before and after the unreadable entry.
