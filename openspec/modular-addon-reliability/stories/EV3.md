# EV3 · Separate Core evidence from addon evaluations

[Story index](README.md#a06) · [A06 design](../../changes/bind-addon-evaluation-evidence/design.md) · [Tasks 3.1–3.2](../../changes/bind-addon-evaluation-evidence/tasks.md#3-ev3-separate-core-evidence-from-addon-evaluations) · [Verification](../verification.md)

**P1** · Evaluation and release · Base plan · Planned

Review entries · [H04](../findings.md#h04), [R47](../findings.md#r47)

## Outcome

The release evidence path must distinguish Core qualification from addon comparisons and validate each declared mode against the selected build and variant inputs.

## Dependencies

- Requires — [EV2](EV2.md).
- Direct dependents — [V1](../verification.md).
- Earliest stage — 5.

## Work boundary

Define the expected evaluation mode and variant inputs at collection. Keep Core evidence Core-only. For an addon run, compare the reported IDs, artifacts and catalogs with the selected build, including at final validation. Keep exploratory reports separate until the complete path supports them.

**Affected paths at the reviewed revision**

[`tools/check_evidence.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/check_evidence.py) · [`tools/release_gate.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/release_gate.py) · [`tools/collect_release.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/collect_release.py) · [`tests/test_release_evidence.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_release_evidence.py) · [`tests/test_release_gate.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_release_gate.py)

## Acceptance criteria

An unchanged Core report still validates. A complete addon report only qualifies for its declared comparison. A report with inconsistent variants, identities or catalogs fails or stays explicitly exploratory. Exercise the collector through the gate with offline fixtures. No paid session or live release is required.

[OpenSpec requirement](../../changes/bind-addon-evaluation-evidence/specs/addon-evaluation-contract/spec.md#requirement-ev3-separate-core-evidence-from-addon-evaluations)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Core evidence](../../changes/bind-addon-evaluation-evidence/specs/addon-evaluation-contract/spec.md#scenario-ev3-core-evidence) | an unchanged valid Core-only report passes through collection and final validation | it qualifies for the established Core comparison without acquiring an addon claim |
| [Declared comparison](../../changes/bind-addon-evaluation-evidence/specs/addon-evaluation-contract/spec.md#scenario-ev3-declared-comparison) | a complete addon report matches the selected archive identities, installed skills and observed variant catalogs | the result is associated only with its declared comparison and cannot qualify a different Core-only evaluation |
| [Incomplete evidence](../../changes/bind-addon-evaluation-evidence/specs/addon-evaluation-contract/spec.md#scenario-ev3-incomplete-evidence) | the comparison metadata, archive digest, variant inputs or catalog disagrees with the selected package | the report fails qualification or is explicitly exploratory throughout collection and gating |

## Evidence to retain

Keep the collector output, validator decision and gate decision for each synthetic report without paid calls or live release operations.
