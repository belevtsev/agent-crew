---
name: coding-teams
description: Coordinate several stories or repositories in isolated worktrees. For one change use coding-team.
---

# Coding teams

Coordinate each story under [coding-team](../coding-team/SKILL.md) with one shared limit across the batch. Apply [review policy](../test-first/references/review-policy.md) independently. `agent-crew:architect` writes each story's plan under coding-team rules. One `agent-crew:architect` also sets dependencies and order across stories. Resolve [routing](../coding-team/references/skill-routing.md) for each affected directory and stage per checkout. Status, plans and reviews stay read-only, including branches and worktrees.

For authorized implementation follow [batch execution](references/batch-execution.md).

1. Read tickets via `agent-crew:jira` when available. Record criteria, repositories, upstream revisions and conflicts. Hold stories with missing criteria until supplied by the user or reliable evidence. Block only affected stories and dependents.
2. Check existing worktrees and branches. Assign `agent-crew:github` authorized setup of a separate branch and worktree per story and repository from a recorded base. Assign the writer its paths and checkout. Serialize conflicts and contended resources.
3. Track the assigned writer's [test-first](../test-first/SKILL.md) evidence per behavior and worktree. Every implemented Jira story including docs requires at least Standard, fresh passing `agent-crew:verifier` then separate `agent-crew:reviewer`. Add `agent-crew:risk-reviewer` for Critical stories. No combined assignment or verifier waiver applies to an implemented Jira story.

Report per story criteria covered and open, sources, applied skills, repositories, branches, worktrees, revisions, checks, findings, dispositions, integration results and delivery separately. Keep evidence and model gaps pending. Preserve branches and worktrees. Require specific authorization for cleanup, Jira updates and other external actions.
