---
name: coding-team
description: Coordinate one feature, bug fix, trivial edit, plan or review. Skip for questions.
---

# Coding team

Use [review policy](../test-first/references/review-policy.md) first and [routing](references/skill-routing.md) for each affected directory and stage. The coordinator is orchestration-only. [Dispatch native subagents](references/assignments.md) and wait. Share six open slots or the client's lower limit. Freeze and check identity read-only. Never author a patch, edit candidate files or run implementation checks. Delegate every fix, however small.

## 1. Understand

Determine mode before writes. Only bounded read-only intake (`agent-crew:lookup`, `agent-crew:context-explorer`, `agent-crew:jira`, `agent-crew:github`) may precede stating observable criteria. Read affected code and any `agent-crew:clarify` brief. For outcome, shared contract or authorization decisions, ask, name your default and wait. If no one can answer, use only a reversible default and disclose it. Hold unresolved contracts or permissions.

Standalone reviews: honor supplied scope and choices. If the PR or diff leaves materially different scopes plausible, ask one question with 2–3 tailored options, recommended first, and wait. If no one can answer, use the recommended scope and disclose it. State scope and criteria before dispatch.

## 2. Plan

Even for Simple, keep plans and reviews read-only. Review only goes to 5. `agent-crew:architect` writes every plan, any size. If unavailable, report it and hold. Never write plans yourself or silently substitute a role or model. Supply criteria, scope, evidence and constraints. Use `agent-crew:architect` for costly decisions too. Plan only reports ordered owners, paths, unrun checks and reviews, then stops.

Before edits [check baseline](references/review.md). For Simple edits, skip the plan, freeze first if committing, require the writer’s self-check on the final candidate, then 6. Otherwise show that plan and continue unless blocked.

## 3. Implement

Follow policy ownership. Hold without a writer. Use [test-first](../test-first/SKILL.md) for every behavior change and `agent-crew:debugger` for unexplained failures. Assign docs to `agent-crew:docs-writer`, requested diagrams to `agent-crew:diagram-writer` via `agent-crew:archify` before freeze.

## 4. Verify

Recheck paths and freeze. Get passing writer checks on it. Assign fresh `agent-crew:verifier` the same candidate, location and rerun unless validly waived. Assign eligible combined review and require approval.

## 5. Review

Review only. Supply criteria, exact head files and the local candidate and full diff, or `agent-crew:github` PR base, head, diff and checks. No reruns, repairs or delivery. Missing verification stays pending. Go to 7.

Start separate implementation reviews only after verification passes or valid waiver. For standalone or separate review use `agent-crew:reviewer`, plus `agent-crew:risk-reviewer` for Critical. Send a failed rerun or blocker to the same implementation owner, then repeat from 4. After two failed fixes, stop retries.

## 6. Deliver

Hold pending work. Only the user authorizes delivery. Commit only on request per [candidate guide](references/review.md) and otherwise leave approved edits locally. Keep isolated commits on their authorized branch. Assign authorized worktree and branch operations, commits, pushes and PRs to `agent-crew:github`. Before a push, show the user any unapproved commits and wait for approval. External writes, push, merge, release, deployment and cleanup each require specific authorization.

## 7. Report

Lead with the outcome. Then give per-behavior status, candidate checks and decisions, CI, actual delivery, guidance, risks and needed actions separately. Omit empty parts.
