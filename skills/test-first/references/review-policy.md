# Review policy

Choose the highest applicable level by impact. Investigate uncertain risk. Honor stricter rules. Behavior changes and implemented Jira stories including docs start at Standard. Check other work against criteria and project rules.

| Level | Scope | Owner | Checks in order |
| --- | --- | --- | --- |
| Simple | Trivial nonbehavioral edit | `agent-crew:coder` | Writer self-check |
| Standard | Bounded, understood low-risk change | `agent-crew:coder` | `agent-crew:verifier` reruns then reviews if eligible |
| Complex | Difficult diagnosis, uncertain dependencies or multiple internal modules | `agent-crew:coder-pro` | `agent-crew:verifier` then `agent-crew:reviewer` |
| Critical | Security, access, financial logic, migrations, persistent state integrity, concurrent writes or races, consequential retries, shared contracts, cross-service behavior or anything else hard to reverse | `agent-crew:coder-pro` | `agent-crew:verifier` then independent `agent-crew:reviewer` and `agent-crew:risk-reviewer` |

The candidate is the exact content under check: a commit, or a base revision plus the listed working-tree changes, including relevant untracked files.

The table assigns team code and tests. Route docs to `agent-crew:docs-writer`, diagrams to `agent-crew:diagram-writer` and other requested artifacts to relevant specialists. Hold if the required writer is unavailable.

Start new verifiers and reviewers who neither authored nor reviewed any revision. Supply criteria, guidance, full diff and evidence. Hold model or effort substitutions until rerun as configured or granted specific user approval. Record only client-confirmed settings.

Combine only for Standard behavior changes with genuine red and green, no material user-visible effect, no implemented Jira story and no stricter separation rule. A material user-visible effect means new or changed screens, wording, output or commands users rely on. Restoring intended behavior is not one. Explicitly assign both stages to `agent-crew:verifier`. Require a passing rerun before diff review and a separate verdict.

For other substantive work or if the verifier cannot review, assign a separate `agent-crew:reviewer` after verification passes or a valid [waiver](exceptions.md).

Only the user may explicitly waive the independent rerun for bounded low-risk Standard behavior changes with genuine red and green outside implemented Jira stories. Never combine a waiver with a red exception.

## Resolve findings

Require each review to start with one plain line `Verdict: approve`, `Verdict: changes requested` for blockers or `Verdict: pending` for gaps, then candidate and evidence. In review-only requests, missing verification is a listed gap and does not alone make the verdict pending. Hold delivery until all required checks and approvals pass on that candidate. Missing, failed, stale or conflicting evidence stays Pending. A check the plan leaves to CI is not missing before it runs. Until it passes, hold the merge, not the commit, push or PR. A push to the target branch counts as the merge. Continue unrelated work.

For a failed rerun, findings or changed scope, dependencies, evidence or candidate, [reassess](findings.md). Every edit invalidates approvals and requires fresh checks and reviews.
