# Three ways to use the team

[Team map](../README.md#how-the-team-works) · [From request to report](#from-request-to-report) · [One change](#one-change) · [Several stories](#several-stories) · [Read-only audit](#read-only-audit)

These examples use fictional tasks and project skills. The diagrams use Codex role names. Claude Code uses hyphens in compound names, so `risk_reviewer` becomes `risk-reviewer`. The main session assigns each specialist directly.

## From request to report

Agent Crew takes one change through seven steps. The coordinator selects the requested mode before the Simple shortcut. `architect` writes every plan. Plan-only requests of any size stop once the coordinator reports it. Review-only requests use the existing diff and check evidence. Both modes stay read-only and skip reruns. Requirements interviews, audits, and requests for a test proposal also stay read-only. The coordinator reports proposed tests as unrun. A review-only verdict judges the diff, lists missing verification as a gap and approves no delivery.

| Step | What happens | Who does it |
| --- | --- | --- |
| 1. Understand | Read the affected code and state the acceptance criteria as observable behaviors. Fill gaps from available Jira or GitHub records through read-only access before implementation or substantive handoffs. | Coordinator, with `lookup`, `context_explorer`, `jira`, or `github` if that helps |
| 2. Plan | Choose the level. Show ordered steps with owners, paths and checks. Simple implementation skips the plan. | `architect` writes the plan. The coordinator chooses the level, supplies the inputs and shows the plan. If `architect` is unavailable, it holds the plan and any edits that need it |
| 3. Implement | Observe the failing check for behavior changes, make the change and pass the same check. Include requested artifacts. | `coder` for Simple and Standard code or tests, `coder_pro` for Complex and Critical, and assigned specialists for other artifacts |
| 4. Verify | Check guidance for the final paths, record the exact Git candidate and collect passing checks. | The coordinator records the candidate. The writer runs the focused check, the control and the checks the plan gives it, or the affected suites and project checks if it gets none, and the plan can give a slow suite to `verifier` or to CI, where it gates the merge. `verifier`, `reviewer` and `risk_reviewer` do not count a suite left to CI as missing evidence. A check left to CI holds only the merge until it passes, not the commit, the push of a task branch or the pull request. A fresh `verifier` reruns when required |
| 5. Review | Judge the same candidate after verification passes. | The same `verifier` for an eligible Standard change, otherwise `reviewer`, plus `risk_reviewer` for Critical |
| 6. Deliver | Carry out only the delivery you authorized. | The coordinator routes delivery and `github` handles authorized Git operations |
| 7. Report | Lead with the outcome, then give the status of each behavior, checks and verdicts, delivery state and open risks. Empty parts are left out. | Coordinator |

If the checkout started clean and you only changed the preview code and added its new test, the team can run the checks there. With unrelated or staged edits, ambiguous scope, or other local inputs that could affect the result, the team isolates the candidate. It confirms the approved literal paths and checks for drift through delivery. These rules apply at every review level. [See candidate and commit checks](../skills/agent-crew/references/review.md).

**When does it ask you something?** When a missing answer would change the outcome, a shared contract or what is authorized, it asks that one question, names its default and waits. In an unattended run it proceeds only on a reversible default and reports it. Work that depends on a contract or authorization choice is held. If you ask for a review and its scope could reasonably mean different things, it offers two or three choices before assigning reviewers. A request with a clear scope continues directly. It also stops after the plan if you asked for a plan only, or if an open decision blocks the first step. If `architect` is unavailable, it stops before the plan and tells you. To continue, [install the matching roles](install.md#match-the-native-roles-to-the-plugin), restore access to the model or approve a substitute.

**What does delivery include?** Only what you asked for, so name the commit, branch or pull request in your request. Without one, the approved change stays uncommitted in your working tree, or in the reported worktree if the team isolated it. Delivery waits until every changed behavior is Verified, Self-verified or Verified with exception. Pending holds it. Work with no behavior change is delivered once the checks and approvals its level requires have passed. A check the plan leaves to CI holds only the merge until it passes, not the commit, the push of a task branch or the pull request. A push to the target branch, the one the change would merge into, counts as the merge.

For an ordinary commit, `github` uses the intended named branch, creating an authorized task branch when requested or needed on a default or detached checkout. It rechecks the approved path inventory, including new files, and commits only those exact literal paths. It holds the commit if a path mixes your edits with the team's work. If a hook rejects the commit, `github` inspects the resulting state and the coordinator routes any repair to the implementation owner. The commit keeps its checks and approvals only if its parent and full tree match the frozen base and tree. A hook that changes the candidate invalidates approval and holds delivery until fresh checks and reviews pass. [Candidate and commit procedures](../skills/agent-crew/references/review.md)

For isolated work, `github` commits only on a dedicated task branch you authorize. For example, if you have staged changes in `notes.md` and ask for a fix in `count.py`, the team can prepare a separate branch for the fix. Your staged notes and original branch stay as they were. The team reports where the change lives and leaves integration to the project’s normal process.

If you ask for a pull request, the coordinator checks the actual push destination, lists any unapproved commits by full ID and waits for your approval. Creating a branch on a populated remote also needs your approval to [keep the base commit and its history reachable](tools.md#github-and-reviews). Then `github` pushes the approved commits, opens the pull request and reads back its URL, head and checks. A failing check there counts as a failed check, so its fix is verified and reviewed again. Pushing that fix needs your approval unless you asked to keep the pull request updated. Merge, release and cleanup each need their own request.

**What if fixes keep failing?** The coordinator returns repairs to the same implementation owner unless the scope or risk requires reassignment. Every fix restarts verification and the required reviews. After two unsuccessful fixes for the same issue, the coordinator stops retrying. A finding on what an earlier repair added, or on the same behavior, counts as the same issue. If every open finding sits in an addition your criteria do not require, the first option is to remove or narrow that addition and list the gap as a follow-up. The coordinator takes that option without asking only if the plan you saw says so, and the result still gets one full round of checks and reviews. If that round fails, or in any other case, it gives you the open findings and options. An unattended run stops there and reports Pending. Only a blocker or a failed check starts another round. The reviewer marks each finding as a blocker or a follow-up. Three kinds of finding always block: an unmet acceptance criterion, an unrequested loss of a rule, and a defect in changed behavior with a concrete failure scenario, unless that defect predates the change and the change neither causes nor exposes it. Once every required review approves, the remaining findings are listed as follow-ups in the report.

## Native delegation

The main conversation is the coordinator. In Codex it asks `spawn_agent` for a named role. In Claude Code it uses `Agent`. Gemini CLI, Cursor and Antigravity use their own subagents. Each client runs the [installed role](roles.md). Where the client supports it, the role has its own model and reasoning setting. Claude Code, Gemini CLI and Antigravity limit the tools of each role. Cursor makes only the inspect and draft roles read-only. In Codex the role has [the permissions of the main session](tools.md#native-tool-access). The coordinator supplies a [bounded handoff](../skills/agent-crew/references/assignments.md), waits for the actual result and decides whether the next step can start. The client manages scheduling and completion. One limit covers all stories, up to six open specialists or the client's lower limit.

For a small internal count fix, `architect` writes a short plan, then `coder` makes the change and records red and green. A fresh verifier reruns the check. When the Standard criteria apply, that same verifier then reviews the diff. Both the passing rerun and an approval must refer to the same candidate. A material user-visible change adds a separate reviewer. A critical retry bug also needs the risk reviewer. [Review policy](../skills/agent-crew/references/review-policy.md)

Use the short guides first. Follow additional instructions when their conditions apply.

| When | Guide |
| --- | --- |
| The checkout has a project skill map | [Rules and stages](../skills/agent-crew/references/skill-routes.md) |
| Other edits could affect checks | [Isolated checks](../skills/agent-crew/references/isolated-git.md) |
| A test needs a stub, red is infeasible or the user requests a waiver | [Evidence exceptions](../skills/agent-crew/references/exceptions.md) |
| A reviewer reports findings or the candidate, scope, dependencies or evidence change | [Findings and reassessment](../skills/agent-crew/references/findings.md) |
| The change removes material code or checks, or a workflow failure needs investigation | [Additional checks](../skills/agent-crew/references/review-cases.md) |
| The task involves GitHub, Jira, documentation or diagrams | [Integration and writing roles](../skills/agent-crew/references/operations.md) |

These are instructions for the native clients. There is no separate scheduling service. Ordinary Git checks need no Python. The [measurement tool](live-evaluation.md#coordinator-token-budget) is optional.

## Guidance and skills

The coordinator discovers applicable project guidelines before matching skills for each planned stage. It reuses discovery within the paths already covered and refreshes it for newly affected directory chains, even in the same module. For moves, it checks both the source and destination chains. It matches again when the checkout, revision, guidance, planned stages or available skills change. Each story and worktree gets its own match. Each specialist receives the relevant requirements and their source paths. [See how discovery works](custom-skills.md#project-guidelines) or [compare the step-by-step examples](skill-routing.md).

![Search for guidelines from the root to the module, then match skills. No match uses the project defaults. A missing requirement holds that step.](diagrams/routing.svg)

## One change

### How much help does this need?

Start [Agent Crew](install.md#use-the-team-by-default) in your client and ask “Fix the item count in the local preview.” The coordinator chooses the [level](../skills/agent-crew/references/review-policy.md) from the actual work. You never need a level flag.

- **Simple** — If the help guide has a typo, `docs_writer` corrects it and checks the rendered text.
- **Standard** — For a local counting bug, `architect` writes a short plan. `coder` then observes a failing example, fixes it and reruns the test. One fresh `verifier` independently reruns it, then checks the diff against empty groups and other callers. The report needs both the result and a reason to approve. This fix corrects a count the preview already showed, so one specialist covers both. A new filter has a material user-visible effect and gets a separate `reviewer` for the diff.
- **Complex** — If the count depends on several internal processing stages, `coder_pro` traces and fixes the cause. A separate `reviewer` checks the change after the `verifier` passes.
- **Critical** — If the count controls a charge, even a one-line change needs both correctness and risk review. If work has already started, the coordinator stops it and shows a revised plan from `architect` before reassigning it. Verify the final candidate and get both reviews. An earlier combined check cannot cover the new risk.

### A Critical change from start to finish

> Fix duplicate orders when a client retries after a timeout. Add a regression test, document retry behavior and keep the change local.

The order service saves an order, but the client never receives the reply. When it tries again, the service creates a second order. This Critical change affects persistent data, so two reviewers examine the same revision independently.

The coordinator first states the criteria: a retry after a lost reply returns the original order ID, exactly one order exists, and a different request still creates its own order. The plan from `architect` names the paths, `coder_pro` as owner, the retry check and both reviews. Nothing in it needs your decision, so work continues.

In this example, `CONTRIBUTING.md` requires the module checks before review. `services/orders/README.md` points the verifier to the order service’s retry suite. `docs/testing.md` gives `coder_pro` a fixture for a lost reply. An accepted `docs/adr/004-idempotency.md` requires replay to return the original order ID, which the reviewers check. The coordinator cites those paths with the applicable requirements in the handoff and report.

The coordinator pairs [test-first guidance](../skills/agent-crew/references/test-first.md) with the project’s `retry-tests` guidance. It includes the requested docs before freezing the candidate for green and independent verification. Once verification passes, the correctness reviewer applies `service-review` while the risk reviewer challenges the failure path independently. The coordinator records both dispositions before delivery.

![Tests pass on revision A, but the risk reviewer finds a duplicate order after a lost reply. The high-risk implementation specialist fixes it and both reviewers reassess revision B.](diagrams/review.svg)

**Which review counts?** Revision A passed its original tests and independent verification. Once `coder_pro` changes the retry logic, the coordinator needs fresh checks and independent verification on revision B, followed by both reviews. A missing or blocking disposition keeps delivery pending. This task asks to keep the change local, so the approved revision stays in the working tree.

[Review rules](../skills/agent-crew/references/review.md) · [Skill instructions](../skills/agent-crew/SKILL.md) · [Editable diagram](diagrams/review.archify.json)

### Test-first evidence

The risk reviewer found a second failure path in revision A. `coder_pro` adds a regression case that simulates a lost reply after the first save. It asserts that replay returns the original ID and exactly one order exists. The commands and results below are illustrative.

| Step | Evidence for the lost-reply case |
| --- | --- |
| Red | `coder_pro` runs `./check orders retry-lost-reply` on A with the new test. It exits 1 with one test run and no skips. Expected `order-17`, got `order-18`. |
| Candidate | `coder_pro` fixes the retry behavior and the docs writer updates the retry instructions. The coordinator freezes B with both changes. |
| Green | `coder_pro` reruns the same command on B. It exits 0 with one pass and no skips. The unchanged assertions confirm `order-17` and one order. The control and all 28 tests in `./check orders` pass. |
| Independent verification | A fresh `verifier` confirms B before and after running `./check orders retry-lost-reply`. It records exit 0, one pass and no skips. |
| Review | After verification passes, the correctness and risk reviewers both assess B and record accepting dispositions. Any later edit would require fresh checks, verification and reviews. |
| Delivery | The coordinator cites B, its checks and both dispositions in the report and leaves the change in the working tree, uncommitted. |

**When is an exception justified?** Suppose a fix arrived before a regression test and the original environment is no longer available. A recorded failed attempt to restore that environment explains the gap. It cannot establish red.

If a documented project rule or explicit user decision allows a red exception for this case, cite it. For example, a project’s `docs/testing.md` permits replaying a recorded failure in memory. On B, including the updated retry instructions, `coder_pro` runs `./check orders replay-in-memory` to green and a fresh verifier independently reruns it. Each records one pass, no skips and exit 0. The check confirms the replay ID and order count. Database transaction behavior remains unverified. Schedule a database replay when the fixture returns.

With that justification, all required checks and accepting review dispositions recorded after verification, report **verified with exception**. Without permission, an adequate alternative, a passing run, or independent verification, keep the change **pending**. A red exception still requires integration checks.

**What if the reviewer or verifier made a mistake?** On unchanged code, identify the finding, original review and exact candidate. Record an explicit withdrawal with evidence that disproves the finding. Then obtain a fresh independent review. An approval alone cannot erase a blocker. If a failed rerun has a named setup fault, a fresh `verifier` can repeat it once with the setup corrected and the candidate unchanged. If it fails again, that failure stands. If it passes, the pass replaces only the failed check it repeats, and a blocker stays open until it is resolved or withdrawn.

**Can I skip the independent rerun?** For a bounded low-risk change outside an implemented Jira story, you can explicitly waive that rerun. For example, a local formatting fix still needs a genuine failing assertion, the same check passing after the fix and all applicable reviews. The coordinator records the decision, obtains approval from a separate `reviewer` and reports **Self-verified**. This option never applies to the order retry above, a red exception or an unavailable verifier without your decision.

**What if a new function cannot be imported?** Try a test-only setup. If necessary, record the original tree and a minimal inert stub for the missing entry point separately. The stub may expose the signature but must contain no business logic, change no existing behavior and cause no side effects. Run the test to the intended failure, replace the stub and rerun the same assertion. If the assertion cannot run, request a scoped red exception.

## Several stories

> Implement EX-11, EX-12, and EX-13 in separate worktrees. Report dependencies and verification for each story.

The CSV export needs the order ID that EX-11 adds to the API. EX-13 changes login instructions and can start immediately. Each story has its own branch and worktree. All three share the coordinator’s queue.

The coordinator chooses a level per story. `architect` plans each story, and one `architect` sets the order between them. Every implemented Jira story needs a separate verifier and reviewer, even the EX-13 documentation update. The API story uses `service-design` and the export uses `export-checks`. The independent help update uses `guide-style` for writing and `link-checks` for verification. Each label shows an example of the guidance for that step.

![EX-11 supplies the API revision for EX-12. EX-13 proceeds independently. The coordinator reports all three outcomes separately.](diagrams/stories.svg)

**What can run in parallel?** EX-11 and EX-13 can start together. EX-12 builds against a recorded EX-11 revision. If that revision changes, the coordinator reassesses EX-12. Include each story’s requested docs before freezing its candidate. Check each behavioral implementation for [red, green and independent verification](#test-first-evidence), then record the required independent review dispositions for each implemented story before delivery. Even when EX-12 passes locally, the export depends on EX-11 reaching production.

[Worktrees and dependencies](../skills/agent-crew/references/batch-execution.md) · [Batch guidance](../skills/agent-crew/references/batch.md) · [Editable diagram](diagrams/stories.archify.json)

## Read-only audit

> Compare the two CI runs. Did the change save time or reduce costs? Report only.

The [sample CI runs](../tools/live_cases.py) measure two things. Elapsed time is how long a developer waits. Total runner time adds up the time spent by every job, including jobs running in parallel.

The coordinator uses `ci-baseline` to select comparable runs. A fresh reviewer applies the read-only parts of `service-review` to check equivalent coverage.

![Elapsed time drops from 120 to 85 seconds, while total runner time rises from 130 to 190 seconds. A reviewer checks the comparison before the team reports that billing impact is unknown.](diagrams/audit.svg)

**Can we claim savings?** Developers waited 35 seconds less, while the jobs used 60 more runner seconds. To estimate the bill, check the runner types, applicable rates, and billing rules. The audit stops at the report. It leaves the workflow and repository unchanged.

To score a test suite, the team plants bugs only in disposable copies and records which ones the tests catch.

[CI audit guidance](../skills/agent-crew/references/audit-playbook.md#cicd) · [Audit guidance](../skills/agent-crew/references/audit.md) · [Editable diagram](diagrams/audit.archify.json)

## Edit the diagrams

The [team map](diagrams/team-map.archify.json), [routing diagram](diagrams/routing.archify.json) and three examples use [Archify](tools.md#archify-diagrams). Edit the `.archify.json` file, then render it in a temporary directory. From the repository root, use the bundled launcher with Node.js 18 or newer. These commands render `review` as a sequence. Use `tree` for `team-map` and `workflow` for `routing`, `stories`, or `audit`.

```sh
archify="$PWD/skills/agent-crew/archify/bin/archify.mjs"
```

```sh
work=$(mktemp -d)
```

```sh
cp docs/diagrams/review.archify.json "$work/"
```

```sh
cd "$work"
```

```sh
node "$archify" finalize sequence review.archify.json review.html --quality showcase --json
```

Open `$work/review.html` and choose **Export → SVG · Auto** to follow the reader’s color scheme. Save the SVG beside the source using the same base name. Check the labels and arrow directions at README width in both themes. Commit the source and SVG together. Keep the interactive viewer and check receipts outside the repository.
