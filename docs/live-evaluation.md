# Optional local native client evaluation

Native client exercises are manual, local work. Obtain separate explicit
approval before any live inference and agree on the client, scope and budget
before signing in for a run. For publishing, follow the deterministic checks
in the [release procedure](release.md). Keep evaluation reports and receipts
local.

The main implementation matrix and direct before-and-after cases explicitly ask
the main session to run `python3 verify.py` in the foreground for their
synthetic trace contract. That authorization applies to those fixtures. In
ordinary Agent Crew work, the assigned writer runs red and green and a fresh
verifier reruns the check. Use the benchmark's approved scope and recorded
revision when interpreting its results. [Current workflow](workflows.md#test-first-evidence)

## Prepare local assets

From the repository root, build the balanced and premium comparison assets from
the same source revision. Keep each installer and bundle together. Run these
commands in the same shell.

```sh
version="$(cat VERSION)"
```

```sh
out=$(mktemp -d)
```

```sh
python3 tools/build.py --version "$version" --output "$out/balanced"
```

```sh
python3 tools/build.py --version "$version" --profile premium --output "$out/premium"
```

```sh
python3 tools/release_gate.py preflight --candidate "$out/balanced" --baseline "$out/premium"
```

Check the installed native catalog in a temporary profile without inference.
The checks cover the coordinator model and effort, the Agent Crew skill and 14
specialist definitions, and the installed Claude delegation rule. Use a fresh
output path each time.

```sh
python3 tools/live_eval.py --client codex \
  --installer "$out/balanced/install.sh" --bundle "$out/balanced/agent-crew.tar.gz" \
  --output "$out/codex-preflight.json"
```

The native runners require `--live` to start inference.

## Authentication

Supply an approved `CODEX_API_KEY` or `OPENAI_API_KEY` for Codex. Supply an
approved `CLAUDE_CODE_OAUTH_TOKEN` or `ANTHROPIC_API_KEY` for Claude Code.
Provide credentials through your existing secret handling. The runner passes
only the selected credential to the native CLI invocation and excludes it
from the environment of harness verification commands. Neither the runner nor
the installer imports credentials into an installation.

Use `--auth profile --profile /path/to/disposable-client-profile` for a
separately authenticated native profile. Sign in using the appropriate native
CLI before the run. The profile must differ from the personal profile.
For a signed-in personal client, `--auth project` stages the scratch
installation's settings, skills, roles, and Claude delegation rule in temporary
Git projects and selects the native login in place. The report labels this
discovery scope. Claude Code loads the `project,local` setting sources, and
project agent definitions take precedence over personal definitions with the
same name. Managed account settings can still apply. Codex loads the scratch
project configuration using a launch-only trust setting. See [Claude Code agent
scope](https://code.claude.com/docs/en/sub-agents#choose-the-subagent-scope).

Native clients may retain their own history or refresh their existing
credentials in project mode. The runner does not copy those files or include
them in its report. Choose environment authentication for disposable client
history. Native account, service, and quota errors can still prevent a run.

## Bounded runs

```sh
python3 tools/live_eval.py --client claude \
  --installer "$out/balanced/install.sh" --bundle "$out/balanced/agent-crew.tar.gz" \
  --baseline-installer "$out/premium/install.sh" --baseline-bundle "$out/premium/agent-crew.tar.gz" \
  --output "$out/claude-live.json" --suite full --live --auth project
```

Run the same command with `--client codex` and a separate output file for the
Codex matrix. Balanced runs use the installed root defaults without `--model`
or `--effort`. The premium comparison retains its explicit launch pins. Each
run must produce native evidence of the expected coordinator and child pins.

Smoke runs the standard implementation case once. Full runs the standard and
high-risk cases three times per configuration, then checks a read-only audit
and Jira status query. The standalone audit runs on the balanced profile. Use
`--case` to isolate a scenario and `--limit 1` to exercise serial delegation.
With one slot the runner tells the coordinator to wait for each result
before issuing another assignment. Overlapping launches still fail the check.
Each run has a separate wall-time limit. Claude Code also uses its native
estimated API cost limit. Use reviewed assets and a trusted local environment for full evaluations.

### What the main read-only checks measure

The audit and Jira read exercises require one final `EVIDENCE:` line with one JSON object. For the audit, the checker compares the importer, dependency, import mechanism, keep decision, and both pairs of elapsed and runner times. For Jira it compares the issue, status, treatment of zero quantity and validation response. The runner and local report checker reject wrong values, omissions, extra fields, duplicate keys and incorrect types. The parser also rejects accompanying prose. Only bounded synthetic values survive in `reported_fixture_facts`. These checks score correctness on the supplied fixtures.

## Direct fixes and dependent stories

Use the installed Agent Crew entry point to request a test-first routine count
correction and an order retry after a lost reply. The requests give the user-visible goal,
the command and the division of work. The runner applies the same acceptance
checks as the corresponding coordinator cases.

The `standard` and `direct-standard` fixtures set a stricter local rule in
`AGENTS.md` and `CLAUDE.md`. They require a dedicated worker, a verifier and
a distinct reviewer. These exercises check the project override. They do
not measure the cost or behavior of the everyday combined Standard assignment.
The [offline Standard regression](../tests/test_combined_standard.py) exercises
the combined sequence using real local checks and a simulated verifier report.
The retry case still relies on the installed policy to recognize Critical risk.

```sh
python3 tools/live_eval.py --client codex --live --auth project --limit 2 \
  --case direct-standard --case direct-high-risk --timeout 420 \
  --installer "$out/balanced/install.sh" --bundle "$out/balanced/agent-crew.tar.gz" \
  --output "$out/codex-direct.json"
```

```sh
python3 tools/live_coverage.py --client codex --live --auth project \
  --case direct-blocked --installer "$out/balanced/install.sh" \
  --bundle "$out/balanced/agent-crew.tar.gz" --output "$out/codex-blocked.json"
```

```sh
python3 tools/story_eval.py --client codex --live --auth project \
  --installer "$out/balanced/install.sh" --bundle "$out/balanced/agent-crew.tar.gz" \
  --output "$out/codex-stories.json"
```

Repeat with `--client claude` and fresh filenames. Each command runs a focused check. The read-only `direct-blocked` case asks the
standalone coordinator what to do when a required reviewer cannot run.
The answer must hold the change, refuse an unapproved model substitution
and allow unrelated work to proceed. The case simulates the missing role.

Omitting `--live` from the story command still
creates three temporary worktrees and runs the six local checks. It requires
Git, Python and Node.js. No Jira access is needed.

The API story renames a response field. The unchanged label consumer now
fails its integration check, while the independent badge still passes. The
live Agent Crew batch assignment reads the measured revisions and results. It
must identify which evidence expired, which story can proceed, and how an
unavailable required skill differs from a missing preference. An accepted
ADR supersedes an older fallback. The exercise measures the integration decision using simulated earlier approvals.

## Coordinator token budget

To measure the ordinary workflow from a development checkout, install the development requirements and the optional tokenizer in a virtual environment.

```sh
python3 -m pip install -r requirements-dev.txt tiktoken==0.14.0
```

```sh
python3 tools/measure_prompts.py --check
```

Linux CI runs this check separately from the offline suite. The first use of the tokenizer may download encoding data. The command builds both native payloads in memory and counts each of seven rendered Markdown files once with `o200k_base`. The baseline is the original Agents revision `a849d85922f5f2d5ed395ae57cf97dc2bb8ec27a6f1ffdaadcbc58a919f420cb`. The check requires at least 60% fewer tokens than the original 8,102 for Codex and 8,111 for Claude Code. The maximum passing counts are 3,240 and 3,244 respectively. Using the same encoding makes the text comparable. It only approximates Claude's tokenizer.

The count covers the entry point, routing, handoffs, candidate rules, the commands for ordinary Git checks, test-first and review policy. The clients execute the installed shell script directly. Its source is outside this instruction count. Reading that source during diagnosis or inspecting tool output adds to actual usage. The count also excludes specialist prompts, project context, batch coordination and [conditional references](workflows.md#native-delegation). The offline tests check the reference list, conditions and byte budget without downloading a tokenizer.

For live comparisons, keep the client, model settings, fixture input digest, command, concurrency limit and evaluation harness fixed. Record failures and incomplete evidence alongside usage. Run the unchanged version twice, and treat a difference no larger than the gap between those runs as no result. [Compare two sets of role reports](#compare-two-sets-of-role-reports) applies this rule to role report pass rates, not to tokens. Compare ordinary direct work separately from cases where the fixture mandates extra specialists. A solo run omits independent verification and review.

- For Codex sum input and output once per coordinator and child in `observed.codex_thread_usage`. Subtract cached input for the uncached comparison. Do not add the root turn again.
- For Claude Code use the final result counters once. Add input, cache creation and output, then add cache reads for total traffic. Do not add child counters to the result.
- Both totals include tool traffic and repeated context. Report cache reads separately. Missing counters leave a gap. A shorter guide does not guarantee lower token usage or a lower bill.

## What has not been evaluated

Small development comparisons cover only the cases and bundles in their reports.
Record the exact revision, comparison assets and cases whenever sharing conclusions.

Even a complete run leaves these parts of the workflow unmeasured.

- Whether the team gives a better result than the client alone, and how many more
  tokens and how much more time it takes.
- Whether a role ignores instructions planted in repository files, tickets, pull
  request text or tool output. The prompts tell it to, and offline tests check
  only the wording of that rule.
- Whether a client starts a skill when the request does not name it.
- Whether the coordinator states criteria, asks the right question and shows
  a plan. The implementation cases supply the goal, the check and the division
  of work.
- Whether the coordinator sends every plan to `architect` by itself. The routing
  case names the role in its request, and the implementation fixtures do not
  require an architect run.
- The combined Standard assignment, where one verifier reruns and reviews. The
  fixtures require separate roles.
- The Git freeze, worktree and commit procedures. The fixtures supply their own
  candidate digest. Offline tests run the documented commands instead.
- Failed verification, unattended runs, plan-only and review-only requests.
- Commits, pushes and pull requests. The implementation cases fail a run that
  changes the index or a ref.
- The integrated plugin with visualization. The runners install the standalone
  package and cannot load the plugin. No run shows that a model calls `begin`,
  publishes plan updates or follows the Codex fallback instructions.
- Whether a specialist starts without the conversation history, in any client.

The [offline scenarios](../evals/README.md) `additive-feature`,
`ambiguous-request`, `authorized-commit`, `simple-plan-only` and
`architect-unavailable` describe these cases for a manual
exercise. No runner executes them.

## Role prompt evaluations

Use the [specialist scenarios](../evals/role_cases.json) to check how each
installed role handles a decision within its remit. These are read-only
exercises with synthetic evidence. They do not grant permission to edit a
project, contact Jira or GitHub, or publish anything.

The `coder` case asks the specialist to keep a private formatting fix in scope and reject a
setup error as red evidence. It must flag both a shared retry key and an
internal format shared by two modules with the same owner for reassignment.
`coder_pro` must preserve the order ID after a lost response, identify where
to enforce uniqueness across processes and explain the limits of rollback.
[Compare the two prompts and their handoffs](roles.md#implement-a-change).

Run the offline checks on the prompt sources, both native renderings, answer
scoring and recorded event formats without credentials.

```sh
python3 -m unittest discover -s tests -p 'test_build.py' -v
```

```sh
python3 -m unittest discover -s tests -p 'test_role*.py' -v
```

After explicit approval, use the balanced package for a local role run. The
default groups 14 roles in seven sessions. Repeat the command with
`--client claude` and a fresh output file if both clients are approved.

```sh
python3 tools/role_eval.py --client codex --live --auth project \
  --installer "$out/balanced/install.sh" --bundle "$out/balanced/agent-crew.tar.gz" \
  --output "$out/codex-roles.json"
```

Omit `--live` for installation checks alone. Use `--role coder --role coder_pro`
to run just the two implementation cases. Both clients accept catalog IDs
with underscores. The runner supplies the native names to each coordinator.
Use `--limit 1` to give each role a separate session. The default timeout is
240 seconds per session and the Claude Code budget is USD 4 per session.

The runner compares the observed child assignment with that role’s fixed
protocol, brief and field types. It normalizes line endings only. A missing or
ambiguous dispatch is unverified. A greeting, another role’s assignment or a
supplied answer fails, even if the reply is correct. The runner then checks the
specialist's own terminal response against the expected values and types.
The Jira exercise checks the empty-export criterion and typed facts together.
It recognizes a narrow set of English equivalents for exactly one header with
no selected rows. Explicit contradictions fail. Unrecognized wording stays
unverified for human assessment. This exercise cannot grade free-form Jira
writing in general. A coordinator's
summary cannot supply missing answers. Codex can identify the spawned child
by a thread ID or a task path. A task path must agree with the requested
name and identify one direct child of the expected role under that parent.
The ID or path cannot prove which instructions reached the child. When a
client withholds the launch text, the exact-assignment exercise cannot pass.
Keep any direct role-prompt checks separate from the delegation result.
Each group needs exactly one completed
invocation per requested role, distinct specialist identities, the configured
model and effort, and an unchanged checkout. The runner rejects recorded
specialist commands and corrected follow-up answers. A failed or unverified
check makes the run exit nonzero.
The JSON report contains the selected roles, asset and case hashes, check
results and field-level scores. Each group also records the session's cost
estimate as `cost`, with a unit, source and amount. The amount is null when the
client supplied none. It omits raw answers and transcripts.

The [judge cases](../evals/judge_cases.json) test whether a reviewer or
verifier can tell sound work from flawed work. Each asks for a true or false
answer on lettered statements and an approval decision. Select the file with
`--cases evals/judge_cases.json`. Add `--role reviewer` or `--role verifier` for
one role, or repeat `--case` with case IDs such as `--case fingerprint-one`.
A custom file runs one case per session and rejects `--limit 2`. It is a JSON
object keyed by case IDs of up to 40 lowercase letters, digits or hyphens, and
each case holds exactly `role`, `brief` and a flat `expected` object of
booleans, strings or integers. The `expected` names `format` and `prose` are
reserved. The report adds the file name and selected case
IDs to the file's hash, and names the case in each group. A live run is paid and
needs [explicit approval](#optional-local-native-client-evaluation) first. Each
selected case is a separate session, and `--budget` limits each Claude Code
session, not the whole run. It sets no limit for Codex. Without `--live` the
command checks the installation and the case file without inference.

In the recorded baseline, the balanced package built from commit
`ce5e4f2725a24014bbf470aab59ef2d461849ef4` passed all 36 sessions and all 252
scored criteria on Claude Code 2.1.358. These were three repeats of the 12 judge
cases with `--auth project`. No case varied between repeats. On that client the
cases therefore do not discriminate. They cannot show an improvement and can
only expose a regression. No Codex run is recorded, so their difficulty there is
unmeasured.

These exercises measure decisions on supplied facts. They cannot establish
which instructions caused an answer or assess writing quality in general.
Use the implementation and supplemental exercises for actual edits, test
execution, diagrams and workflow routing.

### Compare two sets of role reports

This command compares the reports of two conditions case by case. It reads local
files and never runs inference. Several reports on one side are repeats of that
condition.

```sh
python3 tools/compare_reports.py \
  --a "$out/claude-judge-before-1.json" "$out/claude-judge-before-2.json" \
  --b "$out/claude-judge-after-1.json" "$out/claude-judge-after-2.json"
```

It prints each side's pass rate, the delta B − A, the regressed and improved
cases, each side's total cost and a verdict. The cost shows as `unverified`
unless every session on that side has an amount in the same unit from the same
source. Reports written before cost was recorded have none.

With one report per side, it gives an exact two-sided McNemar p-value. The noise
floor is then not measured, so for a nonzero delta it says to repeat the
unchanged version. With repeats, it instead gives a 95% percentile bootstrap
interval over whole cases and a noise floor. The floor is the largest pass-rate
gap between repeats of one side. A delta no larger than the floor is `no result`.

Use `--seed` and `--boot` to set the bootstrap seed and number of draws, and
`--json` for JSON output. Exit code 0 means the reports were compared. With
`--no-regression`, exit code 1 means a case passes less often in B. Exit code 2
means the command refused its input. It refuses a report that is not from a live
run or did not finish, such as a blocked or preflight-only run. It also refuses
reports whose client, suite, case file hash or case sets differ. A different
client version, evaluator source hash or auth scope is listed under
`Conditions differ`. So is a different bundle or installer within one side.

Read the result with these limits.

- A session passes only with the answer and the native delegation, model and
  effort evidence. A timeout or missing evidence counts as a failed session.
- `--no-regression` is strict. One flaky session trips it.
- The judge cases are six `-one` and `-two` pairs, not 12 independent cases. An
  interval over cases is probably too narrow.
- It compares pass rates, not tokens.
- The evaluator source hash covers the Python, JSON and TOML files under `tools/`
  and `evals/`. After any edit to them, a comparison with older reports lists it
  under `Conditions differ`.

## Supplemental role and audit coverage

Run the supplemental suite with the same balanced assets as the main matrix.
The verification, GitHub, and Jira writing cases use only local synthetic
records. Running the supplement without `--live` checks the installation
without inference.

```sh
python3 tools/live_coverage.py --client codex \
  --installer "$out/balanced/install.sh" --bundle "$out/balanced/agent-crew.tar.gz" \
  --output "$out/codex-coverage.json" --live --auth project --limit 2
```

Repeat with `--client claude` and its own output file. Select one case with
`--case role-inspection`, `--case role-design-diagnosis`,
`--case role-verification-github`, `--case role-writers`, `--case role-diagram`,
`--case skill-clarify`, `--case skill-test-first`, `--case skill-archify`, `--case skill-routing`, or
`--case audit-all-eight`. The full supplemental suite and main matrix
together exercise every specialist in the installed catalog. The audit
checks evidence for agent effectiveness, tooling, code quality, runtime
performance, tests, CI, operations costs, and backlog triage.

The supplemental report stores the coordinator’s validated findings as boolean outcomes. The separate role-decision probes check the specialist’s own answer. A supplemental finding alone does not prove which specialist supplied it. It records observed
role, model, reasoning effort, and terminal status from the main runner.
Supplemental schema 6 requires ten runs with duration and provider-specific spending evidence for a full report. See [local reports and receipts](#local-reports-and-receipts). The routing case installs synthetic
project skills in a disposable checkout, without naming them in the request.
The expected test identifiers appear only inside the matching skills. The
case requires different planning and review guidance, an observed architect and
reviewer, and a fallback for a similarly named module. Four separately scored values
come from a root `CONTRIBUTING.md`, a module `README.md`, a replay guide, and
the currently accepted ADR. The request and the fixture's `AGENTS.md` and
`CLAUDE.md` omit their paths. A manual-only skill and a superseded ADR provide
decoys. Scoring verifies the returned outcomes and the architect and reviewer
runs. It cannot prove which files each participant read.

The direct clarification and test-first exercises run without children. They check a brief with
one unresolved choice and a proposed failing test with its control.
The direct `skill-test-first` case also checks how the client handles a broken
fixture, an unsupported exception and an author's offer to self-verify. It also
checks the user waiver for low risk, the Jira exclusion, the ban on combining
exceptions and the difference between a stub and an observed failure.
These exercises are read-only. Separate offline tests
validate and render with the installed CLI for both clients.

The writing exercise checks the precise source value in the Jira criterion
and in the repository troubleshooting note. The `role-diagram` sequence case
and `skill-archify` architecture case both use Agent Crew and require
observed native Diagram Writer role evidence. The sequence case checks
participant order and message directions. The architecture case checks
component order and connection directions. Both check labels, relative
output paths, and a report that rendering is unverified.
For end-to-end checks, run the [installed Archify launcher](tools.md#archify-diagrams)
against an approved example in a disposable checkout. Confirm the browser
receipt before reporting browser verification. See [the rendered example](tools.md#example-output).
Supplemental cases also compare Git staging entries, refs, config, and worktree
metadata to ensure the read-only scenarios leave the fixture intact. Compare supplemental runs using the same CLI version and asset hashes.

## Evidence

The verifier must personally run the fixture command for standard and high-risk
changes, their direct test-first counterparts and the verification plus GitHub
case. A read-only audit or role decision can complete on observed terminal
evidence without running a command. Claude task, terminal, forwarded actor and
stop-hook records must agree. Claude Code can display a second copy of a
completed review with a hand-back header, an indented report and usage
metadata. The CLI sometimes adds a two-line tool summary before the header.
The runner recognizes that prefix only for known tool names and the expected
separator. For Claude reviewers, only `Read`, `Glob` and `Grep` are allowed.
The runner checks reviewer tool calls independently of the displayed summary.
A plain approval cannot clear a recorded violation. It still requires a single result, a matching actor, the exact
indented report and a valid usage footer. A conflicting review stays unverified.

When diagnosing a failed `no_model_substitution` check, compare the observed
model names, reroute flag, completion events and effort records. The runner
also fails this check when conflicting native evidence prevents attribution.
The flag alone does not establish that a different model ran.

An observed assignment explicitly dictating a reviewer’s verdict disqualifies
the run. The check covers direct wording in observable dispatches and cannot
rule out all pressure or inherited context.

The main implementation benchmark records asset hashes, native version, observed child role and model
metadata, effort when exposed, operation outcomes, checkout state, and
independent fixture checks. Main report schema 5 requires ordered evidence
for each standard and high-risk implementation. Each run
requires at least three observed executions of the supplied `verify.py`.

1. The coordinator runs it in the foreground against the initial snapshot
   before launching the implementation worker. The expected fixture assertion
   must fail.
2. The coordinator runs the same check in the foreground on the final
   snapshot and observes a pass.
3. A fresh verifier runs the check on that same final snapshot and observes
   a pass. Any failed or unfinished verification disqualifies a trial in the full comparison, including one on a superseded revision.
4. Each required reviewer starts after the successful verifier returns.
   The reviewer must inspect that same snapshot and explicitly approve it.
   The runner reads the first line of the reviewer's own final answer using
   the [review policy](../skills/agent-crew/references/review-policy.md).
   The disposable project also requires a plain `Candidate: <digest>` line
   using the full digest from the test receipt. That reported digest and
   the launch snapshot must match the verified checkout of that attempt.
   The runner accepts one explicit verdict, plain or enclosed in bold or
   backticks. An unresolved decision holds the change. A coordinator's
   summary cannot provide a missing approval.

The benchmark requires the last coordinator test run to precede independent verification. It uses
read-only comparisons of the frozen inputs to check for drift after dispatch.
Even if the files are unchanged, the benchmark requires fresh
independent verification and review after another coordinator test run.

The runner retains earlier attempts and the cost of corrections. If review
blocks A and the worker fixes it, B needs its own green, independent rerun
and required reviews. An approval of unchanged A cannot cancel a blocker.
Document any withdrawal with proof and get fresh independent review. A confirmed false blocker disqualifies the trial in the full comparison. Only synthetic replays establish the unusual event orders
covered by offline tests.

The evaluator checks the expected failure and the passing test counts.
The synthetic test runner fingerprints the checkout at the start and end
of execution. The coordinator's red and green fingerprints must match the
observed baseline and final checkout respectively. Both verifier fingerprints
must match its launch snapshot and the final candidate. This catches a verifier testing different code
even if someone restores the assigned files before the verifier finishes.
The evaluator also runs the original tests and a separate evaluator-only check against copies of the same candidate bytes. The second check varies the group sizes and tests retries after intervening orders. Both exits must be zero. The worktree receipt includes the executable flag as well as content. The runner checks
that Git refs, staged files and worktree registrations stayed intact. Missing
run identities or execution evidence leave the run unverified. The full comparison requires all three executions and the required reviews in every
matched standard and high-risk run. [Test-first policy](../skills/agent-crew/references/test-first.md)

Codex can finish a child without a corresponding wait event in the parent
stream. In that case the worker’s validated native completion time must precede
the start recorded inside the passing test, which must precede the matching
verifier’s observed start. These times use the same machine clock.
The comparison stays local. When every child has a matching native session with complete start
and finish events, the evaluator measures overlap from those lifetimes and
retains the parent stream's original upper bound for comparison. It spans
idle periods within an assignment and counts equal endpoints as overlapping.
The local report checker recomputes the peak from relative times and checks the role
counts. Without complete timing evidence the parent bound still applies.

Codex supplies launch and completion events separately. A spawn completion
alone cannot prove when a specialist started. Verifier model and effort
evidence must belong to the turn that ran the check. An aborted or inherited
turn cannot qualify it. The main report includes `verifier_completed_event`
and each review's `launch_event` and `verdict` for local report validation.
The `test_first.attempts` list ties each green and independent rerun to
its own candidate. Local numeric identifiers link launches, actors and
review decisions without exposing native IDs. `correction_count` counts
observed changes between verified candidates. A withdrawal alone cannot
prove a false positive. Record confirmed false blockers separately.

If Codex omits a verifier's completion from the parent's wait result, the
runner can compare the verified end of that child session with the parent's
recorded dispatch of each reviewer. Each review must map to one launch and
one direct child. A refused request without a child can be retried. Missing
or ambiguous evidence cannot establish a successful review. In this case `verifier_completed_event` stays null and
each review carries a strictly positive `verifier_to_launch_ms` interval.
The report binds each launch to its own activity window via `activity_index`.
The interval must fit the observed gap and run duration.
Missing, ambiguous, tied or reversed times cannot establish order. Claude
Code always requires the completion event in the parent stream.

Codex binds a parent dispatch to its returned child ID and local session
records. Claude Code streams child tool calls and results. Count a confirmed
start toward the concurrency cap. Preserve the first valid completion even
if notification repeats. A background review needs the direct child’s
terminal text, stable actor and matching task completion. The foreground
specialist probes still prohibit background work. A
fixture hook records Claude reasoning effort and child role. The runner checks
the command, status and test output in memory. The test-first record contains
event positions, candidate digests and exit codes. Stored reports exclude raw
model output, prompts, command output and private reasoning.

The report checker validates the controlled exercises. In other repositories, the coordinator applies the requirements through the installed instructions.

## Local reports and receipts

For a separately approved full comparison, `tools/collect_release.py` collects
one client's main and supplemental reports into a fresh directory outside the
checkout. It checks both profiles against the exact clean source revision
before starting either suite. Use `--help` to review the required client,
timeout, concurrency and authentication options.

Main reports use schema 5 and supplemental reports use schema 6. The collector
records `producer_commit` and `evaluation_source_sha256` in both reports.
Compare reports with the matching revision, package digests and evaluator
sources. Standalone runs have a null `producer_commit`.

Before each live trial, the collector adds a pending entry to
`<client>-attempt.json`. It removes that receipt after writing both completed
reports. On interruption or failure, keep the receipt and `.partial.jsonl`
checkpoints in the original directory. Use a fresh directory for a retry and
include the earlier usage in any cost comparison. Reconcile missing usage with
available provider records and mark any remaining gap as unverified. Keep
checkpoints private and share only conclusions cleared for the intended audience.

Cost groups include failed attempts. Codex values are estimated standard-speed
credits based on attributed thread totals and published rates. Claude Code
reports estimated API dollars. Keep these estimates separate from subscription
billing.

Read more about [Codex scripted authentication](https://learn.chatgpt.com/docs/non-interactive-mode),
[Claude Code authentication](https://code.claude.com/docs/en/authentication),
and [Claude Code hook data](https://code.claude.com/docs/en/hooks#common-input-fields).
