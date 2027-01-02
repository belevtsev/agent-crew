# A03 · Preserve consent and lesson data per checkout

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/learning-enrollment/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

## Why

Project settings can travel with a checkout. A missing store can appear healthy and an outcome write can make independently read counts disagree. The user needs to distinguish a disabled project from lost data.

## What Changes

- [LRN1 · Require local consent for this checkout](../../modular-addon-reliability/stories/LRN1.md)
- [LRN2 · Publish a complete enrollment and detect missing stores](../../modular-addon-reliability/stories/LRN2.md)
- [LRN5 · Read consistent lesson snapshots and return structured errors](../../modular-addon-reliability/stories/LRN5.md)
- [LRN8 · Explain the Learning runtime prerequisite](../../modular-addon-reliability/stories/LRN8.md)

## Capabilities

### New Capabilities

- `learning-enrollment` — Separate installation from explicit enrollment, keep local data recoverable and return reliable read-only results.

## Impact

Base work. Native integrated checks apply only when the release offers Visualisation. An unreadable store under a known enrollment is a data problem. Keep the data intact and return a diagnostic. Never silently create a replacement during normal use.

Review entries · [R01](../../modular-addon-reliability/findings.md#r01), [R11](../../modular-addon-reliability/findings.md#r11), [R43](../../modular-addon-reliability/findings.md#r43), [R41](../../modular-addon-reliability/findings.md#r41), [R42](../../modular-addon-reliability/findings.md#r42), [R12](../../modular-addon-reliability/findings.md#r12)

## Dependencies

| Story | Prerequisites |
| --- | --- |
| [LRN1](../../modular-addon-reliability/stories/LRN1.md) | None |
| [LRN2](../../modular-addon-reliability/stories/LRN2.md) | [LRN1](../../modular-addon-reliability/stories/LRN1.md) |
| [LRN5](../../modular-addon-reliability/stories/LRN5.md) | [LRN2](../../modular-addon-reliability/stories/LRN2.md) |
| [LRN8](../../modular-addon-reliability/stories/LRN8.md) | None |

Only the named prerequisites constrain each story. This proposal records future work. All implementation and verification tasks remain open.
