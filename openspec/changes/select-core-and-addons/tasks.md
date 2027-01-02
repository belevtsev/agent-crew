# A01 · Select Core and addons by client

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/addon-selection/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

Base work. Native integrated checks apply only when the release offers Visualisation. Each pair covers the change and the evidence needed before marking the story complete.

## 1. INS1 Validate receipts and bind managed paths to profiles

[INS1](../../modular-addon-reliability/stories/INS1.md) · [Acceptance](specs/addon-selection/spec.md#requirement-ins1-validate-receipts-and-bind-managed-paths-to-profiles) · P0 · Installer · Requires None

- [ ] 1.1 Use one receipt reader for check, preview, install, rollback and recovery. Record the client, resolved profile root, shared data root and managed files. Keep a single owner for shared runtime files.
- [ ] 1.2 Retain before and after inventories, resolved profile labels, selected owners and the read-only result for every receipt fixture.

## 2. INS2 Honor the clients named for rollback

[INS2](../../modular-addon-reliability/stories/INS2.md) · [Acceptance](specs/addon-selection/spec.md#requirement-ins2-honor-the-clients-named-for-rollback) · P0 · Installer · Requires [INS1](../../modular-addon-reliability/stories/INS1.md)

- [ ] 2.1 Compute affected clients from actual additions, replacements and retirements on the before and after receipts. A carried-forward client entry alone does not make that client part of the change. Keep the head transaction indivisible.
- [ ] 2.2 Compare the requested and affected clients with each profile inventory, addon head and remaining shared runtime after each undo.

## 3. INS5 Select Core with the target and add each requested capability

[INS5](../../modular-addon-reliability/stories/INS5.md) · [Acceptance](specs/addon-selection/spec.md#requirement-ins5-select-core-with-the-target-and-add-each-requested-capability) · P0 · Installer · Requires [INS1](../../modular-addon-reliability/stories/INS1.md)

- [ ] 3.1 Resolve `--target NAME` to Core for the named client. Collect each `--addon NAME` without dropping earlier choices. Normalize `visualisation` to `pixel-office` and `self-improving` to `learning` before validation, deduplication and receipt lookup. Keep `archify` optional. Choose the right Core provider for each client, independent of bundle source. No normal command needs `--roles-only`. Plan changes only to Core and explicitly named addons. Carry forward the installed provider and receipts of omitted addons. Never interpret omission as removal.
- [ ] 3.2 Record the normalized selection, client-specific plan, before and after inventories, and absence of enrollment writes for CLI1 through CLI4.
