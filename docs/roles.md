# Specialist roles

[Model assignments](../README.md#balanced-role-catalog) · [Workflow examples](workflows.md) · [Role prompt evaluations](live-evaluation.md#role-prompt-evaluations)

The coordinator [selects the level](../skills/agent-crew/references/review-policy.md), shows [the architect's plan](workflows.md#from-request-to-report) and starts every specialist. A specialist is meant to work from its own prompt and one written handoff, so put what it must know in the request or in project files, not in earlier chat. The coordinator is told to start each specialist without your conversation history, but the client decides whether that holds: Claude Code also loads the project’s `CLAUDE.md` into every specialist, and Codex and Claude Code can start an agent as a fork that inherits the conversation. We have not confirmed how Gemini CLI, Cursor and Antigravity handle this. This has [not been checked in a live client](live-evaluation.md#what-has-not-been-evaluated). The [handoff](../skills/agent-crew/references/assignments.md) gives the outcome and criteria, sources, checkout and base, candidate, owned paths, allowed actions, applicable project rules and skills, and the evidence to return. Each specialist applies the [common instructions](../roles/common.md), its dedicated prompt, and the relevant [project guidelines and skills](custom-skills.md#project-guidelines). The project supplies the language, framework, build tools, and checks. The specialist returns evidence and decisions to the coordinator, who owns the next handoff.

The coordinator acts on the first line of each report. An assignment can request its own format. Otherwise these are the defaults.

| Report | First line |
| --- | --- |
| Most specialists | `Status: done`, `Status: partial` or `Status: blocked` |
| `verifier`, checks only | `Verification: pass`, `Verification: fail` or `Verification: blocked` |
| `verifier`, combined Standard assignment | `Verdict: approve`, `Verdict: changes requested` or `Verdict: pending`. If the rerun fails or is blocked, the `Verification:` line instead |
| `reviewer` and `risk_reviewer`, final review | `Verdict: approve`, `Verdict: changes requested` or `Verdict: pending` |

Specialists are told not to start other specialists, and not to stage, commit or switch branches unless the assignment says to. Among specialists, only `jira` and `github` may change remote state, with authorization for the specific action.

## Investigate or design

- [`lookup`](../roles/lookup.md) finds a known symbol, literal, or caller. It returns verified file and line references and flags ambiguous matches.
- [`context_explorer`](../roles/context_explorer.md) traces unfamiliar behavior from its entry point to the observed result. It returns the relevant branches, consumers, and tests, with any inferred links marked.
- [`debugger`](../roles/debugger.md) isolates a failure with a small reproduction and a working control. It returns the first divergence, the evidence for its cause, and a repair and regression test for the implementation owner.
- [`architect`](../roles/architect.md) writes every plan, whatever the size of the work. It also settles design choices that are costly to reverse. It returns the recommendation with its tradeoff, then ordered steps, each with its owner role, paths, check and risk, and the validation plan and rollback limits. The plan also says who runs each check, the writer, `verifier` or CI, and what may be removed or narrowed if repairs stop. Unless the edit is Simple, it leaves `verifier` at least one check it can run itself. For each check left to CI, the plan names the job or workflow that runs it before the merge, confirmed in the project's CI configuration. If none can be confirmed, the check goes to the writer or `verifier`. The coordinator supplies the criteria, scope, evidence and constraints, then shows the plan. A Simple implementation skips the plan. If `architect` is unavailable, the coordinator reports that and holds the plan and any edits that need it. Product decisions outside the brief go back to the coordinator.

## Implement a change

- [`coder`](../roles/coder.md) owns Simple and Standard code and test changes. It self-checks Simple edits. For behavior changes it reports the scoped diff, focused test evidence, a working control and the rerun for a fresh verifier. If the work would change a shared contract or consequential stored data, or needs diagnosis across modules, it pauses that edit and hands back the evidence for reassignment.
- [`coder_pro`](../roles/coder_pro.md) owns Complex and Critical changes, from multi-module diagnosis to shared contracts, persistent state and consequential failure paths. It traces consumers and deployment order, checks failure and recovery in scope, and reports compatibility and recovery limits. Decisions about an unresolved contract or unsafe rollout return to the coordinator.

For example, assign `coder` a parser fix for valid input within an existing contract. Assign `coder_pro` an order retry fix that must preserve one stored order after a lost response while older clients can still replay the request. Both roles return the candidate and [test-first evidence](workflows.md#test-first-evidence) for changed behavior to the coordinator.

## Verify and review

- [`verifier`](../roles/verifier.md) independently runs the assigned checks on the candidate and records the command, revision, test selection, counts, skips, and exit status. It gives pass or fail only for a check with a command and an exit status, and returns any other assigned criterion as not verified here, for the review step. Every verification also needs at least one runnable command. If no assigned check ran, the result is blocked, even if every check was left to CI. Under the test-first instructions, the coordinator starts a fresh verifier after green unless the user grants a [bounded low-risk waiver](workflows.md#test-first-evidence). For eligible Standard changes the same verifier reviews the diff after a passing rerun and returns an explicit verdict. A changed candidate needs a fresh run.
- [`reviewer`](../roles/reviewer.md) starts from the diff the coordinator provides, then independently inspects the candidate for acceptance criteria, compatibility, and regressions. It reports findings with the triggering input, affected caller or behavior, and a check that would expose the defect. It marks each finding as a blocker or a follow-up, as do `risk_reviewer` and a `verifier` that reviews the diff.
- [`risk_reviewer`](../roles/risk_reviewer.md) independently challenges consequential failure paths on the same candidate, starting from the same diff. It is used in addition to `reviewer` for Critical changes. It traces scenarios such as overlapping requests, lost replies, and mixed versions, then reports who or what is affected and how recovery would work.

In the order retry example, the verifier reruns the lost-reply regression. The reviewer checks callers and the public response contract. The risk reviewer checks what happens when another retry arrives while the first order is being saved.

## Document or coordinate

- [`docs_writer`](../roles/docs_writer.md) writes and checks repository guides, reference material, and decision records. For instructions that differ by setup, such as version, profile, platform or install method, it first lists the reader cases and covers each one or excludes it by name. It returns the changed pages, the reader cases, supporting sources, link checks, and any claims still awaiting verification.
- [`diagram_writer`](../roles/diagram_writer.md) takes diagram assignments from the coordinator. It creates editable sources, produces requested exports, and reports rendering and legibility checks. Full packages bundle Archify for the role. The lightweight Claude directory build drafts Mermaid by default. [Request a diagram](tools.md#archify-diagrams)
- [`jira_writer`](../roles/jira_writer.md) drafts paste-ready issue or comment text from supplied facts. Questions about missing evidence or decisions go to the coordinator for resolution before submission.
- [`jira`](../roles/jira.md) reads Jira records and applies specifically authorized operations. It confirms the target and verifies the resulting fields, formatting, and status by reading them back.
- [`github`](../roles/github.md) collects pull request revisions and check results tied to the current head. It handles authorized worktree and branch operations, commits, pushes and pull requests. The coordinator supplies the exact candidate, authorization and relevant guards. The specialist reads back the local result or remote URL, head and checks. If a required tool or guard is unavailable, it holds the write and reports it. Opening, merging and releasing each require their own authorization.

## Optional OpenSpec writer for Codex

`openspec_writer` uses `gpt-6.3-astra` at `xhigh`. For projects that already use OpenSpec, copy this role from a repository checkout alongside the 14 bundled Codex roles. Manage the optional file separately from installer and plugin updates and rollback.

From the root of this checkout, create the agents directory for your Codex profile.

```sh
mkdir -p "${CODEX_HOME:-$HOME/.codex}/agents"
```

Copy the [native role file](../platforms/codex/optional-agents/openspec_writer.toml). If a definition already exists at that path, `cp -i` prompts before replacing it.

```sh
cp -i platforms/codex/optional-agents/openspec_writer.toml "${CODEX_HOME:-$HOME/.codex}/agents/openspec_writer.toml"
```

Start a fresh Codex session in the target project. Explicitly ask the Terra coordinator to use the installed role by name with its configured model and effort. Give it the change identifier, approved brief and design references, allowed paths, and the intended draft or edit mode. The following request assigns a scoped edit.

```text
Assign the installed openspec_writer role to draft the order-retry OpenSpec change
from the approved brief and design linked above. Edit only the named change's
OpenSpec artifacts and report the validation results and open decisions.
```

## Optional OpenSpec writer for Claude Code

`openspec-writer` uses Opus 5.6 at `xhigh`. It works with projects that already use OpenSpec and requires Claude Code 2.1.354 or newer with access to Opus 5.6. Copy this role from a repository checkout alongside the 14 bundled Claude Code roles. Manage the optional file separately from the standalone installer, the marketplace plugins and the lightweight Claude directory plugin. [Claude model configuration](https://code.claude.com/docs/en/model-config)

From the root of this checkout, create the agents directory for your Claude Code profile.

```sh
mkdir -p "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/agents"
```

Copy the [native role file](../platforms/claude-code/optional-agents/openspec-writer.md). If a definition already exists at that path, `cp -i` prompts before replacing it.

```sh
cp -i platforms/claude-code/optional-agents/openspec-writer.md "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/agents/openspec-writer.md"
```

Start a fresh Claude Code session in the target project with Sonnet 5.6 High as the coordinator. A Balanced installation sets that default. For a plugin install, [select the coordinator model and effort when launching Claude Code](install.md#claude-code-plugin).

Send the request directly to the coordinator using the profile role's unqualified name, `openspec-writer`, and its declared model and effort. Supply the change identifier, approved requirements and design, allowed paths, and the intended draft or edit mode.

```text
Coordinate this OpenSpec change. Assign all edits to the installed openspec-writer
role. Give it the approved brief and design linked above, and limit edits to the
order-retry change artifacts. Ask it to report validation results and open decisions.
Once the spec is frozen, assign a separate reviewer to review the exact diff.
```

## OpenSpec design and review

The coordinator delegates the spec work, reads the results and reports any unavailable role or model. Assign open design questions to the read-only `architect` and resolve any remaining product decisions before assigning the affected spec text. The Claude directory plugin and the local Claude plugin both use `agent-crew:architect`.

Once the spec is frozen, give a fresh, separate `reviewer` the exact diff, accepted requirements and design, and independent spec validation results where available. Both plugins use `agent-crew:reviewer`. Ask the reviewer to check scenario coverage, compatibility and negative cases, and report missing evidence under the existing review rules. The writer's validation is a self-check. Route any blockers back to the writer and review the revised candidate.

In the Balanced v2.3.0 package, the architect and reviewer use Astra at `xhigh` in Codex and Opus 5.6 at `xhigh` in Claude Code. The Claude `risk-reviewer` also uses Opus 5.6 at `xhigh` for Critical changes. [Role catalog](../README.md#balanced-role-catalog)

## Role sources and native files

Edit the [common instructions](../roles/common.md) and dedicated Markdown bodies in `roles/`. The [catalog](../roles/catalog.toml) defines role metadata. The [build script](../tools/build.py) combines these sources with the [Codex](../platforms/codex/config.toml), [Claude Code](../platforms/claude-code/config.toml), [Gemini CLI](../platforms/gemini-cli/config.toml), [Cursor](../platforms/cursor/config.toml), and [Antigravity](../platforms/antigravity/config.toml) configurations to generate the installable files.

- **Codex** uses TOML with `developer_instructions`, underscore names such as `coder_pro`, and `[features]` restrictions for `draft` (`jira_writer`).
- **Claude Code** uses Markdown with YAML front matter, hyphenated names such as `coder-pro`, and explicit `tools` allowlists.
- **Gemini CLI** uses Markdown with YAML front matter (`kind: local`), hyphenated names, and explicit `tools` allowlists (`read_file`, `glob`, `grep_search`, `list_directory`, `run_shell_command`, `write_file`, `replace`). Each role has its own limits, because the client otherwise stops a role after 30 turns or 10 minutes. `inspect` roles get 100 turns and 30 minutes, `execute` 100 and 60, `edit` 200 and 60, and `draft` 30 and 10. By default, Gemini CLI also stops a shell command that prints nothing for five minutes. Its `tools.shell.inactivityTimeout` setting controls that.
- **Cursor** (now Grok Build, but not its `grok` terminal client) uses Markdown with YAML front matter (`readonly`, `is_background: false`), hyphenated names, and `model: inherit`, so a role uses the model of the session that starts it. `inspect` and `draft` roles set `readonly: true`; `execute` roles (`debugger`, `context-explorer`, `verifier`, `jira`, `github`) set `readonly: false` to run commands and rely on role instructions not to edit candidate files, and `jira-writer` relies on `readonly: true` plus prompt boundaries because Cursor front matter does not provide a separate shell-disable flag.
- **Antigravity** uses Markdown with YAML front matter (`subagent: true`, `mainAgent: false`, `pro`/`flash` tiers, `tools`, and `commandExecutionPolicy`). `inspect` and `draft` roles get only `read_file` and `send_message`, with `commandExecutionPolicy: off`. They have no shell, because commands in Antigravity’s sandbox run without asking and can write to the workspace. They cannot search text or run Git, so the coordinator supplies the paths and the diff. `execute` roles add `run_command` and `manage_task`, which checks or stops a background command, with `commandExecutionPolicy: sandbox`. `edit` roles also get `edit_file` and `write_file`.

Apply shared prompt edits to the source and rebuild the package for all clients. [See how the prompts are evaluated](live-evaluation.md#role-prompt-evaluations).
