# F07 · Align Git checks, routing and review instructions

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/workflow-review-integrity/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

Findings · [W1](../../crew-reliability/findings.md#w1), [W2](../../crew-reliability/findings.md#w2), [W3](../../crew-reliability/findings.md#w3)
Review · Critical · Proposed lead `coder_pro`

## Prerequisites

No other change supplies a prerequisite.

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

Each pair covers one story. Start with the failing control or record why a characterization or measurement is appropriate. Keep both tasks open until the [required evidence and review](../../crew-reliability/verification.md) exist.

## 1. FIX-W1-01 Compare executable modes when capturing a candidate

[Story](../../crew-reliability/stories/FIX-W1-01.md) · [Acceptance](specs/workflow-review-integrity/spec.md#requirement-fix-w1-01-compare-executable-modes-when-capturing-a-candidate) · P2 · Depends on no earlier story

- [ ] 1.1 Extend content checks to the represented file type and 100644 or 100755 mode. Hold mismatches without changing the working permissions, Git configuration or caller index. Retain existing treatment of removals.
- [ ] 1.2 Keep index and tree mode snapshots and before and after worktree fingerprints for direct and isolated paths.

## 2. FIX-W1-02 Detect mode drift through final readback

[Story](../../crew-reliability/stories/FIX-W1-02.md) · [Acceptance](specs/workflow-review-integrity/spec.md#requirement-fix-w1-02-detect-mode-drift-through-final-readback) · P2 · Depends on [FIX-W1-01](../../crew-reliability/stories/FIX-W1-01.md)

- [ ] 2.1 Use the same comparison at every boundary against the intended tree and the final committed mode. On post-hook drift report a new candidate without discarding hook changes or rewinding history.
- [ ] 2.2 Keep fixture commit, tree and clean-checkout mode readbacks for both file-mode settings. Restrict commit exercises to generated disposable repositories.

## 3. FIX-W2-01 Isolate route matching from inherited Git options

[Story](../../crew-reliability/stories/FIX-W2-01.md) · [Acceptance](specs/workflow-review-integrity/spec.md#requirement-fix-w2-01-isolate-route-matching-from-inherited-git-options) · P2 · Depends on no earlier story

- [ ] 3.1 Use the guideline helper’s environment pattern to remove inherited literal, glob, no-glob and case-folding overrides in the child only. Keep existing worktree-root, tracked-base and error checks.
- [ ] 3.2 Capture the resolver exit, diagnostic and parent environment under both filesystem case modes. Identify any unavailable filesystem coverage explicitly.

## 4. FIX-W3-01 Reproduce the audit and change-review distinction

[Story](../../crew-reliability/stories/FIX-W3-01.md) · [Acceptance](specs/workflow-review-integrity/spec.md#requirement-fix-w3-01-reproduce-the-audit-and-change-review-distinction) · P2 · Depends on no earlier story

- [ ] 4.1 Use synthetic CI measurements and an indirect caller. Provide separate positive and refusal examples for each reviewer role, preserving the read-only scope. Capture the current contradictory instruction as the reason to replace it.
- [ ] 4.2 Retain fixture prompts, source facts, expected decisions and negative examples, with any local rule or session override recorded. No inference is needed to validate the fixture.

## 5. FIX-W3-02 Publish consistent instructions for both review modes

[Story](../../crew-reliability/stories/FIX-W3-02.md) · [Acceptance](specs/workflow-review-integrity/spec.md#requirement-fix-w3-02-publish-consistent-instructions-for-both-review-modes) · P2 · Depends on [FIX-W3-01](../../crew-reliability/stories/FIX-W3-01.md)

- [ ] 5.1 Replace the unconditional opening direction. Document the reproduced case, why fixtures alone cannot direct an agent, and which text is replaced. Follow the repository wording repair limit and retain review scope and role permissions.
- [ ] 5.2 Retain generated-text comparison, required wording checks and the offline case results. Report client behavior separately if it has not been observed.
