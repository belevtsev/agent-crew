# FIX-R3-03 · Replace old package execution in both release workflow paths

[Story index](README.md#f09) · [Finding R3](../findings.md#r3) · [F09 design](../../changes/qualify-fresh-release-assets/design.md) · [Tasks 6.1–6.2](../../changes/qualify-fresh-release-assets/tasks.md#6-fix-r3-03-replace-old-package-execution-in-both-release-workflow-paths)

**P3** · Clean release rehearsal · Critical review · Proposed lead coder_pro

## Outcome

Prepublication and public readback must verify only the current installation candidate and retain immutable release metadata, current tag, digest, predecessor drift and retry checks.

## Dependencies

- Requires — [FIX-R3-02](FIX-R3-02.md), [FIX-R1-02](FIX-R1-02.md).
- Direct dependents — None.
- Earliest stage — 7.

## Work boundary

Switch the local and public helper arguments, workflow fixtures, success messages and operator instructions together. Remove predecessor asset downloads and execution from the install rehearsal. Keep metadata checks at the publication boundary and preserve independent Mac and Linux readback. Check that a catalog rename uses the fresh setup decision from the channel guide and retains no old-plugin rehearsal.

**Affected paths at review time**

- [.github/workflows/release.yml](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/.github/workflows/release.yml)
- [tools/verify_public.sh](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/verify_public.sh)
- [tools/release_context.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tools/release_context.py)
- [tests/test_release_workflows.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_release_workflows.py)
- [tests/test_installer.py](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/tests/test_installer.py)
- [docs/release.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/release.md)
- [docs/install.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/install.md)
- [README.md](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/README.md)

## Acceptance criteria

[OpenSpec requirement](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#requirement-fix-r3-03-replace-old-package-execution-in-both-release-workflow-paths) · [Verification rules](../verification.md)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Local and public verification](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r3-03-local-and-public-verification) | the local candidate and a synthetic public mirror are each exercised on Linux and macOS | only the selected current asset bytes are installed, current latest and versioned URLs agree, both digests match and the public path launches no real client or Python |
| [Publication history changes](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r3-03-publication-history-changes) | a recorded prior tag, expected digest, latest identity or immutable flag drifts before promotion or retry | the promotion fixture still stops even though the installation rehearsal needs no older package |
| [Implementation cutover](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r3-03-implementation-cutover) | the candidate-only helper and its callers are reviewed together | both workflow paths, assertions, user commands and logs use fresh-install terminology, and no success depends on running an earlier version |
| [Ordinary release with no integrated ZIP](../../changes/qualify-fresh-release-assets/specs/fresh-release-qualification/spec.md#scenario-fix-r3-03-ordinary-release-with-no-integrated-zip) | the candidate explicitly excludes the integrated ZIP and includes no visualizer change | the current build, ordinary macOS, WebKit and integrated CI checks remain required and no old package, Mac ZIP qualification or live office session is added to installer rehearsal |

## Evidence to retain

Keep mock network and execution logs, workflow assertions and both-host mirror results. The trace must show zero old asset requests, no live publication and no claim that an upgrade was tested.
