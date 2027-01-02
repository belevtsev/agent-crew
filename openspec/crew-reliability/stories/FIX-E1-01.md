# FIX-E1-01 · Retain the model behind coordinator token increases

[Story index](README.md#f05) · [Finding E1](../findings.md#e1) · [F05 design](../../changes/verify-evaluation-evidence/design.md) · [Tasks 1.1–1.2](../../changes/verify-evaluation-evidence/tasks.md#1-fix-e1-01-retain-the-model-behind-coordinator-token-increases)

**P2** · Comparison reliability · Critical review · Proposed lead coder_pro

## Outcome

The Codex trace reader must preserve the selected root model and effort separately from evidence attached to each increase in root usage.

## Dependencies

- Requires — None.
- Direct dependents — [FIX-E1-02](FIX-E1-02.md).
- Earliest stage — 1.

## Work boundary

Replace the disposable root attribution path with explicit observations. Deduplicate repeated totals, separate child usage and track missing, mixed and conflicting model or effort evidence even without a reroute event.

**Affected paths at review time**

- [tools/live_trace.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_trace.py)
- [tests/test_verification_trace.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_verification_trace.py)
- [tests/test_live.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_live.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#requirement-fix-e1-01-retain-the-model-behind-coordinator-token-increases) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Stable attribution](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#scenario-fix-e1-01-stable-attribution) | the selected model matches all root usage increases and the rollout repeats the last counter | the reader retains one attribution per increase, counts each quantity once and keeps children separate |
| [Conflicting models](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#scenario-fix-e1-01-conflicting-models) | a Terra selection accompanies an Astra usage increase without an explicit reroute, or two increases name different models | the mismatch or mixture is captured even though the database selection is unchanged |
| [Unknown or invalid evidence](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md#scenario-fix-e1-01-unknown-or-invalid-evidence) | a usage increase lacks an attributable model, the counter regresses or reported effort contradicts the selection | the trace records the precise uncertainty and never converts it into an observed zero or a verified match |

## Evidence to retain

Keep a synthetic thread database and rollout matrix with known token deltas, expected model observations and the ambiguity reason.
