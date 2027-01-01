# C05 · Run and check paired comparisons

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Add the proposed `agent-crew eval` entry point. Keep the existing role and policy qualifications distinct from comparative evidence.

## Goals / Non-Goals

Let maintainers compare the candidate with stock and with prior Crew on the same inputs and independently verify every reported result. Exclude retrieval from this comparison. Leave the existing publication gate independent.

## Decisions

Freeze an experiment manifest before scheduling. Align observations by client, family, case and repetition. Reuse the candidate observation for both contrasts and charge it once.

Use strict JSON for `crew-comparison/v1`. Derive Markdown from checked records. Recompute coverage, outcomes and cost from source evidence instead of trusting summary fields.

The immutable experiment record identifies the permitted test edits and has separate digest fields for the lesson corpus, independent per-query relevance labels, recurring failure signatures and versioned scoring policy. The policy covers pairing, exclusions, denominators, missing data and attribution. Compute each digest from versioned, deterministically ordered inputs. A new reference or policy requires a new experiment identity and review.

Use synthetic reference files and a checker contract in C05. C14 supplies the actual frozen inputs and retrieval-specific recomputation. Both readers verify each expected artifact against the approved manifest before trusting calculated results. Preserve original evidence and spending even if the score cannot be verified.

## Risks / Trade-offs

Version or setting drift can invalidate a pair. Save partial evidence outside the checkout, mark the gap and pause. Never repair it with an implicit rerun.

## Migration Plan

Expose plan, preflight, replay, check and report paths first. Test a readiness interface using fixtures. Require a valid [C14 readiness decision](../../evaluations-and-failure-prevention/stories/AC-14-07.md) plus separate live approval before dispatch. This operation depends on the later evidence while C05 itself closes entirely offline. Quarantine reports from a changed experiment and create a new manifest for future data.

## Exit evidence

An offline run yields independently checked JSON and Markdown showing gains, losses, missing evidence and attributable cost by client.
