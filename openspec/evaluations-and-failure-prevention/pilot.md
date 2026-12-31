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
| First comparison | One ordinary Standard synthetic count correction | 6 | 12 | 12 | Actual settings, trace quality, full cost attribution, provider limits and fairness. |
| More risks | One Simple, one Complex and one Critical task | 18 | 36 | 48 | Paired changes, source coverage, private authorization, behavior controls and available headroom. |
| Retrieval | One applicable case and one misleading case | 12 | 24 | 72 | Delivery versus use, avoided mistakes, new harm, cost, latency and unanswered questions. |

The complete design uses 36 starts per client and all 72 slots. No automatic retries. An approved replacement needs a revised schedule within the same ceiling, a new launch ID and a record of the displaced slot. Preserve all failed attempts. Never launch session 73. A partial report is acceptable.

### Proposed case allocation

| Slot | Example and source | Independent control |
| --- | --- | --- |
| Standard | Synthetic nested item count | Empty, single-item and uneven groups reject a fixed answer. |
| Simple | Public historical documentation-only correction, subject to provenance and audit of actual scope | A separate valid reference or example remains intact. A change to executable selection rules needs a higher risk classification. |
| Complex | Cleared private cross-module defect, still to be chosen by its owner | Exercise an affected caller and a separate unaffected caller against the original request. |
| Critical | Synthetic lost reply after saving an order | Reusing a key returns the original record. A distinct key still succeeds. |
| Useful match | A new operation with an analogous retry contract | Check original and independent requests without revealing the earlier patch. |
| Misleading match | A read-only lookup with similar vocabulary | No write, suppression or unrelated retry behavior is introduced. |

These examples can change before the manifest is frozen. Keep each issue and its derived variants in one family. Use distinct holdouts for the retrieval trial, excluding copies or rewordings of the training incident and earlier benchmark fixes. Use a known replay only to verify the protection offline. A synthetic substitute cannot stand in for a real private or public trial. Hold an uncleared case and report the missing coverage.

### Before any live start

- Pin the candidate, prior release, matching entry points, evaluator source, assets, toolchain, case and full clean starting tree. Confirm package and client versions, model, effort, tools, timeouts, permissions and allowed model destinations. Freeze the approved corpus before the pilot.
- Define one primary comparison per decision and register the intended summaries and missing-data handling. Keep task text neutral and activation separate. Allow stock its normal capabilities. Rotate setup order across tasks and reverse it for the second fresh attempt.
- Verify the baseline defect, a correct alternative, a plausible wrong solution and the unaffected control. Validate human labels independently for subjective checks. Freeze tuning and measurement partitions before evaluating.
- Confirm client-specific private case permission, input channel and isolation. Keep private inputs, outputs, prompts and checks outside public Git, shared reports and CI. An isolated home alone cannot establish isolation from the network, host services or keychain.
- Record approval for the exact client, scope, stage, spending unit, limit, time, stop conditions and provider capability. A Claude per-session budget cannot cap a whole pilot. Codex has no equivalent hard currency cap in the referenced runner. Hold a requested hard ceiling unless it is enforceable.
- Test reservation and recovery locally. Confirm the no-advice and directly supplied controls cannot query the helper. Repeat the client permission checks before the retrieval stage. A successful preflight grants no spending authority.

### Retrieval conditions

| Condition | Context | Allowed access | Observation |
| --- | --- | --- | --- |
| None | Common neutral task | No lesson access | Baseline recurrence and independent success. |
| Supplied | Same task plus identical approved example and version on both cases | No lookup access | Whether advice helps when supplied and whether the agent ignores it on the near miss. |
| Automatic | Same task with a restricted lookup capability | Read only from the frozen eligible set | Availability, request, selection, version, client receipt and observed use separately. |

Only the assigned intervention varies within a retrieval comparison. Use identical model and settings, baseline, task and tools otherwise. The supplied example includes its applicability conditions and no target answer. The automatic condition should withhold advice on the status read. Block broad command grants. All main and historical trials stay isolated from learning.

A newly approved draft cannot enter a running study. A withdrawn item loses eligibility immediately. Stop affected comparisons and record the missing data instead of silently replacing the frozen set.

## How to read the results

For each client, source, risk and configuration, retain planned, started, completed, timed out, verified and unknown counts. Preserve original attempt outcomes even if a replacement succeeds.

| Measure | Calculation and limits |
| --- | --- |
| Task success | Require a completed attempt with verified behavior and scope. Show the shared grade, completion, usage and Crew obligations separately. Stock obligations are inapplicable. |
| Paired change | Count both passed, both failed, gained, regressed and incomplete. Divide gains minus losses by complete pairs only. Retain incomplete pairs in the coverage denominator. Show each comparison separately. |
| Repeatability | Report success on attempt one, at least once and on both attempts. Show the number of complete two-attempt cases and missing repetitions. |
| Grader errors | Known bad accepted divided by known bad. Known good rejected divided by known good. Report labels, denominators, uncertainty and unresolved disagreements independently. |
| Cost per confirmed success | Divide all attributable costs, including failed work, children and retries, by confirmed successes in that group. Omit the estimate on incomplete attribution or no successes. Count the candidate once even though it serves both comparisons. |
| Elapsed time | Report setup, client and external grading separately. Keep timeouts and budget stops visible. |
| Lesson benefit and harm | Compare prespecified failure signatures against no guidance. Count baseline repeats avoided, persistent mistakes and newly introduced failures. A passed task alone cannot prove receipt, use or causation. |

Keep estimated Codex credits and Claude API dollars in separate columns. Distinguish actual charges from estimates. Reconcile unknown activity before more spending. Preserve family groupings across variants and repeats. Estimate intervals and detectable effect at the independent family level only when the data support them.

## Decisions after the pilot

- **Block immediately** on a confirmed Critical defect. Distinguish a regression against a working prior build from a new feature violating a mandatory rule. Retain a reproducer and require a verified correction.
- **Investigate** conflicting evidence, a single unexplained trial or a missing receipt. Report incomplete comparisons explicitly. Never infer equivalence from a small sample.
- **Calibrate** before proposing numerical gates. Set the acceptable quality loss, minimum useful effect, power, family count, uncertainty method and stop rule before a new independent study. Prioritize quality and consistency for Complex and Critical work. For Simple and Standard work, favor lower cost and faster results at acceptable quality.
- **Improve search only when warranted.** If direct advice helps but lookup consistently misses it, test semantic ranking against the same frozen examples. Measure extra harm, latency, cost and data exposure. If both fail, revisit the lesson or its scope first.

The pilot can demonstrate that the machinery works and expose specific failures. Six cases cannot establish production-wide reliability or a universal release threshold.
