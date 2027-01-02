# Agent Crew reliability and fresh installs

[All plans](../README.md) · [25 findings](findings.md) · [48 stories](stories/README.md) · [Fresh-install decisions](scope.md) · [Acceptance and verification](verification.md)

Protect users from an unsafe rollback, unintended recording changes and misleading evaluation results. This proposed backlog covers the entire review of [Agent Crew 29b8072](https://github.com/belevtsev/agent-crew/tree/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04). All implementation tasks are open.

**9 OpenSpec changes · 48 stories · 137 acceptance scenarios · 96 open tasks**

## Scope

- **Start clean.** Install only the current build. Exclude prior-version support, upgrade or downgrade paths, old installer execution, receipt conversion and data migration. Preserve the user’s existing client settings, roles and personal files.
- **Keep recovery.** A failed install can leave partial files even on a brand-new machine. Recover interrupted work and undo verified changes from this same build. Refuse damaged or unsupported state without silently deleting it.
- **Support five clients.** Keep standalone setup and diagnostics for Codex, Claude Code, Gemini CLI, Cursor and Antigravity. Keep the proposed learning pilot limited to Codex and Claude Code with explicit per-project opt-in. A fresh install never enables learning or recording.
- **Keep the Mac plugin conditional.** Ordinary releases retain the standard macOS binaries and all mandatory CI checks. A release that includes the integrated Mac plugin also needs its own verified archive, native evidence and recording safeguards.
- **Keep evaluation offline.** Prove the corrections with synthetic records and simulated launches. No paid trial, client session or release is part of this plan.

The [scope crosswalk](scope.md) shows why the predecessor-upgrade recommendation in R3 becomes a clean balanced setup and recovery exercise. Historical tag and digest checks still protect release publication. They require no previous installer.

## Recommended order

**Start with [FIX-I1-01](stories/FIX-I1-01.md) and [FIX-I2-01](stories/FIX-I2-01.md).** Two profiles can share a destination without sharing a lock. A transaction can also lose its operation list. Show both failures independently, then combine the ownership and journal checks in [FIX-I1-03](stories/FIX-I1-03.md). One writer should coordinate changes to the common installer.

| Workstream | Start | Evidence before relying on it |
| --- | --- | --- |
| Installer safety · I1–I2 | [FIX-I1-01](stories/FIX-I1-01.md), [FIX-I2-01](stories/FIX-I2-01.md) | A failed writer cannot undo another profile’s successful work. Truncation cannot discard the active receipt. |
| Conditional Mac safety · O1–O3 | [FIX-O2-01](stories/FIX-O2-01.md), [FIX-O3-01](stories/FIX-O3-01.md) | Retry requires a proven stop, deletion checks the actual home, and an old binding cannot commit delayed events. |
| Preview and current clients · I3–I6, M1 | [FIX-I6-01](stories/FIX-I6-01.md), [FIX-M1-01](stories/FIX-M1-01.md) | A preview predicts the real restore, all five current clients pass, and shared readers receive notices even on retry. |
| Evaluation quality · E1–E6 | [FIX-E1-01](stories/FIX-E1-01.md), [FIX-E2-01](stories/FIX-E2-01.md), [FIX-E3-01](stories/FIX-E3-01.md), [FIX-E4-01](stories/FIX-E4-01.md) | Attributed prices, verification order, test counts, reviewer identity and allowed roles agree before and after serialization. |
| Git and review workflows · W1–W3 | [FIX-W1-01](stories/FIX-W1-01.md), [FIX-W2-01](stories/FIX-W2-01.md), [FIX-W3-01](stories/FIX-W3-01.md) | Fresh checkout modes agree, required maps remain visible and auditors can challenge evidence without a patch. |
| Release channels · R1–R3 | [FIX-R1-01](stories/FIX-R1-01.md), [FIX-R2-01](stories/FIX-R2-01.md) | Current asset rehearsal and publication recovery work with accurate standalone and marketplace identities. |
| Office display and measurements · O4–O6 | [FIX-O4-01](stories/FIX-O4-01.md), [FIX-O5-01](stories/FIX-O5-01.md) | The pane identifies unavailable data, expiry wording matches actual removal and measured replay results guide further work. |

## Change inventory

| Change | Scope | Stories | Scenarios | Tasks |
| --- | --- | ---: | ---: | ---: |
| [F01 · Protect shared writes and rollback records](../changes/protect-install-transactions/proposal.md) | I1, I2 | [5](stories/README.md#f01) | [16](../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md) | [10](../changes/protect-install-transactions/tasks.md) |
| [F02 · Make installer previews and diagnostics trustworthy](../changes/make-install-checks-consistent/proposal.md) | I3, I4, I5, I6 | [6](stories/README.md#f02) | [17](../changes/make-install-checks-consistent/specs/installation-previews/spec.md) | [12](../changes/make-install-checks-consistent/tasks.md) |
| [F03 · Require current authority for recording and deletion](../changes/guard-office-recording-ownership/proposal.md) | O1, O2, O3 | [6](stories/README.md#f03) | [17](../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md) | [12](../changes/guard-office-recording-ownership/tasks.md) |
| [F04 · Explain stale views and measure replay costs](../changes/clarify-office-replay-and-retention/proposal.md) | O4, O5, O6 | [5](stories/README.md#f04) | [12](../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md) | [10](../changes/clarify-office-replay-and-retention/tasks.md) |
| [F05 · Verify model costs, test order and reviewer independence](../changes/verify-evaluation-evidence/proposal.md) | E1, E2, E3 | [6](stories/README.md#f05) | [16](../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md) | [12](../changes/verify-evaluation-evidence/tasks.md) |
| [F06 · Stop invalid evaluation runs before further spending](../changes/align-evaluation-entry-points/proposal.md) | E4, E5, E6 | [5](stories/README.md#f06) | [12](../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md) | [10](../changes/align-evaluation-entry-points/tasks.md) |
| [F07 · Align Git checks, routing and review instructions](../changes/preserve-verified-workflows/proposal.md) | W1, W2, W3 | [5](stories/README.md#f07) | [13](../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md) | [10](../changes/preserve-verified-workflows/tasks.md) |
| [F08 · Keep all five clients in the clean-install contract](../changes/define-five-client-clean-installs/proposal.md) | M1 | [4](stories/README.md#f08) | [14](../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md) | [8](../changes/define-five-client-clean-installs/tasks.md) |
| [F09 · Qualify current assets and independent publication channels](../changes/qualify-fresh-release-assets/proposal.md) | R1, R2, R3 | [6](stories/README.md#f09) | [20](../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md) | [12](../changes/qualify-fresh-release-assets/tasks.md) |

Each change has a proposal, design, delta specification and checklist. Each story card names the affected paths at the reviewed revision, its owner, direct prerequisites, dependents, acceptance examples and evidence. The specification is authoritative for acceptance. The checklist is authoritative for completion.

## Dependencies

There are 47 direct story dependencies across 7 earliest-start stages. The [execution order](stories/README.md#earliest-starts) shows all paths. A stage is a scheduling aid. Start a story once its named prerequisites pass. Changes under the same file or shared schema need coordinated editing even when the stories are logically independent.

A longest path runs from the transaction summary through damaged-history refusal, backup validation, final restore checks and selective client undo to the local fault rehearsal and the public workflow switch.

[FIX-I2-01](stories/FIX-I2-01.md) → [FIX-I2-02](stories/FIX-I2-02.md) → [FIX-I3-01](stories/FIX-I3-01.md) → [FIX-I3-02](stories/FIX-I3-02.md) → [FIX-M1-03](stories/FIX-M1-03.md) → [FIX-R3-02](stories/FIX-R3-02.md) → [FIX-R3-03](stories/FIX-R3-03.md)

Office stories have no path into the standalone installer rehearsal. A candidate changing the visualizer still has a separate check under the release guide. The synthetic evaluation replay is also independent of publication. [Release decisions](verification.md#release-decisions) specify which evidence applies in each case.

## Completion

The five P1 findings map to 11 stories. The fifteen P2 findings map to 26 and the five P3 follow-ups map to 11. A completed plan or a passing OpenSpec check does not close a finding. A future implementation needs the scenario results and independent review listed on each card.
