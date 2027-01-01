# Story index

[Roadmap](../README.md) · [Verification](../delivery.md#verification) · [Pilot](../pilot.md)

Select a story ID for its purpose, proposed files, owner, dependencies and exact acceptance scenarios. Select the checklist to see the implementation step and its focused test. A dash means the story can start once the prerequisite changes above its table are complete. Story IDs are stable. Follow dependencies in table order, including AC-08-07 before AC-08-04. C12M is a separate branch required only for an integrated Mac release. The [readiness and publication requirements](../README.md#what-must-happen-first) apply to real operations.

[C01](#c01) · [C02](#c02) · [C03](#c03) · [C04](#c04) · [C05](#c05) · [C06](#c06) · [C07](#c07) · [C08](#c08) · [C09](#c09) · [C10](#c10) · [C11](#c11) · [C12](#c12) · [C12M](#c12m) · [C13](#c13) · [C14](#c14) · [C15](#c15)

## C01

[Grade the final change fairly](../../changes/add-outcome-scoring/proposal.md) · [Design](../../changes/add-outcome-scoring/design.md) · [All scenarios](../../changes/add-outcome-scoring/specs/outcome-scoring/spec.md)

First change. No earlier change is required.

| Story | Outcome | Earlier stories within this change | Checklist |
| --- | --- | --- | --- |
| [AC-01-01](AC-01-01.md) | Score the counting fix offline | — | [1.1–1.2](../../changes/add-outcome-scoring/tasks.md#1-ac-01-01-score-the-counting-fix-offline) |
| [AC-01-02](AC-01-02.md) | Protect the complete candidate | [AC-01-01](AC-01-01.md) | [2.1–2.2](../../changes/add-outcome-scoring/tasks.md#2-ac-01-02-protect-the-complete-candidate) |
| [AC-01-03](AC-01-03.md) | Separate completion from behavior | [AC-01-02](AC-01-02.md) | [3.1–3.2](../../changes/add-outcome-scoring/tasks.md#3-ac-01-03-separate-completion-from-behavior) |
| [AC-01-04](AC-01-04.md) | Score workflow obligations separately | [AC-01-03](AC-01-03.md) | [4.1–4.2](../../changes/add-outcome-scoring/tasks.md#4-ac-01-04-score-workflow-obligations-separately) |
| [AC-01-05](AC-01-05.md) | Link a failed candidate to its repair | [AC-01-03](AC-01-03.md) | [5.1–5.2](../../changes/add-outcome-scoring/tasks.md#5-ac-01-05-link-a-failed-candidate-to-its-repair) |
| [AC-01-06](AC-01-06.md) | Measure an early native build | [AC-01-01](AC-01-01.md) | [6.1–6.2](../../changes/add-outcome-scoring/tasks.md#6-ac-01-06-measure-an-early-native-build) |

## C02

[Curate independent benchmark cases](../../changes/add-benchmark-cases/proposal.md) · [Design](../../changes/add-benchmark-cases/design.md) · [All scenarios](../../changes/add-benchmark-cases/specs/benchmark-cases/spec.md)

Requires [C01](#c01).

| Story | Outcome | Earlier stories within this change | Checklist |
| --- | --- | --- | --- |
| [AC-02-01](AC-02-01.md) | Describe one reproducible case | — | [1.1–1.2](../../changes/add-benchmark-cases/tasks.md#1-ac-02-01-describe-one-reproducible-case) |
| [AC-02-02](AC-02-02.md) | Keep related fixes together | [AC-02-01](AC-02-01.md) | [2.1–2.2](../../changes/add-benchmark-cases/tasks.md#2-ac-02-02-keep-related-fixes-together) |
| [AC-02-03](AC-02-03.md) | Add synthetic counting and retry controls | [AC-02-02](AC-02-02.md) | [3.1–3.2](../../changes/add-benchmark-cases/tasks.md#3-ac-02-03-add-synthetic-counting-and-retry-controls) |
| [AC-02-04](AC-02-04.md) | Qualify a public historical task | [AC-02-02](AC-02-02.md) | [4.1–4.2](../../changes/add-benchmark-cases/tasks.md#4-ac-02-04-qualify-a-public-historical-task) |
| [AC-02-05](AC-02-05.md) | Register a cleared private replay | [AC-02-02](AC-02-02.md) | [5.1–5.2](../../changes/add-benchmark-cases/tasks.md#5-ac-02-05-register-a-cleared-private-replay) |
| [AC-02-06](AC-02-06.md) | Calibrate grader errors | [AC-02-03](AC-02-03.md), [AC-02-04](AC-02-04.md), [AC-02-05](AC-02-05.md) | [6.1–6.2](../../changes/add-benchmark-cases/tasks.md#6-ac-02-06-calibrate-grader-errors) |
| [AC-02-07](AC-02-07.md) | Check pilot coverage by risk and source | [AC-02-06](AC-02-06.md) | [7.1–7.2](../../changes/add-benchmark-cases/tasks.md#7-ac-02-07-check-pilot-coverage-by-risk-and-source) |

## C03

[Isolate both clients and all three configurations](../../changes/isolate-client-configurations/proposal.md) · [Design](../../changes/isolate-client-configurations/design.md) · [All scenarios](../../changes/isolate-client-configurations/specs/client-isolation/spec.md)

Requires [C01](#c01).

| Story | Outcome | Earlier stories within this change | Checklist |
| --- | --- | --- | --- |
| [AC-03-01](AC-03-01.md) | Prepare a fresh workspace | — | [1.1–1.2](../../changes/isolate-client-configurations/tasks.md#1-ac-03-01-prepare-a-fresh-workspace) |
| [AC-03-02](AC-03-02.md) | Select stock and pinned packages | [AC-03-01](AC-03-01.md) | [2.1–2.2](../../changes/isolate-client-configurations/tasks.md#2-ac-03-02-select-stock-and-pinned-packages) |
| [AC-03-03](AC-03-03.md) | Read Codex session evidence | [AC-03-02](AC-03-02.md) | [3.1–3.2](../../changes/isolate-client-configurations/tasks.md#3-ac-03-03-read-codex-session-evidence) |
| [AC-03-04](AC-03-04.md) | Read Claude Code session evidence | [AC-03-02](AC-03-02.md) | [4.1–4.2](../../changes/isolate-client-configurations/tasks.md#4-ac-03-04-read-claude-code-session-evidence) |
| [AC-03-05](AC-03-05.md) | Verify matched inputs before pairing | [AC-03-03](AC-03-03.md), [AC-03-04](AC-03-04.md) | [5.1–5.2](../../changes/isolate-client-configurations/tasks.md#5-ac-03-05-verify-matched-inputs-before-pairing) |
| [AC-03-06](AC-03-06.md) | Enforce the private execution boundary | [AC-03-05](AC-03-05.md) | [6.1–6.2](../../changes/isolate-client-configurations/tasks.md#6-ac-03-06-enforce-the-private-execution-boundary) |

## C04

[Reserve sessions and account for cost](../../changes/control-pilot-spending/proposal.md) · [Design](../../changes/control-pilot-spending/design.md) · [All scenarios](../../changes/control-pilot-spending/specs/pilot-accounting/spec.md)

Requires [C01](#c01).

| Story | Outcome | Earlier stories within this change | Checklist |
| --- | --- | --- | --- |
| [AC-04-01](AC-04-01.md) | Bind approval to a pilot schedule | — | [1.1–1.2](../../changes/control-pilot-spending/tasks.md#1-ac-04-01-bind-approval-to-a-pilot-schedule) |
| [AC-04-02](AC-04-02.md) | Reserve the last slot once | [AC-04-01](AC-04-01.md) | [2.1–2.2](../../changes/control-pilot-spending/tasks.md#2-ac-04-02-reserve-the-last-slot-once) |
| [AC-04-03](AC-04-03.md) | Reconcile interrupted attempts | [AC-04-02](AC-04-02.md) | [3.1–3.2](../../changes/control-pilot-spending/tasks.md#3-ac-04-03-reconcile-interrupted-attempts) |
| [AC-04-04](AC-04-04.md) | Price observed Codex threads | [AC-04-01](AC-04-01.md) | [4.1–4.2](../../changes/control-pilot-spending/tasks.md#4-ac-04-04-price-observed-codex-threads) |
| [AC-04-05](AC-04-05.md) | Price the Claude final receipt | [AC-04-01](AC-04-01.md) | [5.1–5.2](../../changes/control-pilot-spending/tasks.md#5-ac-04-05-price-the-claude-final-receipt) |
| [AC-04-06](AC-04-06.md) | Stop at the approved boundary | [AC-04-03](AC-04-03.md), [AC-04-04](AC-04-04.md), [AC-04-05](AC-04-05.md) | [6.1–6.2](../../changes/control-pilot-spending/tasks.md#6-ac-04-06-stop-at-the-approved-boundary) |

## C05

[Run and check paired comparisons](../../changes/add-matched-comparisons/proposal.md) · [Design](../../changes/add-matched-comparisons/design.md) · [All scenarios](../../changes/add-matched-comparisons/specs/matched-comparisons/spec.md)

Requires [C02](#c02), [C03](#c03), [C04](#c04).

| Story | Outcome | Earlier stories within this change | Checklist |
| --- | --- | --- | --- |
| [AC-05-01](AC-05-01.md) | Freeze an offline experiment | — | [1.1–1.2](../../changes/add-matched-comparisons/tasks.md#1-ac-05-01-freeze-an-offline-experiment) |
| [AC-05-02](AC-05-02.md) | Schedule matched repetitions | [AC-05-01](AC-05-01.md) | [2.1–2.2](../../changes/add-matched-comparisons/tasks.md#2-ac-05-02-schedule-matched-repetitions) |
| [AC-05-03](AC-05-03.md) | Run a controlled comparison | [AC-05-02](AC-05-02.md) | [3.1–3.2](../../changes/add-matched-comparisons/tasks.md#3-ac-05-03-run-a-controlled-comparison) |
| [AC-05-04](AC-05-04.md) | Check reports independently | [AC-05-03](AC-05-03.md) | [4.1–4.2](../../changes/add-matched-comparisons/tasks.md#4-ac-05-04-check-reports-independently) |
| [AC-05-05](AC-05-05.md) | Expose gains and regressions | [AC-05-04](AC-05-04.md) | [5.1–5.2](../../changes/add-matched-comparisons/tasks.md#5-ac-05-05-expose-gains-and-regressions) |
| [AC-05-06](AC-05-06.md) | Compute cost per success | [AC-05-04](AC-05-04.md) | [6.1–6.2](../../changes/add-matched-comparisons/tasks.md#6-ac-05-06-compute-cost-per-success) |
| [AC-05-07](AC-05-07.md) | Show limits of the sample | [AC-05-05](AC-05-05.md), [AC-05-06](AC-05-06.md) | [7.1–7.2](../../changes/add-matched-comparisons/tasks.md#7-ac-05-07-show-limits-of-the-sample) |

## C06

[Keep incidents private to an enabled project](../../changes/store-project-lessons/proposal.md) · [Design](../../changes/store-project-lessons/design.md) · [All scenarios](../../changes/store-project-lessons/specs/project-lesson-storage/spec.md)

Requires [C01](#c01).

| Story | Outcome | Earlier stories within this change | Checklist |
| --- | --- | --- | --- |
| [AC-06-01](AC-06-01.md) | Enable learning for a verified project | — | [1.1–1.2](../../changes/store-project-lessons/tasks.md#1-ac-06-01-enable-learning-for-a-verified-project) |
| [AC-06-02](AC-06-02.md) | Isolate and migrate local state | [AC-06-01](AC-06-01.md) | [2.1–2.2](../../changes/store-project-lessons/tasks.md#2-ac-06-02-isolate-and-migrate-local-state) |
| [AC-06-03](AC-06-03.md) | Make lookup genuinely read-only | [AC-06-02](AC-06-02.md) | [3.1–3.2](../../changes/store-project-lessons/tasks.md#3-ac-06-03-make-lookup-genuinely-read-only) |
| [AC-06-04](AC-06-04.md) | Commit each incident once | [AC-06-02](AC-06-02.md) | [4.1–4.2](../../changes/store-project-lessons/tasks.md#4-ac-06-04-commit-each-incident-once) |
| [AC-06-05](AC-06-05.md) | Expire unapproved drafts after 30 days | [AC-06-04](AC-06-04.md) | [5.1–5.2](../../changes/store-project-lessons/tasks.md#5-ac-06-05-expire-unapproved-drafts-after-30-days) |
| [AC-06-06](AC-06-06.md) | Disable and delete independently | [AC-06-03](AC-06-03.md), [AC-06-05](AC-06-05.md) | [6.1–6.2](../../changes/store-project-lessons/tasks.md#6-ac-06-06-disable-and-delete-independently) |
| [AC-06-07](AC-06-07.md) | Confirm project learning before first use | [AC-06-06](AC-06-06.md) | [7.1–7.2](../../changes/store-project-lessons/tasks.md#7-ac-06-07-confirm-project-learning-before-first-use) |

## C07

[Approve, find and withdraw lessons](../../changes/govern-lesson-reuse/proposal.md) · [Design](../../changes/govern-lesson-reuse/design.md) · [All scenarios](../../changes/govern-lesson-reuse/specs/lesson-reuse/spec.md)

Requires [C06](#c06).

| Story | Outcome | Earlier stories within this change | Checklist |
| --- | --- | --- | --- |
| [AC-07-01](AC-07-01.md) | Bind review to an immutable lesson version | — | [1.1–1.2](../../changes/govern-lesson-reuse/tasks.md#1-ac-07-01-bind-review-to-an-immutable-lesson-version) |
| [AC-07-02](AC-07-02.md) | Verify routine lessons with executable evidence | [AC-07-01](AC-07-01.md) | [2.1–2.2](../../changes/govern-lesson-reuse/tasks.md#2-ac-07-02-verify-routine-lessons-with-executable-evidence) |
| [AC-07-03](AC-07-03.md) | Require two independent Complex decisions | [AC-07-01](AC-07-01.md) | [3.1–3.2](../../changes/govern-lesson-reuse/tasks.md#3-ac-07-03-require-two-independent-complex-decisions) |
| [AC-07-04](AC-07-04.md) | Require human authority for Critical use | [AC-07-02](AC-07-02.md), [AC-07-03](AC-07-03.md) | [4.1–4.2](../../changes/govern-lesson-reuse/tasks.md#4-ac-07-04-require-human-authority-for-critical-use) |
| [AC-07-05](AC-07-05.md) | Share a reviewed general example | [AC-07-04](AC-07-04.md) | [5.1–5.2](../../changes/govern-lesson-reuse/tasks.md#5-ac-07-05-share-a-reviewed-general-example) |
| [AC-07-06](AC-07-06.md) | Rank eligible local matches | [AC-07-02](AC-07-02.md), [AC-07-03](AC-07-03.md), [AC-07-04](AC-07-04.md), [AC-07-05](AC-07-05.md) | [6.1–6.2](../../changes/govern-lesson-reuse/tasks.md#6-ac-07-06-rank-eligible-local-matches) |
| [AC-07-07](AC-07-07.md) | Withdraw or supersede advice | [AC-07-06](AC-07-06.md) | [7.1–7.2](../../changes/govern-lesson-reuse/tasks.md#7-ac-07-07-withdraw-or-supersede-advice) |
| [AC-07-08](AC-07-08.md) | Review pending lessons across sessions | [AC-07-07](AC-07-07.md) | [8.1–8.2](../../changes/govern-lesson-reuse/tasks.md#8-ac-07-08-review-pending-lessons-across-sessions) |
| [AC-07-09](AC-07-09.md) | Track whether a lesson helped or caused harm | [AC-07-08](AC-07-08.md) | [9.1–9.2](../../changes/govern-lesson-reuse/tasks.md#9-ac-07-09-track-whether-a-lesson-helped-or-caused-harm) |

## C08

[Install and restore profiles with Go](../../changes/migrate-native-installation/proposal.md) · [Design](../../changes/migrate-native-installation/design.md) · [All scenarios](../../changes/migrate-native-installation/specs/native-installation/spec.md)

Requires [C01](#c01).

| Story | Outcome | Earlier stories within this change | Checklist |
| --- | --- | --- | --- |
| [AC-08-01](AC-08-01.md) | Resolve the installation plan | — | [1.1–1.2](../../changes/migrate-native-installation/tasks.md#1-ac-08-01-resolve-the-installation-plan) |
| [AC-08-02](AC-08-02.md) | Preserve customized Codex TOML | [AC-08-01](AC-08-01.md) | [2.1–2.2](../../changes/migrate-native-installation/tasks.md#2-ac-08-02-preserve-customized-codex-toml) |
| [AC-08-03](AC-08-03.md) | Preserve customized Claude JSON | [AC-08-01](AC-08-01.md) | [3.1–3.2](../../changes/migrate-native-installation/tasks.md#3-ac-08-03-preserve-customized-claude-json) |
| [AC-08-07](AC-08-07.md) | Define the shared installation payload and catalog | [AC-08-01](AC-08-01.md) | [7.1–7.2](../../changes/migrate-native-installation/tasks.md#7-ac-08-07-define-the-shared-installation-payload-and-catalog) |
| [AC-08-04](AC-08-04.md) | Preview and check offline inputs | [AC-08-02](AC-08-02.md), [AC-08-03](AC-08-03.md), [AC-08-07](AC-08-07.md) | [4.1–4.2](../../changes/migrate-native-installation/tasks.md#4-ac-08-04-preview-and-check-offline-inputs) |
| [AC-08-05](AC-08-05.md) | Activate files and executable together | [AC-08-04](AC-08-04.md) | [5.1–5.2](../../changes/migrate-native-installation/tasks.md#5-ac-08-05-activate-files-and-executable-together) |
| [AC-08-06](AC-08-06.md) | Restore selected clients safely | [AC-08-05](AC-08-05.md) | [6.1–6.2](../../changes/migrate-native-installation/tasks.md#6-ac-08-06-restore-selected-clients-safely) |

## C09

[Diagnose a machine before installation](../../changes/provide-offline-diagnostics/proposal.md) · [Design](../../changes/provide-offline-diagnostics/design.md) · [All scenarios](../../changes/provide-offline-diagnostics/specs/offline-diagnostics/spec.md)

Requires [C08](#c08).

| Story | Outcome | Earlier stories within this change | Checklist |
| --- | --- | --- | --- |
| [AC-09-01](AC-09-01.md) | Run the downloaded doctor offline | — | [1.1–1.2](../../changes/provide-offline-diagnostics/tasks.md#1-ac-09-01-run-the-downloaded-doctor-offline) |
| [AC-09-02](AC-09-02.md) | Preserve profile findings and exit codes | [AC-09-01](AC-09-01.md) | [2.1–2.2](../../changes/provide-offline-diagnostics/tasks.md#2-ac-09-02-preserve-profile-findings-and-exit-codes) |
| [AC-09-03](AC-09-03.md) | Keep native MCP probes explicit | [AC-09-02](AC-09-02.md) | [3.1–3.2](../../changes/provide-offline-diagnostics/tasks.md#3-ac-09-03-keep-native-mcp-probes-explicit) |
| [AC-09-04](AC-09-04.md) | Handle the shell launcher without downloads | [AC-09-01](AC-09-01.md) | [4.1–4.2](../../changes/provide-offline-diagnostics/tasks.md#4-ac-09-04-handle-the-shell-launcher-without-downloads) |

## C10

[Move existing evaluation workflows to Go](../../changes/port-evaluation-workflows/proposal.md) · [Design](../../changes/port-evaluation-workflows/design.md) · [All scenarios](../../changes/port-evaluation-workflows/specs/native-evaluations/spec.md)

Requires [C05](#c05).

| Story | Outcome | Earlier stories within this change | Checklist |
| --- | --- | --- | --- |
| [AC-10-01](AC-10-01.md) | Map the evaluation commands and assets | — | [1.1–1.2](../../changes/port-evaluation-workflows/tasks.md#1-ac-10-01-map-the-evaluation-commands-and-assets) |
| [AC-10-02](AC-10-02.md) | Port offline workflow controls | [AC-10-01](AC-10-01.md) | [2.1–2.2](../../changes/port-evaluation-workflows/tasks.md#2-ac-10-02-port-offline-workflow-controls) |
| [AC-10-03](AC-10-03.md) | Port the main and direct scenarios | [AC-10-01](AC-10-01.md) | [3.1–3.2](../../changes/port-evaluation-workflows/tasks.md#3-ac-10-03-port-the-main-and-direct-scenarios) |
| [AC-10-04](AC-10-04.md) | Port supplemental coverage | [AC-10-03](AC-10-03.md) | [4.1–4.2](../../changes/port-evaluation-workflows/tasks.md#4-ac-10-04-port-supplemental-coverage) |
| [AC-10-05](AC-10-05.md) | Port the dependent story exercise | [AC-10-02](AC-10-02.md) | [5.1–5.2](../../changes/port-evaluation-workflows/tasks.md#5-ac-10-05-port-the-dependent-story-exercise) |
| [AC-10-06](AC-10-06.md) | Port role and judge exercises | [AC-10-01](AC-10-01.md) | [6.1–6.2](../../changes/port-evaluation-workflows/tasks.md#6-ac-10-06-port-role-and-judge-exercises) |
| [AC-10-07](AC-10-07.md) | Collect and validate historical evidence | [AC-10-03](AC-10-03.md), [AC-10-04](AC-10-04.md), [AC-10-05](AC-10-05.md), [AC-10-06](AC-10-06.md) | [7.1–7.2](../../changes/port-evaluation-workflows/tasks.md#7-ac-10-07-collect-and-validate-historical-evidence) |
| [AC-10-08](AC-10-08.md) | Prepare verified evaluator inputs | [AC-10-02](AC-10-02.md), [AC-10-03](AC-10-03.md), [AC-10-04](AC-10-04.md), [AC-10-05](AC-10-05.md), [AC-10-06](AC-10-06.md) | [8.1–8.2](../../changes/port-evaluation-workflows/tasks.md#8-ac-10-08-prepare-verified-evaluator-inputs) |

## C11

[Remove indirect Python calls from bundled tools](../../changes/remove-bundled-python-runtime/proposal.md) · [Design](../../changes/remove-bundled-python-runtime/design.md) · [All scenarios](../../changes/remove-bundled-python-runtime/specs/bundled-runtime/spec.md)

Requires [C01](#c01).

| Story | Outcome | Earlier stories within this change | Checklist |
| --- | --- | --- | --- |
| [AC-11-01](AC-11-01.md) | Inventory packaged execution paths | — | [1.1–1.2](../../changes/remove-bundled-python-runtime/tasks.md#1-ac-11-01-inventory-packaged-execution-paths) |
| [AC-11-02](AC-11-02.md) | Preserve C and C++ extraction | [AC-11-01](AC-11-01.md) | [2.1–2.2](../../changes/remove-bundled-python-runtime/tasks.md#2-ac-11-02-preserve-c-and-c-extraction) |
| [AC-11-03](AC-11-03.md) | Verify rendering and provenance | [AC-11-02](AC-11-02.md) | [3.1–3.2](../../changes/remove-bundled-python-runtime/tasks.md#3-ac-11-03-verify-rendering-and-provenance) |

## C12

[Ship one native executable per platform](../../changes/package-native-releases/proposal.md) · [Design](../../changes/package-native-releases/design.md) · [All scenarios](../../changes/package-native-releases/specs/native-distribution/spec.md)

Requires [C07](#c07), [C08](#c08), [C09](#c09), [C10](#c10), [C11](#c11).

| Story | Outcome | Earlier stories within this change | Checklist |
| --- | --- | --- | --- |
| [AC-12-01](AC-12-01.md) | Assemble the embedded installation payload | — | [1.1–1.2](../../changes/package-native-releases/tasks.md#1-ac-12-01-assemble-the-embedded-installation-payload) |
| [AC-12-02](AC-12-02.md) | Build and measure four native targets | [AC-12-01](AC-12-01.md) | [2.1–2.2](../../changes/package-native-releases/tasks.md#2-ac-12-02-build-and-measure-four-native-targets) |
| [AC-12-04](AC-12-04.md) | Verify Claude specialist delivery | [AC-12-02](AC-12-02.md) | [4.1–4.2](../../changes/package-native-releases/tasks.md#4-ac-12-04-verify-claude-specialist-delivery) |
| [AC-12-05](AC-12-05.md) | Verify Codex roles and plugin installation | [AC-12-02](AC-12-02.md) | [5.1–5.2](../../changes/package-native-releases/tasks.md#5-ac-12-05-verify-codex-roles-and-plugin-installation) |
| [AC-12-06](AC-12-06.md) | Version the release inventory | [AC-12-02](AC-12-02.md), [AC-12-04](AC-12-04.md), [AC-12-05](AC-12-05.md) | [6.1–6.2](../../changes/package-native-releases/tasks.md#6-ac-12-06-version-the-release-inventory) |
| [AC-12-03](AC-12-03.md) | Verify platform selection and downloads | [AC-12-02](AC-12-02.md), [AC-12-06](AC-12-06.md) | [3.1–3.2](../../changes/package-native-releases/tasks.md#3-ac-12-03-verify-platform-selection-and-downloads) |
| [AC-12-07](AC-12-07.md) | Rehearse release readback and recovery | [AC-12-03](AC-12-03.md), [AC-12-06](AC-12-06.md) | [7.1–7.2](../../changes/package-native-releases/tasks.md#7-ac-12-07-rehearse-release-readback-and-recovery) |

## C12M

[Deliver a prebuilt integrated Mac plugin](../../changes/package-integrated-mac-plugin/proposal.md) · [Design](../../changes/package-integrated-mac-plugin/design.md) · [All scenarios](../../changes/package-integrated-mac-plugin/specs/integrated-mac-plugin/spec.md)

Requires [C07](#c07), [C08](#c08), [C09](#c09), [C10](#c10), [C11](#c11) and the three C12 outputs below. The Mac story can start as soon as those outputs are ready. Only a release that declares integrated support needs it before accepting the AC-12-06 inventory and AC-12-07 rehearsal.

| Story | Outcome | Required core stories | Checklist |
| --- | --- | --- | --- |
| [AC-12-08](AC-12-08.md) | Deliver a prebuilt integrated Mac plugin | [AC-12-02](AC-12-02.md), [AC-12-04](AC-12-04.md), [AC-12-05](AC-12-05.md) | [8.1–8.2](../../changes/package-integrated-mac-plugin/tasks.md#8-ac-12-08-deliver-a-prebuilt-integrated-mac-plugin) |

## C13

[Capture corrections and retrieve guidance automatically](../../changes/integrate-workflow-learning/proposal.md) · [Design](../../changes/integrate-workflow-learning/design.md) · [All scenarios](../../changes/integrate-workflow-learning/specs/workflow-learning/spec.md)

Requires [C05](#c05) and the seven core stories in [C12](#c12). The optional plugin may remain pending.

| Story | Outcome | Earlier stories within this change | Checklist |
| --- | --- | --- | --- |
| [AC-13-01](AC-13-01.md) | Check project and helper availability | — | [1.1–1.2](../../changes/integrate-workflow-learning/tasks.md#1-ac-13-01-check-project-and-helper-availability) |
| [AC-13-02](AC-13-02.md) | Retrieve at intake by risk | [AC-13-01](AC-13-01.md) | [2.1–2.2](../../changes/integrate-workflow-learning/tasks.md#2-ac-13-02-retrieve-at-intake-by-risk) |
| [AC-13-03](AC-13-03.md) | Refresh advice only on new evidence | [AC-13-02](AC-13-02.md) | [3.1–3.2](../../changes/integrate-workflow-learning/tasks.md#3-ac-13-03-refresh-advice-only-on-new-evidence) |
| [AC-13-04](AC-13-04.md) | Draft a genuine failure automatically | [AC-13-01](AC-13-01.md) | [4.1–4.2](../../changes/integrate-workflow-learning/tasks.md#4-ac-13-04-draft-a-genuine-failure-automatically) |
| [AC-13-05](AC-13-05.md) | Link recovery and verify the save | [AC-13-04](AC-13-04.md) | [5.1–5.2](../../changes/integrate-workflow-learning/tasks.md#5-ac-13-05-link-recovery-and-verify-the-save) |
| [AC-13-06](AC-13-06.md) | Quarantine evaluation observations | [AC-13-05](AC-13-05.md) | [6.1–6.2](../../changes/integrate-workflow-learning/tasks.md#6-ac-13-06-quarantine-evaluation-observations) |
| [AC-13-07](AC-13-07.md) | Preserve independent handoffs | [AC-13-03](AC-13-03.md), [AC-13-05](AC-13-05.md), [AC-13-06](AC-13-06.md) | [7.1–7.2](../../changes/integrate-workflow-learning/tasks.md#7-ac-13-07-preserve-independent-handoffs) |
| [AC-13-08](AC-13-08.md) | Propose a regression test for a verified correction | [AC-13-05](AC-13-05.md), [AC-13-07](AC-13-07.md) | [8.1–8.2](../../changes/integrate-workflow-learning/tasks.md#8-ac-13-08-propose-a-regression-test-for-a-verified-correction) |

## C14

[Test whether retrieval prevents repeat mistakes](../../changes/evaluate-lesson-retrieval/proposal.md) · [Design](../../changes/evaluate-lesson-retrieval/design.md) · [All scenarios](../../changes/evaluate-lesson-retrieval/specs/retrieval-experiment/spec.md)

Requires [C13](#c13).

| Story | Outcome | Earlier stories within this change | Checklist |
| --- | --- | --- | --- |
| [AC-14-01](AC-14-01.md) | Freeze the eligible collection | — | [1.1–1.2](../../changes/evaluate-lesson-retrieval/tasks.md#1-ac-14-01-freeze-the-eligible-collection) |
| [AC-14-02](AC-14-02.md) | Define the three retrieval conditions | [AC-14-01](AC-14-01.md) | [2.1–2.2](../../changes/evaluate-lesson-retrieval/tasks.md#2-ac-14-02-define-the-three-retrieval-conditions) |
| [AC-14-03](AC-14-03.md) | Constrain lookup permissions | [AC-14-02](AC-14-02.md) | [3.1–3.2](../../changes/evaluate-lesson-retrieval/tasks.md#3-ac-14-03-constrain-lookup-permissions) |
| [AC-14-04](AC-14-04.md) | Trace retrieval from request to use | [AC-14-03](AC-14-03.md) | [4.1–4.2](../../changes/evaluate-lesson-retrieval/tasks.md#4-ac-14-04-trace-retrieval-from-request-to-use) |
| [AC-14-05](AC-14-05.md) | Measure recurrence and harm | [AC-14-04](AC-14-04.md) | [5.1–5.2](../../changes/evaluate-lesson-retrieval/tasks.md#5-ac-14-05-measure-recurrence-and-harm) |
| [AC-14-06](AC-14-06.md) | Measure retrieval quality independently of task success | [AC-14-05](AC-14-05.md) | [6.1–6.2](../../changes/evaluate-lesson-retrieval/tasks.md#6-ac-14-06-measure-retrieval-quality-independently-of-task-success) |
| [AC-14-07](AC-14-07.md) | Verify readiness before any live pilot launch | [AC-14-06](AC-14-06.md) | [7.1–7.2](../../changes/evaluate-lesson-retrieval/tasks.md#7-ac-14-07-verify-readiness-before-any-live-pilot-launch) |

## C15

[Block confirmed Critical defects and calibrate other gates](../../changes/gate-critical-regressions/proposal.md) · [Design](../../changes/gate-critical-regressions/design.md) · [All scenarios](../../changes/gate-critical-regressions/specs/release-evaluation-policy/spec.md)

Requires [C14](#c14).

| Story | Outcome | Earlier stories within this change | Checklist |
| --- | --- | --- | --- |
| [AC-15-01](AC-15-01.md) | Add deterministic offline validation | — | [1.1–1.2](../../changes/gate-critical-regressions/tasks.md#1-ac-15-01-add-deterministic-offline-validation) |
| [AC-15-02](AC-15-02.md) | Block confirmed Critical defects | [AC-15-01](AC-15-01.md) | [2.1–2.2](../../changes/gate-critical-regressions/tasks.md#2-ac-15-02-block-confirmed-critical-defects) |
| [AC-15-03](AC-15-03.md) | Calibrate risk-based numerical gates | [AC-15-02](AC-15-02.md) | [3.1–3.2](../../changes/gate-critical-regressions/tasks.md#3-ac-15-03-calibrate-risk-based-numerical-gates) |
| [AC-15-04](AC-15-04.md) | Publish the operator migration guide | [AC-15-01](AC-15-01.md) | [4.1–4.2](../../changes/gate-critical-regressions/tasks.md#4-ac-15-04-publish-the-operator-migration-guide) |
| [AC-15-05](AC-15-05.md) | Rehearse staged rollout and rollback | [AC-15-03](AC-15-03.md), [AC-15-04](AC-15-04.md) | [5.1–5.2](../../changes/gate-critical-regressions/tasks.md#5-ac-15-05-rehearse-staged-rollout-and-rollback) |
