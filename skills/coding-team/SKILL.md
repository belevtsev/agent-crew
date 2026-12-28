---
name: coding-team
description: Coordinate a feature, bug fix, edit, plan or review. Skip questions.
---

# Coding team

Use [review policy](../test-first/references/review-policy.md) first and [routing](references/skill-routing.md) per path and stage. The coordinator is orchestration-only. [Use native subagents](references/assignments.md) and wait. Share six open slots or lower limit. Freeze, check identity read-only. Never author a patch, edit candidate files or run implementation checks. Delegate fixes.

## 1. Understand

Determine mode before writes. Read code and any `clarify` brief. Only bounded read-only intake (`lookup`, `context_explorer`, `jira`, `github`) before observable criteria. For outcome, shared contract or authorization decisions, ask with a default and wait. If no one can answer, use only a reversible default and disclose it. Hold unresolved contracts or permissions.

Standalone reviews: honor supplied scope and choices. If a PR, diff or context leaves material ambiguity, ask one brief question with 3–5 tailored options (recommended default and custom input). Await selection. State scope and criteria to the user before dispatch.

## 2. Plan

Even for Simple, keep plans and reviews read-only. Review only goes to 5. Plan only reports ordered owners, paths, unrun checks and reviews. `architect` for cross-component or costly decisions.

Before edits [check baseline](references/review.md). Simple: freeze for commit, get writer’s self-check on the final candidate, then 6. Otherwise show that plan and proceed.

## 3. Implement

Follow policy ownership. Require a writer. Use [test-first](../test-first/SKILL.md) for every behavior change, `debugger` for unexplained failures, `docs_writer` for docs, `diagram_writer` via `archify` for requested diagrams before freeze.

## 4. Verify

Recheck paths, freeze, get passing writer checks. Assign fresh `verifier` the same candidate, location and rerun unless validly waived. Use eligible combined review and require approval.

## 5. Review

Review only: send criteria, exact head files, local candidate and full diff or `github` PR base, head, diff and checks. No reruns, repairs or delivery. Missing verification stays pending. To 7.

Standalone/separate: `reviewer`, plus `risk_reviewer` for Critical. Separate only after verification passes or valid waiver. Send a failed rerun or finding to the same implementation owner, then repeat from 4. After two failed fixes, stop with options. Approved implementation: 6.

## 6. Deliver

Hold pending work. Only the user authorizes delivery. Commit only on request or otherwise leave approved edits locally. Keep isolated commits on their authorized branch. Assign authorized worktree and branch operations, commits, pushes and PRs to `github`. Before a push, show the user any unapproved commits and wait for approval. External writes, push, merge, release, deployment and cleanup each require specific authorization.

## 7. Report

Outcome, per-behavior status, candidate checks and decisions, CI, actual delivery, guidance, risks and needed actions separately.
