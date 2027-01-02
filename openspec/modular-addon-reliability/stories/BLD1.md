# BLD1 · Load the intended Pixel Office builder unambiguously

[Story index](README.md#a07) · [A07 design](../../changes/verify-modular-release-assets/design.md) · [Tasks 1.1–1.2](../../changes/verify-modular-release-assets/tasks.md#1-bld1-load-the-intended-pixel-office-builder-unambiguously) · [Verification](../verification.md)

**P2** · Build · Base plan · Planned

Review entries · [M04](../findings.md#m04)

## Outcome

The canonical Pixel Office builder and its compatibility entry point must load the intended release module consistently and produce equivalent packages for the same inputs.

## Dependencies

- Requires — None.
- Direct dependents — [VIS1](VIS1.md), [V1](../verification.md).
- Earliest stage — 1.

## Work boundary

Choose an explicit module path or distinct module names. Retain the current wrapper entry point and any exports used by repository callers. Keep Pixel Office out of the Core payload and outside ordinary platform requirements.

**Affected paths at the reviewed revision**

[`addons/pixel-office/build.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/pixel-office/build.py) · [`tools/build_integrated_plugins.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/build_integrated_plugins.py) · [`tests/test_integrated_plugins.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_integrated_plugins.py)

## Acceptance criteria

Run direct and wrapper help with tools absent, present and later on PYTHONPATH. Compare package contents from the same binary fixture and assert that normal Core builds never depend on a native Mac build. Run native checks only for the integrated Mac deliverable or the existing relevant CI job.

[OpenSpec requirement](../../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md#requirement-bld1-load-the-intended-pixel-office-builder-unambiguously)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Import order](../../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md#scenario-bld1-import-order) | both entry points run help with the tools directory absent, present or later on PYTHONPATH | each resolves the intended builder and exits successfully without a circular import |
| [Package equivalence](../../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md#scenario-bld1-package-equivalence) | both entry points package the same fixture executable and release input | repository-consumed exports remain usable and package contents match |
| [Independent build](../../changes/verify-modular-release-assets/specs/modular-release-inventory/spec.md#scenario-bld1-independent-build) | ordinary Core artifacts are built without the integrated Mac deliverable | no native Mac build is required and Core contains no Pixel Office binary or recording hooks |

## Evidence to retain

Retain direct and wrapper invocation results, the repository caller inventory and matching package member lists from the same binary fixture.
