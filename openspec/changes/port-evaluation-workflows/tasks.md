# C10 · Move existing evaluation workflows to Go

[Proposal](proposal.md) · [Design](design.md) · [Acceptance](specs/native-evaluations/spec.md) · [Verification policy](../../evaluations-and-failure-prevention/delivery.md#verification)

**Prerequisite changes** · [C05](../add-matched-comparisons/proposal.md)

## 1. AC-10-01 Map the evaluation commands and assets

[Story](../../evaluations-and-failure-prevention/stories/AC-10-01.md) · [Scenarios](specs/native-evaluations/spec.md#requirement-ac-10-01-map-the-evaluation-commands-and-assets) · No earlier story in this change

- [ ] 1.1 Inventory documented preparation, preflight, offline, live, collection, verification and reporting options. Define a native mapping and load reviewed input manifests without executing historical builders.
- [ ] 1.2 Exercise help and preflight for every mapped command with a prepared package and missing or corrupt assets. Confirm no live process, downloads or interpreter calls on the offline path. Run every mapped live command without the live option and confirm that no client starts.

## 2. AC-10-02 Port offline workflow controls

[Story](../../evaluations-and-failure-prevention/stories/AC-10-02.md) · [Scenarios](specs/native-evaluations/spec.md#requirement-ac-10-02-port-offline-workflow-controls) · After AC-10-01

- [ ] 2.1 Move synthetic order, local issue and pull-request fixtures, audit math, changed candidate checks and decision scoring behind the native offline command. Keep unexecuted prompt scenarios marked as such.
- [ ] 2.2 Replay a lost acknowledgement, duplicated order and changed review revision with successful controls. Compare reference decisions and ensure no external service is contacted.

## 3. AC-10-03 Port the main and direct scenarios

[Story](../../evaluations-and-failure-prevention/stories/AC-10-03.md) · [Scenarios](specs/native-evaluations/spec.md#requirement-ac-10-03-port-the-main-and-direct-scenarios) · After AC-10-01

- [ ] 3.1 Replace Python fixtures, exact command matching, hook dispatch and allowed commands together. Port smoke, full, direct, read-only audit and synthetic Jira cases. Preserve profile pins, concurrency limits and strict role overrides.
- [ ] 3.2 Replay clean and defective traces on both clients. Change the failing assertion, actor, command, ordering, typed fact or candidate digest one at a time. Reject worker-only red or green, stale reviews, failed verification even on a superseded revision in the full comparison, and verdicts dictated by the coordinator.

## 4. AC-10-04 Port supplemental coverage

[Story](../../evaluations-and-failure-prevention/stories/AC-10-04.md) · [Scenarios](specs/native-evaluations/spec.md#requirement-ac-10-04-port-supplemental-coverage) · After AC-10-03

- [ ] 4.1 Map the ten supplemental cases and focused blocked case. Preserve exact synthetic tool expectations, read-only boundaries, native effort metadata and the difference between a coordinator finding and a specialist answer.
- [ ] 4.2 Replay both client histories for all selected cases. Drop one, change a tool result and substitute an unapproved reviewer. Check partial coverage and the separate held-work verdict.

## 5. AC-10-05 Port the dependent story exercise

[Story](../../evaluations-and-failure-prevention/stories/AC-10-05.md) · [Scenarios](specs/native-evaluations/spec.md#requirement-ac-10-05-port-the-dependent-story-exercise) · After AC-10-02

- [ ] 5.1 Recreate three temporary worktrees and six local checks with native fixtures. Track upstream digests, required skills, preferences and the accepted design decision. Keep the optional client interpretation separate.
- [ ] 5.2 Rename the API field, verify that the dependent label breaks and that the badge stays green. Replay the expected assignment response with one stale result.

## 6. AC-10-06 Port role and judge exercises

[Story](../../evaluations-and-failure-prevention/stories/AC-10-06.md) · [Scenarios](specs/native-evaluations/spec.md#requirement-ac-10-06-port-role-and-judge-exercises) · After AC-10-01

- [ ] 6.1 Map all 14 roles and judge cases to native selectors. Preserve direct-child checks, effort and model pins, grouping, typed answers and isolated judge sessions.
- [ ] 6.2 Replay the seven default role groups and individual planted and clean judge cases for both clients. Swap a speaker and omit identity metadata to verify attribution fails.

## 7. AC-10-07 Collect and validate historical evidence

[Story](../../evaluations-and-failure-prevention/stories/AC-10-07.md) · [Scenarios](specs/native-evaluations/spec.md#requirement-ac-10-07-collect-and-validate-historical-evidence) · After AC-10-03, AC-10-04, AC-10-05, AC-10-06

- [ ] 7.1 Implement temporary strict main schema 5 and supplemental schema 6 readers, a distinct native format and paired collection outside the checkout. Preserve clean revision checks, pending receipts and partial checkpoints on interruption.
- [ ] 7.2 Replay valid and tampered historical reports. Check mismatched provenance, duplicate keys, missing cost, interruption, cross-format substitution and rejection of a native record claiming an old command. After all native equivalents pass parity, remove the schema 5 and 6 readers and check that those reports are refused as unsupported.

## 8. AC-10-08 Prepare verified evaluator inputs

[Story](../../evaluations-and-failure-prevention/stories/AC-10-08.md) · [Scenarios](specs/native-evaluations/spec.md#requirement-ac-10-08-prepare-verified-evaluator-inputs) · After AC-10-02, AC-10-03, AC-10-04, AC-10-05, AC-10-06

- [ ] 8.1 Prepare a separately versioned data package for redistributable fixtures and an approved evaluator-only input location for protected checks. Pin both sets of inputs to the release by digest. Resolve private assets only from authorized external storage. Classify the expected values in `evals/role_cases.json`, `evals/judge_cases.json` and the existing workflow cases as public evaluator data.
- [ ] 8.2 Rehearse offline grading on a clean machine with the executable and verified inputs. Try a mismatched manifest and a stub client attempting to see the evaluator directory. Inspect every published package for protected benchmark answers and private data, and every client workspace for any expected value.
