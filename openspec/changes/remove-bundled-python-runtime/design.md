# C11 · Remove indirect Python calls from bundled tools

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Inspect `skills/agent-crew/archify/UPSTREAM.md` and the pinned `runtime.tar.gz`. The C++ extraction module currently launches a Python process. Ordinary rendering uses Node.js.

## Goals / Non-Goals

Keep supported bundled analysis and rendering functional without invoking a Python interpreter. Retain Node.js and tar where the supported integration needs them. Project-owned tools remain the project’s responsibility.

## Decisions

Inventory launch paths through packaged scripts and nested archives. Compare a reviewed upstream adapter and a compatible native replacement against the same C and C++ fixtures.

Preserve the Node.js rendering interface, archive provenance, checksums, notices and the lightweight Claude fallback. Analyzing a language does not require the product to execute it.

## Risks / Trade-offs

A silent fallback could drop symbols from diagrams. Fail explicit analysis checks when output is incomplete. Hold the new package until extraction and rendering fixtures agree.

## Migration Plan

Pin the revised runtime in staging. Review notices and extraction results, then rebuild the distribution. Keep the previous package identity available for rollback and never relabel old bytes.

## Exit evidence

An interpreter trap stays untouched through analysis, rendering and other supported helper launches. Missing build inputs produce actionable diagnostics.
