# C07 · Approve, find and withdraw lessons

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Reuse the verifier and reviewer roles from `roles/catalog.toml`. Decisions about reusable guidance have their own evidence and authority.

## Goals / Non-Goals

Limit task guidance to applicable, independently reviewed lessons and separately approved, generalized examples. Keep suggestions advisory. Embeddings and remote search are outside the initial implementation.

## Decisions

Bind each decision to an actor, trusted assignment, lesson revision, evidence and intended use. Require distinct roles for Complex lessons and owner-controlled decisions for Critical use and sharing. An agent running as the same operating system user is outside the protection boundary of these confirmations. The helper rejects role claims and noninteractive calls, and cannot detect an agent that drives the owner’s terminal or edits the records. The owner shares and withdraws with `agent-crew learn share` and `agent-crew learn withdraw`. Both show the exact version and ask for confirmation.

Filter eligibility in SQLite before deterministic term matching in Go. Return bounded conditions and checks. A shared copy contains only approved material and has a separate version and audience.

A private queue supports inspection, assignment, rejection and later resolution. It exposes pending evidence only to authorized participants. Inspecting it cannot trigger model calls or extend the review window. Ordinary lookup cannot see drafts.

Keep a private mapping from a source version to its approved derivatives. A confirmed withdrawal for harm invalidates the affected derivatives and all cached or pending deliveries. A recipient can suspend a questionable version locally while a maintainer investigates. Keep feedback private to that recipient. Independent shared approvals and withdrawal controls survive ordinary deletion of source data without retaining private evidence.

Exercise [the recovery contract](../../evaluations-and-failure-prevention/stories/AC-06-02.md) after a withdrawal at the source and separately after a suspension in a receiving project. Check restored records, pending deliveries and cached copies before they can be used. The latest owner decisions take precedence over approval in an older backup.

## Risks / Trade-offs

If evidence, identity or scope is uncertain, keep the lesson pending. Withdraw a bad version at the source, invalidate cached results and retain an owner-visible reason.

## Migration Plan

Start with no eligible lessons. Test each transition against a synthetic project and verify that a revision change removes eligibility. Rebuild the index from approved current records only.

## Exit evidence

Review fixtures show eligible advice, refusal after a scope change, a human-approved synthetic example and immediate withdrawal.
