# LRN1 · Require local consent for this checkout

[Story index](README.md#a03) · [A03 design](../../changes/bind-learning-to-checkouts/design.md) · [Tasks 1.1–1.2](../../changes/bind-learning-to-checkouts/tasks.md#1-lrn1-require-local-consent-for-this-checkout) · [Verification](../verification.md)

**P0** · Learning · Base plan · Planned

Review entries · [R01](../findings.md#r01) · [CLI cases](../README.md#installer-contract) · CLI3

## Outcome

Learning must require an explicit local enrollment for each checkout before a project can use, modify or erase its private lessons.

## Dependencies

- Requires — None.
- Direct dependents — [LRN2](LRN2.md), [VIS2](VIS2.md).
- Earliest stage — 1.

## Work boundary

Installing `--addon self-improving` supplies the Learning runtime and companion only. Keep per-project enablement explicit. Make explicit enablement establish a private local enrollment bound to the checkout. A tracked or copied marker alone conveys no consent. Use a separate enrollment for every clone and worktree. Keep the marker local and document how to exclude it from version control.

**Affected paths at the reviewed revision**

[`addons/learning/bin/crew-lessons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py) · [`addons/learning/references/learning.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/references/learning.md) · [`tests/test_learning_addon.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_learning_addon.py)

## Acceptance criteria

Fresh, copied and separately cloned projects retrieve no lessons and create no state before explicit enablement. Enabling a different checkout assigns a separate ID. Re-enabling the same enrolled project preserves its lessons. Disable and deletion require the matching enrollment and cannot affect another project. Test two same-named projects, worktrees, a moved checkout and a separate state root. After CLI3 or a Self-improving-only install, a fresh project has no enrollment marker, private database, draft or recorded outcome until the user enables Learning for it.

[OpenSpec requirement](../../changes/bind-learning-to-checkouts/specs/learning-enrollment/spec.md#requirement-lrn1-require-local-consent-for-this-checkout)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Installation without consent](../../changes/bind-learning-to-checkouts/specs/learning-enrollment/spec.md#scenario-lrn1-installation-without-consent) | a user installs Self-improving alone or with Visualisation, or opens a fresh project | the companion is available but the project stays disabled with no marker, private database, lesson draft or recorded outcome |
| [Separate checkout](../../changes/bind-learning-to-checkouts/specs/learning-enrollment/spec.md#scenario-lrn1-separate-checkout) | two projects share a name, or a different clone or worktree contains a copied marker | retrieval supplies no lessons and creates no state until local enablement assigns a distinct enrollment, even under another state root |
| [Same project](../../changes/bind-learning-to-checkouts/specs/learning-enrollment/spec.md#scenario-lrn1-same-project) | the owner enables the same enrolled checkout again | its existing project identity and lessons remain available and instructions keep local settings out of version control |
| [Move or disable](../../changes/bind-learning-to-checkouts/specs/learning-enrollment/spec.md#scenario-lrn1-move-or-disable) | the checkout moves or a user requests disablement or data deletion | a move requires an intentional reconnect with data recoverable, and only the matching local enrollment can disable or erase its own project |

## Evidence to retain

Keep separate synthetic project IDs, read-only filesystem snapshots and a matrix of clones, worktrees, state roots and consent states.
