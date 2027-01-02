# Review findings and story coverage

[Roadmap](README.md) · [Story index](stories/README.md) · [Scope decisions](scope.md) · [Verification](verification.md)

Each ID refers to the source review of [Agent Crew 29b8072](https://github.com/belevtsev/agent-crew/tree/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04). The source review identified plausible failure paths and evidence gaps. It did not establish incidents in a published release. Priorities are inherited from the report. Story acceptance follows the fresh-install decisions here.

All linked stories for a finding must meet their acceptance scenarios before that finding can close. No finding is closed by this draft. R3 uses the replacement criteria below. M1 closes on an agreed and tested five-client contract. Switching to native binaries later requires separate evidence.

| Finding | Priority | Outcome | Stories |
| --- | --- | --- | --- |
| [I1](findings.md#i1) | P1 | A failed install can remove files another profile just installed | [FIX-I1-01](stories/FIX-I1-01.md), [FIX-I1-02](stories/FIX-I1-02.md), [FIX-I1-03](stories/FIX-I1-03.md) |
| [I2](findings.md#i2) | P1 | An incomplete rollback journal can advance the receipt without restoring the files | [FIX-I2-01](stories/FIX-I2-01.md), [FIX-I2-02](stories/FIX-I2-02.md) |
| [O1](findings.md#o1) | P1 | A cleanup retry can authorize deletion of a different recording | [FIX-O1-01](stories/FIX-O1-01.md), [FIX-O1-02](stories/FIX-O1-02.md) |
| [O2](findings.md#o2) | P1 | An alternate home can produce a false deletion confirmation | [FIX-O2-01](stories/FIX-O2-01.md), [FIX-O2-02](stories/FIX-O2-02.md) |
| [O3](findings.md#o3) | P1 | An in-flight event can be saved after the active profile has changed | [FIX-O3-01](stories/FIX-O3-01.md), [FIX-O3-02](stories/FIX-O3-02.md) |
| [E1](findings.md#e1) | P2 | Coordinator usage can be priced under the wrong Codex model | [FIX-E1-01](stories/FIX-E1-01.md), [FIX-E1-02](stories/FIX-E1-02.md) |
| [E2](findings.md#e2) | P2 | Supplemental verification can pass without proof of order or test count | [FIX-E2-01](stories/FIX-E2-01.md), [FIX-E2-02](stories/FIX-E2-02.md) |
| [E3](findings.md#e3) | P2 | The offline ledger can accept a previous reviewer as fresh | [FIX-E3-01](stories/FIX-E3-01.md), [FIX-E3-02](stories/FIX-E3-02.md) |
| [E4](findings.md#e4) | P2 | The live scorer can accept a run the report checker later rejects | [FIX-E4-01](stories/FIX-E4-01.md), [FIX-E4-02](stories/FIX-E4-02.md), [FIX-E4-03](stories/FIX-E4-03.md) |
| [E5](findings.md#e5) | P2 | A duplicate case selection can waste a live run | [FIX-E5-01](stories/FIX-E5-01.md) |
| [W1](findings.md#w1) | P2 | A verified script can lose its executable bit on checkout | [FIX-W1-01](stories/FIX-W1-01.md), [FIX-W1-02](stories/FIX-W1-02.md) |
| [W2](findings.md#w2) | P2 | The routing helper can miss a required map on case-insensitive volumes | [FIX-W2-01](stories/FIX-W2-01.md) |
| [W3](findings.md#w3) | P2 | The audit guide assigns reviewers who are instructed to require a patch | [FIX-W3-01](stories/FIX-W3-01.md), [FIX-W3-02](stories/FIX-W3-02.md) |
| [I3](findings.md#i3) | P2 | Rollback preview can succeed with a missing or damaged role backup | [FIX-I3-01](stories/FIX-I3-01.md), [FIX-I3-02](stories/FIX-I3-02.md) |
| [I4](findings.md#i4) | P2 | The rollback preview does not identify what will be undone | [FIX-I4-01](stories/FIX-I4-01.md) |
| [I5](findings.md#i5) | P2 | Recovery can skip a shared-client warning | [FIX-I5-01](stories/FIX-I5-01.md) |
| [I6](findings.md#i6) | P2 | Duplicate Codex role detection depends on TOML spelling | [FIX-I6-01](stories/FIX-I6-01.md), [FIX-I6-02](stories/FIX-I6-02.md) |
| [R1](findings.md#r1) | P2 | The marketplace test assumes both publication channels have advanced | [FIX-R1-01](stories/FIX-R1-01.md), [FIX-R1-02](stories/FIX-R1-02.md) |
| [R2](findings.md#r2) | P2 | Manual release preflight can succeed without a revision | [FIX-R2-01](stories/FIX-R2-01.md) |
| [O4](findings.md#o4) | P2 | Claude can show an old frame as current after a refresh failure | [FIX-O4-01](stories/FIX-O4-01.md), [FIX-O4-02](stories/FIX-O4-02.md) |
| [R3](findings.md#r3) | P3 | Replace the old upgrade exercise with fresh balanced setup and recovery | [FIX-R3-01](stories/FIX-R3-01.md), [FIX-R3-02](stories/FIX-R3-02.md), [FIX-R3-03](stories/FIX-R3-03.md) |
| [O5](findings.md#o5) | P3 | Distinguish call-link expiry from physical deletion | [FIX-O5-01](stories/FIX-O5-01.md) |
| [E6](findings.md#e6) | P3 | The checker points operators to reports it must reject | [FIX-E6-01](stories/FIX-E6-01.md) |
| [O6](findings.md#o6) | P3 | Measure full-history work behind the 500-row view limit | [FIX-O6-01](stories/FIX-O6-01.md), [FIX-O6-02](stories/FIX-O6-02.md) |
| [M1](findings.md#m1) | P3 | Preserve five current clients on a fresh installation | [FIX-M1-01](stories/FIX-M1-01.md), [FIX-M1-02](stories/FIX-M1-02.md), [FIX-M1-03](stories/FIX-M1-03.md), [FIX-M1-04](stories/FIX-M1-04.md) |

## I1

**P1 · Installer · A failed install can remove files another profile just installed**

The documented multi-profile setup uses different `CODEX_HOME` and `XDG_STATE_HOME` values but shares `~/.agents/skills`. The installer locks only its state directory. A and B can both prepare journals while the shared skill is absent. If A finishes first, B detects a changed destination and enters automatic recovery. B walks every planned row. Seeing the expected new bytes is enough for B to remove A’s file, even if B never wrote it. A retains a success receipt.

**Decision for this plan** — Use two profiles on the same build with separate state roots and one shared skill destination.

- [FIX-I1-01 · Serialize writers that share destinations](stories/FIX-I1-01.md)
- [FIX-I1-02 · Record which writes the installer owns](stories/FIX-I1-02.md)
- [FIX-I1-03 · Recover only writes owned by the interrupted transaction](stories/FIX-I1-03.md)

**Evidence from the reviewed revision** — [docs/install.md 544-570](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/install.md#L544-L570) · [installer/install.sh.in 261-268](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L261-L268) · [installer/install.sh.in 482-501](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L482-L501) · [installer/install.sh.in 1428-1430](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L1428-L1430) · [installer/install.sh.in 1502-1513](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L1502-L1513) · [installer/install.sh.in 1579-1608](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L1579-L1608) · [tests/test_installer.py 1133-1149](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py#L1133-L1149)

## I2

**P1 · Installer · An incomplete rollback journal can advance the receipt without restoring the files**

On a first install that created files, an accidentally truncated `operations.tsv` can yield an empty restore list. There is no prior receipt. Rollback records the target as changed, validates the rows it has, publishes a head with that target removed and reports success. Installed files can remain, and the normal next rollback has no head to follow. A lost final row can produce a partial version of the same failure.

**Decision for this plan** — Require complete current-format records. Refuse unknown state intact. No importer or fallback reader.

- [FIX-I2-01 · Seal each transaction before activation](stories/FIX-I2-01.md)
- [FIX-I2-02 · Reject damaged records before restoring files](stories/FIX-I2-02.md)

**Evidence from the reviewed revision** — [installer/install.sh.in 1179-1206](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L1179-L1206) · [installer/install.sh.in 1235-1249](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L1235-L1249) · [installer/install.sh.in 1374-1399](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L1374-L1399) · [installer/install.sh.in 1406-1419](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L1406-L1419) · [installer/install.sh.in 1461-1493](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L1461-L1493) · [installer/install.sh.in 1538-1547](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L1538-L1547)

## O1

**P1 · Mac office · A cleanup retry can authorize deletion of a different recording**

Consider an old window with a pending retry, followed by a new recording generation whose cleanup journal is later lost. A matching active record and reserve let the status check return `Unknown` with no error. `RetryCleanup` admits that combination, recovers the active identity, checks generation consistency and calls `disable`. That path creates the stopping decision and purges the database. The surviving files establish which generation exists, but do not establish that the owner chose to delete it. Existing tests separate a missing journal with no recording from a stale retry with an intact journal.

**Decision for this plan** — Keep the decision to delete bound to the interrupted stop. Ownership evidence alone cannot authorize it.

- [FIX-O1-01 · Distinguish a stop decision from a recoverable activation](stories/FIX-O1-01.md)
- [FIX-O1-02 · Keep a stale retry from deleting newer recordings](stories/FIX-O1-02.md)

**Evidence from the reviewed revision** — [visualizer/internal/office/status.go 113-136](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/status.go#L113-L136) · [visualizer/internal/office/lifecycle.go 91-114](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/lifecycle.go#L91-L114) · [visualizer/internal/office/lifecycle.go 278-295](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/lifecycle.go#L278-L295) · [visualizer/internal/office/lifecycle.go 344-385](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/lifecycle.go#L344-L385) · [visualizer/internal/office/status_test.go 454-464](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/status_test.go#L454-L464) · [visualizer/internal/office/service_test.go 955-1001](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/service_test.go#L955-L1001) · [visualizer/internal/mcp/office.go 86](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/mcp/office.go#L86)

## O2

**P1 · Mac office · An alternate home can produce a false deletion confirmation**

The service constructs the recording root and scheduled job path from the process home. Only enable checks the account home. With recordings in the actual account home, launching the existing helper by absolute path from a process with a different empty `HOME` can inspect an empty root, find no local job definition and return confirmed Off. The CLI then says all recordings were deleted. The real database and job can still exist. The guide explicitly permits turning off with a changed home.

**Decision for this plan** — Prove the target account home before reporting deletion. Keep the two clients independent.

- [FIX-O2-01 · Verify the storage home before claiming deletion](stories/FIX-O2-01.md)
- [FIX-O2-02 · Surface unconfirmed cleanup in every control](stories/FIX-O2-02.md)

**Evidence from the reviewed revision** — [docs/visualizer.md 55-58](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/visualizer.md#L55-L58) · [docs/visualizer.md 78](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/visualizer.md#L78) · [visualizer/internal/office/service.go 41-64](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/service.go#L41-L64) · [visualizer/internal/office/install.go 276-290](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/install.go#L276-L290) · [visualizer/internal/office/lifecycle.go 60-77](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/lifecycle.go#L60-L77) · [visualizer/internal/office/lifecycle.go 118-125](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/lifecycle.go#L118-L125) · [visualizer/internal/office/status.go 157-169](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/status.go#L157-L169) · [visualizer/cmd/crew/main.go 152-165](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/cmd/crew/main.go#L152-L165)

## O3

**P1 · Mac office · An in-flight event can be saved after the active profile has changed**

Profile A checks its binding before reading the hook input. Input can block. During the wait, profile B can resume recording, reuse the active generation and replace the binding. When A continues, the storage layer checks the generation but does not recheck the binding. A delayed event, including a valid plan update, can be appended after A should be paused. The current profile-switch test makes the calls sequentially.

**Decision for this plan** — Bind delayed writes to the precise profile decision, including A to B to A.

- [FIX-O3-01 · Give each recording handover a distinct identity](stories/FIX-O3-01.md)
- [FIX-O3-02 · Recheck consent when committing delayed events](stories/FIX-O3-02.md)

**Evidence from the reviewed revision** — [docs/visualizer.md 66-68](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/visualizer.md#L66-L68) · [visualizer/internal/office/service.go 68-125](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/service.go#L68-L125) · [visualizer/internal/office/lifecycle.go 183-209](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/lifecycle.go#L183-L209) · [visualizer/internal/state/state.go 94-107](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/state/state.go#L94-L107) · [visualizer/internal/state/state.go 447-456](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/state/state.go#L447-L456) · [visualizer/internal/recording/store.go 152-168](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/store.go#L152-L168) · [visualizer/internal/office/install_test.go 211-226](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/install_test.go#L211-L226)

## E1

**P2 · Evaluations · Coordinator usage can be priced under the wrong Codex model**

The root model and effort come from the thread record. The rollout parser observes the models associated with increases in token usage, but the root caller discards the populated agent. Only children receive the mixed-model billing checks. If the root row says Terra and its usage-bearing rollout says Astra with no separate reroute event, the checker can reprice the same wrong label. At the repository’s own rates, one million uncached input tokens and no output would be estimated at 25 credits instead of 200. This is an illustrative calculation, not an observed invoice.

**Decision for this plan** — Recompute the price from attributable evidence and refuse unsupported savings claims.

- [FIX-E1-01 · Retain the model behind coordinator token increases](stories/FIX-E1-01.md)
- [FIX-E1-02 · Withhold savings on ambiguous root evidence](stories/FIX-E1-02.md)

**Evidence from the reviewed revision** — [tools/live_trace.py 886-892](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_trace.py#L886-L892) · [tools/live_trace.py 1033](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_trace.py#L1033) · [tools/live_trace.py 1166-1187](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_trace.py#L1166-L1187) · [tools/live_trace.py 1203-1211](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_trace.py#L1203-L1211) · [tools/live_eval.py 1056-1085](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_eval.py#L1056-L1085) · [tools/accounting.py 18-24](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/accounting.py#L18-L24) · [tools/accounting.py 71-89](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/accounting.py#L71-L89)

## E2

**P2 · Evaluations · Supplemental verification can pass without proof of order or test count**

The GitHub verification fixture asks the verifier to finish first, followed by an independent coordinator run of the two tests. The case does not supply an expected test count to the native scorer. The acceptance logic checks a child command and exit, a coordinator exit and digest, and the reported answer. A coordinator run preceding the verifier can satisfy those checks. An answer claiming two tests can also pass without an observed two-test summary. The serialized checker cannot reconstruct the required order.

**Decision for this plan** — Verify independent commands, counts and order from captured facts for both clients.

- [FIX-E2-01 · Capture both verification commands and observed counts](stories/FIX-E2-01.md)
- [FIX-E2-02 · Require verifier completion before coordinator execution](stories/FIX-E2-02.md)

**Evidence from the reviewed revision** — [tools/live_coverage.py 132-137](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_coverage.py#L132-L137) · [tools/live_coverage.py 207-249](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_coverage.py#L207-L249) · [tools/live_eval.py 882-885](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_eval.py#L882-L885) · [tools/live_coverage.py 890-897](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_coverage.py#L890-L897) · [tools/live_coverage.py 999-1004](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_coverage.py#L999-L1004) · [tools/live_coverage.py 1027-1038](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_coverage.py#L1027-L1038)

## E3

**P2 · Evaluations · The offline ledger can accept a previous reviewer as fresh**

The policy requires a new reviewer after repair. A new run identifier can carry the same native actor as a reviewer on an earlier revision. The ledger tracks those actors for verifier independence, but ordinary final approval checks distinct current reviewers and authors, with a narrower disqualification after withdrawal. This allows a history the independent native report checker rejects.

**Decision for this plan** — Use task-wide actor history across revisions, including role changes.

- [FIX-E3-01 · Reject previous reviewers at dispatch across revisions](stories/FIX-E3-01.md)
- [FIX-E3-02 · Make all scoring paths agree on reviewer identity](stories/FIX-E3-02.md)

**Evidence from the reviewed revision** — [skills/agent-crew/references/review-policy.md 16](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/references/review-policy.md#L16) · [skills/agent-crew/references/findings.md 7](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/references/findings.md#L7) · [evals/evidence.py 228-244](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/evals/evidence.py#L228-L244) · [evals/evidence.py 415-422](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/evals/evidence.py#L415-L422) · [evals/evidence.py 621-631](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/evals/evidence.py#L621-L631) · [tests/test_evals.py 594-601](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_evals.py#L594-L601) · [tools/check_evidence.py 353-365](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/check_evidence.py#L353-L365)

## E4

**P2 · Evaluations · The live scorer can accept a run the report checker later rejects**

Worker restrictions are applied only when a case supplies implementation checks. A read-only Jira run with a correctly configured extra lookup worker, or an audit with a coder, can otherwise pass the live scorer. The report validator demands the exact Jira roster and excludes coding roles from read-only cases. The paired collector can start the supplemental suite before the mismatch is discovered.

**Decision for this plan** — Require the same routing result before spending and after serialization. Finish with synthetic end-to-end replay.

- [FIX-E4-01 · Align read-only role rules across both scorers](stories/FIX-E4-01.md)
- [FIX-E4-02 · Stop collection before an invalid follow-on suite](stories/FIX-E4-02.md)
- [FIX-E4-03 · Reconcile saved and live comparison evidence offline](stories/FIX-E4-03.md)

**Evidence from the reviewed revision** — [tools/live_eval.py 850-872](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_eval.py#L850-L872) · [tools/check_evidence.py 544-551](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/check_evidence.py#L544-L551) · [tools/collect_release.py 45-65](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/collect_release.py#L45-L65) · [tools/live_cases.py 272-291](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_cases.py#L272-L291)

## E5

**P2 · Evaluations · A duplicate case selection can waste a live run**

The main runner accepts repeated `--case` arguments and restarts the repeat index for each occurrence. The second occurrence of the same case, profile and repeat selects the same directory. Creating its home again fails after the preceding trial could already have incurred cost. The supplemental runner already rejects duplicates.

**Decision for this plan** — Reject duplicate names before creating output or dispatching any trial.

- [FIX-E5-01 · Reject duplicate case names before reservation](stories/FIX-E5-01.md)

**Evidence from the reviewed revision** — [tools/live_eval.py 159-165](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_eval.py#L159-L165) · [tools/live_eval.py 945-953](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_eval.py#L945-L953) · [tools/live_eval.py 1125-1154](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_eval.py#L1125-L1154) · [tools/live_eval.py 1177-1185](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_eval.py#L1177-L1185) · [tools/live_coverage.py 1060-1066](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_coverage.py#L1060-L1066)

## W1

**P2 · Workflow · A verified script can lose its executable bit on checkout**

The candidate helper compares Git-filtered content and tree IDs. With `core.fileMode=false`, a modified tracked script can run locally after changing from non-executable to executable while the private index retains `100644`. The tree and file contents agree through freeze and commit, but a new checkout cannot run the script directly. A mode change alone after freeze can also go unnoticed.

**Decision for this plan** — Require the tested executable mode through capture, commit and readback.

- [FIX-W1-01 · Compare executable modes when capturing a candidate](stories/FIX-W1-01.md)
- [FIX-W1-02 · Detect mode drift through final readback](stories/FIX-W1-02.md)

**Evidence from the reviewed revision** — [skills/agent-crew/scripts/candidate.sh 90-97](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/scripts/candidate.sh#L90-L97) · [skills/agent-crew/scripts/candidate.sh 100-122](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/scripts/candidate.sh#L100-L122) · [skills/agent-crew/scripts/candidate.sh 182-207](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/scripts/candidate.sh#L182-L207) · [tests/test_direct_git.py 410-434](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_direct_git.py#L410-L434) · [Git file mode semantics](https://git-scm.com/docs/git-config)

## W2

**P2 · Workflow · The routing helper can miss a required map on case-insensitive volumes**

When the working file is missing on a case-insensitive volume, the resolver searches the index with a Git pattern. The child Git process inherits `GIT_LITERAL_PATHSPECS`. If that setting is 1, a newly staged map that is missing on disk and absent in HEAD can be missed. The helper returns no rules. A separate manual check could still catch it.

**Decision for this plan** — Control Git pathspec settings for every resolver subprocess.

- [FIX-W2-01 · Isolate route matching from inherited Git options](stories/FIX-W2-01.md)

**Evidence from the reviewed revision** — [skills/agent-crew/scripts/route-skills.mjs 17-21](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/scripts/route-skills.mjs#L17-L21) · [skills/agent-crew/scripts/route-skills.mjs 65-80](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/scripts/route-skills.mjs#L65-L80) · [skills/agent-crew/scripts/route-skills.mjs 91-95](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/scripts/route-skills.mjs#L91-L95) · [skills/agent-crew/scripts/find-guidelines.mjs 6-12](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/scripts/find-guidelines.mjs#L6-L12) · [skills/agent-crew/references/skill-routes.md 18](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/references/skill-routes.md#L18) · [tests/test_skill_routing.py 244-250](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_skill_routing.py#L244-L250) · [Git pathspec environment](https://git-scm.com/docs/git)

## W3

**P2 · Workflow · The audit guide assigns reviewers who are instructed to require a patch**

The audit workflow asks a fresh reviewer to challenge material findings. Both reviewer roles direct the agent to start with a diff and request it if the change cannot be inspected. The bundled audit cases supply a measurement record and source files, with no proposed edit. A reviewer following the change-review instruction literally can stop before challenging the conclusions. This is a contract conflict. The frequency of actual refusals is unknown.

**Decision for this plan** — Test the no-edit audit contract and preserve the change-review diff requirement.

- [FIX-W3-01 · Reproduce the audit and change-review distinction](stories/FIX-W3-01.md)
- [FIX-W3-02 · Publish consistent instructions for both review modes](stories/FIX-W3-02.md)

**Evidence from the reviewed revision** — [skills/agent-crew/references/audit.md 7-10](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/references/audit.md#L7-L10) · [roles/reviewer.md 6-10](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/roles/reviewer.md#L6-L10) · [roles/risk_reviewer.md 6-9](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/roles/risk_reviewer.md#L6-L9) · [tools/live_cases.py 272-282](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_cases.py#L272-L282) · [tools/live_coverage.py 614-634](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/live_coverage.py#L614-L634)

## I3

**P2 · Installer · Rollback preview can succeed with a missing or damaged role backup**

The planner checks preference backups before recommending a restore. Other nonempty backups are selected by path and validated later while preparing the transaction. A damaged role or skill backup can yield a successful dry run followed by a real restore failure. This is misleading preflight feedback. The later staging check still prevents that bad file from being installed.

**Decision for this plan** — Seed backup cases by replacing authorized personal files during a fresh install.

- [FIX-I3-01 · Validate restore sources during preview](stories/FIX-I3-01.md)
- [FIX-I3-02 · Recheck backups and edits at the write boundary](stories/FIX-I3-02.md)

**Evidence from the reviewed revision** — [installer/install.sh.in 1206-1233](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L1206-L1233) · [installer/install.sh.in 1389-1396](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L1389-L1396) · [installer/install.sh.in 1657-1673](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L1657-L1673) · [tests/test_balanced_installer.py 162-186](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_balanced_installer.py#L162-L186)

## I4

**P2 · Installer · The rollback preview does not identify what will be undone**

The guide asks users to confirm the intended role transaction before removing a plugin. The preview shows the invoking installer’s version and changed paths. It never identifies the current transaction or the destination version per target. An older installer can undo a newer receipt. Several updates can touch identical paths, and a checkpoint can have no changed paths.

**Decision for this plan** — Use multiple transaction IDs on one build. Show return to the pre-install state explicitly.

- [FIX-I4-01 · Show the exact transaction for each undo](stories/FIX-I4-01.md)

**Evidence from the reviewed revision** — [docs/install.md 284-290](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/install.md#L284-L290) · [docs/install.md 408-414](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/install.md#L408-L414) · [installer/install.sh.in 1187-1201](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L1187-L1201) · [installer/install.sh.in 1374-1376](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L1374-L1376) · [installer/install.sh.in 1657-1668](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L1657-L1668)

## I5

**P2 · Installer · Recovery can skip a shared-client warning**

Install Codex and later add Gemini and Codex together. A Codex-only rollback can restore instructions Gemini also reads. Normal completion reports this mismatch. If the process stops after publishing the heads but before removing the pending marker, the retry recognizes the committed rollback and exits before running the shared-folder check. Gemini remains installed against a potentially incompatible copy without the promised warning.

**Decision for this plan** — Use one build for Codex, a joint install and selective undo. No historical package is needed.

- [FIX-I5-01 · Report shared skill conflicts after committed recovery](stories/FIX-I5-01.md)

**Evidence from the reviewed revision** — [docs/install.md 139-141](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/install.md#L139-L141) · [installer/install.sh.in 1562-1575](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L1562-L1575) · [installer/install.sh.in 1623-1627](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L1623-L1627) · [installer/install.sh.in 1672-1677](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L1672-L1677) · [tests/test_installer.py 1151-1181](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py#L1151-L1181) · [tests/test_multi_client.py 619-654](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_multi_client.py#L619-L654)

## I6

**P2 · Installer · Duplicate Codex role detection depends on TOML spelling**

An existing `agents/custom.toml` with `name = """reviewer"""` defines a valid string. The shell scanner stops at the next quote and extracts an empty value, so it skips the file. The doctor uses `tomllib` and can report `ROLE_DUPLICATE` after installation or `--check` appeared clean. Escaped basic strings can produce similar disagreement.

**Decision for this plan** — Support personal TOML that exists independently of Agent Crew.

- [FIX-I6-01 · Define one interpretation of personal Codex role names](stories/FIX-I6-01.md)
- [FIX-I6-02 · Enforce duplicate decisions in every installer mode](stories/FIX-I6-02.md)

**Evidence from the reviewed revision** — [installer/install.sh.in 587-615](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L587-L615) · [installer/install.sh.in 635-641](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L635-L641) · [installer/doctor.py 317-323](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/doctor.py#L317-L323) · [installer/doctor.py 358-361](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/doctor.py#L358-L361) · [tests/test_installer.py 1330-1348](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py#L1330-L1348) · [TOML string syntax](https://toml.io/en/v1.0.0#string)

## R1

**P2 · Releases · The marketplace test assumes both publication channels have advanced**

The recovery guide permits advancing `PUBLISHED_VERSION` after successful public installer verification even if the directory push cannot be repaired by retry. It also requires leaving marketplace instructions on the version still served. The test insists that the marketplace section contain a link to the standalone tag. A correct split with only the previous plugin link fails that assertion. Adding an unrelated link would satisfy it without verifying the actual role pin. Delaying the standalone marker can then conflict with the next release’s predecessor check.

**Decision for this plan** — Preserve separate public identities. Tags A and B are synthetic metadata only. No earlier installer is a dependency.

- [FIX-R1-01 · Separate standalone and served marketplace versions](stories/FIX-R1-01.md)
- [FIX-R1-02 · Validate the role link where users actually install it](stories/FIX-R1-02.md)

**Evidence from the reviewed revision** — [docs/release.md 87-98](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/release.md#L87-L98) · [tests/test_build.py 841-849](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_build.py#L841-L849) · [docs/install.md 175-199](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/install.md#L175-L199) · [tools/release_context.py 65-82](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/release_context.py#L65-L82) · [tools/ci_scope.py 25-29](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/ci_scope.py#L25-L29)

## R2

**P2 · Releases · Manual release preflight can succeed without a revision**

The documented release preflight promises a full commit, clean checkout and reconstruction from an export of that revision. The parser makes `--commit` optional for preflight. Omitting it skips producer verification and uses the working builder. Local build products can therefore pass against the same uncommitted sources. Both hosted workflows supply the commit. The gap is the meaning of a successful manual preflight.

**Decision for this plan** — Require revision-bound preflight even when invoked manually.

- [FIX-R2-01 · Bind every release preflight to a clean full commit](stories/FIX-R2-01.md)

**Evidence from the reviewed revision** — [docs/release.md 44-49](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/release.md#L44-L49) · [tools/release_gate.py 371-393](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/release_gate.py#L371-L393) · [tools/check_evidence.py 148-171](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/check_evidence.py#L148-L171) · [tests/test_release_gate.py 239-252](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_release_gate.py#L239-L252)

## O4

**P2 · Mac office · Claude can show an old frame as current after a refresh failure**

The pane command suppresses `BuildFrame` errors. With the switch still on, a failed read can produce a successful status with neither a frame nor `unchanged`. The JavaScript client retains the old frame and its token in both cases. If it has shown a plan or a worker before, it can display stale progress indefinitely during repeated read failures. The existing cache test covers unchanged and unknown status responses.

**Decision for this plan** — Distinguish cached success from failed reads and verify recovery without reopening.

- [FIX-O4-01 · Return distinct outcomes for Claude frame reads](stories/FIX-O4-01.md)
- [FIX-O4-02 · Redraw the Claude pane on failure and recovery](stories/FIX-O4-02.md)

**Evidence from the reviewed revision** — [visualizer/cmd/crew/main.go 173-208](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/cmd/crew/main.go#L173-L208) · [visualizer/internal/claudemod/register.js 65-98](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/claudemod/register.js#L65-L98) · [visualizer/internal/claudemod/register.js 300-329](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/claudemod/register.js#L300-L329) · [visualizer/cmd/crew/pane_ui_test.go 527-557](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/cmd/crew/pane_ui_test.go#L527-L557) · [visualizer/internal/claudemod/frame_test.go 166-173](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/claudemod/frame_test.go#L166-L173)

## R3

**P3 · Releases · Replace the old upgrade exercise with fresh balanced setup and recovery**

The review noted that the predecessor exercise omitted the recommended balanced setup. The owner has since excluded all previous-version support. The new risk to test is whether the recommended current build can install, repeat and recover from a clean start.

**Decision for this plan** — The original upgrade proposal is superseded. Test this candidate’s clean balanced setup, repeat, interruption, recovery and undo in local and public verification paths.

- [FIX-R3-01 · Rehearse a clean balanced install and undo](stories/FIX-R3-01.md)
- [FIX-R3-02 · Exercise current-build interruption and recovery](stories/FIX-R3-02.md)
- [FIX-R3-03 · Replace old package execution in both release workflow paths](stories/FIX-R3-03.md)

**Evidence from the reviewed revision** — [README.md 33-39](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/README.md#L33-L39) · [tools/verify_public.sh 108-113](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/verify_public.sh#L108-L113) · [tools/verify_public.sh 215-226](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/verify_public.sh#L215-L226) · [tools/verify_public.sh 234-255](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/verify_public.sh#L234-L255) · [tests/balanced_fixture.py 31-41](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/balanced_fixture.py#L31-L41)

## O5

**P3 · Mac office · Distinguish call-link expiry from physical deletion**

The policy promises deletion at the next database use after five minutes or at hourly cleanup. A status request can inspect the database read-only without running maintenance. The expiry predicate already prevents an expired call link from being used. The mismatch concerns how long the row remains present.

**Decision for this plan** — State eligibility and physical deletion separately. Leave the read-only status check intact.

- [FIX-O5-01 · State when call links expire and when rows disappear](stories/FIX-O5-01.md)

**Evidence from the reviewed revision** — [PRIVACY.md 13](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/PRIVACY.md#L13) · [visualizer/internal/office/status.go 143-151](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/office/status.go#L143-L151) · [visualizer/internal/recording/inspect.go 22-57](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/inspect.go#L22-L57) · [visualizer/internal/recording/calls.go 21-31](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/calls.go#L21-L31) · [visualizer/internal/recording/admission.go 81-105](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/admission.go#L81-L105)

## E6

**P3 · Evaluations · The checker points operators to reports it must reject**

The checker’s header tells operators to use standalone `live_eval.py --suite full` reports. The development runner deliberately clears the producer commit. The checker requires it to match the reviewed revision. A legitimate standalone run can therefore consume time and credits and still be ineligible for the described check.

**Decision for this plan** — Document the current paired collector. Do not accept an earlier schema or standalone output as qualified.

- [FIX-E6-01 · Explain which reports qualify for evidence checks](stories/FIX-E6-01.md)

**Evidence from the reviewed revision** — [tools/check_evidence.py 1-11](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/check_evidence.py#L1-L11) · [tools/report_output.py 46-53](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/report_output.py#L46-L53) · [tools/check_evidence.py 712-731](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/check_evidence.py#L712-L731) · [docs/live-evaluation.md 473-482](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/live-evaluation.md#L473-L482)

## O6

**P3 · Mac office · Measure full-history work behind the 500-row view limit**

The live view limits its response only after the store has loaded the activity prefix, rebuilt the replay snapshot, read settings and summed usage. This work runs under the same exclusive lifecycle lock used by recording operations. A fresh live view of a long, changing session repeatedly scans history. The wire limit does not bound the cost of the database read. I established the scaling behavior from source and did not measure a latency or event-loss threshold.

**Decision for this plan** — Measure under concurrent input and compare replay correctness. Optimization is a separate decision.

- [FIX-O6-01 · Measure full replay during concurrent recording](stories/FIX-O6-01.md)
- [FIX-O6-02 · Decide whether replay needs optimization](stories/FIX-O6-02.md)

**Evidence from the reviewed revision** — [visualizer/internal/viewer/native.go 88-112](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/viewer/native.go#L88-L112) · [visualizer/internal/recording/store.go 152-169](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/store.go#L152-L169) · [visualizer/internal/recording/store.go 636-678](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/store.go#L636-L678) · [visualizer/internal/recording/projection.go 11-33](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/projection.go#L11-L33) · [visualizer/internal/recording/model_usage.go 12-37](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/recording/model_usage.go#L12-L37) · [visualizer/internal/state/state.go 142-158](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/visualizer/internal/state/state.go#L142-L158)

## M1

**P3 · Migration · Preserve five current clients on a fresh installation**

The earlier Go/OpenSpec proposal covers two clients. The reviewed installer exposes five. The fresh-install contract must name the supported targets and a testable cutover condition before the existing installer can be retired.

**Decision for this plan** — Keep all five current installations and diagnostics in scope. Apply the same contract before native replacement without importing historical data.

- [FIX-M1-01 · Specify the five-client installation matrix](stories/FIX-M1-01.md)
- [FIX-M1-02 · Exercise fresh setup and diagnostics for all current clients](stories/FIX-M1-02.md)
- [FIX-M1-03 · Verify selective undo across the five-client matrix](stories/FIX-M1-03.md)
- [FIX-M1-04 · Carry the clean-install contract into the native plan](stories/FIX-M1-04.md)

**Evidence from the reviewed revision** — [openspec/evaluations-and-failure-prevention/README.md 9-13](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/openspec/evaluations-and-failure-prevention/README.md#L9-L13) · [openspec/changes/migrate-native-installation/specs/native-installation/spec.md 9-36](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/openspec/changes/migrate-native-installation/specs/native-installation/spec.md#L9-L36) · [installer/install.sh.in 152-183](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/installer/install.sh.in#L152-L183) · [docs/install.md 113-141](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/install.md#L113-L141)
