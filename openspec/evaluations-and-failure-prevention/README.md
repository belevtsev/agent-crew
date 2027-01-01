# Agent Crew evaluations and failure prevention

[All features](../README.md) · [Story index](stories/README.md) · [Engineering and verification](delivery.md) · [Pilot protocol](pilot.md)

**Draft for review** · 6 milestones · 15 core changes · 1 conditional change · 98 stories · 380 acceptance scenarios · 196 open tasks

The plan asks three questions. Does Crew help Codex and Claude Code solve the same task? What got worse since the previous version? Can a reviewed lesson prevent a repeat mistake without causing another one?

These plans cover Codex and Claude Code. Other clients need their own stories.

The proposed delivery is one native Go executable per platform. Users can install, diagnose, evaluate and manage project lessons without Python. Both clients keep their 14 specialist roles.

**Learning is off by default.** The owner explicitly enables the verified project and approved roots on this machine. Codex and Claude Code share the decision. Only then may Crew capture a failure or retrieve approved guidance. Neither installation nor a pilot approval opts a project in. [Review the enrollment and cancellation scenarios](stories/AC-06-07.md).

## Where to start

Start with [AC-01-01 · Score the counting fix offline](stories/AC-01-01.md). A function counts groups instead of items. A correct result for group sizes 2, 0 and 2 is **4**. The independent checks also try empty groups and a single item. Solving the problem alone is valid.

1. Read the [two acceptance scenarios](../changes/add-outcome-scoring/specs/outcome-scoring/spec.md#requirement-ac-01-01-score-the-counting-fix-offline).
2. Use the [first two checklist items](../changes/add-outcome-scoring/tasks.md#1-ac-01-01-score-the-counting-fix-offline) for the fixture and its proof.
3. Once that story passes, [protect the candidate](stories/AC-01-02.md) and [measure a representative build](stories/AC-01-06.md) independently.

The files describe future work. No implementation, benchmark run, private data access, publication or spending is authorized by this plan.

## Delivery order

A change is a proposed review unit. Its number matches the engineering roadmap, independent of actual pull request numbers. Each story can be assigned and checked separately. A change can use several small pull requests when it needs separate reviews.

| Milestone | Change | Requires | Backlog | Work |
| --- | --- | --- | --- | --- |
| 1 | [C01 · Grade the final change fairly](../changes/add-outcome-scoring/proposal.md) | — | [6 stories](stories/README.md#c01) | [Tasks](../changes/add-outcome-scoring/tasks.md) |
| 1 | [C02 · Curate independent benchmark cases](../changes/add-benchmark-cases/proposal.md) | [C01](../changes/add-outcome-scoring/proposal.md) | [7 stories](stories/README.md#c02) | [Tasks](../changes/add-benchmark-cases/tasks.md) |
| 2 | [C03 · Isolate both clients and all three configurations](../changes/isolate-client-configurations/proposal.md) | [C01](../changes/add-outcome-scoring/proposal.md) | [6 stories](stories/README.md#c03) | [Tasks](../changes/isolate-client-configurations/tasks.md) |
| 2 | [C04 · Reserve sessions and account for cost](../changes/control-pilot-spending/proposal.md) | [C01](../changes/add-outcome-scoring/proposal.md) | [6 stories](stories/README.md#c04) | [Tasks](../changes/control-pilot-spending/tasks.md) |
| 2 | [C05 · Run and check paired comparisons](../changes/add-matched-comparisons/proposal.md) | [C02](../changes/add-benchmark-cases/proposal.md), [C03](../changes/isolate-client-configurations/proposal.md), [C04](../changes/control-pilot-spending/proposal.md) | [7 stories](stories/README.md#c05) | [Tasks](../changes/add-matched-comparisons/tasks.md) |
| 3 | [C06 · Keep incidents private to an enabled project](../changes/store-project-lessons/proposal.md) | [C01](../changes/add-outcome-scoring/proposal.md) | [7 stories](stories/README.md#c06) | [Tasks](../changes/store-project-lessons/tasks.md) |
| 3 | [C07 · Approve, find and withdraw lessons](../changes/govern-lesson-reuse/proposal.md) | [C06](../changes/store-project-lessons/proposal.md) | [9 stories](stories/README.md#c07) | [Tasks](../changes/govern-lesson-reuse/tasks.md) |
| 4 | [C08 · Install and restore profiles with Go](../changes/migrate-native-installation/proposal.md) | [C01](../changes/add-outcome-scoring/proposal.md) | [7 stories](stories/README.md#c08) | [Tasks](../changes/migrate-native-installation/tasks.md) |
| 4 | [C09 · Diagnose a machine before installation](../changes/provide-offline-diagnostics/proposal.md) | [C08](../changes/migrate-native-installation/proposal.md) | [4 stories](stories/README.md#c09) | [Tasks](../changes/provide-offline-diagnostics/tasks.md) |
| 4 | [C10 · Move existing evaluation workflows to Go](../changes/port-evaluation-workflows/proposal.md) | [C05](../changes/add-matched-comparisons/proposal.md) | [8 stories](stories/README.md#c10) | [Tasks](../changes/port-evaluation-workflows/tasks.md) |
| 4 | [C11 · Remove indirect Python calls from bundled tools](../changes/remove-bundled-python-runtime/proposal.md) | [C01](../changes/add-outcome-scoring/proposal.md) | [3 stories](stories/README.md#c11) | [Tasks](../changes/remove-bundled-python-runtime/tasks.md) |
| 5 | [C12 · Ship one native executable per platform](../changes/package-native-releases/proposal.md) | [C07](../changes/govern-lesson-reuse/proposal.md), [C08](../changes/migrate-native-installation/proposal.md), [C09](../changes/provide-offline-diagnostics/proposal.md), [C10](../changes/port-evaluation-workflows/proposal.md), [C11](../changes/remove-bundled-python-runtime/proposal.md) | [7 stories](stories/README.md#c12) | [Tasks](../changes/package-native-releases/tasks.md) |
| 5 | [C12M · Integrated Mac plugin (conditional)](../changes/package-integrated-mac-plugin/proposal.md) | [C07](../changes/govern-lesson-reuse/proposal.md), [C08](../changes/migrate-native-installation/proposal.md), [C09](../changes/provide-offline-diagnostics/proposal.md), [C10](../changes/port-evaluation-workflows/proposal.md), [C11](../changes/remove-bundled-python-runtime/proposal.md), plus AC-12-02, AC-12-04 and AC-12-05 | [1 story](stories/README.md#c12m) | [Tasks](../changes/package-integrated-mac-plugin/tasks.md) |
| 5 | [C13 · Capture corrections and retrieve guidance automatically](../changes/integrate-workflow-learning/proposal.md) | [C05](../changes/add-matched-comparisons/proposal.md), [C12](../changes/package-native-releases/proposal.md) | [8 stories](stories/README.md#c13) | [Tasks](../changes/integrate-workflow-learning/tasks.md) |
| 6 | [C14 · Test whether retrieval prevents repeat mistakes](../changes/evaluate-lesson-retrieval/proposal.md) | [C13](../changes/integrate-workflow-learning/proposal.md) | [7 stories](stories/README.md#c14) | [Tasks](../changes/evaluate-lesson-retrieval/tasks.md) |
| 6 | [C15 · Block confirmed Critical defects and calibrate other gates](../changes/gate-critical-regressions/proposal.md) | [C14](../changes/evaluate-lesson-retrieval/proposal.md) | [5 stories](stories/README.md#c15) | [Tasks](../changes/gate-critical-regressions/tasks.md) |

**Milestones** · 1 Fair grading · 2 Execution and cost · 3 Local lessons · 4 Python-free commands · 5 Client integration · 6 Retrieval and release decisions

After C01, work can start in parallel on cases, client setup, budgets, project storage, installation and bundled tools. C05 joins the first three. C12 joins the learning, installation, diagnostic, evaluation and packaging work. Keep changes to shared command registration under one owner.

### When the integrated Mac plugin is required

The 15 core changes cover 97 stories. [C12M](../changes/package-integrated-mac-plugin/proposal.md) owns only [AC-12-08](stories/AC-12-08.md). It can start after AC-12-02, AC-12-04 and AC-12-05. The seven core C12 stories can finish independently. This keeps AC-12-03, AC-12-06, AC-12-07, all eight C13 stories, all seven C14 stories and all five C15 stories available while C12M is pending.

Before staging a new native release, record whether it includes the integrated Mac plugin. When excluded, keep standalone macOS and both ordinary clients in scope. Every release still needs the full Validate run on its commit, including the webkit job and the integrated plugin build checks. Only the integrated ZIP, its qualification and its readback are conditional. Leave AC-12-08 open until it passes its own checks. When included, require its verified archive before the final inventory and mirror rehearsal. [Release selection](../changes/package-native-releases/design.md#conditional-mac-release-dependency) stays fixed on retry. Missing evidence blocks the selected release. Changing scope requires a newly reviewed candidate.

### What must happen first

| Work | Prerequisite | Evidence |
| --- | --- | --- |
| Grade allowed test changes | [AC-01-02](stories/AC-01-02.md) checks a fixture policy. AC-02-01 records the same permissions for each case. | Authorized regressions can pass. Protected, undeclared or weakened checks cannot. |
| Restore a lesson library | [AC-06-02](stories/AC-06-02.md) reconciles current decisions before serving restored data. AC-07-07 and AC-07-09 verify withdrawal and suspension across recovery. | Old snapshots cannot revive advice or reactivate learning. |
| Build installation and diagnosis | [AC-08-07](stories/AC-08-07.md) checks the reader against expected fixture records. AC-08-04 checks preview and AC-09-01 checks diagnosis. | AC-12-01 validates generated data with both consumers. AC-12-02 verifies the compiled binaries. |
| Include the integrated Mac plugin | Only a release declaring the plugin needs [AC-12-08](stories/AC-12-08.md) before AC-12-06 pins its archive and AC-12-07 rechecks it. | Both clients can use the verified Apple silicon download without Python or Go. The office and project learning have separate controls. |
| Select a download | Finish [the versioned inventory](stories/AC-12-06.md) before AC-12-03. | A portable marketplace uses its host’s verified roles-only installation. A full platform package carries the matching CLI. |
| Verify quarantine | [AC-13-06](stories/AC-13-06.md) tests storage isolation. [AC-14-03](stories/AC-14-03.md) exercises all three conditions once they exist. | An approval during a replay cannot change any current trial. |
| Verify retrieval scores | AC-05-01 defines the manifest. AC-14-01 freezes the actual inputs. [AC-14-06](stories/AC-14-06.md) independently replays scores before AC-14-07. | A changed label, failure signature or scoring policy invalidates the result under the original identity. |
| Start a live pilot | C04 and C05 use simulated decisions. [AC-14-07](stories/AC-14-07.md) must verify readiness before the first real start, alongside a separate stage approval. | Missing clearance, stale inputs or uncertain spending stop dispatch. The ceiling remains 72 sessions. |
| Publish a release | C12 stages and rehearses the declared channels. C15 requalifies the complete candidate, including later workflow edits and C12M whenever selected. | [The final release check](stories/AC-15-02.md) runs immediately before each promotion, including retries. Publication also needs explicit authority. No paid pilot is required. |

## Follow one failure through the plan

| What happened | Story | Evidence |
| --- | --- | --- |
| An order was saved, the reply was lost and a retry duplicated it. | [AC-02-03](stories/AC-02-03.md) | Same key returns the original ID. A different key still creates an order. |
| The first fix blocks every new order. A second fix passes both checks. | [AC-13-05](stories/AC-13-05.md) | One pending incident links the failed candidate to the verified correction. |
| Review can happen in a later session. | [AC-07-08](stories/AC-07-08.md) | The queue shows the current version, evidence, required decisions and time left. |
| The lesson governs persistent writes. | [AC-07-04](stories/AC-07-04.md) | A person approves the exact version for Critical use. |
| A later task only reads an order’s status. | [AC-07-06](stories/AC-07-06.md) | The lookup withholds the inapplicable advice. |
| Another team could use the retry check. | [AC-07-05](stories/AC-07-05.md) | A person approves a separate general rule and synthetic example. Private evidence stays local. |
| A verified correction could become a regression check. | [AC-13-08](stories/AC-13-08.md) | A proposal shows the failing and passing cases. Editing the project requires separate authorization. |
| A later agent reports a harmful suggestion. | [AC-07-09](stories/AC-07-09.md) | The receiving project suspends it pending review. Confirmed source withdrawal blocks affected shared versions. |
| A maintainer asks whether retrieval helped. | [AC-14-05](stories/AC-14-05.md) | Compare no advice, supplied advice and automatic lookup on unseen cases. Count avoided repeats and new errors. |
| A correct answer hides a poor search result. | [AC-14-06](stories/AC-14-06.md) | Independent relevance labels expose missed items, false matches and correct abstentions. |

## How to read these files

- The story file gives the reason for the work, proposed code locations, lead role, prerequisites and links to acceptance and delivery tasks.
- Each change has a `proposal.md` for scope, `design.md` for implementation choices, `specs/<capability>/spec.md` for requirements and scenarios, and `tasks.md` for the work and its verification. Checkboxes live only in the checklist.
- The same story ID appears in its requirement and checklist heading. Change the acceptance text in the delta spec. Update links if a heading changes. During archival, move references to the accepted capability and archived checklist together.
- All behavioral requirements here are proposed additions to the first local OpenSpec inventory. Nothing has been promoted to the accepted baseline. The plan uses [merged main cc81f97](https://github.com/belevtsev/agent-crew/tree/cc81f9767a45c0f4ff8867341b30617a932ab5ff) for the unified skill and optional office paths. These paths differ from the six-skill layout on the original planning base [41ea0ce](https://github.com/belevtsev/agent-crew/tree/41ea0ce904fde643d91c98fadeea12fd56304a01). Recheck the target paths before implementing a story.

## Validate the plan

Run from the repository root with OpenSpec CLI 2.4.2 or a compatible release.

```sh
openspec list
openspec validate --changes --strict --no-interactive
openspec status --change add-outcome-scoring --json
```

A complete set of planning artifacts means the change is specified. Only checked tasks with evidence establish implementation progress. Product tests, native platforms and pilot outcomes require separate evidence.
