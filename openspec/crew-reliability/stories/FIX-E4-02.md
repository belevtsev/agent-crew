# FIX-E4-02 · Stop collection before an invalid follow-on suite

[Story index](README.md#f06) · [Finding E4](../findings.md#e4) · [F06 design](../../changes/align-evaluation-entry-points/design.md) · [Tasks 2.1–2.2](../../changes/align-evaluation-entry-points/tasks.md#2-fix-e4-02-stop-collection-before-an-invalid-follow-on-suite)

**P2** · Comparison reliability · Critical review · Proposed lead coder_pro

## Outcome

The paired collector must check the completed main evidence before starting the supplemental suite and preserve failure evidence until a valid pair has been published.

## Dependencies

- Requires — [FIX-E4-01](FIX-E4-01.md).
- Direct dependents — [FIX-E4-03](FIX-E4-03.md).
- Earliest stage — 2.

## Work boundary

Validate main admission before dispatch and ensure the attempt receipt survives refusal, interruption or incomplete writes. Preserve partial usage without representing it as a valid completed pair.

**Affected paths at review time**

- [tools/collect_release.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/collect_release.py)
- [tools/live_eval.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_eval.py)
- [tools/check_evidence.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/check_evidence.py)
- [tools/accounting.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/accounting.py)
- [tools/report_output.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/report_output.py)
- [tests/test_release_evidence.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_release_evidence.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md#requirement-fix-e4-02-stop-collection-before-an-invalid-follow-on-suite) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Invalid main report](../../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md#scenario-fix-e4-02-invalid-main-report) | a stub main run returns nominal success with disallowed read-only roles | no supplemental launch occurs, the specific rejection is visible and cost and partial evidence remain available |
| [Interrupted collection](../../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md#scenario-fix-e4-02-interrupted-collection) | the supplemental run or final write fails after a valid main suite | the receipt survives, incomplete output cannot qualify and retry uses a fresh attempt without losing prior spend |
| [Complete pair](../../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md#scenario-fix-e4-02-complete-pair) | both synthetic reports meet their independent admission checks and both outputs are durably written | the supplemental suite starts exactly once and only then can the receipt be retired |

## Evidence to retain

Record stub launch counts, attempt files, checkpoint identities and publication state for main failure, partial second-suite failure and clean success.
