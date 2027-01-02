# EV1 · Use one addon identity map for evaluation

[Story index](README.md#a06) · [A06 design](../../changes/bind-addon-evaluation-evidence/design.md) · [Tasks 1.1–1.2](../../changes/bind-addon-evaluation-evidence/tasks.md#1-ev1-use-one-addon-identity-map-for-evaluation) · [Verification](../verification.md)

**P1** · Evaluation · Base plan · Planned

Review entries · [H03](../findings.md#h03), [R44](../findings.md#r44), [R46](../findings.md#r46)

## Outcome

Evaluation must resolve each public addon name to one matching archive and reuse that identity map for installation, checking, case execution and reporting.

## Dependencies

- Requires — [INS5](INS5.md).
- Direct dependents — [EV2](EV2.md).
- Earliest stage — 3.

## Work boundary

Use the same public-name mapping as the installer. Read archive identities once and require an exact one-to-one match with requested IDs. Stage canonical names or reject unsupported naming consistently. Pass one resolved mapping through setup, check, every balanced run and reporting. Keep native plugin verification in VIS2, separate from archive-only evaluation.

**Affected paths at the reviewed revision**

[`tools/live_eval.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/live_eval.py) · [`installer/install.sh.in`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/installer/install.sh.in) · [`tests/test_live.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_live.py)

## Acceptance criteria

Swap archive argument order and retain the correct SHA-256 for each name. Locally renamed valid archives work consistently or fail before setup with a clear explanation. Missing metadata, duplicates and unmatched archives produce a structured evaluation failure. The premium control stays Core-only. A request for `self-improving` reports the digest of the `learning` archive. A native plugin request never passes through the archive reader.

[OpenSpec requirement](../../changes/bind-addon-evaluation-evidence/specs/addon-evaluation-contract/spec.md#requirement-ev1-use-one-addon-identity-map-for-evaluation)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Reversed archive order](../../changes/bind-addon-evaluation-evidence/specs/addon-evaluation-contract/spec.md#scenario-ev1-reversed-archive-order) | the Archify and Learning bundle arguments are supplied in the reverse order to the addon names | each reported digest matches the archive actually installed under that identity, including self-improving mapped to learning |
| [Renamed archive](../../changes/bind-addon-evaluation-evidence/specs/addon-evaluation-contract/spec.md#scenario-ev1-renamed-archive) | a local file has a different name and valid manifest identity | the evaluator stages the canonical name or rejects unsupported naming before setup with a clear message, consistently across preflight and cases |
| [Invalid mapping](../../changes/bind-addon-evaluation-evidence/specs/addon-evaluation-contract/spec.md#scenario-ev1-invalid-mapping) | metadata is missing, a bundle is duplicated or unmatched, or a native plugin is supplied to an archive check | the evaluator returns a structured failure without a traceback or partial setup and directs native plugin verification to its own path |
| [Control variant](../../changes/bind-addon-evaluation-evidence/specs/addon-evaluation-contract/spec.md#scenario-ev1-control-variant) | balanced trials request addons and the comparison includes premium | every balanced case receives the same mapping and the premium control remains Core-only |

## Evidence to retain

Retain the selected IDs, independent fixture hashes and preflight and simulated case reports for both argument orders.
