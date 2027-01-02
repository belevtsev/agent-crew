# FIX-W3-02 · Publish consistent instructions for both review modes

[Story index](README.md#f07) · [Finding W3](../findings.md#w3) · [F07 design](../../changes/preserve-verified-workflows/design.md) · [Tasks 5.1–5.2](../../changes/preserve-verified-workflows/tasks.md#5-fix-w3-02-publish-consistent-instructions-for-both-review-modes)

**P2** · Independent audit · Critical review · Proposed lead docs_writer with a separate test owner

## Outcome

Both reviewer instructions and their generated variants must select records for an evidence-only audit and a diff for a change review, preserving independent judgment and read-only operation.

## Dependencies

- Requires — [FIX-W3-01](FIX-W3-01.md).
- Direct dependents — None.
- Earliest stage — 2.

## Work boundary

Replace the unconditional opening direction. Document the reproduced case, why fixtures alone cannot direct an agent, and which text is replaced. Follow the repository wording repair limit and retain review scope and role permissions.

**Affected paths at review time**

- [roles/reviewer.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/roles/reviewer.md)
- [roles/risk_reviewer.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/roles/risk_reviewer.md)
- [skills/agent-crew/references/audit.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/references/audit.md)
- [tools/build.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/build.py)
- [tests/test_native_coordination.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_native_coordination.py)
- [tests/test_plugin_packages.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_plugin_packages.py)
- [tests/test_integrated_plugins.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_integrated_plugins.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md#requirement-fix-w3-02-publish-consistent-instructions-for-both-review-modes) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Generated audit instructions](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md#scenario-fix-w3-02-generated-audit-instructions) | each supported distribution renders the two reviewer roles for the evidence-only case | both roles ask for records, controls and affected callers and permit a substantive challenge without inventing a diff |
| [Missing change evidence](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md#scenario-fix-w3-02-missing-change-evidence) | those same instructions are applied to a change review with no inspectable patch | both roles require the patch and return pending, and no additional permission, writer or model substitution is introduced |

## Evidence to retain

Retain generated-text comparison, required wording checks and the offline case results. Report client behavior separately if it has not been observed.
