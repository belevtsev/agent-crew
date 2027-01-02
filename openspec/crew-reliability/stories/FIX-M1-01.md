# FIX-M1-01 · Specify the five-client installation matrix

[Story index](README.md#f08) · [Finding M1](../findings.md#m1) · [F08 design](../../changes/define-five-client-clean-installs/design.md) · [Tasks 1.1–1.2](../../changes/define-five-client-clean-installs/tasks.md#1-fix-m1-01-specify-the-five-client-installation-matrix)

**P3** · Five-client coverage · Critical review · Proposed lead coder_pro

## Outcome

The expected client matrix must enumerate Codex, Claude Code, Gemini CLI, Cursor and Antigravity and independently specify selection, destinations, roles, settings and diagnostics.

## Dependencies

- Requires — None.
- Direct dependents — [FIX-M1-02](FIX-M1-02.md).
- Earliest stage — 1.

## Work boundary

Define hand-checked fixtures for native role filenames and settings, shared readers and configuration overrides. Name the resolver’s expected targets before rendering any product output. Preserve documented host limitations.

**Affected paths at review time**

- [installer/install.sh.in](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in)
- [installer/doctor.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/doctor.py)
- [tools/build.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/build.py)
- [docs/install.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/install.md)
- [tests/test_multi_client.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_multi_client.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md#requirement-fix-m1-01-specify-the-five-client-installation-matrix) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Selection modes](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md#scenario-fix-m1-01-selection-modes) | the user chooses each client, both, all, reordered lists, repeated target tokens or no target | both means Codex and Claude, all includes all five, repeated names resolve once and automatic discovery selects only detected Codex and Claude installations |
| [Invalid selection](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md#scenario-fix-m1-01-invalid-selection) | an empty token, unknown target, incompatible choice or overlapping destinations cannot be resolved safely | the operation gives a diagnostic before profile or receipt writes |
| [Settings and boundaries](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md#scenario-fix-m1-01-settings-and-boundaries) | the fixture lists the five default roots, supported overrides and role settings | each client has an independent expectation for settings, role names, skill paths and read-only diagnosis, and no setup changes consent |

## Evidence to retain

Keep a versioned fixture table, owners of shared paths and expected exit classes for every selection. Compare the table with the published current-client contracts.
