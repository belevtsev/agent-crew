# Story index for modular addon reliability

[Roadmap](../README.md) · [Review entries](../findings.md) · [Final gate](../verification.md)

The 32 story IDs come from the approved PR #34 plan. Priority orders work within available capacity. A stage is the earliest possible start once a story’s named prerequisites pass. Other stories in an earlier stage do not block it.

## Earliest starts

| Stage | Base work | Only for Visualisation |
| --- | --- | --- |
| 1 | [INS1](INS1.md), [INS3](INS3.md), [LRN1](LRN1.md), [LRN8](LRN8.md), [DX3](DX3.md), [DX4](DX4.md), [BLD1](BLD1.md), [BLD2](BLD2.md), [REL1](REL1.md), [DOC1](DOC1.md) | None |
| 2 | [INS2](INS2.md), [INS5](INS5.md), [INS4](INS4.md), [LRN2](LRN2.md), [DX2](DX2.md), [REL2](REL2.md) | [VIS1](VIS1.md) |
| 3 | [INS6](INS6.md), [LRN5](LRN5.md), [LRN3](LRN3.md), [LRN4](LRN4.md), [DX1](DX1.md), [EV1](EV1.md), [DOC3](DOC3.md) | None |
| 4 | [INS7](INS7.md), [LRN6](LRN6.md), [EV2](EV2.md) | None |
| 5 | [INS8](INS8.md), [LRN7](LRN7.md), [EV3](EV3.md), [DOC2](DOC2.md) | [VIS2](VIS2.md) |

V1 is an independent verification step after the applicable work. Its base prerequisites are [DOC2](DOC2.md), [DOC3](DOC3.md), [INS8](INS8.md), [LRN7](LRN7.md), [LRN8](LRN8.md), [DX1](DX1.md), [DX2](DX2.md), [DX3](DX3.md), [DX4](DX4.md), [EV3](EV3.md), [BLD1](BLD1.md), [BLD2](BLD2.md), [REL2](REL2.md). A release offering Visualisation also requires [VIS2](VIS2.md).

[A01](#a01) · [A02](#a02) · [A03](#a03) · [A04](#a04) · [A05](#a05) · [A06](#a06) · [A07](#a07) · [A08](#a08) · [A09](#a09)

## A01

[Select Core and addons by client](../../changes/select-core-and-addons/proposal.md) · [Checklist](../../changes/select-core-and-addons/tasks.md)

| Story | Priority | Owner | Requires | Direct dependents | Stage |
| --- | --- | --- | --- | --- | --- |
| [INS1 · Validate receipts and bind managed paths to profiles](INS1.md) | P0 | Installer | None | [INS2](INS2.md), [INS5](INS5.md), [INS4](INS4.md), [DX1](DX1.md), [DX2](DX2.md) | 1 |
| [INS2 · Honor the clients named for rollback](INS2.md) | P0 | Installer | [INS1](INS1.md) | [INS6](INS6.md) | 2 |
| [INS5 · Select Core with the target and add each requested capability](INS5.md) | P0 | Installer | [INS1](INS1.md) | [INS6](INS6.md), [DX1](DX1.md), [EV1](EV1.md), [DOC3](DOC3.md) | 2 |

## A02

[Finish interrupted commands exactly once](../../changes/recover-addon-commands/proposal.md) · [Checklist](../../changes/recover-addon-commands/tasks.md)

| Story | Priority | Owner | Requires | Direct dependents | Stage |
| --- | --- | --- | --- | --- | --- |
| [INS3 · Make one rollback safe to retry and keep cancellation working](INS3.md) | P0 | Installer | None | [INS7](INS7.md) | 1 |
| [INS4 · Restore permissions and clean up interrupted repairs](INS4.md) | P0 | Installer | [INS1](INS1.md) | [INS6](INS6.md) | 2 |
| [INS6 · Plan every requested change before the first write](INS6.md) | P0 | Installer | [INS2](INS2.md), [INS4](INS4.md), [INS5](INS5.md) | [INS7](INS7.md) | 3 |
| [INS7 · Resume an interrupted multi-component command](INS7.md) | P0 | Installer | [INS3](INS3.md), [INS6](INS6.md) | [INS8](INS8.md), [VIS2](VIS2.md), [DOC2](DOC2.md) | 4 |
| [INS8 · Prove upgrade, contention and recovery behavior](INS8.md) | P1 | Installer tests | [INS7](INS7.md) | [V1](../verification.md) | 5 |

## A03

[Preserve consent and lesson data per checkout](../../changes/bind-learning-to-checkouts/proposal.md) · [Checklist](../../changes/bind-learning-to-checkouts/tasks.md)

| Story | Priority | Owner | Requires | Direct dependents | Stage |
| --- | --- | --- | --- | --- | --- |
| [LRN1 · Require local consent for this checkout](LRN1.md) | P0 | Learning | None | [LRN2](LRN2.md), [VIS2](VIS2.md) | 1 |
| [LRN2 · Publish a complete enrollment and detect missing stores](LRN2.md) | P0 | Learning | [LRN1](LRN1.md) | [LRN5](LRN5.md), [LRN3](LRN3.md), [LRN4](LRN4.md) | 2 |
| [LRN5 · Read consistent lesson snapshots and return structured errors](LRN5.md) | P1 | Learning | [LRN2](LRN2.md) | [LRN7](LRN7.md) | 3 |
| [LRN8 · Explain the Learning runtime prerequisite](LRN8.md) | P1 | Learning CLI | None | [V1](../verification.md) | 1 |

## A04

[Capture verified repairs and review lessons](../../changes/govern-repair-capture/proposal.md) · [Checklist](../../changes/govern-repair-capture/tasks.md)

| Story | Priority | Owner | Requires | Direct dependents | Stage |
| --- | --- | --- | --- | --- | --- |
| [LRN3 · Keep corrections and re-open expired incidents](LRN3.md) | P1 | Learning | [LRN2](LRN2.md) | [LRN6](LRN6.md), [LRN7](LRN7.md) | 3 |
| [LRN4 · Define the supported lesson scope syntax](LRN4.md) | P1 | Learning | [LRN2](LRN2.md) | [LRN7](LRN7.md) | 3 |
| [LRN6 · Require review evidence and explicit human approval](LRN6.md) | P1 | Learning workflow | [LRN3](LRN3.md) | [LRN7](LRN7.md) | 4 |
| [LRN7 · Connect the opt-in workflow to real lesson capture](LRN7.md) | P1 | Learning workflow | [LRN3](LRN3.md), [LRN4](LRN4.md), [LRN5](LRN5.md), [LRN6](LRN6.md) | [V1](../verification.md) | 5 |

## A05

[Report actual addon health offline](../../changes/diagnose-managed-addons/proposal.md) · [Checklist](../../changes/diagnose-managed-addons/tasks.md)

| Story | Priority | Owner | Requires | Direct dependents | Stage |
| --- | --- | --- | --- | --- | --- |
| [DX1 · Check installed addons against their receipts](DX1.md) | P1 | Diagnostics | [INS1](INS1.md), [INS5](INS5.md) | [V1](../verification.md) | 3 |
| [DX2 · Keep offline diagnostics useful when one addon is unreadable](DX2.md) | P1 | Diagnostics | [INS1](INS1.md) | [V1](../verification.md) | 2 |
| [DX3 · Distinguish plugin management from archive installation](DX3.md) | P2 | Diagnostics | None | [VIS2](VIS2.md), [V1](../verification.md) | 1 |
| [DX4 · Package declared doctor commands and normalize errors](DX4.md) | P2 | Build and diagnostics | None | [V1](../verification.md) | 1 |

## A06

[Match evaluation evidence to the selected installation](../../changes/bind-addon-evaluation-evidence/proposal.md) · [Checklist](../../changes/bind-addon-evaluation-evidence/tasks.md)

| Story | Priority | Owner | Requires | Direct dependents | Stage |
| --- | --- | --- | --- | --- | --- |
| [EV1 · Use one addon identity map for evaluation](EV1.md) | P1 | Evaluation | [INS5](INS5.md) | [EV2](EV2.md) | 3 |
| [EV2 · Measure the companion catalog actually exposed by each client](EV2.md) | P1 | Evaluation | [EV1](EV1.md) | [EV3](EV3.md) | 4 |
| [EV3 · Separate Core evidence from addon evaluations](EV3.md) | P1 | Evaluation and release | [EV2](EV2.md) | [V1](../verification.md) | 5 |

## A07

[Build and publish the declared release inventory](../../changes/verify-modular-release-assets/proposal.md) · [Checklist](../../changes/verify-modular-release-assets/tasks.md)

| Story | Priority | Owner | Requires | Direct dependents | Stage |
| --- | --- | --- | --- | --- | --- |
| [BLD1 · Load the intended Pixel Office builder unambiguously](BLD1.md) | P2 | Build | None | [VIS1](VIS1.md), [V1](../verification.md) | 1 |
| [BLD2 · Preserve script semantics within the installer size budget](BLD2.md) | P1 | Build | None | [V1](../verification.md) | 1 |
| [REL1 · Make release inventory explicit and complete](REL1.md) | P1 | Release | None | [REL2](REL2.md), [VIS1](VIS1.md) | 1 |
| [REL2 · Exercise uploads and document the release checks](REL2.md) | P1 | Release | [REL1](REL1.md) | [V1](../verification.md) | 2 |

## A08

[Deliver Visualisation as a conditional Mac capability](../../changes/deliver-optional-visualisation/proposal.md) · [Checklist](../../changes/deliver-optional-visualisation/tasks.md)

| Story | Priority | Owner | Requires | Direct dependents | Stage |
| --- | --- | --- | --- | --- | --- |
| [VIS1 · Deliver the optional Apple silicon package with its release](VIS1.md) | P1 | Build and release | [BLD1](BLD1.md), [REL1](REL1.md) | [VIS2](VIS2.md) | 2 |
| [VIS2 · Install Visualisation with a single Core workflow](VIS2.md) | P1 | Installer and client integration | [VIS1](VIS1.md), [INS7](INS7.md), [DX3](DX3.md), [LRN1](LRN1.md) | [V1](../verification.md) when offering Visualisation | 5 |

## A09

[Explain installation, removal and optional rendering](../../changes/document-modular-installation/proposal.md) · [Checklist](../../changes/document-modular-installation/tasks.md)

| Story | Priority | Owner | Requires | Direct dependents | Stage |
| --- | --- | --- | --- | --- | --- |
| [DOC1 · Remove the unsafe uninstall instruction first](DOC1.md) | P0 | Documentation | None | [DOC2](DOC2.md) | 1 |
| [DOC2 · Publish commands that match each installation mode](DOC2.md) | P1 | Documentation | [DOC1](DOC1.md), [INS7](INS7.md) | [V1](../verification.md) | 5 |
| [DOC3 · Remove stale Archify instructions and protect existing diagrams](DOC3.md) | P2 | Documentation | [INS5](INS5.md) | [V1](../verification.md) | 3 |
