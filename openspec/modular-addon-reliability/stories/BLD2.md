# BLD2 · Preserve script semantics within the installer size budget

[Story index](README.md#a07) · [A07 design](../../changes/verify-modular-release-assets/design.md) · [Tasks 2.1–2.2](../../changes/verify-modular-release-assets/tasks.md#2-bld2-preserve-script-semantics-within-the-installer-size-budget) · [Verification](../verification.md)

**P1** · Build · Base plan · Planned

Review entries · [M05](../findings.md#m05), [R22](../findings.md#r22), [R23](../findings.md#r23)

## Outcome

The build must preserve shell behavior and embedded Python semantics and keep both rendered installers within 131072 bytes including the terminating byte.

## Dependencies

- Requires — None.
- Direct dependents — [V1](../verification.md).
- Earliest stage — 1.

## Work boundary

Protect shell literal and continuation lines or reject unsupported forms during the build. Preserve Python token boundaries and compare syntax trees. Run the size check on each installer change.

**Affected paths at the reviewed revision**

[`tools/build.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/build.py) · [`tests/test_build.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_build.py)

## Acceptance criteria

Compare shell output for quoted and unquoted heredocs, continuation lines, blank lines and comments. Compare Python syntax trees for nested suites, multiline plain and formatted strings, and both shipped doctors on supported versions. Render both profiles, require size plus the terminating byte to stay within 131,072 bytes, then run sh -n and ShellCheck.

[OpenSpec requirement](../../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md#requirement-bld2-preserve-script-semantics-within-the-installer-size-budget)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Shell literals](../../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md#scenario-bld2-shell-literals) | quoted and unquoted heredocs, continuations, indentation, blank lines and comments are compacted | arguments and output agree with the original or the build explicitly rejects the unsupported construct before publishing |
| [Python tokens](../../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md#scenario-bld2-python-tokens) | nested suites and multiline plain and formatted strings are compared with both shipped doctors on supported Python versions | accepted output has an equivalent parsed syntax tree and unsupported input cannot silently change meaning |
| [Argument budget](../../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md#scenario-bld2-argument-budget) | a balanced or premium installer is rendered after an installer change | size plus one byte fits the limit, syntax and ShellCheck pass and an oversized test candidate fails the size check |

## Evidence to retain

Retain original and compacted sample results, syntax-tree comparisons, byte counts and syntax and ShellCheck outcomes for both profiles.
