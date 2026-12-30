# Audit playbook

Read the sections that match the requested focus. Give each specialist the revision, evidence source, expected result, read-only scope, and stopping condition.

## Agent effectiveness

Use only authorized incident examples. Identify the expected outcome, instruction or tool version, observed behavior, and failure evidence. Recreate recurring or severe mistakes with synthetic inputs and controlled tool responses. Capture the failing assertion and a working control. Replay against the same conditions before and after a proposed correction. Use the [coding review guidance](../../coding-team/references/review.md) for fixture evidence rules. Keep raw history and credentials out of reports and fixtures. If reproduction fails, label it unconfirmed.

## Tooling

Use `agent-crew:verifier` to record representative invocations, time waiting, errors, and repeated work. Separate execution, queue time, and scheduling delays when possible. Overlapping calls may save elapsed time while doing more aggregate work. Compare similar tasks, versions, and resources. Send unexplained delays to `agent-crew:debugger` and distinguish the observed bottleneck from a proposed cause.

## Code quality

Use `agent-crew:lookup` for exact references and `agent-crew:context-explorer` for less obvious consumers. Look for genuine duplication, needless indirection, and stale compatibility code. Have an independent reviewer try to find a reason the candidate must remain, including configuration, generated consumers, dynamic loading, and public install paths. A helper called only by the installer is still in use. Report a removal hypothesis separately if available coverage is insufficient.

## Runtime performance

Measure a representative workload before evaluating alternatives. Include an adverse case suited to the change, such as a cold cache, a large fixture, or a transient network failure. Record query counts, CPU, memory, latency, and workload details when relevant. Keep versions and inputs comparable. Confirm the result with a repeated measurement. Repeat the baseline too, and treat a gain inside its spread as unconfirmed. An unreproduced improvement is a hypothesis.

## Test quality

Find the regression a test can detect by inspecting behavior and relevant failure history. Use a deliberately broken fixture and a passing control where feasible. A permanently green check can conceal a regression. Record whether the case fails for the expected reason. Compare equivalent suites when evaluating flakiness, and separate deterministic breakage from intermittent failures. Leave tests intact.

To score a suite, list the behaviors whose silent failure would hurt most before reading its tests, and freeze the list. In a disposable copy have `agent-crew:coder` plant one bug per behavior, one at a time, and have `agent-crew:verifier` run the suite on each. State in the `agent-crew:coder` assignment that this audit authorizes these bugs in that copy, as an exception to its read-only scope and to test-first. Record caught or missed, and count a miss only when a caller could see the difference. Discard the copies, keep nothing planted, and report each miss with the smallest test that would catch it. The audit writes no tests.

## CI/CD

Use `agent-crew:github` for authorized CI records and `agent-crew:verifier` for measurements. Compare equivalent runs, with runner class, concurrency and cache state accounted for when observable. Report time to finish, aggregate runner time, retries, and failures separately. A faster workflow can cost more. Check what a proposed removal would stop detecting. Preserve required checks and approval rules.

## Operational costs

Use measured resource use and authorized billing evidence when available. State the observation window, rates, units, and excluded data. Separate usage, list-price estimate, actual billed cost, and projected savings. Report financial impact as unknown if assumptions or billing data cannot be verified. For workflow comparisons, include failed attempts, retries, handoffs, verification, and review in cost per accepted change where measurable.

## Backlog triage

Use `agent-crew:jira` and `agent-crew:github` for authorized lookups. Compare issue and pull request claims with current code, change history, related items, and recent owner activity. Suggest dispositions and state the reason and confidence. Rank uncertain or recently active items for human review. A new comment, state change, or updated head can invalidate the recommendation. Record the revision or observed state so a separately authorized operator can recheck it before acting. The audit returns recommendations without writing any remote record.

## Report findings

Consolidate duplicate observations. Rank well-supported high-impact, low-risk findings first, with hypotheses in a separate list. For each finding record focus, candidate revision, measurement or source, alternative explanations tested, confidence, risk, and smallest next experiment. State areas skipped, budget reached, and missing evidence. Keep examples and logs free of private project data.
