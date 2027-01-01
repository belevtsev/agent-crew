# C14 · Test whether retrieval prevents repeat mistakes

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Only the last 24 proposed launch slots test retrieval. All readiness checks run offline before the first live start. The first 48 sessions and historical suites remain isolated from lesson data.

## Goals / Non-Goals

Compare no guidance, supplied guidance and automatic lookup on the same candidate with controlled access to a frozen collection. Use secondary metrics to diagnose receipt and application. Six task families cannot establish general reliability.

## Decisions

Freeze eligible versions before the pilot. The direct and automatic conditions draw from the same approved collection. Only the automatic condition can invoke a restricted lookup.

Separate request, selection, verified delivery and observed use. Test an applicable case and a near miss. Evaluate recurrence and harm independently of final task success.

### Independent scoring replay

Use the [C05 identity contract](../../evaluations-and-failure-prevention/stories/AC-05-01.md) to freeze separate digests for the corpus, query-to-version relevance sets, failure signatures and scoring policy before observations. Keep these evaluator-only inputs inaccessible to the client. Verify both the approved manifest and the original reference bytes on every check. A missing reference file makes the affected metric unverifiable. An observed query lacking a label in an otherwise intact reference set is an explicit coverage gap.

Reconstruct selection, receipt, observed application, paired failure outcomes and harm from primary records. Recalculate all counts, rates, denominators and coverage independently of submitted summaries, then compare. Reject mismatched results even if someone recomputed them using modified references. Report changes to scoring rules under a separately reviewed identity. Preserve the original run history and charges.

## Risks / Trade-offs

A client may lack sufficiently narrow permissions or observable delivery. Report the gap and hold the affected trial. Withdrawn guidance invalidates affected future runs even if frozen.

## Migration Plan

Freeze independent case families, lesson versions and relevance labels before session one. Rehearse every condition offline, including AC-13-06 quarantine isolation. Produce a readiness record tied to the exact approved scope. C04 and C05 accept only a current record plus explicit stage approval for live starts. Repeat the checks before expansion. Stop on contamination and preserve partial evidence.

Keep the consent decision outside the scored workspace. Validate current receiving-project opt-in, version, permitted use and audience before constructing a direct prompt and again before an automatic handoff. For the direct condition, verify separate human approval to show that exact labeled example on both cases. This authorization covers study exposure alone. Operational use still depends on relevance and task permissions. A frozen record preserves experiment identity and grants no ongoing access. Paused or superseded versions invalidate affected work without replacing the historical snapshot.

Measure relevance against frozen labels at selection time. Track client receipt and observed application separately. Count correct abstentions only on observed automatic queries with an empty reference set. Scored sessions never update the live ranking or feedback records.

## Exit evidence

Stub clients and the actual lookup helper demonstrate both controls, successful retrieval, abstention and an unverified delivery without spending quota.
