# EV2 · Measure the companion catalog actually exposed by each client

[Story index](README.md#a06) · [A06 design](../../changes/bind-addon-evaluation-evidence/design.md) · [Tasks 2.1–2.2](../../changes/bind-addon-evaluation-evidence/tasks.md#2-ev2-measure-the-companion-catalog-actually-exposed-by-each-client) · [Verification](../verification.md)

**P1** · Evaluation · Base plan · Planned

Review entries · [H04](../findings.md#h04), [R45](../findings.md#r45)

## Outcome

Evaluation must keep installed and observed skills separate, with a per-client and per-variant expected catalog that includes each requested companion.

## Dependencies

- Requires — [EV1](EV1.md).
- Direct dependents — [EV3](EV3.md).
- Earliest stage — 4.

## Work boundary

Derive the expected catalog per client and variant. Record installed files separately from native observations. Preserve the expected companion and duplicate observations while excluding unrelated personal skills.

**Affected paths at the reviewed revision**

[`tools/live_eval.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/live_eval.py) · [`tools/live_trace.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/live_trace.py) · [`tools/check_evidence.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/check_evidence.py) · [`tests/test_live.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_live.py) · [`tests/test_live_coverage.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_live_coverage.py)

## Acceptance criteria

For Claude and Codex fixtures, distinguish present, missing, duplicate and unavailable native observations. Missing expected companions fail. An unavailable signal stays unverified. A balanced Learning installation reports both Agent Crew skills. Core-only and Archify-only runs keep the Core catalog. Verify preflight and simulated case execution.

[OpenSpec requirement](../../changes/bind-addon-evaluation-evidence/specs/addon-evaluation-contract/spec.md#requirement-ev2-measure-the-companion-catalog-actually-exposed-by-each-client)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Expected companion](../../changes/bind-addon-evaluation-evidence/specs/addon-evaluation-contract/spec.md#scenario-ev2-expected-companion) | a balanced Learning setup for Claude or Codex exposes the coordinator and its companion | both appear in the installed inventory and both are recognized in the native observation independently of unrelated personal skills |
| [Missing or duplicate skill](../../changes/bind-addon-evaluation-evidence/specs/addon-evaluation-contract/spec.md#scenario-ev2-missing-or-duplicate-skill) | a native catalog omits the expected companion or includes it twice | the verdict fails and the observation preserves the discrepancy even if the installation inventory was correct |
| [Unavailable signal](../../changes/bind-addon-evaluation-evidence/specs/addon-evaluation-contract/spec.md#scenario-ev2-unavailable-signal) | the client exposes no usable skill observation | the evidence stays unverified and installed files cannot substitute for the missing observation |
| [Core controls](../../changes/bind-addon-evaluation-evidence/specs/addon-evaluation-contract/spec.md#scenario-ev2-core-controls) | a Core-only, premium or Archify-only trial runs | the expected catalog contains only the Core entry and a separate addon trial cannot change its result |

## Evidence to retain

Retain paired synthetic client catalogs, installed inventories and verdicts from preflight through simulated native observations.
