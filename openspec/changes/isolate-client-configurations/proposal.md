# C03 · Isolate both clients and all three configurations

[Roadmap](../../evaluations-and-failure-prevention/README.md) · [Design](design.md) · [Acceptance](specs/client-isolation/spec.md) · [Checklist](tasks.md)

## Why

Personal settings or different prompts would make it impossible to attribute a win to Crew. Current profile comparisons exercise two Crew setups.

## What Changes

- [Prepare a fresh workspace](../../evaluations-and-failure-prevention/stories/AC-03-01.md).
- [Select stock and pinned packages](../../evaluations-and-failure-prevention/stories/AC-03-02.md).
- [Read Codex session evidence](../../evaluations-and-failure-prevention/stories/AC-03-03.md).
- [Read Claude Code session evidence](../../evaluations-and-failure-prevention/stories/AC-03-04.md).
- [Verify matched inputs before pairing](../../evaluations-and-failure-prevention/stories/AC-03-05.md).
- [Enforce the private execution boundary](../../evaluations-and-failure-prevention/stories/AC-03-06.md).

## Capabilities

### New Capabilities

- `client-isolation`: Compare stock, prior Crew and candidate Crew under matched settings within Codex and within Claude Code.

## Impact

Use `tools/live_eval.py` as a reference for homes and startup. `platforms/codex/config.toml` and `platforms/claude-code/config.toml` define different native settings.

Milestone 2 · Depends on [C01](../add-outcome-scoring/proposal.md) · Proposed lead `coder_pro` · Review level Critical

Offline traces show six clean combinations, parity of common inputs and rejection of a contaminated configuration.
