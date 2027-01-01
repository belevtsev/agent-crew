# C11 · Remove indirect Python calls from bundled tools

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/bundled-runtime/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C01](../add-outcome-scoring/proposal.md)

## 1. AC-11-01 Inventory packaged execution paths

[Story](../../evaluations-and-failure-prevention/stories/AC-11-01.md) · [Scenarios](specs/bundled-runtime/spec.md#requirement-ac-11-01-inventory-packaged-execution-paths) · No earlier story in this change

- [ ] 1.1 Trace runnable payloads through both client trees, shell and Node helpers, nested archives and command dispatch. Classify user execution separately from contributor scripts, input language examples and project tools.
- [ ] 1.2 Use a nested fixture with an interpreter launch and a source-only Python example. Inspect both built payloads to confirm the real dependency is flagged without rejecting the example.

## 2. AC-11-02 Preserve C and C++ extraction

[Story](../../evaluations-and-failure-prevention/stories/AC-11-02.md) · [Scenarios](specs/bundled-runtime/spec.md#requirement-ac-11-02-preserve-c-and-c-extraction) · After AC-11-01

- [ ] 2.1 Evaluate a reviewed upstream change or compatible native adapter for the shared extraction path. Preserve compilation database handling, symbol and dependency output and explicit error reporting. Replace the archive together with its digest in `tools/build.py`, `bin/archify.mjs` and `UPSTREAM.md`, the reviewed source revision and the notices its new contents need.
- [ ] 2.2 Compare representative C and C++ fixtures with expected symbols and edges. Remove a compilation input and use a failing interpreter stub to detect hidden fallback. Repeat the comparison on the built package.

## 3. AC-11-03 Verify rendering and provenance

[Story](../../evaluations-and-failure-prevention/stories/AC-11-03.md) · [Scenarios](specs/bundled-runtime/spec.md#requirement-ac-11-03-verify-rendering-and-provenance) · After AC-11-02

- [ ] 3.1 Check the recorded source revision, digests, notices and licenses against the archive from AC-11-02. Preserve SVG and HTML rendering, routing and Git helpers and the instructions-only Claude fallback.
- [ ] 3.2 Run extraction and both renders with no Python and with interpreter traps. Inspect output, confirm the launcher rejects altered bytes and verify no binary enters the lightweight build.
