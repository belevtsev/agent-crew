# Engineering and verification

[Roadmap](README.md) · [Story index](stories/README.md) · [Pilot protocol](pilot.md)

This is an implementation proposal. The paths under `engine/`, package boundaries, CLI spellings and four target builds are design choices to verify. The user-facing commitments are a single native Go executable per platform, Python-free user workflows, fair evaluations on both clients, and reviewed lessons enabled per project. These plans cover Codex and Claude Code. Other clients need their own stories.

## Technology choices

| Area | Proposed implementation | Reason and proof |
| --- | --- | --- |
| Runtime | One `engine/cmd/agent-crew` entry point and small packages under `engine/internal/`. Pin the Go toolchain, module and sums. | Users download one program. Exercise the same bytes for diagnostics, installation, recovery, evaluation and learning. |
| CLI and child processes | Go `flag`, `context`, `os/exec`, native client event streams and bounded subprocess lifetimes. | Reuse a single command surface and allow only declared child operations. Validate deadlines and missing observations on both clients. |
| Distribution | Pre-rendered client data and catalog via `go:embed`, SHA-256 inventories, reproducible release flags and `CGO_ENABLED=0`. | Embed data before compiling. Assemble full plugins afterward. Keep evaluator-only inputs separate. Rebuild twice and run on each target. |
| Settings | Strict TOML and JSON parsing with source ranges and post-edit validation. Select the TOML parser against the existing merge corpus. | Preserve custom settings byte-for-byte outside managed spans. No whole-file reformat and no Python fallback. |
| Persistence | Go `database/sql` with a pinned `modernc.org/sqlite` version. Separate launch ledger, project databases and shared catalog. | Local transactions and unique keys handle restarts and duplicate events. Test under load and with interrupted writes. |
| Retrieval | Filter on consent, current version, approval and applicability. Use indexed fields and deterministic term ranking in Go. | Keep lookup local and inspectable. Evaluate embeddings only after a measured search miss and on the same frozen cases. |
| Cases and reports | Git snapshots, Go checks, SHA-256 identities, strict JSON decoding, JSON Lines checkpoints and derived Markdown. | Keep checker inputs independent of summaries. Explicitly detect repeated keys, unknown fields and malformed numbers. |
| Accounting | Exact decimal or scaled integer arithmetic, versioned price data and monotonic durations. | Reconcile each client in its own units and preserve unknown costs. |
| Integration | Existing client CLIs, documented Git, shell and Node.js tools where needed, optional office integration. | Keep the existing office module independent. A user project may have its own toolchain. No Agent Crew workflow may invoke Python indirectly. |

The proposed targets are `darwin/amd64`, `darwin/arm64`, `linux/amd64` and `linux/arm64`. [Early measurements](stories/AC-01-06.md) and [native qualification](stories/AC-12-02.md) are separate gates. The [existing release limits](../../docs/release.md) apply until new limits have evidence and review.

## User journeys to preserve

These examples describe the proposed interface for a future release.

| User intent | Proposed entry point | Story |
| --- | --- | --- |
| Check a clean machine offline | `./agent-crew --doctor --target both` | [Pre-install diagnosis](stories/AC-09-01.md) |
| Preview customized defaults | `./agent-crew install --target both --balanced --dry-run` | [Read-only plan](stories/AC-08-04.md) |
| Apply a verified local install or upgrade | `./agent-crew install --target both --balanced` | [Recoverable activation](stories/AC-08-05.md) |
| Match Codex plugin roles | `./agent-crew install --target codex --roles-only` | [Codex package](stories/AC-12-05.md) |
| Add the CLI for the lightweight Claude plugin | `./agent-crew install --target claude --cli-only` | [Installation plan](stories/AC-08-01.md) |
| Restore a prior installation | `./agent-crew --target both --rollback` | [Rollback](stories/AC-08-06.md) |
| Inspect a plan without inference | `agent-crew eval preflight` | [Experiment identity](stories/AC-05-01.md) |
| Verify project opt-in without writing | `agent-crew learn status` | [Read-only operations](stories/AC-06-03.md) |
| Inspect and explicitly enroll this verified project | `agent-crew learn enable` followed by owner confirmation | [Consent](stories/AC-06-07.md) |
| Inspect pending reviews | `agent-crew learn review` | [Review queue](stories/AC-07-08.md) |
| Share an approved general version | `agent-crew learn share` followed by owner confirmation | [Shared example](stories/AC-07-05.md) |
| Withdraw a lesson or a shared version | `agent-crew learn withdraw` followed by owner confirmation | [Withdrawal](stories/AC-07-07.md) |
| Stop capture and guidance on both clients | `agent-crew learn disable` | [Disable](stories/AC-06-06.md) |
| Remove private project records after confirmation | `agent-crew learn delete` | [Scoped deletion](stories/AC-06-06.md) |

Preserve supported flag combinations from [installation options](../../docs/install.md#options). The optional `install.sh` can fetch a verified binary for an online install or requested update. Until a release includes the native executables, the launcher keeps its embedded doctor. From that release on, diagnosis, rollback and offline operations require a verified local file. Explain the changed launcher behavior in the upgrade notes.

On a clean Codex profile, roles-only setup provides the local CLI and native roles. During standalone migration it also backs up and retires managed loose skills. Personal files and Claude stay untouched. Public Codex marketplace and ZIP listings use that verified host installation. Full target-specific archives carry their own matching executable. On Claude, CLI-only setup installs just the CLI and its receipt for users of the lightweight plugin. [Delivery channels and release transitions](../changes/package-native-releases/design.md#distribution-channels)

Record the reviewed [release scope](../changes/package-native-releases/design.md#conditional-mac-release-dependency) before staging. Ordinary releases retain standalone macOS and both client packages without the office. Every release still needs the full Validate run on its commit, including the webkit job and the integrated plugin build checks. Only the integrated ZIP, its qualification and its readback are conditional. Only a release declaring the [integrated Apple silicon Mac plugin](stories/AC-12-08.md) requires its separate prebuilt ZIP for Codex, Claude Code or both. The ordinary Darwin arm64 `agent-crew` CLI handles learning. The optional `crew` helper serves the office viewer and hooks. Check both identities, relocation, roles, settings and rollback on a clean Mac without Python or a Go compiler. Office recording is per client. Replacement and rollback may keep recordings, with recording continuing or staying paused until the owner chooses Resume. Explain that turning off recording deletes them. Only when the owner chooses deletion, get confirmation for each affected client and verify cleanup, including the scheduled job, and stop if it is pending. Never turn recording on or resume it without the owner’s choice. Learning requires independent, explicit per-project consent.

## Contracts between changes

| Producer | Record and invariants | Consumers |
| --- | --- | --- |
| C01 | Candidate digest, completion, shared checks, process obligations and evidence gaps. Observation carries event and run ID, sequence, actor, candidate, check, expectation, result and a local reference. | C02, C05, C06, C10, C13 |
| C02 and C03 | Case and family identity, frozen split, allowed tree, explicit regression test permissions, protected assertions, source clearance, client and profile identity, observed settings and isolated inputs. | C05, C14 |
| C04 | Stable pilot ID, approved manifest, stage and slot, unique launch, prior attempt, charge source, state and elapsed time. Reports are derived. | C05, C10 where applicable, C14 |
| C05 | Manifest identity and independent checker interface, including separate digests for labels, recurring failure signatures and scoring policy. | C14 builds the real study inputs and replays the metrics. |
| C06 and C07 | Project ID, consent revision, minimal observation, correction, last substantive update and authoritative decisions. Shared copies have separate scope and version. Recovery rechecks current restrictions independently of restored records. | C13, C14 |
| AC-08-07 | Shared catalog reader verified only against fixtures and expected records. | AC-08-04 verifies preview, AC-09-01 verifies diagnostics, AC-12-01 verifies production data and AC-12-02 checks the binaries. |
| C12M · AC-12-08 | For a release declaring the integrated plugin, provide the reviewed local Mac archive, measured size, paths, digests, modes and native installation evidence. | Only that release’s AC-12-06 inventory, AC-12-07 mirror rehearsal and C15 promotion checks |
| C08 to C12 | Target, release identity, embedded data manifest, verified package inventory, receipts, supported capabilities and recovery information. | C13, C15 |
| AC-14-07 | Readiness evidence bound to scope, experiment identity and offline checks. Use simulated decisions while building the runner. | C04 and C05 at live dispatch, C15 rehearsal |
| AC-15-02 | Current Critical hold or verified release decision for the final candidate and inventory. | Each authorized release or marketplace promotion, including retries |

Keep one owner for shared command dispatch, format versions and migrations. Parallel writers own separate packages and fixtures. Integrate their registrations through the owner. Recheck the proposed base before creating an isolated worktree. Preserve unrelated checkout changes.

## Lesson lifecycle

1. Learning starts disabled after installation. The owner reviews the exact project, checkout roots, participating clients, local storage, retention, sharing and possible model exposure, then explicitly opts in. The disclosure says that expired drafts are blocked from use but stay on disk until cleanup or deletion. Codex and Claude Code consult the same machine-local decision outside Git. Declining, cancelling, unattended setup and pilot approval leave an unregistered project disabled.
2. A confirmed mistake creates one pending incident. The required record is what was expected, what happened, what failed, likely cause or uncertainty, when the lesson applies, risk, evidence reference and candidate. A correction adds the fix, successor, check and unaffected control. The helper confirms a save only after commit.
3. Reviewers can return to the [private queue](stories/AC-07-08.md) after the session to inspect evidence and the time left, assign independent checks and resolve disagreements. A pending version needs independent approval for its exact text, evidence and permitted use. A code approval never doubles as lesson approval. A rejected version is unavailable. Edited versions re-enter review and invalidate old approvals.
4. An unapproved draft expires at 30 days since its last substantive edit. Enforce expiry at access and commit time, including quarantined evaluation drafts. Late repairs and replay cannot reopen expired records. Physical pruning waits for a permitted write or owner cleanup. It leaves pilot receipts and reports intact. Approved records remain until retired, superseded or deleted.
5. Search after intake, before planning or editing. Repeat only when the context changes or unexpected evidence appears. Recheck authority and applicability before delivery. If a store cannot be read safely, report unavailable and continue ordinary work.
6. Record [per-version feedback](stories/AC-07-09.md) only when permitted. Keep relevance, actual use and effect separate. Harm suspends local reuse pending review. An authorized withdrawal for harm also blocks affected generalizations through a private mapping. [Regression test proposals](stories/AC-13-08.md) require a separate implementation decision. Open proposals stay in the private store and expire after 30 days.
7. Disable stops capture, feedback, lookup and pending delivery on both clients, including direct trial text. The disable message says that expired drafts are blocked from use but stay on disk until cleanup or deletion. Re-enabling cannot restore queued operations. Confirm deletion separately. Explain which approved shared copies have separate withdrawal controls before erasing the private links and local records. Deletion cannot clear an existing harm hold.

| Intended use | Required decision | When to hold |
| --- | --- | --- |
| Simple or Standard, local | One independently assigned agent verifies executable evidence. | Author reviewing own draft, missing control or unclear assignment. |
| Complex, local | A verifier reproduces and checks the repair. A separate reviewer challenges scope and tests a counterexample. | Missing proof stays pending. Disagreements require human resolution. |
| Critical | A human clears the exact version for Critical use. | Earlier lower-risk approval is insufficient. |
| Across projects | A human approves a separate generalized rule and synthetic example for an explicit audience. | Source IDs, private links, source code, incident evidence or a changed version prevent reuse. |

Enforce authority at the helper boundary. Validate actual role assignments and separate human actions from agent operations. A caller-supplied role label is insufficient. Keep unresolved decisions pending if a client cannot establish independent authority. An agent running as the same operating system user is outside the protection boundary of owner confirmations, including enrollment, Critical lesson approval and pilot stage approval. The helper can refuse a noninteractive call or a role claim, and cannot detect an agent that drives a terminal or edits local records. Do not copy transcripts, hidden answers, credentials or raw tool output. A local lookup can still place approved text in a model request, so disclose that path before enabling it.

## Verification

Each story has two open tasks. First capture a failing example or a measurable baseline. Implement the smallest behavior in scope, then demonstrate the positive case, the boundary failure and an unaffected control. For a measurement story, preserve the measured result, assumptions and missing targets. A negative finding is useful evidence and cannot establish support.

Record the story ID, candidate digest, relevant revisions, exact commands, environment, expected and actual results, sanitized evidence location, limitations and required verdicts. Keep private evidence outside Git. Close a story only on the tested candidate. Reopen affected checks after a material change.

- Reassess risk at the start of each change with `architect`. Story cards describe implementation risk separately from the risk of a benchmark task or lesson. When work ships together, use the highest applicable level. Apply [the review policy at the reference revision](https://github.com/belevtsev/agent-crew/blob/cc81f9767a45c0f4ff8867341b30617a932ab5ff/skills/agent-crew/references/review-policy.md) to the actual work, including Critical handling for access, shared contracts, persistence, concurrency, releases or spending.
- Use `coder_pro` for cross-module changes and `docs_writer` for shipped text. A fresh `verifier` reruns focused checks. Use the required independent `reviewer` and Critical `risk_reviewer` on the same content. A lesson decision remains separate.
- Once the engine exists, run `go -C engine test -count=1 ./...` and `go -C engine vet ./...`. Use `CGO_ENABLED=1 go -C engine test -race -count=1 ./...` on a supported native runner. Release binaries use the independent CGO-disabled build.
- Follow [AGENTS.md](../../AGENTS.md) for every installer or client test. Put manual steps in one POSIX script and run `sh tools/disposable.sh /absolute/path/steps.sh "$PWD"` from the root. Never set HOME yourself. No credentials in arguments. Use self-isolating suites directly and follow the [live guide](../../docs/live-evaluation.md) only for separately approved trials.
- Office recording cannot be turned on under `tools/disposable.sh`, because recording refuses a HOME that differs from the account’s home folder. As a planned exception for recording checks only, run them in a separate macOS account created for testing, or on a clean CI runner that keeps its own HOME, in both cases with a logged-in GUI session so the cleanup job can load. Never run them in the owner’s own account. Record this exception in AGENTS.md before the first such run. If no such runner can turn recording on and observe the job, report the checks as unverified.
- Run user workflows with Python absent, then with failing interpreter stubs and child-process observation. Include hooks, nested tools, preview, installation, migration, check, offline diagnostics, recovery and every public evaluation path. Keep developer Python, tests, builders and release automation in a separate environment.

### Compatibility checks for future changes

| Area | Evidence beyond the story fixtures |
| --- | --- |
| C01–C05, C10 | `test_evals`, `test_live`, `test_live_coverage`, `test_native_launches`, `test_verification_trace`, `test_acceptance_histories`, `test_evidence_invariants`, `test_release_evidence`, `test_story_eval`, `test_role_evaluation`. Keep the v5/v6 readers separate from the native reader until parity, then remove them. |
| C06–C07, C13–C14 | New clock, duplicate delivery, competing writer, actor identity, scope, deletion, expiry, read-only, denied access and receipt fixtures. Both native client event formats with simulated clients. |
| C08–C09 | `test_installer`, `test_balanced_installer`, `test_merge_settings`, `test_doctor`, `test_doctor_profiles`. Exercise the pinned predecessor’s receipts, case-sensitive and insensitive filesystems, interruption and user edits. |
| C11–C12 | `test_archify`, `test_build`, `test_plugin_packages`, `test_claude_directory`, reproducible balanced and premium builds, target-native smoke and staged public verification. Check both release scopes with fixtures. |
| C12M | For integrated releases, also require `test_integrated_plugins` and native Apple silicon checks on the actual ZIP for Codex, Claude Code and both together. Recording checks use the recording runner described above. |
| C15 | `test_release_gate`, `test_release_workflows`, `test_ci_scope`, the full Validate run on the release commit (macOS and Linux test jobs, integrated plugin build checks and webkit) and independent release preflight. |

Install [development requirements](../../README.md#development) for the existing contributor checks. Run affected modules and full offline validation for ordinary code changes where appropriate. For documentation-only or skill and role text changes, follow the exact path-based selection and CI boundaries in [AGENTS.md](../../AGENTS.md). For any changed measured guide, include the prompt budget check with the prescribed tokenizer. A simulated client or archive inspection cannot establish native session behavior.

## Before pilot or publication

[AC-14-07](stories/AC-14-07.md) governs the first live pilot start and each continuation. [AC-15-02](stories/AC-15-02.md) governs actual release promotion. C12 packaging rehearsals can finish independently of those operational checks. Rebuild the final client artifacts after workflow changes. Recheck every declared channel against those exact bytes on each attempt. Exercise exclusion with the integrated ZIP and its qualification absent and inclusion with missing, stale and valid evidence. Fixtures cannot qualify the integrated plugin. Test a Critical finding arriving after green CI, a resumed draft, a changed predecessor and a blocked marketplace update. Real release authority remains separate from trial approval.

## Rollback

On a bad recommendation, withdraw it and stop learning independently of normal tasks. On a failed pilot, preserve all receipts, suspend dispatch and reconcile uncertainty. On a broken update, restore the matching executable and profiles from verified local backups. Before any restored library serves advice, verify current consent and reconcile later withdrawals and local suspensions. If current authority is missing, keep learning unavailable and continue ordinary work. Refuse incompatible writes to a newer store. Avoid downgrading a database in place. Preserve all earlier release checks until their replacements have passed parity tests.
