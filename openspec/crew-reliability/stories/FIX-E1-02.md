# FIX-E1-02 · Withhold savings on ambiguous root evidence

[Story index](README.md#f05) · [Finding E1](../findings.md#e1) · [F05 design](../../changes/verify-evaluation-evidence/design.md) · [Tasks 2.1–2.2](../../changes/verify-evaluation-evidence/tasks.md#2-fix-e1-02-withhold-savings-on-ambiguous-root-evidence)

**P2** · Comparison reliability · Critical review · Proposed lead coder_pro

## Outcome

The scorer and independent checker must withhold comparative savings for missing or conflicting root attribution and price only attributable usage.

## Dependencies

- Requires — [FIX-E1-01](FIX-E1-01.md).
- Direct dependents — [FIX-E4-03](FIX-E4-03.md).
- Earliest stage — 2.

## Work boundary

Carry the bounded attribution facts into the current main report and update schema checks and repricing together. Require verified model selection for qualification. Preserve separate outcome, effort and cost verdicts.

**Affected paths at review time**

- [tools/live_eval.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_eval.py)
- [tools/accounting.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/accounting.py)
- [tools/check_evidence.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/check_evidence.py)
- [tools/release_gate.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/release_gate.py)
- [tests/test_release_evidence.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_release_evidence.py)
- [tests/test_live.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_live.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#requirement-fix-e1-02-withhold-savings-on-ambiguous-root-evidence) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Known rates](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#scenario-fix-e1-02-known-rates) | a synthetic root has one million uncached input tokens with no output and a matching model | the project fixture rates produce 25 credits for Terra and 200 for Astra and the independent reprice agrees in both cases |
| [Unpriced run](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#scenario-fix-e1-02-unpriced-run) | model evidence is missing, contradicts the selected root or mixes unallocated quantities | the outcome can still be graded, the amount stays unknown, and aggregation cannot claim a saving or silently omit the run |
| [Altered saved claim](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#scenario-fix-e1-02-altered-saved-claim) | a saved root rate, model label or success flag changes without matching primary observations | the checker rejects the inconsistent claim, including after packing and reading the report |

## Evidence to retain

Keep matching and conflicting reports before and after serialization, recalculated fixed-rate rows and the reasons any result was withheld.
