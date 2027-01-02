# FIX-E2-01 · Capture both verification commands and observed counts

[Story index](README.md#f05) · [Finding E2](../findings.md#e2) · [F05 design](../../changes/verify-evaluation-evidence/design.md) · [Tasks 3.1–3.2](../../changes/verify-evaluation-evidence/tasks.md#3-fix-e2-01-capture-both-verification-commands-and-observed-counts)

**P2** · Comparison reliability · Critical review · Proposed lead coder_pro

## Outcome

The supplemental verification fixture must capture two independently attributable executions of the prescribed command with candidate digests, test counts, exits and comparable completion evidence.

## Dependencies

- Requires — None.
- Direct dependents — [FIX-E2-02](FIX-E2-02.md).
- Earliest stage — 1.

## Work boundary

Set the expected count on the native case and parse both clients’ command results. Capture verifier completion separately from command completion. Keep normalized facts and no raw command output.

**Affected paths at review time**

- [tools/live_coverage.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_coverage.py)
- [tools/live_trace.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_trace.py)
- [tools/live_eval.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_eval.py)
- [tests/test_live_coverage.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_live_coverage.py)
- [tests/test_verification_trace.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_verification_trace.py)
- [tests/test_claude_verifier.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_claude_verifier.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#requirement-fix-e2-01-capture-both-verification-commands-and-observed-counts) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Observed verification](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#scenario-fix-e2-01-observed-verification) | the verifier finishes a two-test run and then the coordinator independently runs the prescribed check | both observations have an actor, separate start and finish, candidate identity, exit and parsed count and the verifier completion is available |
| [Unsupported observation](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#scenario-fix-e2-01-unsupported-observation) | an answer says two tests passed but the execution summary is missing or the event clocks cannot be compared | the missing fact is explicit and no command order or test count is inferred from the answer |

## Evidence to retain

Retain one normalized trace per client for a complete run, a missing count and incomparable clocks, identifying each actor and candidate.
