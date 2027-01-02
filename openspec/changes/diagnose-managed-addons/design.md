# A05 · Report actual addon health offline

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/installed-addon-diagnostics/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

## Context

A missing directory or companion can still yield a clean result. The integrated plugin has a different installation layout and one unreadable entry can prevent later checks.

## Goals / Non-Goals

Use local receipts and actual installed data to report per-client health, availability and activation separately. Base work. Native integrated checks apply only when the release offers Visualisation.

Keep the current installation format. Historical installer support, receipt import and legacy migration are outside this change. Use isolated profiles and synthetic evidence.

## Decisions

1. Inspect the union of active receipts and present data. Compare normalized profile roots, manifest membership, files, modes and versions. A missing managed file and genuine absence require different results.
2. Handle path aliases consistently and contain a parser failure to one addon. Use bounded labels and distinguish unreadable data, unmanaged leftovers, version skew and incidental desktop metadata.
3. Check for packaged standalone commands during the build. Core diagnosis reads local evidence only. The separately invoked Archify checker can report Node and runtime details. Keep native activation checks in the integrated workstream.

## Risks / Trade-offs

Some plugin state cannot be proved offline. Report uncertainty without starting a client, running an addon or changing consent.

## Delivery sequence

| Story | Prerequisites |
| --- | --- |
| [DX1](../../modular-addon-reliability/stories/DX1.md) | [INS1](../../modular-addon-reliability/stories/INS1.md), [INS5](../../modular-addon-reliability/stories/INS5.md) |
| [DX2](../../modular-addon-reliability/stories/DX2.md) | [INS1](../../modular-addon-reliability/stories/INS1.md) |
| [DX3](../../modular-addon-reliability/stories/DX3.md) | None |
| [DX4](../../modular-addon-reliability/stories/DX4.md) | None |

## Evidence

- [DX1](../../modular-addon-reliability/stories/DX1.md) — Retain the synthetic state and data inventories, client selections, diagnostic codes and a no-process and no-write check.
- [DX2](../../modular-addon-reliability/stories/DX2.md) — Retain alias and Linux fixtures, an ordered diagnostic transcript and per-addon status before and after the unreadable entry.
- [DX3](../../modular-addon-reliability/stories/DX3.md) — Retain the offline catalog output for empty, archive-only, plugin-managed and unavailable fixtures.
- [DX4](../../modular-addon-reliability/stories/DX4.md) — Retain the final member list, build rejection and exit-code matrix for standalone and offline diagnostic modes.

[Verification gate](../../modular-addon-reliability/verification.md) · [Source register](../../modular-addon-reliability/findings.md)
