# C08 · Install and restore profiles with Go

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/native-installation/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C01](../add-outcome-scoring/proposal.md)

**Order of work** · After 1, work on 2, 3 and 7 in parallel. Finish all three before 4, then proceed to 5 and 6. The sections follow this order and keep the original story numbers.

## 1. AC-08-01 Resolve the installation plan

[Story](../../evaluations-and-failure-prevention/stories/AC-08-01.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-01-resolve-the-installation-plan) · No earlier story in this change

- [ ] 1.1 Resolve target detection, redirected homes, balanced defaults, roles-only, cli-only, replace, check, list, preview, bundle, version and help into planned actions. Use sample prior receipts and fixed input records, without a real payload, CLI preview or activation.
- [ ] 1.2 Compare planned operations for clean and standalone profiles with inferred and explicit Codex targets. Check refusal of conflicts and a required backup action on authorized replacement. Use expected records only. Actual preview, activation and restoration are checked in AC-08-04 through AC-08-06. Compare the Claude CLI-only plan with its expected records and refuse its invalid combinations.

## 2. AC-08-02 Preserve customized Codex TOML

[Story](../../evaluations-and-failure-prevention/stories/AC-08-02.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-02-preserve-customized-codex-toml) · After AC-08-01

- [ ] 2.1 Validate TOML before editing, locate the managed root fields, update only those values or insert them before tables, then parse and compare the resulting document.
- [ ] 2.2 Use golden files with quoted keys, dotted names, multiline strings, CRLF, custom profiles, unusual numeric spellings and duplicate or wrong-type fields. Check byte parity outside the intended ranges.

## 3. AC-08-03 Preserve customized Claude JSON

[Story](../../evaluations-and-failure-prevention/stories/AC-08-03.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-03-preserve-customized-claude-json) · After AC-08-01

- [ ] 3.1 Validate the complete document with duplicate-key detection. Patch only the managed JSON paths and planned rule file. Preserve unrelated whitespace, escapes, custom keys and number spellings.
- [ ] 3.2 Round-trip customized nested objects and large numbers. Inject duplicate escaped keys and malformed values. Compare before and after bytes in both profiles.

## 7. AC-08-07 Define the shared installation payload and catalog

[Story](../../evaluations-and-failure-prevention/stories/AC-08-07.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-07-define-the-shared-installation-payload-and-catalog) · After AC-08-01

- [ ] 7.1 Define a versioned manifest with release, client, profile, paths, digests, modes, role assignments, managed skill metadata and the allowed path patterns and file kinds. Provide a standalone reader, representative embedded fixtures and independently authored expected records and errors.
- [ ] 7.2 Compare only the reader output against those expected records for both clients, both profiles and all 14 roles. Remove or duplicate entries and vary digest, mode and schema. Add a member outside the allowed paths and one of a disallowed kind, each with a correct digest and mode. Run without preview, installation, doctor or final package assembly.

## 4. AC-08-04 Preview and check offline inputs

[Story](../../evaluations-and-failure-prevention/stories/AC-08-04.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-04-preview-and-check-offline-inputs) · After AC-08-02, AC-08-03, AC-08-07

- [ ] 4.1 Consume the shared payload and catalog defined in AC-08-07. Validate version, digest, ownership, modes and conflicts before staging. Implement dry-run, check and role listing without writes or needless transactions.
- [ ] 4.2 Run the actual preview, check and role listing against the AC-08-07 fixture for both clients and profiles. Compare output with the expected records and AC-08-01 plan. Test implicit and explicit migration, conflicts, malformed catalogs and an altered bundle. Confirm no writes, downloads or new receipt on the read-only path.

## 5. AC-08-05 Activate files and executable together

[Story](../../evaluations-and-failure-prevention/stories/AC-08-05.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-05-activate-files-and-executable-together) · After AC-08-04

- [ ] 5.1 Stage verified data and executable, save recoverable backups and existing modes, serialize competing installations, journal each activation step and retain the previous entry point until commit.
- [ ] 5.2 Fault each staged replacement and receipt write. Verify recovery after failure, including a full disk. Compare activation against the approved preview, test backup before managed retirement and repeat an unchanged installation to confirm no extra receipt.

## 6. AC-08-06 Restore selected clients safely

[Story](../../evaluations-and-failure-prevention/stories/AC-08-06.md) · [Scenarios](specs/native-installation/spec.md#requirement-ac-08-06-restore-selected-clients-safely) · After AC-08-05

- [ ] 6.1 Read the immediate pinned predecessor’s receipts, verify backups and current managed files, track executable references per client and restore the selected versions from local state. Preserve a runnable entry point for each remaining installation.
- [ ] 6.2 Test single-client and combined recovery, predecessor receipts, missing and damaged backups, preview, an edited skill and an edited role with and without replace, and each of `config.toml`, `settings.json` and the Claude delegation rule edited with replace selected. Migrate a standalone Codex profile to roles-only and restore the exact original, including an edited managed file backed up under replace. Verify later edits remain protected. Roll back a Claude CLI-only setup while Codex still uses the CLI.
