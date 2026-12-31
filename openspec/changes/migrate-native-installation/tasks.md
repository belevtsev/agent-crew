# C08 · Install and restore profiles with Go

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/native-installation/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C01](../add-outcome-scoring/proposal.md)

## 1. AC-08-01 Resolve the installation plan

[Story](../../evaluations-and-failure-prevention/stories/AC-08-01.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-01-resolve-the-installation-plan) · No earlier story in this change

- [ ] 1.1 Map existing targets, auto-detection, redirected homes, balanced defaults, Codex roles-only, replace, check, list, preview, bundle, version and help to a single validated plan.
- [ ] 1.2 Exercise option combinations against fake profiles and a test payload. Verify invalid targets, conflicting operations, linked managed destinations and ambiguous paths fail before writes.

## 2. AC-08-02 Preserve customized Codex TOML

[Story](../../evaluations-and-failure-prevention/stories/AC-08-02.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-02-preserve-customized-codex-toml) · After AC-08-01

- [ ] 2.1 Validate TOML before editing, locate the managed root fields, update only those values or insert them before tables, then parse and compare the resulting document.
- [ ] 2.2 Use golden files with quoted keys, dotted names, multiline strings, CRLF, custom profiles, unusual numeric spellings and duplicate or wrong-type fields. Check byte parity outside the intended ranges.

## 3. AC-08-03 Preserve customized Claude JSON

[Story](../../evaluations-and-failure-prevention/stories/AC-08-03.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-03-preserve-customized-claude-json) · After AC-08-01

- [ ] 3.1 Validate the complete document with duplicate-key detection. Patch only the managed JSON paths and planned rule file. Preserve unrelated whitespace, escapes, custom keys and number spellings.
- [ ] 3.2 Round-trip customized nested objects and large numbers. Inject duplicate escaped keys and malformed values. Compare before and after bytes in both profiles.

## 4. AC-08-04 Preview and check offline inputs

[Story](../../evaluations-and-failure-prevention/stories/AC-08-04.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-04-preview-and-check-offline-inputs) · After AC-08-02, AC-08-03

- [ ] 4.1 Validate payload version, digest, ownership, file modes and conflicts before staging. Implement dry-run, check and role listing with a read-only path and idempotent no-change handling.
- [ ] 4.2 Compare planned files to a subsequent fixture install. Reject an altered bundle and a conflicting user file. Verify unchanged settings create no transaction and previews leave the tree intact.

## 5. AC-08-05 Activate files and executable together

[Story](../../evaluations-and-failure-prevention/stories/AC-08-05.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-05-activate-files-and-executable-together) · After AC-08-04

- [ ] 5.1 Stage verified data and executable, save recoverable backups and existing modes, serialize competing installations, journal each activation step and retain the previous entry point until commit.
- [ ] 5.2 Fault the update after each staged replacement and receipt write, including a full disk. Repeat the same operation in a disposable home and verify one consistent version after recovery.

## 6. AC-08-06 Restore selected clients safely

[Story](../../evaluations-and-failure-prevention/stories/AC-08-06.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-06-restore-selected-clients-safely) · After AC-08-05

- [ ] 6.1 Read historical receipts, verify backups and current managed files, track executable references per client and restore the selected versions from local state. Preserve a runnable entry point for each remaining installation.
- [ ] 6.2 Test one-client and two-client restoration, a legacy receipt, missing backup, modified settings and rollback preview. Check that replace cannot override later edits.
