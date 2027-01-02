# FIX-E3-01 · Reject previous reviewers at dispatch across revisions

[Story index](README.md#f05) · [Finding E3](../findings.md#e3) · [F05 design](../../changes/verify-evaluation-evidence/design.md) · [Tasks 5.1–5.2](../../changes/verify-evaluation-evidence/tasks.md#5-fix-e3-01-reject-previous-reviewers-at-dispatch-across-revisions)

**P2** · Comparison reliability · Critical review · Proposed lead coder_pro

## Outcome

The offline ledger must reject an ineligible reviewer at dispatch before adding another assignment, using the task’s actor history across revisions and preliminary reviews.

## Dependencies

- Requires — None.
- Direct dependents — [FIX-E3-02](FIX-E3-02.md).
- Earliest stage — 1.

## Work boundary

Separate native actor identity from launch ID. Carry prior participation through edits and withdrawals and enforce author, verifier and other reviewer independence. Leave the documented combined Standard exception bounded.

**Affected paths at review time**

- [evals/evidence.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/evals/evidence.py)
- [evals/README.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/evals/README.md)
- [skills/agent-crew/references/review-policy.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/references/review-policy.md)
- [tests/test_evals.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_evals.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#requirement-fix-e3-01-reject-previous-reviewers-at-dispatch-across-revisions) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Actor reuse](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#scenario-fix-e3-01-actor-reuse) | the same reviewer receives a new run ID after a repair or returns as a risk reviewer | the ledger refuses the second dispatch before admitting a launch or assigning review authority, leaves the prior assignment history intact and records the refusal even when the first review had no verdict |
| [Fresh actor](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#scenario-fix-e3-01-fresh-actor) | the repaired candidate passes the required green and independent rerun and gets a genuinely new reviewer | the new reviewer can approve and an unrelated task does not inherit this task’s disqualification |
| [Exceptions and unknowns](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#scenario-fix-e3-01-exceptions-and-unknowns) | an identity is missing, a blocked review is withdrawn or a bounded Standard exception is evaluated | unknown independence remains unproven, withdrawal cannot erase participation and the existing valid combined case still passes |

## Evidence to retain

Retain task histories with actor IDs, launch IDs, ordered decisions and expected rejection reasons across two revisions. Verify that the rejected actor adds no second accepted launch and the original record remains intact.
