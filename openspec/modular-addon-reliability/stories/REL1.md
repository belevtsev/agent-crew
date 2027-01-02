# REL1 · Make release inventory explicit and complete

[Story index](README.md#a07) · [A07 design](../../changes/verify-modular-release-assets/design.md) · [Tasks 3.1–3.2](../../changes/verify-modular-release-assets/tasks.md#3-rel1-make-release-inventory-explicit-and-complete) · [Verification](../verification.md)

**P1** · Release · Base plan · Planned

Review entries · [R25](../findings.md#r25), [R26](../findings.md#r26)

## Outcome

Release validation must derive the required inventory from the reviewed catalog and compare exact artifact names and nonempty digests throughout publication.

## Dependencies

- Requires — None.
- Direct dependents — [REL2](REL2.md), [VIS1](VIS1.md).
- Earliest stage — 1.

## Work boundary

Derive the expected archives from the reviewed addon catalog independently of the files found on disk. Compare the exact set and nonempty digests from build through draft, promotion checks and public verification. Keep predecessor validation separate.

**Affected paths at the reviewed revision**

[`tools/build.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/build.py) · [`.github/workflows/release.yml`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/.github/workflows/release.yml) · [`tools/release_context.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/release_context.py) · [`tools/verify_public.sh`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/verify_public.sh) · [`tests/test_release_workflows.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_release_workflows.py)

## Acceptance criteria

The base release needs install.sh, Core, Archify and Learning. VIS1 adds the exact integrated Mac artifact only to a release offering Visualisation. The ordinary plugin ZIP remains distinct. A missing archive, absent digest or unexpected entry blocks readiness. Zero addon archives are valid only for a declared empty archive catalog. Test legitimate two-asset and multi-asset predecessors.

[OpenSpec requirement](../../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md#requirement-rel1-make-release-inventory-explicit-and-complete)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Current catalog](../../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md#scenario-rel1-current-catalog) | the reviewed catalog declares Archify and Learning archives | the base candidate contains install.sh, the Core bundle and both declared archives and is checked against the same inventory at each stage |
| [Missing or additional asset](../../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md#scenario-rel1-missing-or-additional-asset) | an expected file or digest is absent or an unexpected entry appears | readiness fails before promotion, even if a scan of the produced directory would otherwise report a complete set |
| [Empty catalog](../../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md#scenario-rel1-empty-catalog) | a fixture deliberately declares zero archive addons or a nonempty declaration yields zero files | only the declared empty case can qualify without archive addons |
| [Independent channels](../../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md#scenario-rel1-independent-channels) | a valid two-asset or multi-asset predecessor and a candidate with or without optional Visualisation are checked | predecessor pins remain distinct from the candidate inventory and only the Visualisation offering needs the matching integrated Mac package |

## Evidence to retain

Retain the reviewed inventory, fixture files and comparison results for candidate, predecessor, draft and public-readback cases.
