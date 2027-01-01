# C08 · Install and restore profiles with Go

[Roadmap](../../evaluations-and-failure-prevention/README.md) · [Design](design.md) · [Acceptance](specs/native-installation/spec.md) · [Checklist](tasks.md)

## Why

Custom settings merges currently require Python. Updating a shared executable can strand one client on a mismatched version.

## What Changes

- [Resolve the installation plan](../../evaluations-and-failure-prevention/stories/AC-08-01.md).
- [Preserve customized Codex TOML](../../evaluations-and-failure-prevention/stories/AC-08-02.md).
- [Preserve customized Claude JSON](../../evaluations-and-failure-prevention/stories/AC-08-03.md).
- [Preview and check offline inputs](../../evaluations-and-failure-prevention/stories/AC-08-04.md).
- [Activate files and executable together](../../evaluations-and-failure-prevention/stories/AC-08-05.md).
- [Restore selected clients safely](../../evaluations-and-failure-prevention/stories/AC-08-06.md).
- [Define the shared installation payload and catalog](../../evaluations-and-failure-prevention/stories/AC-08-07.md).

## Capabilities

### New Capabilities

- `native-installation`: Install, preview, check and restore a matching executable and client files without a Python dependency.

## Impact

Use `installer/install.sh.in`, `installer/merge_settings.py` and `docs/install.md` as compatibility references. Preserve the immediate pinned predecessor’s receipts and existing client choices.

Milestone 4 · Depends on [C01](../add-outcome-scoring/proposal.md) · Proposed lead `coder_pro` · Review level Critical

A clean installation, customized upgrade, interrupted update and rollback all leave consistent profiles and a usable executable with Python absent.
