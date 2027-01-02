# A02 · Finish interrupted commands exactly once

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/addon-transaction-recovery/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

## Context

The first addon can commit before a second one fails. Retrying can then remove an extra installation. Core finalization can also leave cancellation disabled for the next component.

## Goals / Non-Goals

Make failures predictable before the first managed write and recover the remaining work after an interruption. Base work. Native integrated checks apply only when the release offers Visualisation.

Keep the current installation format. Historical installer support, receipt import and legacy migration are outside this change. Use isolated profiles and synthetic evidence.

## Decisions

1. Prepare every component, backup and conflict check up front. Order locks consistently, then recheck the prepared heads. Planning must leave installed state untouched on rejection.
2. Keep an invocation record across component commits. Identify a retry by its canonical selection, profiles, release and flags. Compare actual, original and intended heads before requiring an existing head. A removed last head can be a completed undo.
3. Protect the small finalization step. On a handled signal, preserve evidence of a committed rollback until a matching retry consumes it. Restore handlers before starting the next unit. Recover staging files before skipping a content match.

## Risks / Trade-offs

An interruption can expose a committed subset. Report completed components and preserve the remaining plan. Do not promise instantaneous rollback of every visible effect. A conflict in recovery must stop without overwriting a later edit.

## Delivery sequence

| Story | Prerequisites |
| --- | --- |
| [INS3](../../modular-addon-reliability/stories/INS3.md) | None |
| [INS4](../../modular-addon-reliability/stories/INS4.md) | [INS1](../../modular-addon-reliability/stories/INS1.md) |
| [INS6](../../modular-addon-reliability/stories/INS6.md) | [INS2](../../modular-addon-reliability/stories/INS2.md), [INS4](../../modular-addon-reliability/stories/INS4.md), [INS5](../../modular-addon-reliability/stories/INS5.md) |
| [INS7](../../modular-addon-reliability/stories/INS7.md) | [INS3](../../modular-addon-reliability/stories/INS3.md), [INS6](../../modular-addon-reliability/stories/INS6.md) |
| [INS8](../../modular-addon-reliability/stories/INS8.md) | [INS7](../../modular-addon-reliability/stories/INS7.md) |

## Evidence

- [INS3](../../modular-addon-reliability/stories/INS3.md) — Retain the pause point, process exit, heads, journal and exact retry result for both addon and Core-only cases.
- [INS4](../../modular-addon-reliability/stories/INS4.md) — Capture modes and hashes before repair, after each separate undo, and after recovery on both sides of the staged move.
- [INS6](../../modular-addon-reliability/stories/INS6.md) — Compare the complete client, settings, receipt and backup snapshots before and after a failed preflight with both addon orders.
- [INS7](../../modular-addon-reliability/stories/INS7.md) — Save the command identity, per-component original and intended heads, completion records and snapshots for every retry boundary.
- [INS8](../../modular-addon-reliability/stories/INS8.md) — Retain deterministic fixture versions, controlled failure points and before and after snapshots. Keep native Mac evidence separate from simulated client checks.

[Verification gate](../../modular-addon-reliability/verification.md) · [Source register](../../modular-addon-reliability/findings.md)
