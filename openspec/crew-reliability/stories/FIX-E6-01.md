# FIX-E6-01 · Explain which reports qualify for evidence checks

[Story index](README.md#f06) · [Finding E6](../findings.md#e6) · [F06 design](../../changes/align-evaluation-entry-points/design.md) · [Tasks 4.1–4.2](../../changes/align-evaluation-entry-points/tasks.md#4-fix-e6-01-explain-which-reports-qualify-for-evidence-checks)

**P3** · Report guidance · Critical review · Proposed lead docs_writer with a separate test owner

## Outcome

The checker must identify the paired collector as the source of revision-bound reports and explain why standalone reports cannot qualify.

## Dependencies

- Requires — None.
- Direct dependents — [FIX-E4-03](FIX-E4-03.md).
- Earliest stage — 1.

## Work boundary

Align the header, help, refusal text and guide. Keep standalone producer identity null. Explain the distinction between the main report pair and a complete main-plus-supplemental envelope.

**Affected paths at review time**

- [tools/check_evidence.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/check_evidence.py)
- [tools/report_output.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/report_output.py)
- [tools/collect_release.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/collect_release.py)
- [docs/live-evaluation.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/live-evaluation.md)
- [tests/test_release_evidence.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_release_evidence.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md#requirement-fix-e6-01-explain-which-reports-qualify-for-evidence-checks) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Standalone output](../../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md#scenario-fix-e6-01-standalone-output) | a user supplies a standalone full-suite report without a producer commit | the checker refuses qualification and names the paired collector without starting it or modifying the report |
| [Paired provenance](../../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md#scenario-fix-e6-01-paired-provenance) | the complete fixture carries the reviewed commit, matching evaluator identity and exact package digests | the provenance step passes and a wrong commit or digest is rejected even if all answer checks pass |

## Evidence to retain

Retain help output, a paired synthetic control and refusals for missing or mismatched producer identity. Use no real report or paid session.
