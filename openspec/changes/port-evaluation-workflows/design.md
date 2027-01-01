# C10 · Move existing evaluation workflows to Go

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Use `docs/live-evaluation.md`, `evals/README.md` and `tools/check_evidence.py` as the migration inventory. Keep prior profile comparisons distinct from stock comparisons.

## Goals / Non-Goals

Run the documented evaluation workflows with native commands and keep strict verification of schema 5 and 6 evidence until the native format passes parity. Keep contributor tests and packaging tools available during the migration. Do not weaken mandatory native coordination checks.

## Decisions

Give native commands, prompts, hooks and expected traces new identities together. Use prepared assets. Compare offline outputs with the contributor-only reference implementation. Treat the expected values of the existing synthetic cases as public evaluator data. Keep them out of the client workspace.

Dispatch readers by explicit format. Preserve the complete schema 5 and 6 checks until parity and handle native evidence under its own identity. Keep paid execution separate from replay. Only the new planned pilot uses the AC-14-07 readiness decision. Existing live exercises still require the explicit live option and their own explicit approval and remain isolated from learning.

## Risks / Trade-offs

An overly permissive compatibility reader could certify a command never observed. Refuse mismatched formats and keep the existing release gate until parity is demonstrated.

## Migration Plan

Freeze legacy accept and reject fixtures first. Migrate one workflow at a time. Switch the published examples only after each native equivalent passes positive and negative replays. Once all have passed, remove the schema 5 and 6 readers.

## Exit evidence

Recorded traces from both clients reproduce the established qualification outcomes and reject invented evidence without a user Python runtime.
