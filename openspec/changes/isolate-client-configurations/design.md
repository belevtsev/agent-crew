# C03 · Isolate both clients and all three configurations

[Proposal](proposal.md) · [Engineering conventions](../../evaluations-and-failure-prevention/delivery.md) · [Checklist](tasks.md)

## Context

Use `tools/live_eval.py` as a reference for homes and startup. `platforms/codex/config.toml` and `platforms/claude-code/config.toml` define different native settings.

## Goals / Non-Goals

Compare stock, prior Crew and candidate Crew under matched settings within Codex and within Claude Code. Preserve the current balanced and premium qualification paths. Do not add a Crew instruction to the stock configuration.

## Decisions

Build fresh workspaces and client homes for every attempt. Attach activation separately from task text. Use reviewed prebuilt packages and map entry points by package identity.

Parse the native event streams independently. Compare observed root settings. Keep personal resources, hidden tests and lesson data outside the allowed environment. Disable web tools and network access from commands equally in every configuration of a measured session, so no client can fetch a published fix.

## Risks / Trade-offs

A disposable home leaves host services reachable. Stop a private launch when permission or isolation cannot be demonstrated. Discard the workspace after retaining approved evidence.

## Migration Plan

Build against recorded events and stub processes. Emit a per-client compatibility report. Permit a version pair only when manifests and observed settings agree.

## Exit evidence

Offline traces show six clean combinations, parity of common inputs and rejection of a contaminated configuration.
