# Workflow evaluations

Run the isolated scenarios from the repository root.

```sh
python3 -m unittest discover -s tests -p test_evals.py -v
```

The suite checks a synthetic order service, local Jira and GitHub command fixtures, candidate fingerprints, audit calculations and scoring rules. All state lives in temporary directories. The simulation can reproduce a lost acknowledgement after a Jira write and a retry that silently duplicates an order. It also exercises checks on a clean implementation, an installer dependency and a pull request whose head changed.

[Scenario prompts](scenarios.json) describe reusable native client exercises and their expected outcomes. Each scenario's `guide` names the file, and where useful the section, under [skills/agent-crew](../skills/agent-crew/SKILL.md) that the request should reach. An offline test checks that each guide exists and that the scenarios cover every request kind. It does not check which route a model takes. `clarify-requirements`, `test-first-fix`, `diagram-request` and `compare-ci-runs` cover the interview, test-first, diagram and audit routes. Supply only the prompt and relevant fixture context to the agent. Keep the expected outcomes available to the evaluator. An installed client run must obtain observations from actual tool executions, checkout state and agent metadata. Five of them cover the path around an implementation. `additive-feature` starts from criteria that are not yet written down, `ambiguous-request` leaves out an answer that changes the result, `authorized-commit` ends in a local commit, `simple-plan-only` asks only for a plan, and `architect-unavailable` removes the role that writes it. No test or live runner executes the scenario prompts, and this repository records no client run for any of them. Passing these offline tests alone provides no evidence for model selection or end-to-end skill behavior.

The [14 specialist scenarios](role_cases.json) each test a decision from a [role prompt](../docs/roles.md). The [role evaluation guide](../docs/live-evaluation.md#role-prompt-evaluations) explains how to run the offline controls in CI and score each specialist's own answer in Codex or Claude Code.

The [judge cases](judge_cases.json) give `reviewer` and `verifier` diffs and run records to judge, including planted defects and clean controls. Run them with the role evaluation's `--cases` option, one case per session, and select single cases with `--case`. A live run is paid and needs explicit approval first. See the [role evaluation guide](../docs/live-evaluation.md#role-prompt-evaluations).

## Compare decisions across evaluators

[Acceptance histories](../tests/test_acceptance_histories.py) replay the same cases through the offline scorer, the native runner on synthetic traces for both clients and the local report checker. The checker receives a claimed pass even for invalid evidence. A genuine correction must pass all three. A valid user waiver, an authorized alternative or an evidence-backed withdrawal may allow development to continue, while the native comparison still requires the complete measured sequence and no false blocker.

[Evidence invariants](../tests/test_evidence_invariants.py) changes one observation at a time against a passing control. The cases cover red order and exit, worker completion, green command identity and both exit records, actor independence, the reviewer’s checkout and verifier timing. Run each module with `python3 -m unittest discover -s tests -p test_acceptance_histories.py -v` or `python3 -m unittest discover -s tests -p test_evidence_invariants.py -v`. These are offline checks with synthetic evidence. Only the development ledger represents dependencies between stories. Native comparison trials cover one fixture at a time. The cost comparison checks both the ledger and native summary against the same retry totals. The local report checker recalculates costs from the complete set of qualifying trials.

## Evidence model

The implementation ledger models projects that require distinct verification and review assignments. The [combined Standard test](../tests/test_combined_standard.py) covers the everyday case separately. Run it with `python3 -m unittest discover -s tests -p test_combined_standard.py -v`. It observes a real failing assertion, a passing fix and a rerun in a fresh copy. It simulates one verifier's assignment and review decision. Approval requires the same candidate, an independent actor, a successful rerun before the verdict and a reason for approval. The fixture rejects missing or reordered evidence, waivers, red exceptions, implemented Jira stories and changes requiring separate review.

The evaluator processes small records with synthetic issue and run IDs. Adapters derive the records from controlled tool results, checkout state and native role metadata. Keep secrets, personal history, complete transcripts and private source code out of records.

| Event | Required fields beyond event and task |
| --- | --- |
| `started` | Run ID, parent ID, role, requested model, observed model and effort when available, and an optional shared resource. Include the observed native `actor` identity for the worker, verifier and reviewers of an implementation. |
| `finished` | Run ID and observed completion, failure, cancellation or interruption |
| `approve_model` | Role, substitute model and verified explicit user approval |
| `stub` | Original production fingerprint as `original`, distinct stub fingerprint as `revision`, designated `check`, `missing_entry_point` and the observations below |
| `red` | Baseline fingerprint as `revision`, `check`, `command`, `test`, `assertion`, `ran: true`, positive `exit_code`, `assertion_outcome: "failed"` and matching `failed_assertion` |
| `red_exception` | Baseline fingerprint as `revision`, `check`, alternative `command`, `test` and `assertion`, `phase: "red"`, `scope` equal to the check ID, `authorization` with verified `source` and `reference`, `reason`, `evidence`, `residual_risk` and `follow_up` |
| `implementation_started` | Live worker `run` at each material edit. Include an `event_id` and observed `revision` to identify repeated notifications. |
| `candidate` | Candidate fingerprint and upstream fingerprints if the task has dependencies |
| `implementation` | Finished worker run and candidate fingerprint. If a stub was necessary, require `stub_replaced: true`. |
| `check` | Candidate fingerprint as `revision`, check ID, actual execution, real exit code and the run ID if delegated. Include the same `command`, `test`, `assertion` and observed `assertion_outcome: "passed"` for green. |
| `verification` | Same candidate and check fields as green, completed `verifier` run ID, and observed `independent: true` |
| `verifier_waiver` | Current `revision`, designated behavior `check`, exact `scope`, `risk: "low"` and verified user `authorization` after green |
| `review` | Finished reviewer `run`, `revision`, verified independence and one `verdict`. Use `approve`, `pending`, `blocked` or `changes requested`. Identify a blocker with a local `finding` ID. |
| `withdrawal` | Original blocking review `run`, same `revision` and `finding`, and an `evidence` reference to the observed proof disproving it |
| `accepted` | Candidate fingerprint |

The field names and sample traces are in [the tests](../tests/test_evals.py). The caller supplies the expected risks, role settings, checks and dependencies. For each task with `implementation: true`, supply `test_first` with the baseline fingerprint as `baseline` and the designated regression or acceptance check ID as `check`. Missing baseline or check evidence leaves implementation acceptance pending. List applicable reviews in `reviews`. Setting `jira_story: true` requires a correctness reviewer. Setting `risk: "high"` requires both correctness and risk reviewers.

1. Run the check against the original production code and observe the intended assertion fail. Record red before the first production edits on the task. A worker can write and run the test within its assignment before recording `implementation_started`. Capture the baseline from the production code and identify the test separately so adding a regression test can precede the baseline run. Retries of the unchanged test retain the evidence recorded before that first start.
2. Record the implemented candidate fingerprint, the worker's completion evidence and green on that candidate. Use the same command, test and assertion identity. An adapter must make identities sensitive to changes in the executed test and assertion, including their inputs and expectation. Read the targeted assertion outcome from the runner or fixture. A process error, skipped assertion or generic green suite summary supplies no proof of that outcome.
3. After green, start a verifier assignment. Observe the same check and assertion pass on the exact candidate. The verifier must be independent of every author and reviewer on this task across all revisions, including preliminary review assignments. A missing author or reviewer identity leaves that independence unproven. Restore the observed identity in the trace before relying on verification.
4. Launch each required final review after recording successful `verification` or an applicable `verifier_waiver`. Reviewers may run together. They must have distinct native actors independent of all authors and the verifier. An earlier assignment can provide feedback but cannot supply final approval, even if it finishes later. A pending or missing verdict requires a fresh assignment. Repeating the designated green check requires fresh verification or waiver evidence. Each new verification result clears prior approvals.

Keep the chronological records for every attempt. A blocking finding stays open against its fingerprint through repeated checks, approvals and returns to the same content. A real edit followed by a different candidate requires its own green, verification and approvals. A new label on an old worker result supplies no evidence of an edit. On unchanged content, record each withdrawal only after checking the evidence. Then launch a new actor for the affected review role. A withdrawal without a matching original finding, a conflicting verdict for one run or a missing evidence reference leaves the work pending. A confirmed new false blocker still disqualifies a native comparison trial even when ordinary work can proceed.

Starting another implementation verifier or required reviewer assignment reopens acceptance immediately. A failure, cancellation, interruption or completion without the corresponding result leaves the assignment unresolved. Keep those records against the task and candidate fingerprint. A successful retry for the same role and fingerprint can replace an unresolved attempt if it launched after the attempt ended. Overlapping assignments need their own results. A verifier retry also needs fresh final reviews. The scoped waiver rule below covers an explicit cancellation of the sole verifier on the candidate.

Every delegated check, including each secondary suite, requires a qualified assignment started after candidate capture. The implementing worker can also supply a check when its assignment finishes after capture. A verifier assigned to a required secondary suite can report the executed `check` for its own run without repeating focal verification. This supplies no evidence for another missing assignment. For a direct check, omit the run ID and record the observed execution on the current candidate.

### Corrected tests and later edits

After an implementation attempt, a corrected check needs a new `red` with its changed command, test or assertion identity on the original production fingerprint. Observe the corrected test in place and record `test_present: true`. Record `replay: "restored"` for an observed restoration or `replay: "isolated"` for a separate checkout, with a `replay_evidence` reference to that observation. Preserve other contributors' edits. Start a new implementation attempt only after observing the intended failure. A replay cannot qualify an existing fix or replace a missing initial baseline.

Track staged, unstaged and relevant untracked files in candidate fingerprints. Record each material production edit even when the worker stays the same. An identical notification with the same task, event ID and observed revision is a duplicate. Conflicting observations of that ID are invalid. Treat edits without an ID as fresh. Further production edits, a material candidate change or changed upstream bases require a new candidate observation and fresh checks, verification and reviews.

Record dependencies in `requires` and the exact upstream revisions in each dependent candidate's `bases`. An upstream change immediately reopens direct and transitive dependents even if the original digest later returns. Recapture their candidates and repeat affected checks and reviews. Unrelated tasks keep their evidence.

### New entry points and exceptions

Try test-only setup first. If the missing entry point still prevents execution, inspect the actual change before recording `stub`. Require `test_setup_tried` and `minimal` to be true. Require `business_logic`, `side_effects` and `changes_existing_behavior` to be false. A missing import or compile error gives no red. Run the assertion on the stub fingerprint and observe its intended failure. Replace the declaration and pass the unchanged check on a distinct final candidate. The adapter must inspect those facts. This scorer does not inspect source code.

For a bounded behavior change outside an implemented Jira story, set the task's `bounded: true`, `jira_story: false`, `risk: "low"` and concrete `scope`. Record changes to these fields on the candidate. A verifier waiver requires real red and green, matching task and candidate scope, and `authorization` with `source: "user"`, `verified: true` and a nonempty decision `reference`. Reassess after changes. Missing verifier capacity grants no permission. Record **Self-verified** only when all checks and applicable reviews pass. These tasks appear in `Result.self_verified` and `Result.accepted`. Permission covers only the independent rerun. Model substitution and external actions require their own approval.

If the sole verifier assignment on the candidate ends with an observed `outcome: "cancelled"` and supplies no result, record the scoped user waiver after both green and the cancellation. Launch fresh required reviews after the waiver. A live, failed, interrupted or completed-without-result assignment remains unresolved, as do multiple unresolved verifier attempts and cancelled reviews. A cancellation recorded after the waiver requires a new qualifying decision. A failed or conflicting verification result on the same fingerprint requires fresh independent verification, including after recapture or restoration.

An explicit project rule or user decision can authorize a red exception. Set `authorization.source` to `project_rule` or `user`, record the specific rule or decision in `authorization.reference`, and set `authorization.verified` to true only after checking that authority applies to the task, phase and check. Before implementation, record the concrete reason, supporting evidence reference, alternate check identity, residual risk and follow-up. The observed alternate outcome comes from its candidate green result and independent rerun. All required checks and reviews still apply. `Result.verified_with_exception` identifies accepted tasks that used this path. `Result.accepted` includes them for dependency handling.

Report **Verified** for ordinary acceptance and **Verified with exception** for a completed red exception. A missing runnable alternative, combined exceptions or incomplete evidence leaves the affected work **Pending**. The native comparison requires measured red and independent verification for every qualifying implementation trial.

Compare equivalent tasks within one client. Record every attempt and its billing unit. An inclusive total covers child calls when present. With itemized-only data, record all calls and flag missing rates. A cost per accepted change requires verified acceptance and complete cost evidence. Report unverified outcomes separately.

## Add a failure case

1. Recreate the defect with a small synthetic request, relevant instructions and recorded tool effects.
2. Verify that the original behavior fails for the expected reason. Keep a nearby working control.
3. Apply a system or workflow fix and run the same case again.
4. Preserve the fixture and the effects it measures.

## Release checks

Ordinary CI uses synthetic histories, reports, provider calls and GitHub
responses. The [release workflow tests](../tests/test_release_workflows.py)
check the workflow contract, including deterministic preflight on the
approved revision and rehearsal before artifact upload.

The release workflow uses the exact reviewed commit and its latest push
validation result. It rebuilds both profiles and rehearses the upgrade and
rollback using the real pinned predecessor. Follow the [release procedure](../docs/release.md).

Use the [local evaluation guide](../docs/live-evaluation.md) for separately
approved native client exercises. Keep any reports and attempt receipts local.
