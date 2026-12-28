# Review policy

Choose the highest applicable level by impact. Investigate uncertain risk. Honor stricter rules. Behavior changes and implemented Jira stories including docs start at Standard. Check other work against criteria and project rules.

| Level | Scope | Owner | Checks in order |
| --- | --- | --- | --- |
| Simple | Trivial nonbehavioral edit | `agents-crew:coder` | Writer self-check |
| Standard | Bounded, understood low-risk change | `agents-crew:coder` | `agents-crew:verifier` reruns then reviews if eligible |
| Complex | Difficult diagnosis, uncertain dependencies or multiple internal modules | `agents-crew:coder-pro` | `agents-crew:verifier` then `agents-crew:reviewer` |
| Critical | Security, access, financial logic, migrations, persistent state integrity, concurrent writes or races, consequential retries, shared contracts, cross-service behavior or anything else hard to reverse | `agents-crew:coder-pro` | `agents-crew:verifier` then independent `agents-crew:reviewer` and `agents-crew:risk-reviewer` |

The candidate is the exact content under check: a commit, or a base revision plus the listed working-tree changes, including relevant untracked files.

The table assigns code and tests in team workflows. Route documentation to `agents-crew:docs-writer`, diagrams to `agents-crew:diagram-writer` and other requested artifacts to the relevant specialist. Hold if the required writer is unavailable.

Start new verifiers and reviewers who neither authored nor reviewed any revision. Supply criteria, guidance, full diff and evidence. Hold model or effort substitutions until rerun as configured or granted specific user approval. Record only client-confirmed settings.

Combine only for Standard behavior changes with genuine red and green, no material user-visible effect, no implemented Jira story and no stricter separation rule. A material user-visible effect means new or changed screens, wording, output or commands that users rely on. Restoring intended behavior is not one. Explicitly assign both stages to `agents-crew:verifier`. Require a passing rerun before diff review and a separate verdict.

For other substantive work or if the verifier cannot review, assign a separate `agents-crew:reviewer` after verification passes or a valid [waiver](exceptions.md).

Only the user may explicitly waive the independent rerun for bounded low-risk Standard behavior changes with genuine red and green outside implemented Jira stories. Never combine a waiver with a red exception.

## Resolve findings

Require each review to start with one plain line `Verdict: approve`, `Verdict: changes requested` for blockers or `Verdict: pending` for gaps, followed by candidate and evidence. In a review-only request, missing verification is a listed gap and does not itself make the verdict pending. Hold delivery until all required checks and approvals pass on that candidate. Missing, failed, stale or conflicting evidence stays Pending. Continue unrelated work.

For a failed rerun, findings or changed scope, dependencies, evidence or candidate, [reassess](findings.md). Every edit invalidates approvals and requires fresh checks and reviews.
