# A03 · Preserve consent and lesson data per checkout

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/learning-enrollment/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

## Context

Project settings can travel with a checkout. A missing store can appear healthy and an outcome write can make independently read counts disagree. The user needs to distinguish a disabled project from lost data.

## Goals / Non-Goals

Separate installation from explicit enrollment, keep local data recoverable and return reliable read-only results. Base work. Native integrated checks apply only when the release offers Visualisation.

Keep the current installation format. Historical installer support, receipt import and legacy migration are outside this change. Use isolated profiles and synthetic evidence.

## Decisions

1. Bind explicit enablement to private local enrollment and a checkout identity. Treat a clone or separate worktree as a new choice. A moved checkout requires an intentional reconnect to recover local state.
2. Initialize storage before publishing a complete marker. Preserve the old consistent state across interrupted enable or disable. Keep erasure as a separate action on the matching enrollment.
3. Read records and outcome totals in one database snapshot. Keep failures structured and path-free. Document the current optional Python prerequisite without coupling Core to Learning or expanding the future Go port.

## Risks / Trade-offs

An unreadable store under a known enrollment is a data problem. Keep the data intact and return a diagnostic. Never silently create a replacement during normal use.

## Delivery sequence

| Story | Prerequisites |
| --- | --- |
| [LRN1](../../modular-addon-reliability/stories/LRN1.md) | None |
| [LRN2](../../modular-addon-reliability/stories/LRN2.md) | [LRN1](../../modular-addon-reliability/stories/LRN1.md) |
| [LRN5](../../modular-addon-reliability/stories/LRN5.md) | [LRN2](../../modular-addon-reliability/stories/LRN2.md) |
| [LRN8](../../modular-addon-reliability/stories/LRN8.md) | None |

## Evidence

- [LRN1](../../modular-addon-reliability/stories/LRN1.md) — Keep separate synthetic project IDs, read-only filesystem snapshots and a matrix of clones, worktrees, state roots and consent states.
- [LRN2](../../modular-addon-reliability/stories/LRN2.md) — Save an interruption matrix for enable and disable, status codes and before and after inventories for the retrieval and doctor cases.
- [LRN5](../../modular-addon-reliability/stories/LRN5.md) — Keep the coordinated reader and writer schedule, redacted error objects, exit codes and read-only state comparison.
- [LRN8](../../modular-addon-reliability/stories/LRN8.md) — Save supported and unsupported interpreter results and the offline doctor process log for an isolated fixture.

[Verification gate](../../modular-addon-reliability/verification.md) · [Source register](../../modular-addon-reliability/findings.md)
