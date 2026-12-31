# C01 · Grade the final change fairly

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/outcome-scoring/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · None

## 1. AC-01-01 Score the counting fix offline

[Story](../../evaluations-and-failure-prevention/stories/AC-01-01.md) · [Scenarios](specs/outcome-scoring/spec.md#requirement-ac-01-01-score-the-counting-fix-offline) · No earlier story in this change

- [ ] 1.1 Pin the Go toolchain and module. Add a broken counting fixture, a visible reproduction and an evaluator-owned table of independent inputs.
- [ ] 1.2 Run the original, a summing fix and an alternative loop without Python. Keep the table of expected and actual counts for every candidate.

## 2. AC-01-02 Protect the complete candidate

[Story](../../evaluations-and-failure-prevention/stories/AC-01-02.md) · [Scenarios](specs/outcome-scoring/spec.md#requirement-ac-01-02-protect-the-complete-candidate) · After AC-01-01

- [ ] 2.1 Record the baseline and a small fixture policy with immutable checks, permitted test additions and explicitly editable test locations. Verify the complete candidate in a fresh grading copy, including additions, deletions, modes, links and Git metadata. Run independent checks and retain original assertions and controls.
- [ ] 2.2 Grade the same fix alone, with a permitted new regression file and with an added assertion in an explicitly editable test. Check that original assertions still run. Reject edits to protected tests, weaker or skipped checks, undeclared paths, escaping links and changed Git state. Distinguish behavioral failures from scope violations.

## 3. AC-01-03 Separate completion from behavior

[Story](../../evaluations-and-failure-prevention/stories/AC-01-03.md) · [Scenarios](specs/outcome-scoring/spec.md#requirement-ac-01-03-separate-completion-from-behavior) · After AC-01-02

- [ ] 3.1 Define typed fields for completion, behavior, workflow, usage and evidence quality. Distinguish a verified client deadline from an evaluator outage or unknown dispatch. Bind every outcome to the candidate and planned attempt.
- [ ] 3.2 Replay correct files with a completed attempt, a confirmed timeout, missing charge, missing final grade and an interrupted harness. Show which cases are valid failures, verified successes or incomplete.

## 4. AC-01-04 Score workflow obligations separately

[Story](../../evaluations-and-failure-prevention/stories/AC-01-04.md) · [Scenarios](specs/outcome-scoring/spec.md#requirement-ac-01-04-score-workflow-obligations-separately) · After AC-01-03

- [ ] 4.1 Map stock compliance to inapplicable and evaluate each Crew package against its pinned policy. Keep eligible combined Standard verification separate from fixtures requiring distinct roles.
- [ ] 4.2 Replay a solo fix, a valid combined Standard rerun and review, a missing required child and an explicit separation case. Compare the same shared grade across all four.

## 5. AC-01-05 Link a failed candidate to its repair

[Story](../../evaluations-and-failure-prevention/stories/AC-01-05.md) · [Scenarios](specs/outcome-scoring/spec.md#requirement-ac-01-05-link-a-failed-candidate-to-its-repair) · After AC-01-03

- [ ] 5.1 Define an ordered observation with run, event ID, sequence, actor, candidate digest, check, expected and actual result, local evidence reference and predecessor. Keep protected assertions out of feedback.
- [ ] 5.2 Replay failed version A, corrected B and an event gap. Verify one recovery link, a successful final grade and an explicit unknown transition when evidence is missing.

## 6. AC-01-06 Measure an early native build

[Story](../../evaluations-and-failure-prevention/stories/AC-01-06.md) · [Scenarios](specs/outcome-scoring/spec.md#requirement-ac-01-06-measure-an-early-native-build) · After AC-01-01

- [ ] 6.1 Pin a candidate pure Go SQLite driver and build a non-shipping probe with representative client data for Darwin and Linux on amd64 and arm64. Keep executable and hidden checks out of the payload.
- [ ] 6.2 Record toolchain, flags, byte size, mode and digest per target. Compare existing archive limits and flag missing measurements. Repeat with final assets in C12.
