# C12M · Deliver a prebuilt integrated Mac plugin

[Proposal](proposal.md) · [Release selection](../package-native-releases/design.md#conditional-mac-release-dependency) · [Checklist](tasks.md)

## Context

This change is required only for a native release whose reviewed scope includes the integrated Apple silicon Mac plugin. Ordinary releases do not need the office source, an office build or evidence specific to that archive.

## Goals / Non-Goals

Qualify the integrated ZIP independently. Keep the normal macOS CLI, portable marketplace and lightweight directory contracts unchanged.

## Decisions

[AC-12-08](../../evaluations-and-failure-prevention/stories/AC-12-08.md) follows the standalone native build and ordinary client package checks. Verify the [integration contract](https://github.com/belevtsev/agent-crew/blob/8db22b1e13923ad57c7df786001a0ac4a8bf52e0/tests/test_integrated_plugins.py#L158-L201) against the intended implementation revision. The reference branch supplies the office components. They are a prerequisite for this archive and are outside the planning PR.

Stage `agent-crew-integrated-macos-arm64.zip` from reviewed release inputs. Within each plugin only `bin/agent-crew` and `bin/crew` have executable mode 0755. Keep ordinary assets at 0644. Pin each path, version and digest, including the viewer and hook configuration. Use relocatable plugin-root paths. Verify the CLI matches the standalone build, and route office hook and MCP traffic exclusively to the office helper. Preserve the ordinary package and lightweight Claude mode rules.

Use the local staged archive and role assets for AC-12-08. Require native evidence for clean installations, relocation, controls, upgrade, interruption and rollback on Apple silicon without Python or a Go toolchain. AC-12-06 pins the completed artifact. AC-12-07 downloads it from the staged mirror and repeats the checks. Actual publication stays behind C15.

For an upgrade or rollback, follow the [reference replacement procedure](https://github.com/belevtsev/agent-crew/blob/8db22b1e13923ad57c7df786001a0ac4a8bf52e0/docs/install.md#L239-L253). Verify the replacement first and retain the prior marketplace and role inputs. Explain that turning off recording deletes that client’s recordings and removes its scheduled cleanup job. Require a separate owner decision for each affected client. Refusal, silence or [unconfirmed cleanup](https://github.com/belevtsev/agent-crew/blob/8db22b1e13923ad57c7df786001a0ac4a8bf52e0/docs/visualizer.md#L51-L61) stops replacement. Keep the old plugin available for cleanup. Restore matching Codex roles before removing the current marketplace on rollback. Leave recording off and project learning consent unchanged.

## Risks / Trade-offs

Do not claim support if the reference components, matching release bytes or native qualification are missing. Once selected, the channel cannot be silently dropped to clear an interrupted or failed release.

## Migration Plan

Qualify the local artifact after the ordinary CLI and client checks. Pass its measurements to the selected release inventory and repeat the integration checks on the bytes read back from the mirror. C15 rechecks the selected scope and candidate before promotion.

## Exit evidence

Preserve the exact target, ZIP digest, verified member modes, independent client results and recovery outcomes. Skipping the channel for a core release leaves this story pending until its own evidence passes.
