# DOC3 · Remove stale Archify instructions and protect existing diagrams

[Story index](README.md#a09) · [A09 design](../../changes/document-modular-installation/design.md) · [Tasks 3.1–3.2](../../changes/document-modular-installation/tasks.md#3-doc3-remove-stale-archify-instructions-and-protect-existing-diagrams) · [Verification](../verification.md)

**P2** · Documentation · Base plan · Planned

Review entries · [L02](../findings.md#l02), [R14](../findings.md#r14), [R21](../findings.md#r21), [R49](../findings.md#r49), [R50](../findings.md#r50), [R54](../findings.md#r54)

## Outcome

Current role descriptions, documentation and planning references must describe Mermaid as the default and Archify as optional while preserving editable sources.

## Dependencies

- Requires — [INS5](INS5.md).
- Direct dependents — [V1](../verification.md).
- Earliest stage — 3.

## Work boundary

Align current guidance and the role description with Mermaid by default and optional Archify. Update the five active path references or annotate historical material explicitly. If the existing retirement notice runs, point to the optional addon. Preserve the existing diagram-writer fallback.

**Affected paths at the reviewed revision**

[`README.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/README.md) · [`docs/install.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/install.md) · [`docs/tools.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/tools.md) · [`docs/roles.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/roles.md) · [`roles/catalog.toml`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/roles/catalog.toml) · [`openspec/`](https://github.com/belevtsev/agent-crew/tree/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/openspec)

## Acceptance criteria

Check generated and source text for stale paths with and without a trailing slash. Confirm five specification locations were reviewed. An existing `.archify.json` stays intact when rendering is unavailable. No new legacy installer or migration is required. Record the justification for any changed role or skill wording.

[OpenSpec requirement](../../changes/document-modular-installation/specs/modular-installation-guidance/spec.md#requirement-doc3-remove-stale-archify-instructions-and-protect-existing-diagrams)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Current guidance](../../changes/document-modular-installation/specs/modular-installation-guidance/spec.md#scenario-doc3-current-guidance) | a reader compares the catalog, guides, generated text and any existing retirement notice | each current instruction describes the optional renderer consistently and any historical statement is clearly scoped to its release |
| [Path inventory](../../changes/document-modular-installation/specs/modular-installation-guidance/spec.md#scenario-doc3-path-inventory) | a maintainer searches for the retired directory with and without its trailing slash | all five cited OpenSpec locations are accounted for and current references point to the addon without adding legacy migration work |
| [Existing source](../../changes/document-modular-installation/specs/modular-installation-guidance/spec.md#scenario-doc3-existing-source) | an editable Archify source already exists and rendering is unavailable | the source stays intact, the user receives an editable draft with the unmet prerequisite and visual checks remain unverified |

## Evidence to retain

Retain the path inventory, disposition of each historical reference, source-draft example and rationale for every role or skill text edit.
