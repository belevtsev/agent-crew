# A04 · Capture verified repairs and review lessons

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/repair-lesson-lifecycle/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

## Context

An elapsed draft can suppress a fresh incident. Changed guidance can look like a duplicate. The declared repair and review events alone do not establish automatic capture or human consent.

## Goals / Non-Goals

Convert one verified repair into one pending draft, then make only reviewed advice available in the enrolled project. Base work. Native integrated checks apply only when the release offers Visualisation.

Keep the current installation format. Historical installer support, receipt import and legacy migration are outside this change. Use isolated profiles and synthetic evidence.

## Decisions

1. Use one write transaction for expiry and duplicate resolution. An incident key identifies a case. Content identity determines whether this is an exact repeat or a correction that needs independent verification.
2. Handle scope as an explicit global star or a canonical path and descendants. Preserve Core prompt boundaries. Use the current project, task risk and affected paths for read-only intake.
3. Bind the verified version to distinct reviewers and, for Critical decisions, a real user response. Deliver the verified repair through a supported adapter with an incident ID. A retry must not multiply drafts.

## Risks / Trade-offs

Unsupported clients must disclose the manual path. Preserve the distinction between an agent following instructions and a tested automatic adapter. No cross-project use or paid learning pilot is introduced.

## Delivery sequence

| Story | Prerequisites |
| --- | --- |
| [LRN3](../../modular-addon-reliability/stories/LRN3.md) | [LRN2](../../modular-addon-reliability/stories/LRN2.md) |
| [LRN4](../../modular-addon-reliability/stories/LRN4.md) | [LRN2](../../modular-addon-reliability/stories/LRN2.md) |
| [LRN6](../../modular-addon-reliability/stories/LRN6.md) | [LRN3](../../modular-addon-reliability/stories/LRN3.md) |
| [LRN7](../../modular-addon-reliability/stories/LRN7.md) | [LRN3](../../modular-addon-reliability/stories/LRN3.md), [LRN4](../../modular-addon-reliability/stories/LRN4.md), [LRN5](../../modular-addon-reliability/stories/LRN5.md), [LRN6](../../modular-addon-reliability/stories/LRN6.md) |

## Evidence

- [LRN3](../../modular-addon-reliability/stories/LRN3.md) — Save incident IDs, content identities, state transitions and deterministic clock results for new, identical, corrected and expired drafts.
- [LRN4](../../modular-addon-reliability/stories/LRN4.md) — Retain accepted and rejected scope examples with round-trip and matching results from draft through retrieval.
- [LRN6](../../modular-addon-reliability/stories/LRN6.md) — Keep a synthetic approval matrix showing decision source, version, author, reviewer separation and which lessons later become retrievable.
- [LRN7](../../modular-addon-reliability/stories/LRN7.md) — Retain an adapter-level trace of incident delivery, deduplication, review, approval, retrieval and withdrawal with synthetic identifiers.

[Verification gate](../../modular-addon-reliability/verification.md) · [Source register](../../modular-addon-reliability/findings.md)
