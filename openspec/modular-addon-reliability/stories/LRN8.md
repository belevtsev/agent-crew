# LRN8 · Explain the Learning runtime prerequisite

[Story index](README.md#a03) · [A03 design](../../changes/bind-learning-to-checkouts/design.md) · [Tasks 4.1–4.2](../../changes/bind-learning-to-checkouts/tasks.md#4-lrn8-explain-the-learning-runtime-prerequisite) · [Verification](../verification.md)

**P1** · Learning CLI · Base plan · Planned

Review entries · [R12](../findings.md#r12)

## Outcome

The present Learning CLI must report its Python 3.11 prerequisite clearly before loading version-specific modules and keep that prerequisite scoped to Learning.

## Dependencies

- Requires — None.
- Direct dependents — [V1](../verification.md).
- Earliest stage — 1.

## Work boundary

For the Python CLI in this PR, check the interpreter before loading version-specific modules and document Python 3.11 or later for Learning. Keep the normal installer and Core independent of the optional CLI. Do not add a second runtime or expand the separate Go migration.

**Affected paths at the reviewed revision**

[`addons/learning/bin/crew-lessons.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/bin/crew-lessons.py) · [`docs/addons.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/addons.md) · [`addons/learning/references/learning.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/learning/references/learning.md)

## Acceptance criteria

With an older interpreter every entry point gives a short prerequisite message and a predictable failure. On supported versions help, a disabled lookup and doctor succeed. The offline installer doctor makes no attempt to run the addon or another interpreter and describes what it actually checked.

[OpenSpec requirement](../../changes/bind-learning-to-checkouts/specs/learning-enrollment/spec.md#requirement-lrn8-explain-the-learning-runtime-prerequisite)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Older interpreter](../../changes/bind-learning-to-checkouts/specs/learning-enrollment/spec.md#scenario-lrn8-older-interpreter) | a user invokes any Learning entry point with an older Python interpreter | the CLI gives a short prerequisite message and predictable failure without an import traceback |
| [Supported interpreter](../../changes/bind-learning-to-checkouts/specs/learning-enrollment/spec.md#scenario-lrn8-supported-interpreter) | a supported interpreter runs help, disabled retrieval and doctor | the documented commands succeed in their expected states and disabled retrieval remains read-only |
| [Core isolation](../../changes/bind-learning-to-checkouts/specs/learning-enrollment/spec.md#scenario-lrn8-core-isolation) | a user installs Core alone or runs ordinary offline addon diagnostics | the installer gains no dependency on the Learning CLI and diagnostics never launch the addon or a second interpreter to claim runtime success |

## Evidence to retain

Save supported and unsupported interpreter results and the offline doctor process log for an isolated fixture.
