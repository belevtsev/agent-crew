# Use your own skills

[Overview](../README.md) · [Installation](install.md) · [Tools and permissions](tools.md)

A skill supplies instructions for a task. A role is the specialist who does the work. You can give the team your API checklist, test conventions, or documentation rules without changing any role definitions or rebuilding the installer.

You can name project skills in a request or let the coordinator route them by scope and stage. Add optional project rules for steps that require specific skills.

The folders, instruction files and commands below are for Codex and Claude Code. For Gemini CLI, Cursor and Antigravity, follow the vendor's documentation for skill folders and instruction files. The project map works the same way.

## Project guidelines

Before matching skills, the coordinator uses native search and file reads in either client. It looks for `CONTRIBUTING.md`, READMEs, relevant docs and architecture decision records (ADRs) at the checkout root and along the affected directory chain. It also reads applicable `AGENTS.md` or `CLAUDE.md` instructions. Finding unlinked guidelines requires no opt-in, additional project skill, shell access or Node.js.

The coordinator checks each document’s scope and status. It uses relevant sections of current guidance for the module and stage, and treats proposed or superseded decisions as context. Rules scoped to sibling modules stay with those modules. The coordinator reuses findings only for directory chains already covered in the current checkout and revision. Before work reaches a new directory, it searches that chain even if the directory belongs to the same module. For a move, it checks both the source and destination chains. It also refreshes discovery when the checkout, revision or guidance changes.

Guidance applies within the authority the user and client already granted. A contributing guide can identify a required check, while approval to run it against an external service still comes from the user or governing instructions. The coordinator reports the source paths, material constraints and any guidance or checks it could not verify. [See a worked example](workflows.md#one-change) and the [optional filename helper](tools.md#project-guideline-candidates).

## Automatic routing

Start with a skill that describes **what it does, which module it covers, and when to use it**. After discovering guidance for the affected paths, the coordinator checks the current client's available skills for every planned stage, even if your request mentions no skill by name. The same workflow works across languages and tools. A project can use any language, framework or build system.

![Search for current project guidelines, match active skills to the module and task, then check the results. With no match, use project conventions. Hold work that lacks a requirement.](diagrams/routing.svg)

1. **Identify the module.** Check the current checkout, paths, [project guidelines](#project-guidelines), manifests, build scripts, nearby tests and CI definitions. A repository can contain several independent toolchains.
2. **Match each planned stage.** Use the active client’s eligible descriptions. Respect explicit user choices, mandatory project rules and scope. Read only the applicable instructions. A testing skill can guide a failing example and a rerun while a contract review uses a different skill.
3. **Hand off the relevant part.** Give the specialist the module, stage, skill name, applicable requirements and the evidence to return. Keep read-only roles within their tools. A specialist may not be able to load your skill, so the handoff includes the skill text or a path it can read.
4. **Verify and refresh.** Record the command, observed behavior, checked caller or artifact that demonstrates use. A match alone proves nothing about execution. Match again when newly affected paths, the module, checkout, revision, guidance, planned stages or available skills change the inputs. Confirm routing covers the final paths before freezing the candidate. Keep each story and each checkout separate.

Start without a configuration file. For example, a project skill could describe itself as “Review changes under services/orders for duplicate writes after a lost reply. Trace the caller and check the retry regression.” Asking the team to review that module can select it automatically. An unrelated module stays outside its scope.

The coordinator follows the [installed routing instructions](../skills/agent-crew/references/skill-routing.md). Native selection depends on which skills the client exposes and how well their descriptions fit. [Codex CLI 0.176.0 and later](https://learn.chatgpt.com/docs/build-skills) lists names and locations without descriptions by default. The instructions tell the coordinator to read the front matter of enabled skills whose name or location could fit, so give a skill a name that says what it covers. The package does not install a background service or scan hidden profiles. A match cannot enable a disabled skill, start a manual-only workflow, change a model, grant extra tools or authorize a remote action.

[Explore examples by module](skill-routing.md) · [Workflow diagrams](workflows.md) · [Editable routing diagram](diagrams/routing.archify.json)

## Choose a skill explicitly

In a fresh session, open `/skills` to check what the client can see. Name the project skill and say which part of the task it should guide. The examples use the standalone shortcut. In a plugin session, [select Agent Crew](install.md#use-the-team-by-default) before entering the same request.

| Client | Example request |
| --- | --- |
| Codex | `$agent-crew Use $api-review to review the staged API change. Leave the checkout unchanged.` |
| Claude Code | `/agent-crew Use the api-review skill for the staged API change. Return findings only.` |
| Either client | `Use my release checklist for verification. Pass its required checks to the verifier. Keep publication out of scope.` |

In Claude Code, `/api-review` also invokes that skill directly. If a skill allows only manual invocation, run it yourself and give the team the resulting checklist.

## Create a portable skill

Choose a distinct name and save the following example as `SKILL.md` in one of these directories. Project paths are relative to the repository root. Use a personal directory when you want the skill in all of your local projects.

| Scope | Codex | Claude Code |
| --- | --- | --- |
| This repository | `.agents/skills/api-review/` | `.claude/skills/api-review/` |
| Your account on this machine | `~/.agents/skills/api-review/` | `~/.claude/skills/api-review/` |

```markdown
---
name: api-review
description: Review a proposed API change for backward compatibility and test coverage.
---

Compare the public request, response, and error contracts with the base revision.
Trace one existing caller for each changed field.
Report the caller, the breaking input, and the test that would catch the regression.
Mark unsupported conclusions as unverified. Leave files unchanged.
```

To share it with both clients, place the same file in both project directories. Commit the two files with the project if teammates should use the same instructions. Keep credentials, local paths, and private examples out of shared skills.

## Set project rules

For a recurring rule, put a short instruction in the project’s `AGENTS.md` for Codex and `CLAUDE.md` for Claude Code. For example, “For changes to the public API, apply the api-review skill. Give the reviewer the compatibility checklist and ask for a caller and regression test for each finding.”

### Optional rules for a module

When a specific skill must cover a step, every client uses the same optional `.agents/skill-routes.json` at the checkout root. Keep it in the project that owns the rules. This example uses project skills called `retry-tests` and `service-review`.

```json
{
  "version": 1,
  "rules": [
    {"scope": "services/orders", "stage": "reproduce", "skill": "retry-tests"},
    {"scope": "services/orders", "stage": "verify", "skill": "retry-tests"},
    {"scope": "services/orders", "stage": "review", "skill": "service-review", "required": true}
  ]
}
```

Each rule covers its directory and descendants. `services/orders` does not match `services/orders-archive`. Use `.` for the entire checkout. Use literal relative directories and one [stage name](../skills/agent-crew/references/skill-routes.md#steps) per rule. The installer leaves this file alone. The coordinator reads the [installed project-rules instructions](../skills/agent-crew/references/skill-routes.md) only when a map exists. They define the format, how to resolve a map and how to review a change to it.

Enter module and scope paths through the real checkout directories. The resolver accepts the filesystem's spelling for existing directories, preserves the spelling of planned components, and rejects symlinks anywhere in either path.

- A name included in the map is reserved for its listed scopes and stages during automatic routing. Other eligible skills still match by description.
- Requirements accumulate. When preferences overlap, the more specific scope comes first, then file order. A requirement for the same skill takes precedence.
- In this example, missing `retry-tests` leaves the project’s normal tests in place. Missing `service-review` holds the review, even if the implementation is ready. Other independent work can continue. A conflicting decision or invalid map must be resolved before relying on it.
- Ask Agent Crew directly for clarification or an audit. Project rules name additional skills. They cannot recursively invoke bundled workflows.

### Check the rules locally

The [resolver](../skills/agent-crew/scripts/route-skills.mjs) checks explicit rules against the eligible skill names passed to it. The coordinator normally supplies those names from the active client. It checks descriptions and module scope even when the language is familiar. For a manual preview, use Git and Node.js 18+ and the installed path for either client. Identify each authorized worktree’s Git root separately. Run the helper there with a module path relative to that root.

For Codex, set the path from the installer preview. The default is shown here.

```sh
resolver="$HOME/.agents/skills/agent-crew/scripts/route-skills.mjs"
```

For Claude Code, use its configured skills directory.

```sh
resolver="${CLAUDE_CONFIG_DIR:-$HOME/.claude}/skills/agent-crew/scripts/route-skills.mjs"
```

For the other clients, use `agent-crew/scripts/route-skills.mjs` in the client's [skills folder](install.md#what-changes).

In the same shell, check the rules with both project skills available, then with only `retry-tests`.

```sh
node "$resolver" services/orders retry-tests service-review
```

```sh
node "$resolver" services/orders retry-tests
```

The first command shows `service-review` under `stages.review.required`. The second shows it under `stages.review.blocked`. The helper lists preferences, missing optional skills and all names reserved by the map. It reads only the local rules, executes no project scripts, and writes nothing. It cannot check client visibility or prove a skill ran.

The resolver requires the Git root. On failure, retry there or inspect the trusted map directly. A map tracked by the index or HEAD still applies when sparse checkout or a local deletion removes it from the worktree. This includes alternate casing that names the same path on a case-insensitive checkout. For a review that changes or deletes the map, derive review requirements from the map at the trusted base revision and review the proposed change against those requirements.

Use direct inspection for non-Git projects or when the tools are unavailable. If the coordinator cannot determine whether a required rule applies, it pauses the affected step and reports the gap. In a checkout with no map in the worktree, index or HEAD, normal skill matching and project guideline discovery continue.

### Example result

| Module | Step | Skill | Evidence |
| --- | --- | --- | --- |
| `services/orders` | Reproduce | `retry-tests` | Repeating a request created a second order before the fix. |
| `services/orders` | Verify | `retry-tests` | The same request now returns the original ID. |
| `services/orders` | Review | `service-review` | Pending because this client cannot access the required skill. |
| `shared/format` | Verify | Repository defaults | The documented formatting checks passed. |

### Example handoff to the diagram writer

In a project skill called `warehouse-style`, specify the diagram title “Packing slips on demand” and the vertical positions of its four messages, 170, 235, 300, and 365. Then ask the coordinator to apply that skill when drawing a request from the warehouse terminal to the dispatch service, a lookup in the slip store, and the two replies.

Both clients can pass the same conventions to the diagram writer. Compare the [editable source](diagrams/slip-lookup.archify.json) with the [rendered example](tools.md#example-output). The style belongs in the project. The specialist owns the diagram.

## Keep customizations separate

- Use a unique directory and skill name. Reserve `agent-crew` for builds from this checkout. If you use the published v2.3.0 release, reserve [its six skill names](install.md#published-v230-workflows).
- Keep personal instructions outside installer-managed files. The installer leaves separately named skills in place during install, update, and rollback.
- If a skill is missing, check the current checkout, directory name, frontmatter, and client policy. Start a new session after changing the skill. Run a read-only example and verify that the result follows your checklist.
- If the installer reports a duplicate or conflicting file, inspect it with `--dry-run` before choosing how to resolve it. Avoid `--replace` for personal customizations.

See [Codex skills](https://developers.openai.com/codex/skills/), [Claude Code skills](https://code.claude.com/docs/en/skills), and [how Claude Code loads skills into specialists](https://code.claude.com/docs/en/sub-agents#preload-skills-into-subagents).
