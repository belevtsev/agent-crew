# A04 · Capture verified repairs and review lessons

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/repair-lesson-lifecycle/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

## Why

An elapsed draft can suppress a fresh incident. Changed guidance can look like a duplicate. The declared repair and review events alone do not establish automatic capture or human consent.

## What Changes

- [LRN3 · Keep corrections and re-open expired incidents](../../modular-addon-reliability/stories/LRN3.md)
- [LRN4 · Define the supported lesson scope syntax](../../modular-addon-reliability/stories/LRN4.md)
- [LRN6 · Require review evidence and explicit human approval](../../modular-addon-reliability/stories/LRN6.md)
- [LRN7 · Connect the opt-in workflow to real lesson capture](../../modular-addon-reliability/stories/LRN7.md)

## Capabilities

### New Capabilities

- `repair-lesson-lifecycle` — Convert one verified repair into one pending draft, then make only reviewed advice available in the enrolled project.

## Impact

Base work. Native integrated checks apply only when the release offers Visualisation. Unsupported clients must disclose the manual path. Preserve the distinction between an agent following instructions and a tested automatic adapter. No cross-project use or paid learning pilot is introduced.

Review entries · [M02](../../modular-addon-reliability/findings.md#m02), [R10](../../modular-addon-reliability/findings.md#r10), [R38](../../modular-addon-reliability/findings.md#r38), [R36](../../modular-addon-reliability/findings.md#r36), [R37](../../modular-addon-reliability/findings.md#r37), [R39](../../modular-addon-reliability/findings.md#r39), [R40](../../modular-addon-reliability/findings.md#r40), [R35](../../modular-addon-reliability/findings.md#r35), [M03](../../modular-addon-reliability/findings.md#m03), [R52](../../modular-addon-reliability/findings.md#r52)

## Dependencies

| Story | Prerequisites |
| --- | --- |
| [LRN3](../../modular-addon-reliability/stories/LRN3.md) | [LRN2](../../modular-addon-reliability/stories/LRN2.md) |
| [LRN4](../../modular-addon-reliability/stories/LRN4.md) | [LRN2](../../modular-addon-reliability/stories/LRN2.md) |
| [LRN6](../../modular-addon-reliability/stories/LRN6.md) | [LRN3](../../modular-addon-reliability/stories/LRN3.md) |
| [LRN7](../../modular-addon-reliability/stories/LRN7.md) | [LRN3](../../modular-addon-reliability/stories/LRN3.md), [LRN4](../../modular-addon-reliability/stories/LRN4.md), [LRN5](../../modular-addon-reliability/stories/LRN5.md), [LRN6](../../modular-addon-reliability/stories/LRN6.md) |

Only the named prerequisites constrain each story. This proposal records future work. All implementation and verification tasks remain open.
