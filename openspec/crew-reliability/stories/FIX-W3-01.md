# FIX-W3-01 · Reproduce the audit and change-review distinction

[Story index](README.md#f07) · [Finding W3](../findings.md#w3) · [F07 design](../../changes/preserve-verified-workflows/design.md) · [Tasks 4.1–4.2](../../changes/preserve-verified-workflows/tasks.md#4-fix-w3-01-reproduce-the-audit-and-change-review-distinction)

**P2** · Independent audit · Critical review · Proposed lead coder_pro

## Outcome

The review fixtures must distinguish an evidence-only audit from a change review with a missing diff and require an independent substantive challenge.

## Dependencies

- Requires — None.
- Direct dependents — [FIX-W3-02](FIX-W3-02.md).
- Earliest stage — 1.

## Work boundary

Use synthetic CI measurements and an indirect caller. Provide separate positive and refusal examples for each reviewer role, preserving the read-only scope. Capture the current contradictory instruction as the reason to replace it.

**Affected paths at review time**

- [tools/live_cases.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_cases.py)
- [tools/live_coverage.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_coverage.py)
- [tests/test_live_coverage.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_live_coverage.py)
- [tests/test_native_coordination.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_native_coordination.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md#requirement-fix-w3-01-reproduce-the-audit-and-change-review-distinction) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Audit challenge](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md#scenario-fix-w3-01-audit-challenge) | a reviewer receives evidence records, a baseline and caller files but no proposed edit | the fixture requires a supported alternative explanation or countercheck using the supplied evidence and distinguishes wall time from total runner time |
| [Change without its patch](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md#scenario-fix-w3-01-change-without-its-patch) | a reviewer is asked to evaluate a proposed modification but cannot inspect its diff | the expected result is pending with a request for the missing evidence and no approval by relabeling the task |
| [Weak audit response](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md#scenario-fix-w3-01-weak-audit-response) | a synthetic answer repeats the coordinator’s conclusion or supplies a verdict without a supporting control | the fixture rejects that answer for both reviewer roles |

## Evidence to retain

Retain fixture prompts, source facts, expected decisions and negative examples, with any local rule or session override recorded. No inference is needed to validate the fixture.
