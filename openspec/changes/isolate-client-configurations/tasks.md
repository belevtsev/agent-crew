# C03 · Isolate both clients and all three configurations

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/client-isolation/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C01](../add-outcome-scoring/proposal.md)

## 1. AC-03-01 Prepare a fresh workspace

[Story](../../evaluations-and-failure-prevention/stories/AC-03-01.md) · [Scenarios](specs/client-isolation/spec.md#requirement-ac-03-01-prepare-a-fresh-workspace) · No earlier story in this change

- [ ] 1.1 Materialize a clean tree and isolated home, profile, cache and temporary directory for each attempt. Exclude solution history, protected checks, prior outputs and personal settings.
- [ ] 1.2 Plant distinct markers in two stub sessions and host fixtures. Confirm no other attempt sees them and the same baseline digest is reproduced.

## 2. AC-03-02 Select stock and pinned packages

[Story](../../evaluations-and-failure-prevention/stories/AC-03-02.md) · [Scenarios](specs/client-isolation/spec.md#requirement-ac-03-02-select-stock-and-pinned-packages) · After AC-03-01

- [ ] 2.1 Resolve immutable package, catalog and activation identities for each version. Give stock ordinary client abilities with Crew discovery disabled, except the web tools and network access that AC-03-05 disables for every configuration. Preserve balanced and premium as a separate comparison.
- [ ] 2.2 Replay a valid three-way setup and cases with a swapped archive, inherited Crew role or unknown historical entry point. Assert zero historical builder calls.

## 3. AC-03-03 Read Codex session evidence

[Story](../../evaluations-and-failure-prevention/stories/AC-03-03.md) · [Scenarios](specs/client-isolation/spec.md#requirement-ac-03-03-read-codex-session-evidence) · After AC-03-02

- [ ] 3.1 Build argument and event adapters for a pinned Codex client. Collect root settings, thread identities, effort, tool permissions, exit status and final usage per thread.
- [ ] 3.2 Use a stub with a solo stock trace, a Crew child and a missing effort field. Verify actual observations survive without inferring defaults.

## 4. AC-03-04 Read Claude Code session evidence

[Story](../../evaluations-and-failure-prevention/stories/AC-03-04.md) · [Scenarios](specs/client-isolation/spec.md#requirement-ac-03-04-read-claude-code-session-evidence) · After AC-03-02

- [ ] 4.1 Map structured Claude startup, permission, agent, effort and final usage events to the common observation. Replace the Python effort hook with a reviewed native observation path.
- [ ] 4.2 Replay standalone and plugin names, a nested agent and a missing final receipt. Check that the raw name remains attributable and a missing total stays unknown.

## 5. AC-03-05 Verify matched inputs before pairing

[Story](../../evaluations-and-failure-prevention/stories/AC-03-05.md) · [Scenarios](specs/client-isolation/spec.md#requirement-ac-03-05-verify-matched-inputs-before-pairing) · After AC-03-03, AC-03-04

- [ ] 5.1 Compare prompt bytes, allowed tools, permissions, network policy, baseline, client version, model and effort within each client. Record setup-specific activation and delegated roles separately. In the later retrieval experiment, permit only the [declared difference between conditions](../../evaluations-and-failure-prevention/stories/AC-14-02.md).
- [ ] 5.2 Replay all six configurations with matching inputs. Change one effective setting after preflight and demonstrate that its pair is held without affecting the other client. Replay a web search and a command that fetches a published fix, and confirm that both attempts are incomplete.

## 6. AC-03-06 Enforce the private execution boundary

[Story](../../evaluations-and-failure-prevention/stories/AC-03-06.md) · [Scenarios](specs/client-isolation/spec.md#requirement-ac-03-06-enforce-the-private-execution-boundary) · After AC-03-05

- [ ] 6.1 Require a verified environment policy covering filesystem, network, host services and approved model destinations. Deliver sensitive task input through an authorized private channel and exclude it from process arguments and shared logs.
- [ ] 6.2 Use synthetic sentinels in prompt and workspace. Inspect recorded launches and exports. Deny private startup with only a disposable home or an unapproved destination.
