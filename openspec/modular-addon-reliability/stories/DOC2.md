# DOC2 · Publish commands that match each installation mode

[Story index](README.md#a09) · [A09 design](../../changes/document-modular-installation/design.md) · [Tasks 2.1–2.2](../../changes/document-modular-installation/tasks.md#2-doc2-publish-commands-that-match-each-installation-mode) · [Verification](../verification.md)

**P1** · Documentation · Base plan · Planned

Review entries · [H05](../findings.md#h05), [R07](../findings.md#r07), [R13](../findings.md#r13), [R48](../findings.md#r48), [R51](../findings.md#r51) · [CLI cases](../README.md#installer-contract) · CLI1, CLI2, CLI3, CLI4

## Outcome

Published guides, generated plugin instructions and help must describe the same additive installation, opt-in, update, check and recovery behavior.

## Dependencies

- Requires — [DOC1](DOC1.md), [INS7](INS7.md).
- Direct dependents — [V1](../verification.md).
- Earliest stage — 5.

## Work boundary

Lead with the three fresh-install commands and the CLI4 update example. Explain that omitted addons stay installed and require explicit removal. Show the public names in help, `--list-addons`, diagnostics, generated guides and skill instructions. Document the supported targets, Apple silicon requirement, matching local bundles, explicit opt-ins, roles-only advanced mode, checks and rollback scope. Label a feature unavailable when its package is absent.

**Affected paths at the reviewed revision**

[`docs/install.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/install.md) · [`docs/addons.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/addons.md) · [`docs/tools.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/tools.md) · [`tools/prepare_directories.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/prepare_directories.py) · [`skills/agent-crew/references/archify.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/skills/agent-crew/references/archify.md)

## Acceptance criteria

Exercise the examples in disposable profiles using local and simulated download sources. CLI1 selects Core alone on a fresh profile. On a repeat run it leaves existing addons intact. CLI2 and CLI3 need no extra flags. Existing plugins keep one Core entry, including when adding Archify. A clean local install never skips Core because `--addon-bundle` is present. CLI4 covers both no flags beyond the target and a single named addon after both are installed. The generated README agrees with installer help. The uninstall procedure retains lessons.

[OpenSpec requirement](../../changes/document-modular-installation/specs/modular-installation-guidance/spec.md#requirement-doc2-publish-commands-that-match-each-installation-mode)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Fresh examples](../../changes/document-modular-installation/specs/modular-installation-guidance/spec.md#scenario-doc2-fresh-examples) | a reader follows CLI1, CLI2 or CLI3 on a supported clean profile | the result matches the documented selection without extra user build steps or roles-only flags, even when a local addon bundle is supplied |
| [Update examples](../../changes/document-modular-installation/specs/modular-installation-guidance/spec.md#scenario-doc2-update-examples) | a user with both addons runs only the target command or names a single addon | the guide states that CLI4 preserves omitted addons, and explicit removal leaves lessons intact |
| [Plugin guidance](../../changes/document-modular-installation/specs/modular-installation-guidance/spec.md#scenario-doc2-plugin-guidance) | a plugin user follows the generated README to add Archify or check an installed companion | only one Core workflow remains and the documented commands select exactly the intended clients and companions |
| [Availability](../../changes/document-modular-installation/specs/modular-installation-guidance/spec.md#scenario-doc2-availability) | the local build lacks the Mac artifact or a client is unsupported | help, the option table and addon inventory agree on names, prerequisites and availability and explain preview, rollback and explicit activation |

## Evidence to retain

Retain the generated instructions and the observed installation inventory for each example using disposable profiles and local or simulated remote assets.
