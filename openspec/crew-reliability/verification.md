# Acceptance, evidence and release decisions

[Roadmap](README.md) · [Story index](stories/README.md) · [Scope decisions](scope.md) · [Finding coverage](findings.md)

These checks are planned. No application behavior, native-client session, publication, destructive operation or model evaluation is authorized by this document. The starting point is [the reviewed main commit](https://github.com/belevtsev/agent-crew/tree/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04).

## When a story is ready

1. Confirm the direct prerequisites on the card have their own evidence. An independent story can start immediately. Test fixtures may simulate another component unless the card explicitly requires its completed output.
2. Confirm the affected paths still match the target checkout. Allocate a single writer where stories touch the same installer, schema, workflow, role or client control. A dependency stage does not permit concurrent writes to the same file.
3. For a defect, show a failure and a passing control before changing behavior. For a documentation correction, measure the mismatch against the referenced behavior. For O6 record a reproducible baseline before proposing any optimization.
4. Verify the complete positive, negative and interruption cases in the linked requirement. Compare stored state before and after the operation, including failures. Preserve reproducible fixture identities and compact, sanitized evidence.
5. Have a fresh verifier rerun against the exact candidate. Use an independent reviewer for Complex and Critical changes and a separate risk reviewer for Critical changes. Follow the current [review policy](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/skills/agent-crew/references/review-policy.md) if the work reveals higher risk. Changes to reviewed bytes require fresh evidence and review.
6. Check off the two tasks only when their proof exists. A finding closes when all its mapped stories pass. A release or native replacement still requires the separate evidence for its scope.

## Suggested independent work

| Area | Candidate checks | Failure evidence |
| --- | --- | --- |
| F01 and F02 | Run the selected installer, balanced, multi-client and doctor suites. Use two distinct state roots, the same state root, disjoint destinations and matching-byte conflicts. | Compare content hashes, modes, logical file absence, heads, checkpoint kind, pending state and lock ownership at each stop. Preserve unresolved state. |
| F03 | Use injected account homes and jobs, a blocked input reader and the Go race detector. Cover both clients and A to B to A switches. | Keep job calls, generation and binding transitions, session count and cursor. Validate explicit stop separately from retry. |
| F04 | Exercise Go frame output, the Claude pane harness, read-only clock inspection and the viewer fixture. Measure equal synthetic histories at three sizes. | Record visible output and unchanged responses separately. Report variation, timeouts, lock cost, missing events and full-replay equivalence. |
| F05 and F06 | Use fabricated root and child activity, saved reports and stub collectors. Check both clients, valid controls and one altered input at a time. | Compare live, serialized and packaged decisions for cost, eligibility, actor identity, test order and count. Keep a counter proving no actual provider dispatch. |
| F07 | Use disposable Git repositories with both mode settings, case-sensitive and case-insensitive filesystems, staged-only maps and generated reviewer variants. | Keep indexes, tree modes, fresh checkout reads, scoped instructions and refusal decisions. Record any untested filesystem mode. |
| F08 | Cover the [current five-client contract](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/install.md#additional-clients-in-checkout-builds), default detection, mixed lists, settings and target-specific undo. | Compare the rendered result with an independent catalog. Separate file evidence from observed client behavior. |
| F09 | Exercise strict manual preflight, split directory publication, release metadata drift, canonical tag and latest URLs, the local artifact and a fake public mirror. | Keep current asset digests, channel identity, rollback comparison and a trace of allowed downloads. No predecessor package requests or real promotion. |

### Test boundaries for future implementation

- Direct installer or client exercises must follow [the repository’s disposable runner instructions](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/AGENTS.md#testing-an-installer-or-a-client). Put the complete exercise in one POSIX script and start it with `sh tools/disposable.sh /absolute/path/steps.sh "$PWD"`. Use separate disposable homes, never personal profiles. The self-isolating suites and `tools/verify_public.sh` run directly.
- Keep tests offline with synthetic data and fake scheduler, provider and remote publication responses. A replay, a WebKit fixture or a stubbed service does not establish real desktop behavior, a live scheduler result or paid model quality. Label any separate native evidence with the exact build, client, platform, architecture and environment.
- Follow [the source wording rules](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/AGENTS.md#skill-and-role-text) for W3 and other changes that rewrite role or skill instructions. Record the reproduced case or other allowed basis, local overrides, why code alone cannot enforce the behavior and the shipped text replaced. Run the six prescribed wording modules and any policy, routing or prompt-budget additions that apply. If a replacement draws another blocking finding after one repair, follow the repository’s removal rule and retain the gap.
- Keep work on personal settings, synthetic transcripts and recordings out of published evidence. Record only fixture IDs, a source revision, commands, expected and actual outcomes, sanitized counts or digests and status. No raw prompts, private paths, saved titles, login material or settings belong in a review attachment.
- The [Validate workflow](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/.github/workflows/ci.yml) remains required for its applicable scope. At the reviewed revision the full run includes four test parts on each of two hosts and WebKit. Preserve module checks, race tests, real integrated build checks and both-profile preflight. OpenSpec changes sit outside the narrow documentation-only selector.

## Release decisions

These are proposed evidence gates for the affected work. They are distinct from prerequisites for drafting or starting unrelated stories.

| Decision | Required evidence | Effect of missing evidence |
| --- | --- | --- |
| Standalone installer safety | All I1 and I2 stories, including the cross-profile and damaged journal controls. The last dependent is [FIX-I1-03](stories/FIX-I1-03.md). | Hold installer delivery. Do not certify recovery from record existence alone. |
| Corrected installer functionality | The I3–I6 cases and the current client matrix through [FIX-M1-03](stories/FIX-M1-03.md). | Do not claim reliable preview, restore or diagnostics for the affected paths. |
| Ordinary release rehearsal | [FIX-R1-02](stories/FIX-R1-02.md), [FIX-R2-01](stories/FIX-R2-01.md), [FIX-R3-03](stories/FIX-R3-03.md), required CI, current channel readback and existing release checks. | Stop on incomplete assets, identity drift or a current release hold. Publication always needs separate authority. |
| Integrated Mac package | All O1–O3 cases, the applicable display and retention controls, existing CI and independent evidence for the declared ZIP and its client checks. | Hold integrated distribution. A release explicitly excluding that ZIP still needs ordinary macOS and required build checks. Never change the declared scope silently during a retry. |
| Evidence-based comparison | All E1–E4 cases and the complete offline replay in [FIX-E4-03](stories/FIX-E4-03.md). E5 and E6 protect selection and provenance. | Withhold an unsupported inference or saving. No paid pilot is required for the other workstreams. Passing the replay grants no spending authority. |
| Candidate, routing and audit claims | [FIX-W1-02](stories/FIX-W1-02.md), [FIX-W2-01](stories/FIX-W2-01.md), [FIX-W3-02](stories/FIX-W3-02.md). | Withhold the specific unverified workflow claim. Missing diffs still hold change reviews. |
| Native installer replacement | [FIX-M1-04](stories/FIX-M1-04.md) aligns the plans. The future build must independently pass every required five-client fixture on supported targets without user-facing Python. | Hold replacement while preserving the current clean-install path. No earlier-version reader is needed. |
| Replay optimization | [FIX-O6-02](stories/FIX-O6-02.md) provides the evidence and recommendation. | Do not claim a measured performance change without data. An optimization needs a separate decision. |

## Native office evidence

Keep optional ZIP qualification separate from code-specific release obligations. The [reviewed release procedure](https://github.com/belevtsev/agent-crew/blob/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04/docs/release.md#L53-L65) also calls for a separately approved real scheduler cycle before approval when a candidate changes `visualizer/`. A release excluding the ZIP and carrying a visualizer change still has that obligation under the current procedure. Keep standalone and office fixes in separate review units so an unrelated installer fix can proceed without an office change.

Never simulate that approval in CI or mark a real check complete from a fake scheduler result. Do not run tests against a personal profile as part of these stories. Where native release evidence needs a separate maintainer action, record it as unverified until supplied under the applicable release rules. No permission to remove recordings or perform live checks follows from this plan.

## Plan integrity checks

Run these from the repository root with the OpenSpec CLI. The loop checks only the nine changes in this plan. It performs no implementation or client checks.

```sh
set -eu
export OPENSPEC_TELEMETRY=0
for change in \
  protect-install-transactions \
  make-install-checks-consistent \
  guard-office-recording-ownership \
  clarify-office-replay-and-retention \
  verify-evaluation-evidence \
  align-evaluation-entry-points \
  preserve-verified-workflows \
  define-five-client-clean-installs \
  qualify-fresh-release-assets
do
  openspec validate "$change" --type change --strict --no-interactive
done
openspec status --change protect-install-transactions --json
```

For repository-wide coverage, also run `openspec validate --changes --no-interactive`. With CLI 2.4.2 the untouched [review baseline](https://github.com/belevtsev/agent-crew/tree/29b8072e2ddcdb5286bf64daf23c7dcca7ac5a04) already has five requirement-length warnings when `--strict` is added. They belong to AC-06-02, AC-06-07, AC-12-08, AC-13-01 and AC-13-08. Compare the full strict result with that baseline and report any new failure separately.

The new inventory has 9 changes, 48 unique stories, 137 named scenarios, 47 direct dependency edges and 96 unchecked tasks. Match every card to one requirement and two tasks, check both directions of each dependency and resolve every local link. Recompute earliest stages from the direct edges. Removing all office stories must leave ordinary installer and publication work reachable. Removing evaluation stories must also leave ordinary delivery reachable.
