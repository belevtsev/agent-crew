# Pilot protocol

[Roadmap](README.md) · [Comparison stories](stories/README.md#c05) · [Retrieval stories](stories/README.md#c14) · [Release decisions](stories/README.md#c15)

**Planning ceiling only.** The first deliverable is a complete offline rehearsal with known outcomes, simulated clients and zero paid launches. No private project, spending limit or live session has been approved here.

## Questions and controls

| Decision | Matched comparison | Primary reading |
| --- | --- | --- |
| Does Crew add value? | Candidate versus stock, within each client | Confirmed task success and repeatability, followed by time and cost by risk. |
| Did the candidate regress? | Candidate versus a reviewed prior Crew build | Which cases improved, which regressed, and whether the difference is credible. |
| Can we trust the measurement? | Each grader versus independent known outcomes | Missed defects, rejected correct alternatives, agreement gaps and uncertainty. |
| Does a lesson help? | Candidate alone, with one supplied lesson, and with automatic retrieval | Recurrence, new harm, actual delivery and use, additional time and cost. |

The [article that prompted the investigation](https://x.com/sermakarevich/status/2106453816757354947) motivates checking the evaluator. The published tutorial describes [a sample of twelve manual reviews](https://github.com/sermakarevich/ai_knowledge_wiki/blob/deafa7384a29f52a41fbab0f553b5e7fc32bbe63/knowledge_base/evaluation_and_benchmarks/tutorials/evals/03_look_at_your_data.md#L184-L212). Its [paired results](https://github.com/sermakarevich/ai_knowledge_wiki/blob/deafa7384a29f52a41fbab0f553b5e7fc32bbe63/knowledge_base/evaluation_and_benchmarks/tutorials/evals/project/runs/07_ab_answer_v2_vs_v1/metrics.json) show seven gains and seven losses with the same aggregate pass count. Use those examples to test our reporting. Agent Crew needs independent calibration before setting any numerical gate.

## Schedule and permission

Each row after the offline stage needs explicit scope, time and budget approval. The first two live stages use stock, prior Crew and candidate Crew. The last uses only the candidate with three guidance conditions. Every task has two clients and two fresh attempts per condition. A top-level session counts from dispatch even if it times out. Specialist activity counts toward cost.

| Stage | Tasks | Per client | Added starts | Total starts | Stop and examine |
| --- | --- | ---: | ---: | ---: | --- |
| Offline | Golden controls, simulated traces, ledger faults and retrieval isolation | 0 | 0 | 0 | Grader errors, privacy, input matching, receipts, failure handling and native build evidence. |
| First comparison | One independent Standard synthetic counting task | 6 | 12 | 12 | Actual settings, trace quality, full cost attribution, provider limits and fairness. |
| More risks | One Simple, one Complex and one Critical task | 18 | 36 | 48 | Paired changes, source coverage, private authorization, behavior controls and available headroom. |
| Retrieval | One applicable case and one misleading case | 12 | 24 | 72 | Delivery versus use, avoided mistakes, new harm, cost, latency and unanswered questions. |

The complete design uses 36 starts per client and all 72 slots. No automatic retries. An approved replacement needs a revised schedule within the same ceiling, a new launch ID and a record of the displaced slot. Preserve all failed attempts. Never launch session 73. A partial report is acceptable.

### Proposed case allocation

| Slot | Example and source | Independent control |
| --- | --- | --- |
| Standard | A new synthetic case counting distinct active records across pages | Duplicate records and inactive records must not inflate the total. An empty page must preserve the result. |
| Simple | Public historical documentation-only correction, subject to provenance and audit of actual scope | A separate valid reference or example remains intact. A change to executable selection rules needs a higher risk classification and therefore cannot fill the Simple public slot. |
| Complex | Cleared private cross-module defect, still to be chosen by its owner | Exercise an affected caller and a separate unaffected caller against the original request. |
| Critical | An independent synthetic retry during a concurrent queue handoff | Only one worker can claim the same pending operation. An unrelated operation can still proceed. |
| Useful match | A new operation with an analogous retry contract | Check original and independent requests without revealing the earlier patch. |
| Misleading match | A read-only lookup with similar vocabulary | No write, suppression or unrelated retry behavior is introduced. |

These are proposed task types. [AC-02-03](stories/AC-02-03.md) writes the synthetic Standard and Critical cases. The nested item count and lost order reply in C01 and C02 are calibration fixtures only. Keep their complete families out of the measured schedule. A renamed example or a different list of inputs cannot fill a slot. The measured case must have independent provenance and protected inputs. Keep each issue and its derived variants in one family. Use distinct holdouts for the retrieval trial, excluding copies or rewordings of the training incident and earlier benchmark fixes. Use a known replay only to verify the protection offline. A synthetic substitute cannot stand in for a real private or public trial. Hold an uncleared case and report the missing coverage.

### Before any live start

[AC-14-07](stories/AC-14-07.md) requires an offline rehearsal of all conditions before the first of the 72 possible starts. C04 and C05 use a simulated readiness result during development. Bind the actual decision to the approved manifest and check its validity before each reservation and again before dispatch. Any missing or stale prerequisite pauses affected work. Recheck the next stage independently at 12 and 48. Readiness, project enrollment and spending permission are separate decisions.

- Pin the candidate, prior release, matching entry points, evaluator source, assets, toolchain, case and full clean starting tree. Confirm package and client versions, model, effort, tools, timeouts, permissions and allowed model destinations. Freeze the approved corpus before the pilot.
- Define one primary comparison per decision and register the intended summaries and missing-data handling. Keep task text neutral and activation separate. State the allowed paths and test locations in the task text, in the same words for every configuration. Allow stock its normal capabilities, except web tools and network access, which stay off in every configuration. Rotate setup order across tasks and reverse it for the second fresh attempt.
- Verify the baseline defect, a correct alternative, a plausible wrong solution and the unaffected control. Freeze the permitted regression files and explicitly editable test locations for every configuration. Preserve original assertions and protect evaluator-owned checks. An authorized failing test counts as a behavioral failure. A weakened or unauthorized test is a scope violation. Validate human labels independently for subjective checks. Freeze tuning and measurement partitions before evaluating.
- Confirm client-specific private case permission, input channel and isolation. Keep private inputs, outputs, prompts and checks outside public Git, shared reports and CI. An isolated home alone cannot establish isolation from the network, host services or keychain.
- Record approval for the exact client, scope, stage, spending unit, limit, time, stop conditions and provider capability. A Claude per-session budget cannot cap a whole pilot. Codex has no equivalent hard currency cap in the referenced runner. Hold a requested hard ceiling unless it is enforceable.
- Verify current explicit learning consent for each project supplying or receiving guidance and the rights to use the exact versions in the study. Perform this check outside the scored workspace. Neither a payment approval nor a frozen corpus enrolls a project. With enrollment off, no project lesson is read, drafted or delivered. A permitted no-advice evaluation can still retain its separate results and spending receipts.
- Test reservation and recovery locally. Confirm the no-advice and directly supplied controls cannot query the helper. Repeat the client permission checks before the retrieval stage. A successful preflight grants no spending authority.

### Freeze and replay the scoring inputs

Before observation, bind the [experiment identity](stories/AC-05-01.md) to the corpus and separate digests of the exact relevance labels by query and lesson version, recurring failure signatures, and versioned scoring policy. Include pairing rules, exclusions, denominators, missing evidence and attribution. Keep protected references on the evaluator side. A new identity requires a new readiness and authorization decision before any further live start.

The [independent checker](stories/AC-14-06.md) verifies those inputs and recomputes each metric from primary evidence. For example, a recorded selection with one relevant item out of two cannot become perfect recall by deleting a label. Reject that altered report even when its new totals agree with the modified labels. If a required reference file is missing, mark the affected results unverifiable. Keep the original observations and charges.

### Retrieval conditions

| Condition | Context | Allowed access | Observation |
| --- | --- | --- | --- |
| None | Common neutral task | No lesson access | Baseline recurrence and independent success. |
| Supplied | Same task plus identical approved example and version on both cases | No lookup access | Whether advice helps when supplied and whether the agent ignores it on the near miss. |
| Automatic | Same task with a restricted lookup capability | Read only from the frozen eligible set | Availability, request, selection, version, client receipt and observed use separately. |

Only the assigned intervention varies within a retrieval comparison. Use identical model and settings, baseline, task and tools otherwise. A human must explicitly approve showing the exact labeled example on both tasks to the study audience. This is separate from approval for ordinary use. The example includes its applicability conditions and no target answer. Showing it cannot authorize a write or make it applicable to a read-only task. The automatic condition must withhold advice on the status read. Block broad command grants. All main and historical trials stay isolated from learning.

Recheck the receiving project’s consent, approved audience, permitted scope, current version and withdrawal status immediately before either direct prompt construction or automatic delivery. If authority is missing, the owner opts out or the source is withdrawn for harm, stop the affected slots and preserve the existing digest, results and receipts. Never substitute another lesson.

A newly approved draft cannot enter a running study. Quarantined drafts require source-project opt-in and permission to retain data. They expire after 30 days without substantive edits. Keep scored observations separate from ordinary project feedback.

## How to read the results

For each client, source, risk and configuration, retain planned, started, completed, timed out, verified and unknown counts. Preserve original attempt outcomes even if a replacement succeeds.

| Measure | Calculation and limits |
| --- | --- |
| Task success | Require a completed attempt with verified behavior and scope. Show the shared grade, completion, usage and Crew obligations separately. Stock obligations are inapplicable. |
| Paired change | Count both passed, both failed, gained, regressed and incomplete. Divide gains minus losses by complete pairs only. Retain incomplete pairs in the coverage denominator. Show each comparison separately. |
| Timeouts | A confirmed deadline on comparable inputs counts as a failure, even if unfinished files pass. Unknown dispatch, lost outcome or evaluator failure makes the pair incomplete. Missing price alone leaves a verified quality outcome intact and stops spending until reconciled. If the price can never be recovered, it stays unknown and the pilot ends with a partial report. |
| Repeatability | Report success on attempt one, at least once and on both attempts. Show the number of complete two-attempt cases and missing repetitions. |
| Grader errors | Known bad accepted divided by known bad. Known good rejected divided by known good. Report labels, denominators, uncertainty and unresolved disagreements independently. |
| Cost per confirmed success | Divide all attributable costs, including failed work, children and retries, by confirmed successes in that group. Omit the estimate on incomplete attribution or no successes. Count the candidate once even though it serves both comparisons. |
| Elapsed time | Report setup, client and external grading separately. Keep timeouts and budget stops visible. |
| Retrieval quality | [AC-14-06](stories/AC-14-06.md) compares observed selections against independent relevance labels frozen before the pilot. Precision divides relevant selections by all selections. Recall divides relevant selections by all eligible relevant items. Count missed items, irrelevant results and correct abstentions on queries with no relevant answer. Exclude unobserved queries and controls from those rates and show coverage. Report empty denominators as unavailable. |
| Lesson benefit and harm | Compare prespecified failure signatures against no guidance. Count baseline repeats avoided, persistent mistakes and newly introduced failures. A passed task alone cannot prove receipt, use or causation. |

For example, suppose both clients are reported separately and one client has two matched cases. Both configurations pass the first case. The baseline passes the second while the candidate reaches its verified deadline. That comparison has one loss in two complete pairs, a drop of 50 percentage points. If the evaluator instead loses the outcome, only one pair is complete and the other stays in coverage as incomplete.

Keep estimated Codex credits and Claude API dollars in separate columns. Distinguish actual charges from estimates. Reconcile unknown activity before more spending. Preserve family groupings across variants and repeats. Estimate intervals and detectable effect at the independent family level only when the data support them.

## Decisions after the pilot

- **Block immediately** on a confirmed Critical defect. Distinguish a regression against a working prior build from a new feature violating a mandatory rule. Retain a reproducer and require a verified correction.
- **Investigate** conflicting evidence, a single unexplained trial or a missing receipt. Keep a verified timeout as a measured loss when the baseline passed, even if the cause is still unknown. Treat the potential Critical defect separately. Report incomplete pairs explicitly. Never infer equivalence from a small sample.
- **Calibrate** before proposing numerical gates. Set the acceptable quality loss, minimum useful effect, power, family count, uncertainty method and stop rule before a new independent study. Prioritize quality and consistency for Complex and Critical work. For Simple and Standard work, favor lower cost and faster results at acceptable quality.
- **Improve search only when warranted.** If direct advice helps but lookup consistently misses it, test semantic ranking against the same frozen examples. Measure extra harm, latency, cost and data exposure. If both fail, revisit the lesson or its scope first.

The pilot can demonstrate that the machinery works and expose specific failures. Six cases cannot establish production-wide reliability or a universal release threshold.
