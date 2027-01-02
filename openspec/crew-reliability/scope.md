# Fresh-install scope and earlier plans

[Roadmap](README.md) · [Findings](findings.md) · [Story index](stories/README.md) · [Verification](verification.md)

## Decision

All users start with a clean Agent Crew installation. No previous-version support is required. This decision supersedes the older upgrade examples for this repair plan. It is not permission to remove anything from an existing machine.

A **clean profile** can still contain the user’s own client settings, roles, rules and personal skills. A **current-build transaction** is a recorded change made by this exact candidate. **Undo** restores the verified preimage of that transaction. A preimage describes which files existed, their original contents and modes, the managed inventory and the per-client receipt heads. Created files have an explicit absent preimage.

| Situation | Planned behavior | Coverage |
| --- | --- | --- |
| First setup on an empty profile | Install only the selected current assets. An unchanged repeat creates no new transaction. | [FIX-M1-02](stories/FIX-M1-02.md), [FIX-R3-01](stories/FIX-R3-01.md) |
| First setup with personal preferences or roles | Preserve unrelated values. Flag conflicts and back up authorized replacements. Never infer consent to delete personal files. | [FIX-I3-01](stories/FIX-I3-01.md), [FIX-I6-02](stories/FIX-I6-02.md) |
| A file, receipt, recording store or report belongs to another build or an unsupported format | Do not import, convert, reuse, overwrite or silently purge managed state. For a conflict, leave it intact and explain how to choose a clear destination or make a separate owner-controlled decision. | [FIX-I2-01](stories/FIX-I2-01.md), [FIX-E6-01](stories/FIX-E6-01.md), [FIX-M1-04](stories/FIX-M1-04.md) |
| Change targets, repair or select roles-only on this build | Only valid transactions of the same candidate may enter its recovery history. Keep existing ownership checks on shared destinations. | [FIX-I1-03](stories/FIX-I1-03.md), [FIX-I4-01](stories/FIX-I4-01.md), [FIX-M1-03](stories/FIX-M1-03.md) |
| Interrupted before publishing the new heads | Restore only proven writes, preserving user edits and every other writer’s changes. Uncertain ownership stops the operation. | [FIX-I1-02](stories/FIX-I1-02.md), [FIX-I1-03](stories/FIX-I1-03.md), [FIX-I2-02](stories/FIX-I2-02.md) |
| Interrupted after publishing heads | Complete the committed operation once. Redeliver any necessary warning without undoing the next transaction. | [FIX-I5-01](stories/FIX-I5-01.md), [FIX-R3-02](stories/FIX-R3-02.md) |
| Published tag and directory differ | Verify channel identities, immutable tag and digest history, matching roles and retry pins using metadata. No old assets need to be installed. | [FIX-R1-01](stories/FIX-R1-01.md), [FIX-R1-02](stories/FIX-R1-02.md), [FIX-R3-03](stories/FIX-R3-03.md) |
| A Mac recording is paused, damaged or being removed | Keep prior consent and deletion authority separate. A fresh start is never implicit permission to delete recordings. | [FIX-O1-01](stories/FIX-O1-01.md), [FIX-O2-01](stories/FIX-O2-01.md), [FIX-O3-02](stories/FIX-O3-02.md) |

## One build, three transactions

1. Install the reviewed candidate for Codex in a disposable profile. Record head A and the user’s original file inventory.
2. On that same build, install Codex and Gemini CLI together. The shared handoff guide can change even though the version is identical. Record the two new heads, B.
3. Preview Codex-only undo. It must show the Codex transaction B returning to A while Gemini stays on B. Stop after the heads change and before pending cleanup finishes.
4. Retry. The head stays at A. The relevant shared-folder warning is present, the Gemini receipt is intact and no second undo occurs.

This exercises the failure in [FIX-I5-01](stories/FIX-I5-01.md) using the current [shared folder fixture](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_multi_client.py#L619-L632). It requires no old packages, imported receipts or earlier client binaries.

## How the review changes under this decision

| Review item | Required evidence now | Excluded work |
| --- | --- | --- |
| I2 | Complete current-format records, true no-ops, adopted bytes and verified zero-write checkpoints | Historical journal readers or migrations |
| I3 and I4 | Authorized replacement of personal files and successive transactions on the same build, with IDs and destination heads | Stale installer execution and three-version fixtures |
| I5 | Fresh per-client and joint transactions with interrupted and retried undo | Cross-version rollback |
| R1 and R2 | Correct channel metadata, exact candidate rebuild and separate verified role pins | Running a predecessor to prove a current installation |
| R3 | The balanced and default clean setup, repeat, recovery and undo scenarios replace the original predecessor-upgrade exercise | Downloading an old installer or old bundle for any rehearsal |
| M1 | Retain current client capabilities on clean targets and prove native parity before switching | Coexistence, dual ownership or conversion of an earlier installation |
| O1–O6 and E1–E6 | Current-generation controls, current evidence contracts and synthetic observations | Migrating old recordings or accepting old report schemas |

## Relationship to the earlier OpenSpec roadmap

The [evaluation and learning roadmap](../evaluations-and-failure-prevention/README.md) is a separate draft. The following rules supersede overlapping compatibility examples for this plan. No AC story is a prerequisite for a FIX story. The current product repairs can ship independently of the proposed Go replacement. [FIX-M1-04](stories/FIX-M1-04.md) owns the later reconciliation of the named story cards, specifications and task text before any native switch.

| Earlier scope | Apply this rule to new work |
| --- | --- |
| [AC-08-01](../evaluations-and-failure-prevention/stories/AC-08-01.md), [AC-08-04](../evaluations-and-failure-prevention/stories/AC-08-04.md), [AC-08-05](../evaluations-and-failure-prevention/stories/AC-08-05.md), [AC-08-06](../evaluations-and-failure-prevention/stories/AC-08-06.md), [AC-08-07](../evaluations-and-failure-prevention/stories/AC-08-07.md) | Start with current assets and ordinary client preferences. Remove the earlier-receipt import case. Use first-install and same-build transitions for roles-only and recovery. Extend the expected catalog and coverage to five clients. |
| [AC-09-01](../evaluations-and-failure-prevention/stories/AC-09-01.md), [AC-09-02](../evaluations-and-failure-prevention/stories/AC-09-02.md), [AC-09-03](../evaluations-and-failure-prevention/stories/AC-09-03.md), [AC-09-04](../evaluations-and-failure-prevention/stories/AC-09-04.md) | Diagnose supported current installs for all five clients. Keep eligible native probes explicit and retain the separate fresh-machine checks. |
| [AC-10-07](../evaluations-and-failure-prevention/stories/AC-10-07.md), [AC-10-08](../evaluations-and-failure-prevention/stories/AC-10-08.md) | Use current-format evidence, explicit producer identity and safe test fixtures. Do not add historical report readers or rescore old paid sessions. |
| [AC-12-03](../evaluations-and-failure-prevention/stories/AC-12-03.md), [AC-12-05](../evaluations-and-failure-prevention/stories/AC-12-05.md), [AC-12-06](../evaluations-and-failure-prevention/stories/AC-12-06.md), [AC-12-07](../evaluations-and-failure-prevention/stories/AC-12-07.md) | Separate immutable publication history from installation. Replace predecessor execution, upgrades and downgrades with fresh-target rehearsal, interrupted current setup, undo and current artifact readback. |
| [AC-12-08](../evaluations-and-failure-prevention/stories/AC-12-08.md) | Keep the integrated Mac ZIP conditional. Use a clean installation and interrupted same-build setup for recovery. Keep independent office consent, explicit removal, relocation and cleanup checks. |
| [AC-15-01](../evaluations-and-failure-prevention/stories/AC-15-01.md), [AC-15-02](../evaluations-and-failure-prevention/stories/AC-15-02.md), [AC-15-04](../evaluations-and-failure-prevention/stories/AC-15-04.md), [AC-15-05](../evaluations-and-failure-prevention/stories/AC-15-05.md) | Keep exact-candidate validation, hold checks, retry and release authorization. Publish fresh setup and reset instructions for all five clients. |
| [AC-06-02](../evaluations-and-failure-prevention/stories/AC-06-02.md), [AC-06-07](../evaluations-and-failure-prevention/stories/AC-06-07.md), [AC-07-07](../evaluations-and-failure-prevention/stories/AC-07-07.md), [AC-07-09](../evaluations-and-failure-prevention/stories/AC-07-09.md) | No historical lesson import is required. Same-build recovery still respects the latest consent, expiry, withdrawal and suspension decisions. New installation enables neither recording nor project learning. |

## Retire old rehearsal paths

- Replace the [old skill retirement fixtures](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py#L512-L670) with the refusal and preservation control in [FIX-I2-01](stories/FIX-I2-01.md) and the same-build roles-only case in [FIX-M1-03](stories/FIX-M1-03.md). Keep legitimate current-build receipt, backup and user-edit coverage.
- Replace the [marketplace rename exercise](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/release.md#L65) with the current-catalog setup and metadata controls in [FIX-R1-02](stories/FIX-R1-02.md), [FIX-R3-03](stories/FIX-R3-03.md). Old tags may describe publication history. A test must never require installing, upgrading or refreshing an old plugin.
- Retire former package execution in both [local](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/.github/workflows/release.yml#L64-L72) and [public](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/.github/workflows/release.yml#L256-L267) workflow paths at the same time as their helper arguments and operator guidance.

## Platform and runtime boundaries

The reviewed installer uses shell with selected Python helpers. The repairs address the current code paths. They do not introduce a new end-user Python dependency. Keep the existing Python-free clean path and explicit refusal when a current custom merge needs a missing prerequisite.

The separate Go proposal targets a single native executable per supported platform, free of Python for every user-facing operation. It must inherit the corrected behaviors and the five-client clean matrix before replacement. Keep evaluation and project learning limited to the agreed Codex and Claude Code scope. Gemini CLI, Cursor and Antigravity need installation and diagnostics here. No project gains recording, lesson capture, retrieval, sharing, probe access or paid evaluation authority by installation.
