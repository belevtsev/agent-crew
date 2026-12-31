# C08 · Install and restore profiles with Go

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/native-installation/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C01](../add-outcome-scoring/proposal.md)

**Order of work** · After 1, work on 2, 3 and 7 in parallel. Finish all three before 4, then proceed to 5 and 6. The numbers preserve the original story IDs.

## 1. AC-08-01 Resolve the installation plan

[Story](../../evaluations-and-failure-prevention/stories/AC-08-01.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-01-resolve-the-installation-plan) · No earlier story in this change

- [ ] 1.1 Map target selection, redirected homes, balanced defaults, roles-only, replace, check, list, preview, bundle, version and help into one plan. For roles-only, distinguish clean setup from retiring files tracked in the selected standalone receipt.
- [ ] 1.2 Compare implicit and explicit Codex targets in clean and standalone profiles. Preview only managed removals, reject conflicting options or modified managed files without explicit replacement and preserve personal files, unrelated settings and Claude. Rehearse actual restoration in AC-08-06.

## 2. AC-08-02 Preserve customized Codex TOML

[Story](../../evaluations-and-failure-prevention/stories/AC-08-02.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-02-preserve-customized-codex-toml) · After AC-08-01

- [ ] 2.1 Validate TOML before editing, locate the managed root fields, update only those values or insert them before tables, then parse and compare the resulting document.
- [ ] 2.2 Use golden files with quoted keys, dotted names, multiline strings, CRLF, custom profiles, unusual numeric spellings and duplicate or wrong-type fields. Check byte parity outside the intended ranges.

## 3. AC-08-03 Preserve customized Claude JSON

[Story](../../evaluations-and-failure-prevention/stories/AC-08-03.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-03-preserve-customized-claude-json) · After AC-08-01

- [ ] 3.1 Validate the complete document with duplicate-key detection. Patch only the managed JSON paths and planned rule file. Preserve unrelated whitespace, escapes, custom keys and number spellings.
- [ ] 3.2 Round-trip customized nested objects and large numbers. Inject duplicate escaped keys and malformed values. Compare before and after bytes in both profiles.

## 4. AC-08-04 Preview and check offline inputs

[Story](../../evaluations-and-failure-prevention/stories/AC-08-04.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-04-preview-and-check-offline-inputs) · After AC-08-02, AC-08-03, AC-08-07

- [ ] 4.1 Consume the shared payload and catalog defined in AC-08-07. Validate version, digest, ownership, modes and conflicts before staging. Implement dry-run, check and role listing without writes or needless transactions.
- [ ] 4.2 Compare preview with the resulting plan for a clean profile and standalone migration. Reject a catalog mismatch, altered bundle or conflicting user file. Verify no changes on an unchanged install and no writes on preview.

## 5. AC-08-05 Activate files and executable together

[Story](../../evaluations-and-failure-prevention/stories/AC-08-05.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-05-activate-files-and-executable-together) · After AC-08-04

- [ ] 5.1 Stage verified data and executable, save recoverable backups and existing modes, serialize competing installations, journal each activation step and retain the previous entry point until commit.
- [ ] 5.2 Fault the update after each staged replacement and receipt write, including a full disk. Repeat the same operation in a disposable home and verify one consistent version after recovery.

## 6. AC-08-06 Restore selected clients safely

[Story](../../evaluations-and-failure-prevention/stories/AC-08-06.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-06-restore-selected-clients-safely) · After AC-08-05

- [ ] 6.1 Read historical receipts, verify backups and current managed files, track executable references per client and restore the selected versions from local state. Preserve a runnable entry point for each remaining installation.
- [ ] 6.2 Test single-client and combined recovery, legacy receipts, missing backups, modified settings and preview. Migrate a standalone Codex profile to roles-only and restore the exact original, including an edited managed file backed up under replace. Verify later edits remain protected.

## 7. AC-08-07 Define the shared installation payload and catalog

[Story](../../evaluations-and-failure-prevention/stories/AC-08-07.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-07-define-the-shared-installation-payload-and-catalog) · After AC-08-01

- [ ] 7.1 Define a versioned, data-only manifest covering release, client, profile, path, digest, mode, role assignments and managed skill metadata. Provide a shared reader and deterministic embedded fixture independent of release assembly.
- [ ] 7.2 Compare the catalog and preview for both clients and profiles with a known fixture covering all 14 roles. Remove an entry, duplicate a destination and change a digest, mode or schema. Require a bounded error before writes or a healthy diagnosis.
