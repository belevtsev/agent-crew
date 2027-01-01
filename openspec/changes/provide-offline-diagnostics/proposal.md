# C09 · Diagnose a machine before installation

[Roadmap](../../evaluations-and-failure-prevention/README.md) · [Design](design.md) · [Acceptance](specs/offline-diagnostics/spec.md) · [Checklist](tasks.md)

## Why

The standalone shell diagnostic currently embeds Python. A downloaded native executable should work before the installer creates any state.

## What Changes

- [Run the downloaded doctor offline](../../evaluations-and-failure-prevention/stories/AC-09-01.md).
- [Preserve profile findings and exit codes](../../evaluations-and-failure-prevention/stories/AC-09-02.md).
- [Keep native MCP probes explicit](../../evaluations-and-failure-prevention/stories/AC-09-03.md).
- [Handle the shell launcher without downloads](../../evaluations-and-failure-prevention/stories/AC-09-04.md).
- **BREAKING** From the first release that includes the native executables, a saved or piped shell launcher needs a verified local executable for diagnosis on a new machine. [AC-12-03](../../evaluations-and-failure-prevention/stories/AC-12-03.md) removes the embedded doctor in that release, not earlier.

## Capabilities

### New Capabilities

- `offline-diagnostics`: Provide offline diagnosis from a single file and keep optional native MCP probes separate and bounded.

## Impact

Match `docs/install.md`, `tests/test_doctor.py` and `tests/test_doctor_profiles.py`. The launcher keeps its embedded diagnostic until the first release that includes the native executables.

Milestone 4 · Depends on [C08](../migrate-native-installation/proposal.md) · Proposed lead `coder_pro` · Review level Critical

The downloaded executable works offline before installation. Saved and inline launchers handle a missing binary without fetching it.
