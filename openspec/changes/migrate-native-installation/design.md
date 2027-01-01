# C08 · Install and restore profiles with Go

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Use `installer/install.sh.in`, `installer/merge_settings.py` and `docs/install.md` as compatibility references. Preserve the immediate pinned predecessor’s receipts and existing client choices.

## Goals / Non-Goals

Install, preview, check and restore a matching executable and client files without a Python dependency. Keep the installer independent of client logins. Handle the offline diagnostic separately in C09. The scope is Codex and Claude Code. Other clients need their own stories.

## Decisions

Validate all destinations and both selected profiles before writes. Locate managed TOML and JSON values by source range, replace just those ranges and parse again.

Stage the binary, client files and receipts as one recoverable transaction. Track each client reference to a working executable so a partial rollback cannot break the other client.

AC-08-01 checks planned actions with sample receipts. The [shared reader](../../evaluations-and-failure-prevention/stories/AC-08-07.md) needs only deterministic input fixtures and independently written expected records. AC-08-04 checks real preview output against those records. AC-08-05 verifies activation and backups. C09 checks diagnostic behavior, and C12 checks generated data followed by compiled artifacts. Start the allow-list from the paths that `read_bundle` in `installer/install.sh.in` accepts.

A clean Codex roles-only setup installs the matching CLI and TOML roles. Switching from standalone to plugin also retires the skills identified by the old receipt. Preview all removals and preserve personal files. A locally changed managed file requires explicit replacement and a verified backup. The exceptions are `config.toml`, `settings.json` and the Claude delegation rule. A later edit to one of them stops rollback even with replacement. Rollback restores the previous bytes and modes. A Claude CLI-only setup installs just the matching CLI and its receipt for users of the lightweight plugin.

## Risks / Trade-offs

A partial update or edited settings can defeat restoration. Keep a verified predecessor, stop on conflicts and rehearse recovery at each transaction boundary.

## Migration Plan

Rehearse import of the pinned predecessor’s receipts with disposable homes. Compare the native preview with the expected managed changes, then fault each activation step. Restore from verified local backups.

## Exit evidence

A clean installation, customized upgrade, interrupted update and rollback all leave consistent profiles and a usable executable with Python absent.
