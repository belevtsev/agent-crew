# FIX-W2-01 · Isolate route matching from inherited Git options

[Story index](README.md#f07) · [Finding W2](../findings.md#w2) · [F07 design](../../changes/preserve-verified-workflows/design.md) · [Tasks 3.1–3.2](../../changes/preserve-verified-workflows/tasks.md#3-fix-w2-01-isolate-route-matching-from-inherited-git-options)

**P2** · Required routing · Critical review · Proposed lead coder

## Outcome

The resolver must control Git pathspec interpretation for every subprocess and detect a required map present only in the index or trusted revision.

## Dependencies

- Requires — None.
- Direct dependents — None.
- Earliest stage — 1.

## Work boundary

Use the guideline helper’s environment pattern to remove inherited literal, glob, no-glob and case-folding overrides in the child only. Keep existing worktree-root, tracked-base and error checks.

**Affected paths at review time**

- [skills/agent-crew/scripts/route-skills.mjs](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/scripts/route-skills.mjs)
- [skills/agent-crew/scripts/find-guidelines.mjs](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/scripts/find-guidelines.mjs)
- [tests/test_skill_routing.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_skill_routing.py)
- [tests/test_guidelines.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_guidelines.py)

## Acceptance criteria

[OpenSpec requirement](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md#requirement-fix-w2-01-isolate-route-matching-from-inherited-git-options) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Index-only map](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md#scenario-fix-w2-01-index-only-map) | a newly staged map is absent on disk and in HEAD on a case-insensitive volume with GIT_LITERAL_PATHSPECS set to 1 | the resolver reports the missing tracked map and holds resolution instead of returning an empty rule list |
| [Other inherited modes](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md#scenario-fix-w2-01-other-inherited-modes) | glob, no-glob and case-folding settings are varied on both volume types | resolver outcomes match the clean environment for tracked and untracked controls and the parent settings are unchanged |
| [Genuinely absent map](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md#scenario-fix-w2-01-genuinely-absent-map) | worktree, index and relevant base contain no map and all probes complete | resolution succeeds without project rules while a failed probe remains an explicit uncertainty |

## Evidence to retain

Capture the resolver exit, diagnostic and parent environment under both filesystem case modes. Identify any unavailable filesystem coverage explicitly.
