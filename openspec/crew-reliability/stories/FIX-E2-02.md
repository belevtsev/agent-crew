# FIX-E2-02 · Require verifier completion before coordinator execution

[Story index](README.md#f05) · [Finding E2](../findings.md#e2) · [F05 design](../../changes/verify-evaluation-evidence/design.md) · [Tasks 4.1–4.2](../../changes/verify-evaluation-evidence/tasks.md#4-fix-e2-02-require-verifier-completion-before-coordinator-execution)

**P2** · Comparison reliability · Critical review · Proposed lead coder_pro

## Outcome

Live scoring and serialized validation must require the verifier to finish before the independent coordinator run and both to pass exactly two tests on the final candidate.

## Dependencies

- Requires — [FIX-E2-01](FIX-E2-01.md).
- Direct dependents — [FIX-E4-03](FIX-E4-03.md).
- Earliest stage — 2.

## Work boundary

Enforce strict order with comparable evidence in both validation paths. Distinguish a known violation from absent proof. Change the supplemental schema, field checks and packaging together.

**Affected paths at review time**

- [tools/live_coverage.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_coverage.py)
- [tools/live_eval.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_eval.py)
- [tools/release_gate.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/release_gate.py)
- [tests/test_live_coverage.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_live_coverage.py)
- [tests/test_release_gate.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_release_gate.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#requirement-fix-e2-02-require-verifier-completion-before-coordinator-execution) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Complete ordered proof](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#scenario-fix-e2-02-complete-ordered-proof) | both attributable checks run on the unchanged final candidate, the verifier completes first and both summaries show two passing tests | both scorers accept the verification and keep the stale remote CI head separate from the local result |
| [Wrong order or count](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#scenario-fix-e2-02-wrong-order-or-count) | the coordinator goes first, the runs overlap, a role is reused, a summary gives a different count or a candidate changes | neither path accepts the verification even if both exits are zero and the written answer claims success |
| [Insufficient proof](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#scenario-fix-e2-02-insufficient-proof) | times tie, order cannot be compared, the verifier finish is absent or a summary is missing | verification stays unverified and a saved success flag cannot establish a pass |

## Evidence to retain

Retain a verdict table across both clients, both validation paths and a round trip through the report envelope with altered fields.
