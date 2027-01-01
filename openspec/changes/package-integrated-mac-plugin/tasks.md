# C12M · Deliver a prebuilt integrated Mac plugin

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/integrated-mac-plugin/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C07](../govern-lesson-reuse/proposal.md), [C08](../migrate-native-installation/proposal.md), [C09](../provide-offline-diagnostics/proposal.md), [C10](../port-evaluation-workflows/proposal.md), [C11](../remove-bundled-python-runtime/proposal.md)

**Conditional work** · This change is required only for a native release whose reviewed scope includes the integrated Apple silicon Mac plugin. Start after [AC-12-02](../../evaluations-and-failure-prevention/stories/AC-12-02.md), [AC-12-04](../../evaluations-and-failure-prevention/stories/AC-12-04.md), [AC-12-05](../../evaluations-and-failure-prevention/stories/AC-12-05.md). Keep the original story and task IDs for traceability. Core delivery can finish with these tasks still open.

## 8. AC-12-08 Deliver a prebuilt integrated Mac plugin

[Story](../../evaluations-and-failure-prevention/stories/AC-12-08.md) · [Scenarios](specs/integrated-mac-plugin/spec.md#requirement-ac-12-08-deliver-a-prebuilt-integrated-mac-plugin) · After AC-12-02, AC-12-04, AC-12-05

- [ ] 8.1 Stage a deterministic Apple silicon marketplace archive for both clients. Include reviewed client metadata, roles or the matching Codex roles-only companion, office viewer assets, the existing office helper and the verified Darwin arm64 CLI. Record target, version, size, modes and digests independently of publication.
- [ ] 8.2 Rebuild twice. In disposable Mac profiles install on each client and both together without Python, Go or a checkout. Check hooks, roles, independent settings, bad artifacts, upgrade and rollback. Rehearse kept recordings, both continuing and paused until Resume, then chosen deletion with pending and confirmed cleanup, and interruption. Use synthetic recordings, with no inference or publication. Run every step that turns on recording in a separate macOS test account or on a clean CI runner, as the [recording runner rule](../../evaluations-and-failure-prevention/delivery.md#verification) requires. Repeat the start of the hooks, MCP and the CLI from a quarantined copy, before and after the documented step. If the runner does not enforce the attribute, report this check as unverified.
