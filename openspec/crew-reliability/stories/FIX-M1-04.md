# FIX-M1-04 · Carry the clean-install contract into the native plan

[Story index](README.md#f08) · [Finding M1](../findings.md#m1) · [F08 design](../../changes/define-five-client-clean-installs/design.md) · [Tasks 4.1–4.2](../../changes/define-five-client-clean-installs/tasks.md#4-fix-m1-04-carry-the-clean-install-contract-into-the-native-plan)

**P3** · Five-client coverage · Critical review · Proposed lead docs_writer with a separate test owner

## Outcome

The future native replacement decision must require fresh-install and diagnostic parity for all five clients, without requiring older installers, earlier receipts or cross-version conversion.

## Dependencies

- Requires — [FIX-M1-03](FIX-M1-03.md).
- Direct dependents — None.
- Earliest stage — 6.

## Work boundary

Reconcile the named OpenSpec proposals, story cards, scenarios and checklists with the scope crosswalk. Define a future matrix for one native Go executable per platform without Python. Keep the integrated ZIP conditional and any learning expansion separately scoped.

**Affected paths at review time**

- [openspec/evaluations-and-failure-prevention/README.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/openspec/evaluations-and-failure-prevention/README.md)
- [openspec/evaluations-and-failure-prevention/delivery.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/openspec/evaluations-and-failure-prevention/delivery.md)
- [openspec/changes/migrate-native-installation/design.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/openspec/changes/migrate-native-installation/design.md)
- [openspec/changes/provide-offline-diagnostics/design.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/openspec/changes/provide-offline-diagnostics/design.md)
- [openspec/changes/package-native-releases/design.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/openspec/changes/package-native-releases/design.md)
- [openspec/changes/package-integrated-mac-plugin/design.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/openspec/changes/package-integrated-mac-plugin/design.md)
- [openspec/changes/gate-critical-regressions/design.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/openspec/changes/gate-critical-regressions/design.md)

## Acceptance criteria

[OpenSpec requirement](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md#requirement-fix-m1-04-carry-the-clean-install-contract-into-the-native-plan) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Planning reconciliation](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md#scenario-fix-m1-04-planning-reconciliation) | the linked native proposals and cards are examined for older receipt import, version upgrades, downgrade or coexistence requirements | each obsolete criterion is explicitly replaced by fresh setup or same-build recovery, and no remaining prerequisite requires running a previous version |
| [Replacement gate](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md#scenario-fix-m1-04-replacement-gate) | the future native candidate lacks evidence for one supported client, one promised target architecture or a Python-free user path | the proposed replacement remains blocked even if Codex and Claude checks pass, without blocking independent repairs of the current installer |
| [Independent scopes](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md#scenario-fix-m1-04-independent-scopes) | the candidate excludes the integrated Mac ZIP or the project owner has not enabled learning | ordinary setup retains five-client coverage, no new learning or recording authority is inferred, and existing mandatory CI checks remain required |

## Evidence to retain

Keep the requirement-to-fixture mapping, dependency check and strict OpenSpec validation. Mark future native execution pending until a real native build exists.
