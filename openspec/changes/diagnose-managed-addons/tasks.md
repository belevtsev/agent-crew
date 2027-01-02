# A05 · Report actual addon health offline

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/installed-addon-diagnostics/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

Base work. Native integrated checks apply only when the release offers Visualisation. Each pair covers the change and the evidence needed before marking the story complete.

## 1. DX1 Check installed addons against their receipts

[DX1](../../modular-addon-reliability/stories/DX1.md) · [Acceptance](specs/installed-addon-diagnostics/spec.md#requirement-dx1-check-installed-addons-against-their-receipts) · P1 · Diagnostics · Requires [INS1](../../modular-addon-reliability/stories/INS1.md), [INS5](../../modular-addon-reliability/stories/INS5.md)

- [ ] 1.1 Pass the normalized state location, shared data root and selected profiles to offline diagnostics. Compare the union of installed data and active receipts. Check recorded files, modes, expected manifest and companion rows. Distinguish a version mismatch from missing or damaged data.
- [ ] 1.2 Retain the synthetic state and data inventories, client selections, diagnostic codes and a no-process and no-write check.

## 2. DX2 Keep offline diagnostics useful when one addon is unreadable

[DX2](../../modular-addon-reliability/stories/DX2.md) · [Acceptance](specs/installed-addon-diagnostics/spec.md#requirement-dx2-keep-offline-diagnostics-useful-when-one-addon-is-unreadable) · P1 · Diagnostics · Requires [INS1](../../modular-addon-reliability/stories/INS1.md)

- [ ] 2.1 Use the same path rules in install, list, check and doctor. Distinguish relative paths from invalid absolute paths. Handle parse and directory errors per addon. Report safe, bounded labels, skip incidental desktop metadata and continue checking other addons.
- [ ] 2.2 Retain alias and Linux fixtures, an ordered diagnostic transcript and per-addon status before and after the unreadable entry.

## 3. DX3 Distinguish plugin management from archive installation

[DX3](../../modular-addon-reliability/stories/DX3.md) · [Acceptance](specs/installed-addon-diagnostics/spec.md#requirement-dx3-distinguish-plugin-management-from-archive-installation) · P2 · Diagnostics · Requires None

- [ ] 3.1 Show public addon names with supported targets and platforms. Read the integrated plugin’s local receipt separately from archive receipts. Report plugin-managed or unknown when the native state cannot be established offline. Distinguish installed software from recording or project enrollment.
- [ ] 3.2 Retain the offline catalog output for empty, archive-only, plugin-managed and unavailable fixtures.

## 4. DX4 Package declared doctor commands and normalize errors

[DX4](../../modular-addon-reliability/stories/DX4.md) · [Acceptance](specs/installed-addon-diagnostics/spec.md#requirement-dx4-package-declared-doctor-commands-and-normalize-errors) · P2 · Build and diagnostics · Requires None

- [ ] 4.1 Require each declared archive doctor command to be in the final payload. Reject an unsupported command at build time. Give standalone Archify an explicit unreadable-runtime error and consistent exit codes.
- [ ] 4.2 Retain the final member list, build rejection and exit-code matrix for standalone and offline diagnostic modes.
