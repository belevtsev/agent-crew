# VIS1 · Deliver the optional Apple silicon package with its release

[Story index](README.md#a08) · [A08 design](../../changes/deliver-optional-visualisation/design.md) · [Tasks 1.1–1.2](../../changes/deliver-optional-visualisation/tasks.md#1-vis1-deliver-the-optional-apple-silicon-package-with-its-release) · [Verification](../verification.md)

**P1** · Build and release · Visualisation only · Planned

Review entries · [L01](../findings.md#l01) · [CLI cases](../README.md#installer-contract) · CLI2, CLI3

## Outcome

A release offering Visualisation must provide a matching prebuilt Apple silicon package and checksum while ordinary Core and archive delivery remain independent.

## Dependencies

- Requires — [BLD1](BLD1.md), [REL1](REL1.md).
- Direct dependents — [VIS2](VIS2.md).
- Earliest stage — 2.

## Work boundary

Produce the integrated Mac ZIP and its checksum from the same revision as Core. Publish it as an optional, versioned artifact when Visualisation is offered. Support the matching local file for offline installs. The release catalog must distinguish this plugin from archive addons and the ordinary plugin ZIP. Keep Go and other build tools on the build host.

**Affected paths at the reviewed revision**

[`addons/pixel-office/build.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/addons/pixel-office/build.py) · [`tools/build_integrated_plugins.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/build_integrated_plugins.py) · [`.github/workflows/release.yml`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/.github/workflows/release.yml) · [`tools/release_context.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/release_context.py) · [`tools/verify_public.sh`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tools/verify_public.sh) · [`tests/test_release_workflows.py`](https://github.com/belevtsev/agent-crew/blob/fcf7db6aff32a9cbdb798d385cf1118ce96e66ef/tests/test_release_workflows.py)

## Acceptance criteria

A release offering Visualisation includes its exact package, checksum, compatibility data, draft readback and public verification. Missing or mismatched files block that offering. A base-only release passes without the Mac artifact. CLI1 and Self-improving alone never fetch it. Test complete and partial drafts offline. No user-side build is required.

[OpenSpec requirement](../../changes/deliver-optional-visualisation/specs/visualisation-installation/spec.md#requirement-vis1-deliver-the-optional-apple-silicon-package-with-its-release)

| Scenario | When | Expected result |
| --- | --- | --- |
| [Visualisation available](../../changes/deliver-optional-visualisation/specs/visualisation-installation/spec.md#scenario-vis1-visualisation-available) | a release advertises Visualisation | the integrated Mac ZIP, compatibility data and checksum match the reviewed Core revision and pass draft and public inventory checks |
| [Incomplete artifact](../../changes/deliver-optional-visualisation/specs/visualisation-installation/spec.md#scenario-vis1-incomplete-artifact) | a required Mac package is absent, from another revision or has a mismatched digest | the Visualisation offering cannot qualify, and the ordinary plugin ZIP cannot stand in for the integrated package |
| [Independent base](../../changes/deliver-optional-visualisation/specs/visualisation-installation/spec.md#scenario-vis1-independent-base) | a base-only release, CLI1 installation or independent Self-improving installation runs | no integrated Mac artifact is required or downloaded and no Mac build tools are required on the user machine |
| [Local source](../../changes/deliver-optional-visualisation/specs/visualisation-installation/spec.md#scenario-vis1-local-source) | a supported user selects the matching local integrated package | the same client and version checks apply as for the downloaded artifact and the user need not compile it |

## Evidence to retain

Retain the source revision, package identity, supported client matrix and offline complete, partial and missing-artifact publication rehearsals.
