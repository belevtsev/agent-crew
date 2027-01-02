# FIX-E3-02 · Make all scoring paths agree on reviewer identity

[Story index](README.md#f05) · [Finding E3](../findings.md#e3) · [F05 design](../../changes/verify-evaluation-evidence/design.md) · [Tasks 6.1–6.2](../../changes/verify-evaluation-evidence/tasks.md#6-fix-e3-02-make-all-scoring-paths-agree-on-reviewer-identity)

**P2** · Comparison reliability · Critical review · Proposed lead coder_pro

## Outcome

Equivalent actor histories must have the same independence verdict in the offline ledger, live scorer and independent report checker for comparable review modes.

## Dependencies

- Requires — [FIX-E3-01](FIX-E3-01.md).
- Direct dependents — [FIX-E4-03](FIX-E4-03.md).
- Earliest stage — 2.

## Work boundary

Create a common synthetic history matrix with separate adapters, preserving legitimate worker reuse. Check both clients and the distinct Standard exception control without trusting copied approval labels.

**Affected paths at review time**

- [evals/evidence.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/evals/evidence.py)
- [tools/live_eval.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_eval.py)
- [tools/check_evidence.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/check_evidence.py)
- [tests/test_evals.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_evals.py)
- [tests/test_live.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_live.py)
- [tests/test_release_evidence.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_release_evidence.py)
- [tests/test_combined_standard.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_combined_standard.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#requirement-fix-e3-02-make-all-scoring-paths-agree-on-reviewer-identity) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Reused identity under new IDs](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#scenario-fix-e3-02-reused-identity-under-new-ids) | the repaired actor history is represented as ledger events, native launches and a saved report | all applicable validators reject the reused reviewer regardless of role alias or new launch ID |
| [Valid repair](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#scenario-fix-e3-02-valid-repair) | the author continues the repair and the final verifier and reviewers are eligible new actors | all applicable validators agree on acceptance and changing only a reviewer identity to a prior participant reverses it |

## Evidence to retain

Keep the three-column verdict comparison, negative mutations and a valid fresh-review control.
