# Story index for Agent Crew reliability

[Roadmap](../README.md) · [All findings](../findings.md) · [Scope decisions](../scope.md) · [Verification](../verification.md)

The 48 story IDs use the original review finding and a two-digit sequence. Each card lists prerequisites and direct dependents. A stage is the earliest point a story can start if its own prerequisites pass. No story depends on every item in an earlier stage. The proposed checklist in each change owns completion status.

[F01](#f01) · [F02](#f02) · [F03](#f03) · [F04](#f04) · [F05](#f05) · [F06](#f06) · [F07](#f07) · [F08](#f08) · [F09](#f09)

## Earliest starts

| Stage | Ready when their listed prerequisites pass |
| --- | --- |
| 1 | [FIX-I1-01](FIX-I1-01.md), [FIX-I2-01](FIX-I2-01.md), [FIX-I6-01](FIX-I6-01.md), [FIX-O2-01](FIX-O2-01.md), [FIX-O3-01](FIX-O3-01.md), [FIX-O4-01](FIX-O4-01.md), [FIX-O5-01](FIX-O5-01.md), [FIX-E1-01](FIX-E1-01.md), [FIX-E2-01](FIX-E2-01.md), [FIX-E3-01](FIX-E3-01.md), [FIX-E4-01](FIX-E4-01.md), [FIX-E5-01](FIX-E5-01.md), [FIX-E6-01](FIX-E6-01.md), [FIX-W1-01](FIX-W1-01.md), [FIX-W2-01](FIX-W2-01.md), [FIX-W3-01](FIX-W3-01.md), [FIX-M1-01](FIX-M1-01.md), [FIX-R2-01](FIX-R2-01.md), [FIX-R1-01](FIX-R1-01.md) |
| 2 | [FIX-I2-02](FIX-I2-02.md), [FIX-I1-02](FIX-I1-02.md), [FIX-I6-02](FIX-I6-02.md), [FIX-O2-02](FIX-O2-02.md), [FIX-O1-01](FIX-O1-01.md), [FIX-O3-02](FIX-O3-02.md), [FIX-O4-02](FIX-O4-02.md), [FIX-E1-02](FIX-E1-02.md), [FIX-E2-02](FIX-E2-02.md), [FIX-E3-02](FIX-E3-02.md), [FIX-E4-02](FIX-E4-02.md), [FIX-W1-02](FIX-W1-02.md), [FIX-W3-02](FIX-W3-02.md), [FIX-R1-02](FIX-R1-02.md) |
| 3 | [FIX-I1-03](FIX-I1-03.md), [FIX-I3-01](FIX-I3-01.md), [FIX-I4-01](FIX-I4-01.md), [FIX-O1-02](FIX-O1-02.md), [FIX-O6-01](FIX-O6-01.md), [FIX-E4-03](FIX-E4-03.md), [FIX-M1-02](FIX-M1-02.md) |
| 4 | [FIX-I3-02](FIX-I3-02.md), [FIX-I5-01](FIX-I5-01.md), [FIX-O6-02](FIX-O6-02.md) |
| 5 | [FIX-M1-03](FIX-M1-03.md), [FIX-R3-01](FIX-R3-01.md) |
| 6 | [FIX-M1-04](FIX-M1-04.md), [FIX-R3-02](FIX-R3-02.md) |
| 7 | [FIX-R3-03](FIX-R3-03.md) |

The 19 first-stage stories have no prerequisite stories. Serialize changes to shared files or data formats. Use the [workstream priorities](../README.md#recommended-order) to select the next task.

## F01

[Protect shared writes and rollback records](../../changes/protect-install-transactions/proposal.md) · [Design](../../changes/protect-install-transactions/design.md) · [Requirements](../../changes/protect-install-transactions/specs/fresh-install-transactions/spec.md) · [Tasks](../../changes/protect-install-transactions/tasks.md)

| Story | Finding | Earliest stage | Direct prerequisites | Checklist |
| --- | --- | --- | --- | --- |
| [FIX-I1-01 · Serialize writers that share destinations](FIX-I1-01.md) | [I1](../findings.md#i1) · P1 | 1 | None | [1.1–1.2](../../changes/protect-install-transactions/tasks.md#1-fix-i1-01-serialize-writers-that-share-destinations) |
| [FIX-I2-01 · Seal each transaction before activation](FIX-I2-01.md) | [I2](../findings.md#i2) · P1 | 1 | None | [2.1–2.2](../../changes/protect-install-transactions/tasks.md#2-fix-i2-01-seal-each-transaction-before-activation) |
| [FIX-I2-02 · Reject damaged records before restoring files](FIX-I2-02.md) | [I2](../findings.md#i2) · P1 | 2 | [FIX-I2-01](FIX-I2-01.md) | [3.1–3.2](../../changes/protect-install-transactions/tasks.md#3-fix-i2-02-reject-damaged-records-before-restoring-files) |
| [FIX-I1-02 · Record which writes the installer owns](FIX-I1-02.md) | [I1](../findings.md#i1) · P1 | 2 | [FIX-I1-01](FIX-I1-01.md), [FIX-I2-01](FIX-I2-01.md) | [4.1–4.2](../../changes/protect-install-transactions/tasks.md#4-fix-i1-02-record-which-writes-the-installer-owns) |
| [FIX-I1-03 · Recover only writes owned by the interrupted transaction](FIX-I1-03.md) | [I1](../findings.md#i1) · P1 | 3 | [FIX-I1-02](FIX-I1-02.md), [FIX-I2-02](FIX-I2-02.md) | [5.1–5.2](../../changes/protect-install-transactions/tasks.md#5-fix-i1-03-recover-only-writes-owned-by-the-interrupted-transaction) |

## F02

[Make installer previews and diagnostics trustworthy](../../changes/make-install-checks-consistent/proposal.md) · [Design](../../changes/make-install-checks-consistent/design.md) · [Requirements](../../changes/make-install-checks-consistent/specs/installation-previews/spec.md) · [Tasks](../../changes/make-install-checks-consistent/tasks.md)

| Story | Finding | Earliest stage | Direct prerequisites | Checklist |
| --- | --- | --- | --- | --- |
| [FIX-I3-01 · Validate restore sources during preview](FIX-I3-01.md) | [I3](../findings.md#i3) · P2 | 3 | [FIX-I2-02](FIX-I2-02.md) | [1.1–1.2](../../changes/make-install-checks-consistent/tasks.md#1-fix-i3-01-validate-restore-sources-during-preview) |
| [FIX-I3-02 · Recheck backups and edits at the write boundary](FIX-I3-02.md) | [I3](../findings.md#i3) · P2 | 4 | [FIX-I3-01](FIX-I3-01.md), [FIX-I1-03](FIX-I1-03.md) | [2.1–2.2](../../changes/make-install-checks-consistent/tasks.md#2-fix-i3-02-recheck-backups-and-edits-at-the-write-boundary) |
| [FIX-I4-01 · Show the exact transaction for each undo](FIX-I4-01.md) | [I4](../findings.md#i4) · P2 | 3 | [FIX-I2-02](FIX-I2-02.md) | [3.1–3.2](../../changes/make-install-checks-consistent/tasks.md#3-fix-i4-01-show-the-exact-transaction-for-each-undo) |
| [FIX-I5-01 · Report shared skill conflicts after committed recovery](FIX-I5-01.md) | [I5](../findings.md#i5) · P2 | 4 | [FIX-I1-03](FIX-I1-03.md) | [4.1–4.2](../../changes/make-install-checks-consistent/tasks.md#4-fix-i5-01-report-shared-skill-conflicts-after-committed-recovery) |
| [FIX-I6-01 · Define one interpretation of personal Codex role names](FIX-I6-01.md) | [I6](../findings.md#i6) · P2 | 1 | None | [5.1–5.2](../../changes/make-install-checks-consistent/tasks.md#5-fix-i6-01-define-one-interpretation-of-personal-codex-role-names) |
| [FIX-I6-02 · Enforce duplicate decisions in every installer mode](FIX-I6-02.md) | [I6](../findings.md#i6) · P2 | 2 | [FIX-I6-01](FIX-I6-01.md) | [6.1–6.2](../../changes/make-install-checks-consistent/tasks.md#6-fix-i6-02-enforce-duplicate-decisions-in-every-installer-mode) |

## F03

[Require current authority for recording and deletion](../../changes/guard-office-recording-ownership/proposal.md) · [Design](../../changes/guard-office-recording-ownership/design.md) · [Requirements](../../changes/guard-office-recording-ownership/specs/office-recording-ownership/spec.md) · [Tasks](../../changes/guard-office-recording-ownership/tasks.md)

| Story | Finding | Earliest stage | Direct prerequisites | Checklist |
| --- | --- | --- | --- | --- |
| [FIX-O2-01 · Verify the storage home before claiming deletion](FIX-O2-01.md) | [O2](../findings.md#o2) · P1 | 1 | None | [1.1–1.2](../../changes/guard-office-recording-ownership/tasks.md#1-fix-o2-01-verify-the-storage-home-before-claiming-deletion) |
| [FIX-O2-02 · Surface unconfirmed cleanup in every control](FIX-O2-02.md) | [O2](../findings.md#o2) · P1 | 2 | [FIX-O2-01](FIX-O2-01.md) | [2.1–2.2](../../changes/guard-office-recording-ownership/tasks.md#2-fix-o2-02-surface-unconfirmed-cleanup-in-every-control) |
| [FIX-O1-01 · Distinguish a stop decision from a recoverable activation](FIX-O1-01.md) | [O1](../findings.md#o1) · P1 | 2 | [FIX-O2-01](FIX-O2-01.md) | [3.1–3.2](../../changes/guard-office-recording-ownership/tasks.md#3-fix-o1-01-distinguish-a-stop-decision-from-a-recoverable-activation) |
| [FIX-O1-02 · Keep a stale retry from deleting newer recordings](FIX-O1-02.md) | [O1](../findings.md#o1) · P1 | 3 | [FIX-O1-01](FIX-O1-01.md), [FIX-O2-02](FIX-O2-02.md) | [4.1–4.2](../../changes/guard-office-recording-ownership/tasks.md#4-fix-o1-02-keep-a-stale-retry-from-deleting-newer-recordings) |
| [FIX-O3-01 · Give each recording handover a distinct identity](FIX-O3-01.md) | [O3](../findings.md#o3) · P1 | 1 | None | [5.1–5.2](../../changes/guard-office-recording-ownership/tasks.md#5-fix-o3-01-give-each-recording-handover-a-distinct-identity) |
| [FIX-O3-02 · Recheck consent when committing delayed events](FIX-O3-02.md) | [O3](../findings.md#o3) · P1 | 2 | [FIX-O3-01](FIX-O3-01.md) | [6.1–6.2](../../changes/guard-office-recording-ownership/tasks.md#6-fix-o3-02-recheck-consent-when-committing-delayed-events) |

## F04

[Explain stale views and measure replay costs](../../changes/clarify-office-replay-and-retention/proposal.md) · [Design](../../changes/clarify-office-replay-and-retention/design.md) · [Requirements](../../changes/clarify-office-replay-and-retention/specs/office-replay-evidence/spec.md) · [Tasks](../../changes/clarify-office-replay-and-retention/tasks.md)

| Story | Finding | Earliest stage | Direct prerequisites | Checklist |
| --- | --- | --- | --- | --- |
| [FIX-O4-01 · Return distinct outcomes for Claude frame reads](FIX-O4-01.md) | [O4](../findings.md#o4) · P2 | 1 | None | [1.1–1.2](../../changes/clarify-office-replay-and-retention/tasks.md#1-fix-o4-01-return-distinct-outcomes-for-claude-frame-reads) |
| [FIX-O4-02 · Redraw the Claude pane on failure and recovery](FIX-O4-02.md) | [O4](../findings.md#o4) · P2 | 2 | [FIX-O4-01](FIX-O4-01.md) | [2.1–2.2](../../changes/clarify-office-replay-and-retention/tasks.md#2-fix-o4-02-redraw-the-claude-pane-on-failure-and-recovery) |
| [FIX-O5-01 · State when call links expire and when rows disappear](FIX-O5-01.md) | [O5](../findings.md#o5) · P3 | 1 | None | [3.1–3.2](../../changes/clarify-office-replay-and-retention/tasks.md#3-fix-o5-01-state-when-call-links-expire-and-when-rows-disappear) |
| [FIX-O6-01 · Measure full replay during concurrent recording](FIX-O6-01.md) | [O6](../findings.md#o6) · P3 | 3 | [FIX-O3-02](FIX-O3-02.md) | [4.1–4.2](../../changes/clarify-office-replay-and-retention/tasks.md#4-fix-o6-01-measure-full-replay-during-concurrent-recording) |
| [FIX-O6-02 · Decide whether replay needs optimization](FIX-O6-02.md) | [O6](../findings.md#o6) · P3 | 4 | [FIX-O6-01](FIX-O6-01.md) | [5.1–5.2](../../changes/clarify-office-replay-and-retention/tasks.md#5-fix-o6-02-decide-whether-replay-needs-optimization) |

## F05

[Verify model costs, test order and reviewer independence](../../changes/verify-evaluation-evidence/proposal.md) · [Design](../../changes/verify-evaluation-evidence/design.md) · [Requirements](../../changes/verify-evaluation-evidence/specs/evaluation-evidence-integrity/spec.md) · [Tasks](../../changes/verify-evaluation-evidence/tasks.md)

| Story | Finding | Earliest stage | Direct prerequisites | Checklist |
| --- | --- | --- | --- | --- |
| [FIX-E1-01 · Retain the model behind coordinator token increases](FIX-E1-01.md) | [E1](../findings.md#e1) · P2 | 1 | None | [1.1–1.2](../../changes/verify-evaluation-evidence/tasks.md#1-fix-e1-01-retain-the-model-behind-coordinator-token-increases) |
| [FIX-E1-02 · Withhold savings on ambiguous root evidence](FIX-E1-02.md) | [E1](../findings.md#e1) · P2 | 2 | [FIX-E1-01](FIX-E1-01.md) | [2.1–2.2](../../changes/verify-evaluation-evidence/tasks.md#2-fix-e1-02-withhold-savings-on-ambiguous-root-evidence) |
| [FIX-E2-01 · Capture both verification commands and observed counts](FIX-E2-01.md) | [E2](../findings.md#e2) · P2 | 1 | None | [3.1–3.2](../../changes/verify-evaluation-evidence/tasks.md#3-fix-e2-01-capture-both-verification-commands-and-observed-counts) |
| [FIX-E2-02 · Require verifier completion before coordinator execution](FIX-E2-02.md) | [E2](../findings.md#e2) · P2 | 2 | [FIX-E2-01](FIX-E2-01.md) | [4.1–4.2](../../changes/verify-evaluation-evidence/tasks.md#4-fix-e2-02-require-verifier-completion-before-coordinator-execution) |
| [FIX-E3-01 · Reject previous reviewers at dispatch across revisions](FIX-E3-01.md) | [E3](../findings.md#e3) · P2 | 1 | None | [5.1–5.2](../../changes/verify-evaluation-evidence/tasks.md#5-fix-e3-01-reject-previous-reviewers-at-dispatch-across-revisions) |
| [FIX-E3-02 · Make all scoring paths agree on reviewer identity](FIX-E3-02.md) | [E3](../findings.md#e3) · P2 | 2 | [FIX-E3-01](FIX-E3-01.md) | [6.1–6.2](../../changes/verify-evaluation-evidence/tasks.md#6-fix-e3-02-make-all-scoring-paths-agree-on-reviewer-identity) |

## F06

[Stop invalid evaluation runs before further spending](../../changes/align-evaluation-entry-points/proposal.md) · [Design](../../changes/align-evaluation-entry-points/design.md) · [Requirements](../../changes/align-evaluation-entry-points/specs/evaluation-run-admission/spec.md) · [Tasks](../../changes/align-evaluation-entry-points/tasks.md)

| Story | Finding | Earliest stage | Direct prerequisites | Checklist |
| --- | --- | --- | --- | --- |
| [FIX-E4-01 · Align read-only role rules across both scorers](FIX-E4-01.md) | [E4](../findings.md#e4) · P2 | 1 | None | [1.1–1.2](../../changes/align-evaluation-entry-points/tasks.md#1-fix-e4-01-align-read-only-role-rules-across-both-scorers) |
| [FIX-E4-02 · Stop collection before an invalid follow-on suite](FIX-E4-02.md) | [E4](../findings.md#e4) · P2 | 2 | [FIX-E4-01](FIX-E4-01.md) | [2.1–2.2](../../changes/align-evaluation-entry-points/tasks.md#2-fix-e4-02-stop-collection-before-an-invalid-follow-on-suite) |
| [FIX-E5-01 · Reject duplicate case names before reservation](FIX-E5-01.md) | [E5](../findings.md#e5) · P2 | 1 | None | [3.1–3.2](../../changes/align-evaluation-entry-points/tasks.md#3-fix-e5-01-reject-duplicate-case-names-before-reservation) |
| [FIX-E6-01 · Explain which reports qualify for evidence checks](FIX-E6-01.md) | [E6](../findings.md#e6) · P3 | 1 | None | [4.1–4.2](../../changes/align-evaluation-entry-points/tasks.md#4-fix-e6-01-explain-which-reports-qualify-for-evidence-checks) |
| [FIX-E4-03 · Reconcile saved and live comparison evidence offline](FIX-E4-03.md) | [E4](../findings.md#e4) · P2 | 3 | [FIX-E1-02](FIX-E1-02.md), [FIX-E2-02](FIX-E2-02.md), [FIX-E3-02](FIX-E3-02.md), [FIX-E4-02](FIX-E4-02.md), [FIX-E5-01](FIX-E5-01.md), [FIX-E6-01](FIX-E6-01.md) | [5.1–5.2](../../changes/align-evaluation-entry-points/tasks.md#5-fix-e4-03-reconcile-saved-and-live-comparison-evidence-offline) |

## F07

[Align Git checks, routing and review instructions](../../changes/preserve-verified-workflows/proposal.md) · [Design](../../changes/preserve-verified-workflows/design.md) · [Requirements](../../changes/preserve-verified-workflows/specs/workflow-review-integrity/spec.md) · [Tasks](../../changes/preserve-verified-workflows/tasks.md)

| Story | Finding | Earliest stage | Direct prerequisites | Checklist |
| --- | --- | --- | --- | --- |
| [FIX-W1-01 · Compare executable modes when capturing a candidate](FIX-W1-01.md) | [W1](../findings.md#w1) · P2 | 1 | None | [1.1–1.2](../../changes/preserve-verified-workflows/tasks.md#1-fix-w1-01-compare-executable-modes-when-capturing-a-candidate) |
| [FIX-W1-02 · Detect mode drift through final readback](FIX-W1-02.md) | [W1](../findings.md#w1) · P2 | 2 | [FIX-W1-01](FIX-W1-01.md) | [2.1–2.2](../../changes/preserve-verified-workflows/tasks.md#2-fix-w1-02-detect-mode-drift-through-final-readback) |
| [FIX-W2-01 · Isolate route matching from inherited Git options](FIX-W2-01.md) | [W2](../findings.md#w2) · P2 | 1 | None | [3.1–3.2](../../changes/preserve-verified-workflows/tasks.md#3-fix-w2-01-isolate-route-matching-from-inherited-git-options) |
| [FIX-W3-01 · Reproduce the audit and change-review distinction](FIX-W3-01.md) | [W3](../findings.md#w3) · P2 | 1 | None | [4.1–4.2](../../changes/preserve-verified-workflows/tasks.md#4-fix-w3-01-reproduce-the-audit-and-change-review-distinction) |
| [FIX-W3-02 · Publish consistent instructions for both review modes](FIX-W3-02.md) | [W3](../findings.md#w3) · P2 | 2 | [FIX-W3-01](FIX-W3-01.md) | [5.1–5.2](../../changes/preserve-verified-workflows/tasks.md#5-fix-w3-02-publish-consistent-instructions-for-both-review-modes) |

## F08

[Keep all five clients in the clean-install contract](../../changes/define-five-client-clean-installs/proposal.md) · [Design](../../changes/define-five-client-clean-installs/design.md) · [Requirements](../../changes/define-five-client-clean-installs/specs/five-client-installation-contract/spec.md) · [Tasks](../../changes/define-five-client-clean-installs/tasks.md)

| Story | Finding | Earliest stage | Direct prerequisites | Checklist |
| --- | --- | --- | --- | --- |
| [FIX-M1-01 · Specify the five-client installation matrix](FIX-M1-01.md) | [M1](../findings.md#m1) · P3 | 1 | None | [1.1–1.2](../../changes/define-five-client-clean-installs/tasks.md#1-fix-m1-01-specify-the-five-client-installation-matrix) |
| [FIX-M1-02 · Exercise fresh setup and diagnostics for all current clients](FIX-M1-02.md) | [M1](../findings.md#m1) · P3 | 3 | [FIX-M1-01](FIX-M1-01.md), [FIX-I6-02](FIX-I6-02.md) | [2.1–2.2](../../changes/define-five-client-clean-installs/tasks.md#2-fix-m1-02-exercise-fresh-setup-and-diagnostics-for-all-current-clients) |
| [FIX-M1-03 · Verify selective undo across the five-client matrix](FIX-M1-03.md) | [M1](../findings.md#m1) · P3 | 5 | [FIX-M1-02](FIX-M1-02.md), [FIX-I3-02](FIX-I3-02.md), [FIX-I4-01](FIX-I4-01.md), [FIX-I5-01](FIX-I5-01.md) | [3.1–3.2](../../changes/define-five-client-clean-installs/tasks.md#3-fix-m1-03-verify-selective-undo-across-the-five-client-matrix) |
| [FIX-M1-04 · Carry the clean-install contract into the native plan](FIX-M1-04.md) | [M1](../findings.md#m1) · P3 | 6 | [FIX-M1-03](FIX-M1-03.md) | [4.1–4.2](../../changes/define-five-client-clean-installs/tasks.md#4-fix-m1-04-carry-the-clean-install-contract-into-the-native-plan) |

## F09

[Qualify current assets and independent publication channels](../../changes/qualify-fresh-release-assets/proposal.md) · [Design](../../changes/qualify-fresh-release-assets/design.md) · [Requirements](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md) · [Tasks](../../changes/qualify-fresh-release-assets/tasks.md)

| Story | Finding | Earliest stage | Direct prerequisites | Checklist |
| --- | --- | --- | --- | --- |
| [FIX-R2-01 · Bind every release preflight to a clean full commit](FIX-R2-01.md) | [R2](../findings.md#r2) · P2 | 1 | None | [1.1–1.2](../../changes/qualify-fresh-release-assets/tasks.md#1-fix-r2-01-bind-every-release-preflight-to-a-clean-full-commit) |
| [FIX-R1-01 · Separate standalone and served marketplace versions](FIX-R1-01.md) | [R1](../findings.md#r1) · P2 | 1 | None | [2.1–2.2](../../changes/qualify-fresh-release-assets/tasks.md#2-fix-r1-01-separate-standalone-and-served-marketplace-versions) |
| [FIX-R1-02 · Validate the role link where users actually install it](FIX-R1-02.md) | [R1](../findings.md#r1) · P2 | 2 | [FIX-R1-01](FIX-R1-01.md) | [3.1–3.2](../../changes/qualify-fresh-release-assets/tasks.md#3-fix-r1-02-validate-the-role-link-where-users-actually-install-it) |
| [FIX-R3-01 · Rehearse a clean balanced install and undo](FIX-R3-01.md) | [R3](../findings.md#r3) · P3 | 5 | [FIX-I3-02](FIX-I3-02.md), [FIX-I4-01](FIX-I4-01.md), [FIX-M1-02](FIX-M1-02.md), [FIX-R2-01](FIX-R2-01.md) | [4.1–4.2](../../changes/qualify-fresh-release-assets/tasks.md#4-fix-r3-01-rehearse-a-clean-balanced-install-and-undo) |
| [FIX-R3-02 · Exercise current-build interruption and recovery](FIX-R3-02.md) | [R3](../findings.md#r3) · P3 | 6 | [FIX-R3-01](FIX-R3-01.md), [FIX-M1-03](FIX-M1-03.md) | [5.1–5.2](../../changes/qualify-fresh-release-assets/tasks.md#5-fix-r3-02-exercise-current-build-interruption-and-recovery) |
| [FIX-R3-03 · Replace old package execution in both release workflow paths](FIX-R3-03.md) | [R3](../findings.md#r3) · P3 | 7 | [FIX-R3-02](FIX-R3-02.md), [FIX-R1-02](FIX-R1-02.md) | [6.1–6.2](../../changes/qualify-fresh-release-assets/tasks.md#6-fix-r3-03-replace-old-package-execution-in-both-release-workflow-paths) |
