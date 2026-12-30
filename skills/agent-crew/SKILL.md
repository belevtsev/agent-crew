---
name: agent-crew
description: Coordinate features, bug fixes, multi-story batches, plans, reviews, requirements interviews, audits and TDD. Skip for unrelated questions.
---

# Agent Crew

Infer intent. Plan, review, status and explicit no-write requests stay read-only and take precedence before implementation. Plan and implement on request.

- “Help me settle the acceptance criteria” → [read-only interview](references/clarify.md)
- “Audit our CI and recommend improvements” → [read-only audit](references/audit.md)
- “Implement both independent tickets” → [batch](references/batch.md)
- “Reproduce the bug with a failing test, then fix it” → [focused test-first work](references/test-first.md)

Batch stories or repositories, even with dependencies. Single changes with substeps use the steps below. For status, report from evidence and stop. Keep test proposals read-only and mark them unrun. Use guides here and never invoke another Agent Crew skill.

Use [review policy](references/review-policy.md) first and [routing](references/skill-routing.md) for each affected directory and stage. [Dispatch native subagents](references/assignments.md). Share six open slots or the client's lower limit. Freeze and check identity read-only. Delegate all patch writing, candidate edits, implementation checks and fixes.

## 1. Understand

Only bounded read-only intake (`lookup`, `context_explorer`, `jira`, `github`) may precede stating observable criteria. Read affected code and any requirements brief. For outcome, shared contract or authorization decisions, ask, name your default and wait. If no one can answer, use only a reversible default and disclose it. Hold unresolved contracts or permissions.

Standalone reviews honor supplied scope and choices. For materially different scopes plausible from the PR or diff, ask one question with 2–3 tailored options, recommended first, and wait. If no one can answer, use the recommended scope and disclose it. State scope and criteria before dispatch.

## 2. Plan

Review only goes to 5. `architect` writes every plan, any size. If unavailable, report it and hold. Never write plans yourself or silently substitute a role or model. Supply criteria, scope, evidence and constraints. Use `architect` for costly decisions too. Plan only reports ordered owners, paths, unrun checks and reviews, then stops.

Before edits [check baseline](references/review.md). For Simple edits, skip the plan, freeze first if committing, require the writer’s self-check on the final candidate, then 6. Otherwise show that plan and continue unless blocked.

## 3. Implement

Follow policy ownership. Use [test-first](references/test-first.md) for behavior changes and `debugger` for unexplained failures. Assign docs to `docs_writer` and requested diagrams to `diagram_writer` before freeze.

## 4. Verify

Recheck paths, freeze and get passing writer checks. Assign fresh `verifier` the same candidate, location and rerun unless validly waived. Assign eligible combined review and require approval.

## 5. Review

Review only. Give criteria, exact head files and local candidate with full diff, or `github` PR base, head, diff and checks. No reruns, repairs or delivery. Missing verification stays pending. Go to 7.

Start separate implementation reviews only after verification passes or valid waiver. For standalone or separate review use `reviewer`, plus `risk_reviewer` for Critical. Send a failed rerun or blocker to the same implementation owner, then repeat from 4. After two failed fixes, stop retries.

## 6. Deliver

Hold pending work. Only the user authorizes delivery. Commit only on request per [candidate guide](references/review.md). Otherwise leave approved edits locally. Keep isolated commits on their authorized branch. Assign authorized worktree and branch operations, commits, pushes and PRs to `github`. Before a push, show the user any unapproved commits and wait for approval. External writes, push, merge, release, deployment and cleanup each require specific authorization.

## 7. Report

Lead with the outcome. Separate per-behavior status, candidate checks and decisions, CI, delivery, guidance, risks and next actions. Omit empty parts.
