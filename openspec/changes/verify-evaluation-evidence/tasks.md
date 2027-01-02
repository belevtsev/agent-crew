# F05 · Verify model costs, test order and reviewer independence

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/evaluation-evidence-integrity/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

Findings · [E1](../../crew-reliability/findings.md#e1), [E2](../../crew-reliability/findings.md#e2), [E3](../../crew-reliability/findings.md#e3)
Review · Critical · Proposed lead `coder_pro`

## Prerequisites

No other change supplies a prerequisite.

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

Each pair covers one story. Start with the failing control or record why a characterization or measurement is appropriate. Keep both tasks open until the [required evidence and review](../../crew-reliability/verification.md) exist.

## 1. FIX-E1-01 Retain the model behind coordinator token increases

[Story](../../crew-reliability/stories/FIX-E1-01.md) · [Acceptance](specs/evaluation-evidence-integrity/spec.md#requirement-fix-e1-01-retain-the-model-behind-coordinator-token-increases) · P2 · Depends on no earlier story

- [ ] 1.1 Replace the disposable root attribution path with explicit observations. Deduplicate repeated totals, separate child usage and track missing, mixed and conflicting model or effort evidence even without a reroute event.
- [ ] 1.2 Keep a synthetic thread database and rollout matrix with known token deltas, expected model observations and the ambiguity reason.

## 2. FIX-E1-02 Withhold savings on ambiguous root evidence

[Story](../../crew-reliability/stories/FIX-E1-02.md) · [Acceptance](specs/evaluation-evidence-integrity/spec.md#requirement-fix-e1-02-withhold-savings-on-ambiguous-root-evidence) · P2 · Depends on [FIX-E1-01](../../crew-reliability/stories/FIX-E1-01.md)

- [ ] 2.1 Carry the bounded attribution facts into the current main report and update schema checks and repricing together. Require verified model selection for qualification. Preserve separate outcome, effort and cost verdicts.
- [ ] 2.2 Keep matching and conflicting reports before and after serialization, recalculated fixed-rate rows and the reasons any result was withheld.

## 3. FIX-E2-01 Capture both verification commands and observed counts

[Story](../../crew-reliability/stories/FIX-E2-01.md) · [Acceptance](specs/evaluation-evidence-integrity/spec.md#requirement-fix-e2-01-capture-both-verification-commands-and-observed-counts) · P2 · Depends on no earlier story

- [ ] 3.1 Set the expected count on the native case and parse both clients’ command results. Capture verifier completion separately from command completion. Keep normalized facts and no raw command output.
- [ ] 3.2 Retain one normalized trace per client for a complete run, a missing count and incomparable clocks, identifying each actor and candidate.

## 4. FIX-E2-02 Require verifier completion before coordinator execution

[Story](../../crew-reliability/stories/FIX-E2-02.md) · [Acceptance](specs/evaluation-evidence-integrity/spec.md#requirement-fix-e2-02-require-verifier-completion-before-coordinator-execution) · P2 · Depends on [FIX-E2-01](../../crew-reliability/stories/FIX-E2-01.md)

- [ ] 4.1 Enforce strict order with comparable evidence in both validation paths. Distinguish a known violation from absent proof. Change the supplemental schema, field checks and packaging together.
- [ ] 4.2 Retain a verdict table across both clients, both validation paths and a round trip through the report envelope with altered fields.

## 5. FIX-E3-01 Reject previous reviewers at dispatch across revisions

[Story](../../crew-reliability/stories/FIX-E3-01.md) · [Acceptance](specs/evaluation-evidence-integrity/spec.md#requirement-fix-e3-01-reject-previous-reviewers-at-dispatch-across-revisions) · P2 · Depends on no earlier story

- [ ] 5.1 Separate native actor identity from launch ID. Carry prior participation through edits and withdrawals and enforce author, verifier and other reviewer independence. Leave the documented combined Standard exception bounded.
- [ ] 5.2 Retain task histories with actor IDs, launch IDs, ordered decisions and expected rejection reasons across two revisions. Verify that the rejected actor adds no second accepted launch and the original record remains intact.

## 6. FIX-E3-02 Make all scoring paths agree on reviewer identity

[Story](../../crew-reliability/stories/FIX-E3-02.md) · [Acceptance](specs/evaluation-evidence-integrity/spec.md#requirement-fix-e3-02-make-all-scoring-paths-agree-on-reviewer-identity) · P2 · Depends on [FIX-E3-01](../../crew-reliability/stories/FIX-E3-01.md)

- [ ] 6.1 Create a common synthetic history matrix with separate adapters, preserving legitimate worker reuse. Check both clients and the distinct Standard exception control without trusting copied approval labels.
- [ ] 6.2 Keep the three-column verdict comparison, negative mutations and a valid fresh-review control.
