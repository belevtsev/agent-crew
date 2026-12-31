# C07 · Approve, find and withdraw lessons

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Reuse the verifier and reviewer roles from `roles/catalog.toml`. Decisions about reusable guidance have their own evidence and authority.

## Goals / Non-Goals

Limit task guidance to applicable, independently reviewed lessons and separately approved, generalized examples. Keep suggestions advisory. Embeddings and remote search are outside the initial implementation.

## Decisions

Bind each decision to an actor, trusted assignment, lesson revision, evidence and intended use. Require distinct roles for Complex lessons and owner-controlled decisions for Critical use and sharing.

Filter eligibility in SQLite before deterministic term matching in Go. Return bounded conditions and checks. A shared copy contains only approved material and has a separate version and audience.

## Risks / Trade-offs

If evidence, identity or scope is uncertain, keep the lesson pending. Withdraw a bad version at the source, invalidate cached results and retain an owner-visible reason.

## Migration Plan

Start with no eligible lessons. Test each transition against a synthetic project and verify that a revision change removes eligibility. Rebuild the index from approved current records only.

## Exit evidence

Review fixtures show eligible advice, refusal after a scope change, a human-approved synthetic example and immediate withdrawal.
