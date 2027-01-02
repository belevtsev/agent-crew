# FIX-E4-03 · Reconcile saved and live comparison evidence offline

[Story index](README.md#f06) · [Finding E4](../findings.md#e4) · [F06 design](../../changes/align-evaluation-entry-points/design.md) · [Tasks 5.1–5.2](../../changes/align-evaluation-entry-points/tasks.md#5-fix-e4-03-reconcile-saved-and-live-comparison-evidence-offline)

**P2** · Comparison reliability · Critical review · Proposed lead coder_pro

## Outcome

A complete synthetic comparison must reproduce its eligibility and cost verdicts from primary observations through collection, serialization, packing and independent validation.

## Dependencies

- Requires — [FIX-E1-02](FIX-E1-02.md), [FIX-E2-02](FIX-E2-02.md), [FIX-E3-02](FIX-E3-02.md), [FIX-E4-02](FIX-E4-02.md), [FIX-E5-01](FIX-E5-01.md), [FIX-E6-01](FIX-E6-01.md).
- Direct dependents — None.
- Earliest stage — 3.

## Work boundary

Use a paired fixture covering both clients and all report types. Exercise a mutation of each decision independently. Reject incomplete new schemas without a compatibility reader or calls to an external service.

**Affected paths at review time**

- [tools/check_evidence.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/check_evidence.py)
- [tools/collect_release.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/collect_release.py)
- [tools/release_gate.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/release_gate.py)
- [tests/test_live.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_live.py)
- [tests/test_live_coverage.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_live_coverage.py)
- [tests/test_release_gate.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_release_gate.py)
- [tests/test_release_evidence.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_release_evidence.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md#requirement-fix-e4-03-reconcile-saved-and-live-comparison-evidence-offline) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Valid offline pair](../../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md#scenario-fix-e4-03-valid-offline-pair) | both clients provide eligible synthetic cases, roles, commands, usage and current producer identities | independent checks agree at each stage, public artifacts contain no raw traces and no session has been dispatched |
| [Altered evidence](../../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md#scenario-fix-e4-03-altered-evidence) | one attributed model, reviewer identity, command boundary, test count, roster or producer digest is changed after collection | the checker detects the affected decision without trusting the saved verdict and refuses the unsupported comparison |

## Evidence to retain

Keep a revision-bound discrepancy matrix with fixture IDs, live and saved verdicts, launch counters, price eligibility and retained failure receipts.
