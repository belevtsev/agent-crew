<p align="center">
  <img src="docs/brand/agent-crew-workflow.png" width="620" alt="A coordinator uses the project configuration to assign work to an architect, a coder, and a reviewer.">
</p>

# Agent Crew for Codex and Claude Code

**Build, verify, and review changes with a team of specialist agents.**

Use the main session to coordinate a single change, run several Jira stories in separate worktrees, or audit a repository in read-only mode.

[Install](#install-or-update) · [Try a command](#try-it-in-a-repository) · [How the team works](#how-the-team-works) · [Models and roles](#balanced-role-catalog) · [Latest release](https://github.com/belevtsev/agent-crew/releases/latest)

[![Validate](https://github.com/belevtsev/agent-crew/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/belevtsev/agent-crew/actions/workflows/ci.yml)

## Choose a workflow

- **[One change](skills/coding-team/SKILL.md)** — Plan a feature or fix, run focused checks, and review the diff.
- **[Several stories](skills/coding-teams/SKILL.md)** — Coordinate Jira stories with separate worktrees, dependencies, and verification for each story.
- **[Read-only audit](skills/team-audit/SKILL.md)** — Investigate code quality, CI, or agent effectiveness and get ranked findings.

- **[Diagramming](skills/archify/SKILL.md)** — Draw a workflow, sequence, or architecture diagram with editable source.
- **[Test-first development](skills/test-first/SKILL.md)** — Reproduce a behavior change with a failing test, then verify the fix.
- **[Requirements clarification](skills/clarify/SKILL.md)** — Turn a request into acceptance criteria and identify decisions that need your input.

[Release v2.1.0](https://github.com/belevtsev/agent-crew/releases/tag/v2.1.0) includes **6 skills and 14 roles** per client. The [lightweight Claude directory package](docs/install.md#lightweight-claude-directory-plugin) drafts diagrams in Mermaid and makes Archify rendering optional.

## Install or update

On macOS or Linux, download the latest published installer from an empty directory. The first release with installer downloads is v1.0.2. If the release assets are still being verified, use the [checkout instructions](docs/install.md#try-a-checkout).

The project has been named Agent Crew since v2.0.0. If you have v1.0.2 installed, even if only as a plugin, read [Upgrade from v1.0.2](docs/install.md#upgrade-from-v102) before you run the installer or change the plugin.

If you use the Agent Crew plugin in Codex, do not run the installer below with `--target both` or `--target codex`, because it would add a second copy of each skill. Update the plugin through the [Codex release marketplace](docs/install.md#codex-release-marketplace) instead. You can still use `--target claude` for a standalone Claude Code setup.

```sh
curl -fsSL https://github.com/belevtsev/agent-crew/releases/latest/download/install.sh -o agent-crew-install.sh
```

Run the installer to set up both clients with the balanced profile.

```sh
sh agent-crew-install.sh --target both --balanced
```

Use `--target codex` or `--target claude` to install one client. In the published v2.1.0 installer, `--balanced` sets the main session to **Terra 6.1 High** in Codex and **Sonnet 5.6 High** in Claude Code. Omit it to keep your current main session settings. It takes Python 3.11 or newer to merge existing custom settings.

Start a fresh session after installing. The [install guide](docs/install.md) covers pinned downloads, dry runs, verification, rollback, [installing from a checkout](docs/install.md#try-a-checkout), and how the [Codex marketplace](docs/install.md#codex-release-marketplace) tracks verified releases.

Use [`--doctor`](docs/install.md#diagnose-a-local-setup) to inspect settings, skills, roles, and MCP configuration. Use [`--roles-only`](docs/install.md#match-the-native-roles-to-the-plugin) to install the named Codex specialists alongside the release marketplace plugin.

## Try it in a repository

Paste one of these into your agent chat. Skill names start with `$` in Codex and `/` in Claude Code. Name the skill to start it reliably, or [set it as your default](docs/install.md#use-the-team-by-default). Replace the sample Jira keys with your own.

**Fix and review a bug · Codex**

```text
$coding-team Fix the CSV parser so it accepts quoted headers. Add a regression test and review the diff.
```

**Plan several stories · Claude Code**

```text
/coding-teams Plan EX-11 and EX-12. Identify shared files and decide which story can start first.
```

**Audit CI · Codex**

```text
$team-audit Find the slowest steps in the last ten comparable CI runs. Report only.
```

**Audit CI · Claude Code**

```text
/team-audit Find the slowest steps in the last ten comparable CI runs. Report only.
```

<details>
<summary>More examples</summary>

**Implement and commit locally · Codex**

```text
$coding-team Add a CSV export to the order list. Commit it on a new branch and keep it local.
```

**Draw a workflow · Claude Code**

```text
/archify Draw the order retry flow. Show the lost reply and keep the editable source.
```

**Reproduce a bug first · Codex**

```text
$test-first Reproduce the duplicate order on retry, then fix it and run the order tests.
```

**Clarify a request · Claude Code**

```text
/clarify Review the CSV export request. Resolve questions from the existing API and ask about any remaining decisions.
```

</details>

## How the team works

The main session coordinates work and reads evidence. It assigns edits, implementation checks, reviews and authorized delivery to native specialists with their own model, reasoning effort and permissions. Each file has one writer at a time. Up to six specialists can be open across the batch, subject to your client’s limit. [Native delegation](docs/workflows.md#native-delegation)

**Understand → Plan → Implement → Verify → Review → Deliver → Report**

You authorize external actions separately, including opening a pull request, merging it, or publishing a release. Audits stay read-only.

[Follow an order retry fix](docs/workflows.md#one-change) · [Coordinate three Jira stories](docs/workflows.md#several-stories) · [Walk through a CI audit](docs/workflows.md#read-only-audit)

<details>
<summary>See the team of 14 specialist roles</summary>

![The main session coordinates specialists in investigation, implementation, verification, collaboration, and documentation.](docs/diagrams/team-map.svg)

</details>

### Verification and review

The coordinator selects the [highest applicable level](skills/test-first/references/review-policy.md) and reassesses it if scope changes. From v2.1.0, `architect` writes every plan in `coding-team` and `coding-teams`. Simple edits skip it. Plan-only and review-only requests stay read-only. The skill instructions guide the clients, and you can check agent compliance against the evidence each run returns.

| Level | Example | Checks |
| --- | --- | --- |
| **Simple** | Fix a broken link | The assigned writer checks the link. |
| **Standard** | Correct a local count | A fresh verifier reruns the test. Eligible low-risk changes can use the same specialist for review. |
| **Complex** | Fix a bug across modules | A verifier reruns the checks, then a reviewer examines the diff. |
| **Critical** | Prevent duplicate orders on retry | A verifier reruns the checks, then the reviewer and risk reviewer assess the diff independently. |

- **Behavior changes need evidence.** The test-first workflow records a failing assertion, a passing rerun, and independent verification on the final candidate. A permitted red exception still needs independent evidence.
- **A waiver is narrow.** Only you can waive the independent rerun for a bounded, low-risk change outside an implemented Jira story. Real red, green, and a fresh review are still required. The result is **Self-verified**.
- **Review follows risk.** Material user-visible changes, implemented Jira stories, and red exceptions require separate verification and review assignments. Follow stricter project rules where they apply. A changed candidate needs fresh checks and approvals.

[From request to report](docs/workflows.md#from-request-to-report) · [Git candidate and delivery checks](docs/tools.md#candidate-and-commit-checks) · [Evidence and exceptions](docs/workflows.md#test-first-evidence)

### How skills follow the work

The coordinator looks for project instructions, READMEs, and architecture decisions along affected paths before matching skills for each planned stage. It checks again when the paths, revision, guidance, or available skills change. If a required skill is missing, the coordinator holds the affected step.

[Set project rules](docs/custom-skills.md#automatic-routing) · [Browse 12 routing examples](docs/skill-routing.md) · [Open the interactive viewer](docs/skill-routing.html)

<details>
<summary>See skill routing on an order retry fix</summary>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/diagrams/skill-routing-dark.png">
  <img alt="The order retry workflow shows the role, skill, and project guidance at each step, from discovery through independent verification and review." src="docs/diagrams/skill-routing-light.png" width="960">
</picture>

</details>

### Balanced role catalog

The table shows the Balanced model and reasoning effort for builds from this checkout. The published v2.1.0 release differs in three Codex roles: `context_explorer` and `verifier` use medium effort, and `github` uses low. Claude Code uses hyphens in compound role names, such as `coder-pro`.

<details>
<summary>Show model assignments for both clients</summary>

| Assignment | Codex | Claude Code |
| --- | --- | --- |
| Main session (`--balanced`) | `gpt-6.1-terra` · high | `claude-sonnet-5-6` · high |
| `architect` | `gpt-6.3-astra` · xhigh | `claude-opus-5-6` · xhigh |
| `coder` | `gpt-6.2-sol` · xhigh | `claude-opus-5-6` · medium |
| `coder_pro` | `gpt-6.2-sol` · xhigh | `claude-opus-5-6` · medium |
| `debugger` | `gpt-6.3-astra` · high | `claude-opus-5-6` · high |
| `reviewer` | `gpt-6.3-astra` · xhigh | `claude-opus-5-6` · xhigh |
| `risk_reviewer` | `gpt-6.3-astra` · xhigh | `claude-opus-5-6` · xhigh |
| `lookup` | `gpt-6-luna` · low | `claude-haiku-5-5` · low |
| `context_explorer` | `gpt-6-luna` · high | `claude-haiku-5-5` · medium |
| `verifier` | `gpt-6-luna` · high | `claude-haiku-5-5` · medium |
| `jira` | `gpt-6-luna` · medium | `claude-haiku-5-5` · medium |
| `jira_writer` | `gpt-6.2-sol` · high | `claude-sonnet-5-6` · high |
| `github` | `gpt-6-luna` · high | `claude-haiku-5-5` · low |
| `docs_writer` | `gpt-6.2-sol` · medium | `claude-sonnet-5-6` · medium |
| `diagram_writer` | `gpt-6.2-sol` · high | `claude-sonnet-5-6` · high |

</details>

[What each specialist does](docs/roles.md) · [Verify your active settings](docs/install.md#verify-in-fresh-sessions) · Optional OpenSpec writer for [Codex](docs/roles.md#optional-openspec-writer-for-codex) or [Claude Code](docs/roles.md#optional-openspec-writer-for-claude-code)

### Tools

Use a signed-in client with access to the configured models, Git, and your project’s build and test tools. Add integrations as needed. The [tools guide](docs/tools.md) covers GitHub, Jira, semantic search, permissions, and the Node.js requirements for the bundled [Archify renderer](docs/tools.md#archify-diagrams).

## Development

<details>
<summary>Set up, test, and build locally with Python 3.11+</summary>

**Create a virtual environment**

```sh
python3 -m venv .venv
```

**Activate it in your current shell**

```sh
. .venv/bin/activate
```

**Install development dependencies**

```sh
python3 -m pip install -r requirements-dev.txt
```

**Run the offline suite**

```sh
python3 -m unittest discover -s tests -v
```

**Build the package**

```sh
python3 tools/build.py --version "$(cat VERSION)" --output dist
```

**Print the README role table**

```sh
python3 tools/build.py --roster
```

CI checks the role table against the [role catalog](roles/catalog.toml) and the [Codex](platforms/codex/config.toml) and [Claude Code](platforms/claude-code/config.toml) assignments.

</details>

[Offline scenarios](evals/README.md) · [Optional live evaluation](docs/live-evaluation.md) · [Release procedure](docs/release.md)

## Privacy

See how the [plugins handle project data](PRIVACY.md).

## License

The [MIT License](LICENSE) covers this project’s own source, prompts, skills, documentation and Archify launcher, including the project-owned material in the original Agents v1.1.0 release. The v1.1.0 tag and release archive omitted the `LICENSE` file. The v1.2.0 tag and release archive include it. The bundled Archify runtime retains its [upstream licenses and notices](skills/archify/UPSTREAM.md).
