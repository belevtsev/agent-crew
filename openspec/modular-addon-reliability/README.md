# Modular Core and addon reliability

[All plans](../README.md) · [32 stories](stories/README.md) · [Review register](findings.md) · [Verification gate](verification.md)

[PR #34](https://github.com/belevtsev/agent-crew/pull/34) · [Reviewed diff](https://github.com/belevtsev/agent-crew/compare/1cdb6990516dd7bad994ac74239609aff35c5833...fcf7db6aff32a9cbdb798d385cf1118ce96e66ef)

**Approved plan · implementation pending.** Keep one Core workflow per selected client, preserve installed addons when they are omitted, and make interrupted operations safe to retry. Treat uninstallation and erasure of private lessons as separate actions.

**9 OpenSpec changes · 32 stories · 118 acceptance scenarios · 64 open tasks**

The [register](findings.md) tracks 15 original findings, 15 numbered findings from the second review and 39 additional notes at `fcf7db6`. These include overlaps and qualifications. The 30 base stories remain independent of the two Visualisation stories. [V1](verification.md) is a separate acceptance gate.

## Installer contract

The following commands describe the approved behavior to implement. At the reviewed revision the integrated plugin is still a local build and the public addon names below are planned.

**`--target` selects Core for the named client. Each `--addon NAME` adds one capability.** On an existing profile, addons omitted from an install command stay installed. The same commands apply to Codex and Claude Code. These examples use Codex on a supported Mac.

```sh
# Core only
sh install.sh --target codex

# Core + Visualisation
sh install.sh --target codex --addon visualisation

# Core + Visualisation + Self-improving
sh install.sh --target codex --addon visualisation --addon self-improving
```

Use `--addon self-improving` as a name and value pair. Each addon can be installed independently. `--target claude --addon self-improving` also works without Visualisation. Archify remains separately optional. A local bundle changes where files come from, never what the user selected.

| Case | Expected result | Delivery stories |
|---|---|---|
| CLI1 | Fresh profile. One Core entry and matching roles. No addon installation, download or plugin dependency. | [INS5](stories/INS5.md), [INS6](stories/INS6.md), [INS8](stories/INS8.md) |
| CLI2 | Fresh profile. One Core entry with Pixel Office for the selected client. No Learning companion. | [INS5](stories/INS5.md), [VIS1](stories/VIS1.md), [VIS2](stories/VIS2.md) |
| CLI3 | Fresh profile. CLI2 plus the Learning runtime and its companion for the selected client. No project enrollment. | [INS5](stories/INS5.md), [VIS1](stories/VIS1.md), [VIS2](stories/VIS2.md), [LRN1](stories/LRN1.md) |
| CLI4 | After CLI3, rerun `sh install.sh --target codex` or name just one addon. Update Core and only named addons. Keep both installed with their prior settings and data. | [INS5](stories/INS5.md), [INS8](stories/INS8.md), [VIS2](stories/VIS2.md), [DOC2](stories/DOC2.md) |

**Decision · Preserve existing addons.** A Core-only installation on an existing profile updates Core alone. A partial selection updates Core and the named addons. Omission never removes, disables or upgrades another addon. Preserve its receipts, settings, data and enrollment. Removal requires an explicit action.

**Installation and activation are separate.** Visualisation installs Pixel Office with recording off on first use. Self-improving installs Learning with explicit opt-in per project. A repeat install preserves the user’s existing preferences.

## Delivery order

Correct the uninstall guidance first in [DOC1](stories/DOC1.md). Start [INS1](stories/INS1.md), [INS3](stories/INS3.md), [LRN1](stories/LRN1.md) in parallel. Coordinate changes to the shared installer through one writer. The [story index](stories/README.md) lists the earliest start for each story and both directions of every dependency.

| Priority | Work | Completion signal |
| --- | --- | --- |
| P0 · 10 | [INS1](stories/INS1.md), [INS2](stories/INS2.md), [INS5](stories/INS5.md), [INS3](stories/INS3.md), [INS4](stories/INS4.md), [INS6](stories/INS6.md), [INS7](stories/INS7.md), [LRN1](stories/LRN1.md), [LRN2](stories/LRN2.md), [DOC1](stories/DOC1.md) | Retain settings, lesson data and other clients through failed installs and repeated undo. |
| P1 · 16 | [INS8](stories/INS8.md), [LRN5](stories/LRN5.md), [LRN8](stories/LRN8.md), [LRN3](stories/LRN3.md), [LRN4](stories/LRN4.md), [LRN6](stories/LRN6.md), [LRN7](stories/LRN7.md), [DX1](stories/DX1.md), [DX2](stories/DX2.md), [EV1](stories/EV1.md), [EV2](stories/EV2.md), [EV3](stories/EV3.md), [BLD2](stories/BLD2.md), [REL1](stories/REL1.md), [REL2](stories/REL2.md), [DOC2](stories/DOC2.md) | Prove ordinary install behavior, lesson governance, diagnostics, evaluation and publication with isolated fixtures. |
| P2 · 4 | [DX3](stories/DX3.md), [DX4](stories/DX4.md), [BLD1](stories/BLD1.md), [DOC3](stories/DOC3.md) | Resolve package and documentation discrepancies without introducing a Mac dependency. |
| P1 · conditional | [VIS1](stories/VIS1.md), [VIS2](stories/VIS2.md) | Require the prebuilt integrated package and real client confirmation only for releases offering Visualisation. |
| Final gate | [V1](verification.md) | Freeze the applicable candidate, verify independently and record a separate decision for Visualisation. |

## OpenSpec changes

| Change | Stories | Artifacts |
| --- | --- | --- |
| [A01 · Select Core and addons by client](../changes/select-core-and-addons/proposal.md) | [INS1](stories/INS1.md), [INS2](stories/INS2.md), [INS5](stories/INS5.md) | [Design](../changes/select-core-and-addons/design.md) · [Requirements](../changes/select-core-and-addons/specs/addon-selection/spec.md) · [Tasks](../changes/select-core-and-addons/tasks.md) |
| [A02 · Finish interrupted commands exactly once](../changes/recover-addon-commands/proposal.md) | [INS3](stories/INS3.md), [INS4](stories/INS4.md), [INS6](stories/INS6.md), [INS7](stories/INS7.md), [INS8](stories/INS8.md) | [Design](../changes/recover-addon-commands/design.md) · [Requirements](../changes/recover-addon-commands/specs/addon-transaction-recovery/spec.md) · [Tasks](../changes/recover-addon-commands/tasks.md) |
| [A03 · Preserve consent and lesson data per checkout](../changes/bind-learning-to-checkouts/proposal.md) | [LRN1](stories/LRN1.md), [LRN2](stories/LRN2.md), [LRN5](stories/LRN5.md), [LRN8](stories/LRN8.md) | [Design](../changes/bind-learning-to-checkouts/design.md) · [Requirements](../changes/bind-learning-to-checkouts/specs/learning-enrollment/spec.md) · [Tasks](../changes/bind-learning-to-checkouts/tasks.md) |
| [A04 · Capture verified repairs and review lessons](../changes/govern-repair-capture/proposal.md) | [LRN3](stories/LRN3.md), [LRN4](stories/LRN4.md), [LRN6](stories/LRN6.md), [LRN7](stories/LRN7.md) | [Design](../changes/govern-repair-capture/design.md) · [Requirements](../changes/govern-repair-capture/specs/repair-lesson-lifecycle/spec.md) · [Tasks](../changes/govern-repair-capture/tasks.md) |
| [A05 · Report actual addon health offline](../changes/diagnose-managed-addons/proposal.md) | [DX1](stories/DX1.md), [DX2](stories/DX2.md), [DX3](stories/DX3.md), [DX4](stories/DX4.md) | [Design](../changes/diagnose-managed-addons/design.md) · [Requirements](../changes/diagnose-managed-addons/specs/installed-addon-diagnostics/spec.md) · [Tasks](../changes/diagnose-managed-addons/tasks.md) |
| [A06 · Match evaluation evidence to the selected installation](../changes/bind-addon-evaluation-evidence/proposal.md) | [EV1](stories/EV1.md), [EV2](stories/EV2.md), [EV3](stories/EV3.md) | [Design](../changes/bind-addon-evaluation-evidence/design.md) · [Requirements](../changes/bind-addon-evaluation-evidence/specs/addon-evaluation-contract/spec.md) · [Tasks](../changes/bind-addon-evaluation-evidence/tasks.md) |
| [A07 · Build and publish the declared release inventory](../changes/verify-modular-release-assets/proposal.md) | [BLD1](stories/BLD1.md), [BLD2](stories/BLD2.md), [REL1](stories/REL1.md), [REL2](stories/REL2.md) | [Design](../changes/verify-modular-release-assets/design.md) · [Requirements](../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md) · [Tasks](../changes/verify-modular-release-assets/tasks.md) |
| [A08 · Deliver Visualisation as a conditional Mac capability](../changes/deliver-optional-visualisation/proposal.md) | [VIS1](stories/VIS1.md), [VIS2](stories/VIS2.md) | [Design](../changes/deliver-optional-visualisation/design.md) · [Requirements](../changes/deliver-optional-visualisation/specs/visualisation-installation/spec.md) · [Tasks](../changes/deliver-optional-visualisation/tasks.md) |
| [A09 · Explain installation, removal and optional rendering](../changes/document-modular-installation/proposal.md) | [DOC1](stories/DOC1.md), [DOC2](stories/DOC2.md), [DOC3](stories/DOC3.md) | [Design](../changes/document-modular-installation/design.md) · [Requirements](../changes/document-modular-installation/specs/modular-installation-guidance/spec.md) · [Tasks](../changes/document-modular-installation/tasks.md) |

The change numbers group related work. Only direct story prerequisites control delivery. Each story has a planned owner, affected locations, testable scenarios, evidence and links to its tasks.

## A retry finishes one command

Retain multi-addon rollback. Rejecting a comma-separated request would remove a documented capability and leave the Core-plus-addon case unresolved. Preflight every selected component first. Once the first write is possible, record enough state to finish the same request after an interruption.

| Situation | Required outcome |
|---|---|
| Archify has a conflict before a Learning and Archify rollback | Report the conflict. Neither head moves. |
| The first rollback committed and the process stopped | On retry, recognize that head and perform only the remaining rollback. This also works if the first head was removed. |
| Only Claude was requested but the latest change affects Codex | Refuse before writing and name the required targets. Preserve both clients. |
| Core finished and the next prepared component is being installed | Cancellation works again. Core’s protected final cleanup stays intact. |
| A request names a new profile for the same receipt history | Refuse to retire the previous profile’s files. Explain the correct profile and state pairing. |

This design adds a durable command record. It guarantees recovery to the intended result after a retry. Some committed components can be visible between an unexpected interruption and recovery. The status and recovery message must say which components completed.

## One Core installation per client

Use `visualisation` as the public name for `pixel-office` and `self-improving` for `learning`. Resolve names before duplicate detection and receipt lookup. Repeating a name or reversing the flags must give the same result. Keep internal package names, file paths and receipt identities stable.

[Pixel Office](https://github.com/belevtsev/agent-crew/blob/fcf7db6/addons/pixel-office/addon.toml#L5-L16) currently supports Codex and Claude Code on Apple silicon Macs. Its integrated plugin [already includes the Core workflow](https://github.com/belevtsev/agent-crew/blob/fcf7db6/addons/pixel-office/build.py#L272-L280). Use that one workflow for Visualisation. Codex also needs its matching native roles. Claude’s integrated plugin already supplies its roles. Never add a second standalone entry.

[The current installer](https://github.com/belevtsev/agent-crew/blob/fcf7db6/installer/install.sh.in#L1904-L1910) accepts only archive addons, and the [current Mac package](https://github.com/belevtsev/agent-crew/blob/fcf7db6/docs/install.md#L250-L266) is a local build. [VIS1](stories/VIS1.md) provides a version-matched package and [VIS2](stories/VIS2.md) adds the native installation path. Until both are verified, the examples describe planned behavior.

| Situation | Proposed behavior |
|---|---|
| Local or downloaded assets | Resolve the same Core and selected addons. `--bundle` and `--addon-bundle` specify sources only. |
| An existing managed Core profile gains Visualisation | Preview a reversible switch to one integrated workflow. Preserve settings, other profiles and existing opt-in choices. If ownership is unclear, stop before writes. |
| The installed Visualisation plugin supplies Core | Keep a single Core workflow. If a Core update would require changing the omitted plugin, explain the matching update needed and stop before writes. |
| Unsupported target, host or unavailable artifact | Name the unavailable component and supported targets. Make no changes, including to Core. |
| `--dry-run` or `--check` | Use the same selection. Preview the plan or check Core and all named addons without changing state. |
| `--rollback` with named addons | Undo only the named addon changes. Restore a usable Core when removing Visualisation. Retain project data. |

The planned commands must work without `--roles-only` or an extra build step for the user. Keep the existing advanced roles mode for explicit plugin management. An already managed Core plugin satisfies the Core requirement when adding an archive such as Archify. Keep the change focused on current installations, with no legacy data migration.

## Learning stays local and explicit

Treat a copied marker as unenrolled. Require one explicit enrollment per checkout, including a separate clone or worktree. A moved checkout needs an intentional reconnect. Existing data must remain recoverable. Disabling, uninstalling and deleting project data are distinct actions.

On an enabled project, capture a verified repair once as a pending draft. No learning writes run in a read-only workflow. Only approved, matching lessons are retrieved. Routine needs one independent review, Complex two, and Critical two plus an actual human decision. Unapproved drafts stop being usable after 30 days. No cross-project reuse is introduced.

## Evidence and scope

Verification evidence must distinguish installation from native discovery. A missing expected companion fails its check. When the client supplies no observation, report it as unverified. Keep the premium comparison and established Core-only evidence separate from addon trials.

Keep the [fresh-install boundary](../crew-reliability/scope.md). Use successive synthetic packages of the current format for rollback, file retirement and CLI4. Predecessor checks use publication metadata. No legacy installer, receipt import or user-data migration is required.

These changes address the present PR. The [evaluation and learning roadmap](../evaluations-and-failure-prevention/README.md) still owns the separate Go migration and pilot. This plan does not start those projects, enable learning, run a paid evaluation or authorize a release.
