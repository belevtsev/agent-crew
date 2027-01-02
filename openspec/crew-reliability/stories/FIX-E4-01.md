# FIX-E4-01 · Align read-only role rules across both scorers

[Story index](README.md#f06) · [Finding E4](../findings.md#e4) · [F06 design](../../changes/align-evaluation-entry-points/design.md) · [Tasks 1.1–1.2](../../changes/align-evaluation-entry-points/tasks.md#1-fix-e4-01-align-read-only-role-rules-across-both-scorers)

**P2** · Comparison reliability · Critical review · Proposed lead coder_pro

## Outcome

The native scorer and report checker must enforce the same case-specific read-only roster and diagnostic reason for each client.

## Dependencies

- Requires — None.
- Direct dependents — [FIX-E4-02](FIX-E4-02.md).
- Earliest stage — 1.

## Work boundary

Centralize allowed and required role sets, normalize native aliases and keep independent checks of actual launches. Preserve legitimate audit reviewer variants and existing implementation worker rules.

**Affected paths at review time**

- [tools/live_cases.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_cases.py)
- [tools/live_eval.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_eval.py)
- [tools/check_evidence.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/check_evidence.py)
- [tests/test_live.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_live.py)
- [tests/test_release_evidence.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_release_evidence.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md#requirement-fix-e4-01-align-read-only-role-rules-across-both-scorers) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Unexpected Jira helper](../../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md#scenario-fix-e4-01-unexpected-jira-helper) | a read-only Jira case launches its required Jira role plus lookup | both paths reject the extra role with the same reason even if the reported facts are correct |
| [Read-only audit](../../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md#scenario-fix-e4-01-read-only-audit) | a read-only audit launches a coder or coder_pro alongside a reviewer | both paths reject the worker while a valid audit using only permitted roles and an eligible reviewer can pass |
| [Native aliases](../../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md#scenario-fix-e4-01-native-aliases) | the same allowed and disallowed rosters are expressed with each client’s native role names | both paths normalize consistently and an unrecognized role cannot silently pass |

## Evidence to retain

Keep a client-by-case table showing the observed roster, live verdict and checker verdict with a correct answer and unchanged checkout in every negative case.
