# A09 · Explain installation, removal and optional rendering

[Proposal](proposal.md) · [Design](design.md) · [Requirements](specs/modular-installation-guidance/spec.md) · [Tasks](tasks.md) · [Roadmap](../../modular-addon-reliability/README.md)

Base work. Native integrated checks apply only when the release offers Visualisation. Each pair covers the change and the evidence needed before marking the story complete.

## 1. DOC1 Remove the unsafe uninstall instruction first

[DOC1](../../modular-addon-reliability/stories/DOC1.md) · [Acceptance](specs/modular-installation-guidance/spec.md#requirement-doc1-remove-the-unsafe-uninstall-instruction-first) · P0 · Documentation · Requires None

- [ ] 1.1 Separate removing software, retaining receipts and deleting a project’s lessons. Explain local data, retention, backups, opt-in, disable and intentional erasure. Remove the blanket instruction to delete the state tree immediately.
- [ ] 1.2 Keep the walkthrough inventories for a clean profile, a profile with two updates and an interrupted removal. Use synthetic lesson data.

## 2. DOC2 Publish commands that match each installation mode

[DOC2](../../modular-addon-reliability/stories/DOC2.md) · [Acceptance](specs/modular-installation-guidance/spec.md#requirement-doc2-publish-commands-that-match-each-installation-mode) · P1 · Documentation · Requires [DOC1](../../modular-addon-reliability/stories/DOC1.md), [INS7](../../modular-addon-reliability/stories/INS7.md)

- [ ] 2.1 Lead with the three fresh-install commands and the CLI4 update example. Explain that omitted addons stay installed and require explicit removal. Show the public names in help, `--list-addons`, diagnostics, generated guides and skill instructions. Document the supported targets, Apple silicon requirement, matching local bundles, explicit opt-ins, roles-only advanced mode, checks and rollback scope. Label a feature unavailable when its package is absent.
- [ ] 2.2 Retain the generated instructions and the observed installation inventory for each example using disposable profiles and local or simulated remote assets.

## 3. DOC3 Remove stale Archify instructions and protect existing diagrams

[DOC3](../../modular-addon-reliability/stories/DOC3.md) · [Acceptance](specs/modular-installation-guidance/spec.md#requirement-doc3-remove-stale-archify-instructions-and-protect-existing-diagrams) · P2 · Documentation · Requires [INS5](../../modular-addon-reliability/stories/INS5.md)

- [ ] 3.1 Align current guidance and the role description with Mermaid by default and optional Archify. Update the five active path references or annotate historical material explicitly. If the existing retirement notice runs, point to the optional addon. Preserve the existing diagram-writer fallback.
- [ ] 3.2 Retain the path inventory, disposition of each historical reference, source-draft example and rationale for every role or skill text edit.
