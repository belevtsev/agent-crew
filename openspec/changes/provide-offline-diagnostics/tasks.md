# C09 · Diagnose a machine before installation

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/offline-diagnostics/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C08](../migrate-native-installation/proposal.md)

## 1. AC-09-01 Run the downloaded doctor offline

[Story](../../evaluations-and-failure-prevention/stories/AC-09-01.md) · [Scenarios](specs/offline-diagnostics/spec.md#requirement-ac-09-01-run-the-downloaded-doctor-offline) · No earlier story in this change

- [ ] 1.1 Use the [shared catalog reader](../../evaluations-and-failure-prevention/stories/AC-08-07.md) and its embedded fixture for standalone doctor. Support explicit targets, auto-detection, redirected homes and balanced checks independently of installer state or the final platform packages.
- [ ] 1.2 Run the actual doctor on both clients and profiles using the AC-08-07 fixtures. Compare the observed expectations and findings with independent reference records. Exercise missing and malformed catalog data in an empty disposable home, with a read-only state path, no archive, no Python, denied network and client traps.

## 2. AC-09-02 Preserve profile findings and exit codes

[Story](../../evaluations-and-failure-prevention/stories/AC-09-02.md) · [Scenarios](specs/offline-diagnostics/spec.md#requirement-ac-09-02-preserve-profile-findings-and-exit-codes) · After AC-09-01

- [ ] 2.1 Map existing finding codes and balanced overrides. Check malformed settings, role assignments, Claude rules, skill names and legacy settings. Respect managed links, linked user metadata, size limits and case-sensitive roots.
- [ ] 2.2 Replay clean and broken fixtures in redirected homes, including duplicate declarations and unreadable profiles. Compare exit codes, finding identity and omissions of sensitive data.

## 3. AC-09-03 Keep native MCP probes explicit

[Story](../../evaluations-and-failure-prevention/stories/AC-09-03.md) · [Scenarios](specs/offline-diagnostics/spec.md#requirement-ac-09-03-keep-native-mcp-probes-explicit) · After AC-09-02

- [ ] 3.1 Permit probes only with explicit doctor and probe flags. Use disposable working directories, skip invalid profiles, constrain each client to 20 seconds and terminate its process group. Strip raw responses, URLs, secrets and unfamiliar names.
- [ ] 3.2 Stub success, pending authentication, timeout, unknown server, malformed profile and a child process. Check redaction, cleanup and absence of login, repair and inference calls.

## 4. AC-09-04 Handle the shell launcher without downloads

[Story](../../evaluations-and-failure-prevention/stories/AC-09-04.md) · [Scenarios](specs/offline-diagnostics/spec.md#requirement-ac-09-04-handle-the-shell-launcher-without-downloads) · After AC-09-01

- [ ] 4.1 Dispatch diagnostic operations before any download path. Verify and use a compatible local executable. Without one, run the embedded doctor, which stays until [AC-12-03](../../evaluations-and-failure-prevention/stories/AC-12-03.md) removes it. Prepare the message that names the native file to obtain and check it only on a fixture launcher without the embedded doctor. Cover saved and inline shell forms.
- [ ] 4.2 Run both forms of the current launcher and of the fixture launcher with a verified, missing and mismatched executable and a download trap. Assert that each propagates the native exit code, or otherwise returns the embedded findings or the local remedy.
