# C11 · Remove indirect Python calls from bundled tools

[Roadmap](../../evaluations-and-failure-prevention/README.md) · [Design](design.md) · [Acceptance](specs/bundled-runtime/spec.md) · [Checklist](tasks.md)

## Why

Nested archives can launch an interpreter even when top-level commands are native. Archify shares such an adapter between C and C++.

## What Changes

- [Inventory packaged execution paths](../../evaluations-and-failure-prevention/stories/AC-11-01.md).
- [Preserve C and C++ extraction](../../evaluations-and-failure-prevention/stories/AC-11-02.md).
- [Verify rendering and provenance](../../evaluations-and-failure-prevention/stories/AC-11-03.md).

## Capabilities

### New Capabilities

- `bundled-runtime`: Keep supported bundled analysis and rendering functional without invoking a Python interpreter.

## Impact

Inspect `skills/agent-crew/archify/UPSTREAM.md` and the pinned `runtime.tar.gz`. The C++ extraction module currently launches a Python process. Ordinary rendering uses Node.js.

Milestone 4 · Depends on [C01](../add-outcome-scoring/proposal.md) · Proposed lead `coder_pro` · Review level Complex

An interpreter trap stays untouched through analysis, rendering and other supported helper launches. Missing build inputs produce actionable diagnostics.
