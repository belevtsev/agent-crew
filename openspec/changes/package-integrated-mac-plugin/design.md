# C12M · Deliver a prebuilt integrated Mac plugin

[Proposal](proposal.md) · [Release selection](../package-native-releases/design.md#conditional-mac-release-dependency) · [Checklist](tasks.md)

## Context

This change is required only for a native release whose reviewed scope includes the integrated Apple silicon Mac plugin. Every release still needs the full Validate run on its commit, including the webkit job and the integrated plugin build checks. Only the integrated ZIP, its qualification and its readback are conditional.

## Goals / Non-Goals

Qualify the integrated ZIP independently. Keep the normal macOS CLI, portable marketplace and lightweight directory contracts unchanged.

## Decisions

[AC-12-08](../../evaluations-and-failure-prevention/stories/AC-12-08.md) follows the standalone native build and ordinary client package checks. Verify the [integration contract](https://github.com/belevtsev/agent-crew/blob/cc81f9767a45c0f4ff8867341b30617a932ab5ff/tests/test_integrated_plugins.py#L159-L220) against the intended implementation revision. Merged main supplies the office components. They are a prerequisite for this archive, and this plan does not deliver them.

Stage `agent-crew-integrated-macos-arm64.zip` from reviewed release inputs. Within each plugin only `bin/agent-crew` and `bin/crew` have executable mode 0755. Keep ordinary assets at 0644. Pin each path, version and digest, including the viewer and hook configuration. Use relocatable plugin-root paths. Verify the CLI matches the standalone build, and route office hook and MCP traffic exclusively to the office helper. Preserve the ordinary package and lightweight Claude mode rules.

Use the local staged archive and role assets for AC-12-08. Require native evidence for clean installations, relocation, controls, upgrade, interruption and rollback on Apple silicon without Python or a Go toolchain. Checks that turn on office recording need the [recording runner](../../evaluations-and-failure-prevention/delivery.md#verification), not `tools/disposable.sh`. Also check a quarantined copy, as the [C12 decisions](../package-native-releases/design.md#decisions) describe. AC-12-06 pins the completed artifact. AC-12-07 downloads it from the staged mirror and repeats the checks. Actual publication stays behind C15.

For an upgrade or rollback, follow the [reference replacement procedure](https://github.com/belevtsev/agent-crew/blob/cc81f9767a45c0f4ff8867341b30617a932ab5ff/docs/install.md#L239-L279). Verify the replacement first and retain the prior marketplace and role inputs. The owner may keep each affected client’s recordings or delete them. Keeping them is what happens without an answer. Replacement then proceeds, and recording either continues or stays paused until the owner chooses Resume. Explain that turning off recording deletes that client’s recordings and removes its scheduled cleanup job. Only when the owner chooses deletion, require confirmation for that client and verified cleanup before replacement. Pending or [unconfirmed cleanup](https://github.com/belevtsev/agent-crew/blob/cc81f9767a45c0f4ff8867341b30617a932ab5ff/docs/visualizer.md#L53-L62) stops that replacement. Keep the old plugin available for cleanup. Restore matching Codex roles before removing the current marketplace on rollback. Never turn on recording that was off or resume paused recording without the owner’s choice. Leave project learning consent unchanged.

## Risks / Trade-offs

Do not claim support if the reference components, matching release bytes or native qualification are missing. Once selected, the channel cannot be silently dropped to clear an interrupted or failed release.

## Migration Plan

Qualify the local artifact after the ordinary CLI and client checks. Pass its measurements to the selected release inventory and repeat the integration checks on the bytes read back from the mirror. C15 rechecks the selected scope and candidate before promotion.

## Exit evidence

Preserve the exact target, ZIP digest, verified member modes, independent client results and recovery outcomes. Skipping the channel for a core release leaves this story pending until its own evidence passes.
