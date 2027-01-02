# F06 · Stop invalid evaluation runs before further spending

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/evaluation-run-admission/spec.md) · [Checklist](tasks.md) · [Roadmap](../../crew-reliability/README.md)

Findings · [E4](../../crew-reliability/findings.md#e4), [E5](../../crew-reliability/findings.md#e5), [E6](../../crew-reliability/findings.md#e6)
Review · Critical · Proposed lead `coder_pro`

## Prerequisites

- [FIX-E4-03](../../crew-reliability/stories/FIX-E4-03.md) needs [FIX-E1-02](../../crew-reliability/stories/FIX-E1-02.md), [FIX-E2-02](../../crew-reliability/stories/FIX-E2-02.md), [FIX-E3-02](../../crew-reliability/stories/FIX-E3-02.md).

Only the named story dependencies are required. Independent stories may start before another checklist is complete.

Each pair covers one story. Start with the failing control or record why a characterization or measurement is appropriate. Keep both tasks open until the [required evidence and review](../../crew-reliability/verification.md) exist.

## 1. FIX-E4-01 Align read-only role rules across both scorers

[Story](../../crew-reliability/stories/FIX-E4-01.md) · [Acceptance](specs/evaluation-run-admission/spec.md#requirement-fix-e4-01-align-read-only-role-rules-across-both-scorers) · P2 · Depends on no earlier story

- [ ] 1.1 Centralize allowed and required role sets, normalize native aliases and keep independent checks of actual launches. Preserve legitimate audit reviewer variants and existing implementation worker rules.
- [ ] 1.2 Keep a client-by-case table showing the observed roster, live verdict and checker verdict with a correct answer and unchanged checkout in every negative case.

## 2. FIX-E4-02 Stop collection before an invalid follow-on suite

[Story](../../crew-reliability/stories/FIX-E4-02.md) · [Acceptance](specs/evaluation-run-admission/spec.md#requirement-fix-e4-02-stop-collection-before-an-invalid-follow-on-suite) · P2 · Depends on [FIX-E4-01](../../crew-reliability/stories/FIX-E4-01.md)

- [ ] 2.1 Validate main admission before dispatch and ensure the attempt receipt survives refusal, interruption or incomplete writes. Preserve partial usage without representing it as a valid completed pair.
- [ ] 2.2 Record stub launch counts, attempt files, checkpoint identities and publication state for main failure, partial second-suite failure and clean success.

## 3. FIX-E5-01 Reject duplicate case names before reservation

[Story](../../crew-reliability/stories/FIX-E5-01.md) · [Acceptance](specs/evaluation-run-admission/spec.md#requirement-fix-e5-01-reject-duplicate-case-names-before-reservation) · P2 · Depends on no earlier story

- [ ] 3.1 Check all selected names as a set while retaining the order of distinct selections and the runner’s built-in repetition and profile ordering.
- [ ] 3.2 Keep parser results, output-directory snapshots and launch counters with inference and client binaries stubbed.

## 4. FIX-E6-01 Explain which reports qualify for evidence checks

[Story](../../crew-reliability/stories/FIX-E6-01.md) · [Acceptance](specs/evaluation-run-admission/spec.md#requirement-fix-e6-01-explain-which-reports-qualify-for-evidence-checks) · P3 · Depends on no earlier story

- [ ] 4.1 Align the header, help, refusal text and guide. Keep standalone producer identity null. Explain the distinction between the main report pair and a complete main-plus-supplemental envelope.
- [ ] 4.2 Retain help output, a paired synthetic control and refusals for missing or mismatched producer identity. Use no real report or paid session.

## 5. FIX-E4-03 Reconcile saved and live comparison evidence offline

[Story](../../crew-reliability/stories/FIX-E4-03.md) · [Acceptance](specs/evaluation-run-admission/spec.md#requirement-fix-e4-03-reconcile-saved-and-live-comparison-evidence-offline) · P2 · Depends on [FIX-E1-02](../../crew-reliability/stories/FIX-E1-02.md), [FIX-E2-02](../../crew-reliability/stories/FIX-E2-02.md), [FIX-E3-02](../../crew-reliability/stories/FIX-E3-02.md), [FIX-E4-02](../../crew-reliability/stories/FIX-E4-02.md), [FIX-E5-01](../../crew-reliability/stories/FIX-E5-01.md), [FIX-E6-01](../../crew-reliability/stories/FIX-E6-01.md)

- [ ] 5.1 Use a paired fixture covering both clients and all report types. Exercise a mutation of each decision independently. Reject incomplete new schemas without a compatibility reader or calls to an external service.
- [ ] 5.2 Keep a revision-bound discrepancy matrix with fixture IDs, live and saved verdicts, launch counters, price eligibility and retained failure receipts.
