# A09 · Explain installation, removal and optional rendering

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/modular-installation-guidance/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

## Context

Core removal leaves addon receipts and private lesson data behind. Current commands and generated plugin guidance disagree on what they install. Several references still describe Archify as bundled.

## Goals / Non-Goals

Give users accurate commands, distinguish activation from installation and protect data during removal. Base work. Native integrated checks apply only when the release offers Visualisation.

Keep the current installation format. Historical installer support, receipt import and legacy migration are outside this change. Use isolated profiles and synthetic evidence.

## Decisions

1. Start the uninstall correction immediately. Explain how to preserve and back up lessons, explicitly erase one project if intended while its CLI is available, then preview and unwind managed components in the right order.
2. Use the same examples for local and downloaded inputs. Show clean installs, later additive updates, dry runs, explicit removals and unsupported features. Label the Mac package conditional.
3. Keep Mermaid as the default and preserve existing editable Archify files. Correct live references or label historical descriptions. Retain the existing fallback instead of adding a redundant role rule.

## Risks / Trade-offs

Guidance can accidentally change what users install. Check generated instructions and every command in disposable profiles. A future skill or role edit still needs its own documented justification and wording checks.

## Delivery sequence

| Story | Prerequisites |
| --- | --- |
| [DOC1](../../modular-addon-reliability/stories/DOC1.md) | None |
| [DOC2](../../modular-addon-reliability/stories/DOC2.md) | [DOC1](../../modular-addon-reliability/stories/DOC1.md), [INS7](../../modular-addon-reliability/stories/INS7.md) |
| [DOC3](../../modular-addon-reliability/stories/DOC3.md) | [INS5](../../modular-addon-reliability/stories/INS5.md) |

## Evidence

- [DOC1](../../modular-addon-reliability/stories/DOC1.md) — Keep the walkthrough inventories for a clean profile, a profile with two updates and an interrupted removal. Use synthetic lesson data.
- [DOC2](../../modular-addon-reliability/stories/DOC2.md) — Retain the generated instructions and the observed installation inventory for each example using disposable profiles and local or simulated remote assets.
- [DOC3](../../modular-addon-reliability/stories/DOC3.md) — Retain the path inventory, disposition of each historical reference, source-draft example and rationale for every role or skill text edit.

[Verification gate](../../modular-addon-reliability/verification.md) · [Source register](../../modular-addon-reliability/findings.md)
