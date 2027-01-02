# DOC1 · Remove the unsafe uninstall instruction first

[Story index](README.md#a09) · [A09 design](../../changes/document-modular-installation/design.md) · [Tasks 1.1–1.2](../../changes/document-modular-installation/tasks.md#1-doc1-remove-the-unsafe-uninstall-instruction-first) · [Verification](../verification.md)

**P0** · Documentation · Base plan · Planned

Review entries · [R02](../findings.md#r02), [R53](../findings.md#r53)

## Outcome

Uninstall instructions must distinguish removal of installed components, retention of user data and deliberate per-project erasure.

## Dependencies

- Requires — None.
- Direct dependents — [DOC2](DOC2.md).
- Earliest stage — 1.

## Work boundary

Separate removing software, retaining receipts and deleting a project’s lessons. Explain local data, retention, backups, opt-in, disable and intentional erasure. Remove the blanket instruction to delete the state tree immediately.

**Affected paths at the reviewed revision**

[`docs/install.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/install.md) · [`docs/addons.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/docs/addons.md) · [`PRIVACY.md`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/PRIVACY.md)

## Acceptance criteria

Walk through removal after a clean install and after two updates. Inventory and preview each addon rollback for the original clients and profiles, then roll back Core. Repeated history may take several steps. Both leave the project database and other projects intact. A deliberate project erase is a separate, confirmed action while the Learning CLI is still available. Stop on conflict or an unfinished transaction.

[OpenSpec requirement](../../changes/document-modular-installation/specs/modular-installation-guidance/spec.md#requirement-doc1-remove-the-unsafe-uninstall-instruction-first)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Normal removal](../../changes/document-modular-installation/specs/modular-installation-guidance/spec.md#scenario-doc1-normal-removal) | a user follows the guide after a fresh install or two updates | the user inventories and previews each affected addon history, undoes it for its original clients and profiles, then removes Core without deleting the state tree or lesson database |
| [Unfinished removal](../../changes/document-modular-installation/specs/modular-installation-guidance/spec.md#scenario-doc1-unfinished-removal) | a conflict or interrupted transaction appears while following the guide | the user is directed to stop, keep backups and resolve the active operation before proceeding |
| [Project data](../../changes/document-modular-installation/specs/modular-installation-guidance/spec.md#scenario-doc1-project-data) | a user wants to disable learning, preserve records or intentionally erase one enrolled project | the privacy and uninstall guides explain local storage, retention, backups and distinct actions, with confirmed erasure while the CLI is available and other projects preserved |

## Evidence to retain

Keep the walkthrough inventories for a clean profile, a profile with two updates and an interrupted removal. Use synthetic lesson data.
