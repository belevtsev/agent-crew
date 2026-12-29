# Install and verify

[Overview](../README.md) · [Tools and permissions](tools.md) · [Release downloads](https://github.com/belevtsev/agent-crew/releases/latest)

Install for Codex, Claude Code, or both on macOS or Linux. The public downloads require no repository clone, GitHub token, or administrator access. You need a signed-in client with access to the selected models to run the skills. Codex users can also install the skills from the [release marketplace](#codex-release-marketplace). A checkout can be installed through [a local marketplace](#install-from-a-local-marketplace) for either client.

The project has been named Agent Crew since v2.0.0. v1.0.2 used the earlier names, such as `agents.tar.gz` and `agents@belevtsev-agents`. To move an existing installation, see [Upgrade from v1.0.2](#upgrade-from-v102).

## Inspect and install

Download the published v2.1.0 installer to an empty directory. The [release page](https://github.com/belevtsev/agent-crew/releases/tag/v2.1.0) contains the matching archive. Use the [checkout instructions](#try-a-checkout) to try a branch or pull request.

```sh
curl -fsSL https://github.com/belevtsev/agent-crew/releases/download/v2.1.0/install.sh -o install.sh
```

```sh
less install.sh
```

```sh
sh install.sh --target both --balanced --dry-run
```

Apply the plan and check the result. To set up a single client, replace `both` with `codex` or `claude` throughout.

```sh
sh install.sh --target both --balanced
```

```sh
sh install.sh --target both --balanced --check
```

```sh
sh install.sh --target both --balanced --list-roles
```

The script verifies the SHA-256 digest of its versioned `agent-crew.tar.gz` before installation. Use [the latest release command](../README.md#install-or-update) to track updates, or keep this script and its matching archive to reproduce a specific setup.

An older installer can downgrade a newer installation without warning. Before applying it to an existing profile, compare its `--version` with the version you previously installed.

To update a standalone installation from v2.0.0 or later, run the install command above with the v2.1.0 installer and the same targets and options. One [rollback](#backups-and-recovery) then returns you to the version you had. If several Codex profiles share one `HOME`, follow the [rollback order](#multiple-profiles). For a Codex plugin, see [Codex release marketplace](#codex-release-marketplace).

### Diagnose a local setup

Run the downloaded installer with `--doctor` to inspect your user profiles before or after installation. It runs offline with Python 3.11 or newer and its standard library. It needs no archive, creates no installer transaction and leaves your settings alone.

```sh
sh install.sh --doctor --target both --balanced
```

```sh
sh install.sh --doctor --target claude
```

Choose `--target both`, `--target codex` or `--target claude`. Without a target, the installer detects clients on `PATH`. It respects `CODEX_HOME` and `CLAUDE_CONFIG_DIR`. It compares configured models and effort with the assignments in this build. Add `--balanced` to flag missing coordinator defaults and check the Claude delegation rule. Without it, a custom main model is reported as information only, including one set by a Codex profile or `ANTHROPIC_MODEL`. The report cannot confirm which model a running session selected.

| Finding | What to check |
| --- | --- |
| `LEGACY_SETTING` | Review Codex’s obsolete `experimental_use_rmcp_client` or `features.multi_agent` keys. For Claude Code, check whether an [SSE server supports HTTP](https://code.claude.com/docs/en/mcp) before changing transport. |
| `MODEL_OVERRIDE` or `ROLE_MODEL` | Review the active profile, environment and the named role’s model assignment. |
| `SKILL_DUPLICATE` | Check the declared name in each `SKILL.md`. From v2.0.0, the installer and doctor count one of your own skills that declares no name under its directory name. Codex reads both `~/.agents/skills` and `$CODEX_HOME/skills`. From v2.0.0, the doctor expects the packaged skills in `~/.agents/skills` and checks the other directory only for duplicate names. The v1.0.2 doctor also reports `SKILL_ROOTS` when its skills span both. Back up customizations before resolving conflicts. |
| `CLAUDE_RULE` | With `--balanced`, review the delegation rule. From v2.0.0, the doctor also warns when the old `rules/belevtsev-agents.md` is still active. |
| `MCP_OFFLINE` | The local scan can flag missing token environment variables. Authentication remains unverified until a native probe runs. |
| `MCP_AUTH` or `MCP_UNCHECKED` | Use the client’s sign-in or approval controls. A pending approval or an unfamiliar response can leave status unknown. Claude Code starts local servers only in a trusted folder, so the probe cannot check them. Run `claude mcp list` in a project you trust. |

Use `--check` to compare installed files with the matching package and `--list-roles` to see the role roster and each role’s file status. Use `--roles-only --check` for a plugin-based Codex role setup. The standalone `--doctor` command runs separately from `--check`, `--list-roles`, `--roles-only`, `--dry-run`, `--replace`, `--rollback`, and `--bundle`.

For MCP status from the native clients, use the optional probe only with client configuration you trust.

```sh
sh install.sh --doctor --target both --probe-mcp
```

The probe starts the selected clients in a temporary directory. They may contact remote services, launch configured MCP programs, use existing authentication, or update client caches. It requests MCP status through an ephemeral Codex session and `claude mcp list`. It never starts a model turn, logs in or repairs a profile. Project-specific connections may differ. A profile error skips that client’s probe.

Each probe has a 20-second timeout, then stops the client and the processes in its group. A server that moved itself to another process group can keep running. The report warns if an enabled user server is missing from the client’s response. It masks unfamiliar server names and omits raw responses, URLs and credential values. The local scan reads the package’s flat Markdown metadata and limits each file to 16 MiB. It never follows links to your settings or to files this package manages. For your own linked roles and skills it reads only the declared name to find duplicates. From v2.0.0, a skill without one counts under its directory name. It also looks inside linked folders of Claude Code roles, which `--check` does not. It reports an incomplete check when it cannot read one.

The doctor command exits `0` when it reports no warnings or errors. Findings, unavailable checks, or invalid flags result in exit status `1`.

### What the installer uses

- A POSIX shell, `curl` for downloads, `tar` for unpacking, and `sha256sum` or `shasum` for integrity checks. The script also uses standard Unix utilities such as `awk`, `cmp`, `find`, `mktemp`, and `sort`.
- Python 3.11 or newer on `PATH` when `--balanced` needs to parse existing nonempty custom settings. This includes previews and checks. The merger uses only the standard library. A clean installation or a skills-only install runs without Python.
- Writable user configuration and state directories. Use physical paths if you have a symlinked home directory or if any configuration or state path passes through a symlink. Invalid or ambiguous settings stop the operation before changes are applied.

## Try a checkout

From the checked-out branch, use Python 3.11 or newer to build and inspect the local package. The `--bundle` option keeps installation offline, including the Archify runtime.

```sh
python3 -m venv .venv
```

```sh
. .venv/bin/activate
```

```sh
python3 -m pip install -r requirements-dev.txt
```

```sh
python3 tools/build.py --version "$(cat VERSION)" --output dist
```

```sh
sh dist/install.sh --target both --balanced --bundle dist/agent-crew.tar.gz --dry-run
```

After reviewing the preview, run the same command without `--dry-run`. Append `--check` to verify the installation. Start fresh client sessions to discover the skills. If the preview stops because of an earlier installation, follow [Upgrade from v1.0.2](#upgrade-from-v102).

## Upgrade from v1.0.2

This section uses the published v2.1.0 installer, saved as `install.sh`. For a [checkout build](#try-a-checkout), use `dist/install.sh` instead, and add `--bundle dist/agent-crew.tar.gz` to preview and installation commands. Rollback does not take `--bundle`.

If you have only a plugin and never ran the installer, skip to [Plugins and marketplaces](#plugins-and-marketplaces). For the v1.0.2 Claude directory package, see [Lightweight Claude directory plugin](#lightweight-claude-directory-plugin).

An `install.sh` you saved earlier may be another version. Check it before you run it.

```sh
sh install.sh --version
```

If it does not print `v2.1.0`, download v2.1.0 again.

```sh
curl -fsSL https://github.com/belevtsev/agent-crew/releases/download/v2.1.0/install.sh -o install.sh
```

From v2.0.0, receipts and backups are kept in `agent-crew` instead of `belevtsev-agents` under `$XDG_STATE_HOME`. The installer does not move them for you. Keep a copy of the v1.0.2 installer. You need it to finish an interrupted installation or to return to v1.0.2.

```sh
curl -fsSL https://github.com/belevtsev/agent-crew/releases/download/v1.0.2/install.sh -o install-v1.0.2.sh
```

Close your client sessions and preview the upgrade with the targets and profile directories you used before.

```sh
sh install.sh --target both --dry-run
```

When the old directory holds an active installation, the installer changes nothing and prints an `mv` command with full, quoted paths. Run the line exactly as printed. Then preview again, and run the installer command without `--dry-run`. Add `--balanced` if you want the main session settings. With [separate state directories](#multiple-profiles), repeat these steps for each one.

If you use the plugin for Codex skills, replace `--target both` with `--roles-only` so the upgrade does not add loose skills. `--roles-only` covers Codex only. For a standalone Claude Code installation, run the same steps again with `--target claude`.

The printed steps depend on what the two directories hold.

- **`agent-crew` exists without an active installation.** A refused or fully rolled back run can leave it. The installer first prints a command that renames it to `agent-crew.inactive`, or `agent-crew.inactive.1` and so on. Run it, then run the installer again to get the move command. The renamed directory can hold private backups. The installer never removes it.
- **A transaction from before v2.0.0 is unfinished.** Repeat the interrupted command with the installer that started it, such as `install-v1.0.2.sh`. Then run the v2.1.0 installer again. Do not move the old directory while the transaction is unfinished.
- **The old directory is active, and `agent-crew` has an active installation or unfinished transaction.** This can happen if you run v1.0.2 again after the move. Do not move or merge them. Run `install-v1.0.2.sh` with `--rollback` for the same targets, preview first. Run the v2.1.0 installer again and repeat the rollback while it still reports state in both directories.

If the old directory has no active installation, the installer continues and notes that private backups may remain there.

### Skills and settings

- **Codex skills** are installed in `~/.agents/skills`. Managed copies in `$CODEX_HOME/skills` are removed in the same transaction, after a backup. Profiles with different `CODEX_HOME` values now share these skills, which affects [rollback and `--roles-only`](#multiple-profiles).
- **Your own copy of a packaged skill** in `$CODEX_HOME/skills`, one the installer never recorded, is reported as a duplicate. `--replace` does not override this. Move the whole skill folder, not only `SKILL.md`, out of the skills directory and preview again. An empty leftover folder makes the v1.0.2 `--check` fail with `Codex skills span duplicate discovery roots`.
- **The Claude delegation rule** changes only with `--balanced`, which installs `rules/agent-crew.md` and removes `rules/belevtsev-agents.md`. If you edited the old rule, the installer reports a conflict. A plain install leaves the old rule in place and active.
- **Your `CLAUDE.md`** is never edited. If it names `rules/belevtsev-agents.md`, change the path yourself after the rule is replaced.

### Plugins and marketplaces

Plugin and marketplace names change too, so remove the old entries and then add the new ones. Skill and role prefixes become `agent-crew:`. Update saved prompts that use `agents:`.

The Codex release marketplace branch now serves the renamed catalog. If you registered it as `belevtsev-agents`, `codex plugin marketplace upgrade` cannot move you to the renamed plugin. In a test with Codex CLI 0.180.0 against a local mirror of the branch, the installed v1.0.2 plugin and its skills kept loading, each app server start warned that the marketplace name `agent-crew` does not match `belevtsev-agents`, and the upgrade command failed for the same reason. The interactive interface was not tested. Remove the old plugin and marketplace, then add the new ones. The marketplace no longer offers the v1.0.2 plugin, so after you remove it, going back means using the [standalone v1.0.2 installer](#return-to-v102).

```sh
codex plugin remove agents@belevtsev-agents
```

```sh
codex plugin marketplace remove belevtsev-agents
```

```sh
codex plugin marketplace add belevtsev/agent-crew --ref codex-marketplace
```

```sh
codex plugin add agent-crew@agent-crew
```

Then run the role setup, following any printed state steps above, and [set up the native roles](#match-the-native-roles-to-the-plugin) from the matching release.

For a local Claude Code or Codex marketplace, remove the old plugin and marketplace, then follow [Install from a local marketplace](#install-from-a-local-marketplace). These are the Claude Code removal commands.

```sh
claude plugin uninstall agents@belevtsev-agents
```

```sh
claude plugin marketplace remove belevtsev-agents
```

### Return to v1.0.2

Set `XDG_STATE_HOME`, `CODEX_HOME` and `CLAUDE_CONFIG_DIR` to the values that the installation used, and unset any that it did not use.

With [separate state directories](#multiple-profiles), follow this section for each one, and set and unset these variables the same way each time you switch profiles. Codex profiles under one `HOME` also need the order in the next paragraph.

Codex profiles under one `HOME` share `~/.agents/skills`, so do not finish one profile at a time. Undo their installations from v2.0.0 or later newest first across all of those profiles, and switch the variables each time. Move each profile’s state back after its last rollback. Run the v1.0.2 `--check` only after every profile is undone and its state is moved back. Before that it can report differing skills or `Codex skills span duplicate discovery roots`. Do not move or replace skills because of it. If a rollback reports skills as changed locally, check this order before you use `--replace`. If the order was wrong, recover as described in [Multiple profiles](#multiple-profiles).

If, with these values, there is no `agent-crew` directory under `${XDG_STATE_HOME:-$HOME/.local/state}`, nothing from v2.0.0 or later is recorded there, so there is nothing to roll back or move. Download `install-v1.0.2.sh` as shown below, then continue from the step that removes the `agent-crew` plugin and marketplace.

The steps below run the v2.1.0 installer as `install.sh`. Your file of that name may be another version, so check it first.

```sh
sh install.sh --version
```

If it does not print `v2.1.0`, download v2.1.0 again.

```sh
curl -fsSL https://github.com/belevtsev/agent-crew/releases/download/v2.1.0/install.sh -o install.sh
```

Before any rollback, check for an unfinished transaction from v2.0.0 or later, with the same `XDG_STATE_HOME` value that the installation used.

```sh
if test -e "${XDG_STATE_HOME:-$HOME/.local/state}/agent-crew/pending"; then echo "Unfinished transaction"; else echo "No unfinished transaction"; fi
```

If there is one, rerun the interrupted command, with the same arguments and the installer version that started it, before anything else. A `--rollback` run over an interrupted installation can undo it and then roll back v1.0.2 as well.

This prints the version that started the transaction.

```sh
state="${XDG_STATE_HOME:-$HOME/.local/state}/agent-crew"; cat "$state/$(cat "$state/pending")/version"
```

If it prints `v2.1.0`, use `install.sh`. If it prints an earlier version, download that installer under another name and use it only for the rerun. This example is for v2.0.0.

```sh
curl -fsSL https://github.com/belevtsev/agent-crew/releases/download/v2.0.0/install.sh -o install-v2.0.0.sh
```

Keep v2.1.0 as `install.sh` for the rollbacks that follow.

- **It was an installation.** After the rerun finishes, roll it back with the steps below, using the same `--target`. Then roll back any earlier installation from v2.0.0 or later.
- **It was a rollback.** The rerun finishes it. Do not roll back again unless another change from v2.0.0 or later remains.

If neither v2.0.0 nor a later version completed an installation since you moved the state, skip the rollback and go to the move. That is the case when it was refused, or when it recovered by itself after Ctrl-C.

Otherwise, use the v2.1.0 installer to undo each installation that v2.0.0 or later completed since the move, newest first. For example, if you installed v2.0.0 and then v2.1.0, roll back twice. One rollback undoes the latest change of every client it selects, so give it the same `--target` as the installation it undoes. A `--target both` installation takes one rollback. Separate Codex and Claude Code installations take one each, with `--target codex` and `--target claude`. Selecting a client that neither v2.0.0 nor a later version changed rolls back its v1.0.2 installation. For a `--roles-only` installation, use `--target codex`. Preview each rollback first. The [preference protection](#backups-and-recovery) applies.

```sh
sh install.sh --target both --rollback --dry-run
```

```sh
sh install.sh --target both --rollback
```

Then move the state back, with the same `XDG_STATE_HOME` value that the installation used. The command does nothing while `agent-crew/pending` exists, and prints `State moved back` only when the move happened. A `pending` file means that a transaction from v2.0.0 or later is unfinished, which v1.0.2 cannot recover. Finish it as described above before you move the state.

```sh
test ! -e "${XDG_STATE_HOME:-$HOME/.local/state}/agent-crew/pending" && test ! -e "${XDG_STATE_HOME:-$HOME/.local/state}/belevtsev-agents" && mv "${XDG_STATE_HOME:-$HOME/.local/state}/agent-crew" "${XDG_STATE_HOME:-$HOME/.local/state}/belevtsev-agents" && echo "State moved back"
```

If it prints nothing, do not continue. Check for `agent-crew/pending` first. Otherwise an old directory may be in the way, for example after a refused v1.0.2 run. Set it aside only if it has no `pending` file and its `heads.tsv` is missing or empty. This command checks both, then you can repeat the move.

```sh
old="${XDG_STATE_HOME:-$HOME/.local/state}/belevtsev-agents"
test ! -s "$old/heads.tsv" && test ! -e "$old/pending" && test ! -e "$old.inactive" && mv "$old" "$old.inactive" && echo "Old directory set aside"
```

If it does not print `Old directory set aside`, inspect the directory. Never move one with a `pending` file. Finish that transaction with the installer that started it. If `old.inactive` already exists, choose another unused name. The set-aside directory can hold private backups.

The remaining steps use `install-v1.0.2.sh`. If you did not keep it, download it.

```sh
curl -fsSL https://github.com/belevtsev/agent-crew/releases/download/v1.0.2/install.sh -o install-v1.0.2.sh
```

If an extra rollback removed v1.0.2, run `install-v1.0.2.sh` again after the move, with the same options as your original v1.0.2 installation, including `--roles-only` or `--balanced`.

After the state has moved back, check the files.

```sh
sh install-v1.0.2.sh --target both --check
```

Use the `--target` of your v1.0.2 installation, because `both` reports missing files if you set up only one client. Add `--balanced` to the check if your v1.0.2 installation used it.

If you used a Codex plugin, its skills are not restored by the rollback, and this full check reports them as missing. Remove the `agent-crew` plugin and marketplace first, if you added them, so you do not end up with two copies of each skill.

```sh
codex plugin remove agent-crew@agent-crew
```

```sh
codex plugin marketplace remove agent-crew
```

Then check whether the v1.0.2 plugin, `agents@belevtsev-agents`, is still installed.

```sh
codex plugin list
```

If it is installed, keep it and skip the standalone skill installation below, which would add a second copy of each skill. Check the roles instead. Add `--balanced` if your v1.0.2 installation used it.

```sh
sh install-v1.0.2.sh --target codex --roles-only --check
```

If it is not installed, install the v1.0.2 skills with the standalone installer, because the `codex-marketplace` branch no longer offers the plugin. Preview, install, and run the full check again with `--target codex`. Do not enable a v1.0.2 plugin from another source as well.

```sh
sh install-v1.0.2.sh --target codex --dry-run
```

```sh
sh install-v1.0.2.sh --target codex
```

Restore Claude Code plugins and local marketplaces by hand.

## Codex release marketplace

The [release marketplace branch](https://github.com/belevtsev/agent-crew/tree/codex-marketplace) tracks verified releases starting at v1.0.2. From v2.0.0, the marketplace and its plugin are both named `agent-crew`, as is the local marketplace built from a checkout. In v1.0.2 they were named `belevtsev-agents` and `agents`. Enable only one source per profile.

Register the release marketplace and install the published plugin.

```sh
codex plugin marketplace add belevtsev/agent-crew --ref codex-marketplace
```

```sh
codex plugin add agent-crew@agent-crew
```

A refresh installs the latest verified release. To go back to an earlier release from v2.0.0 on, remove the `agent-crew` plugin and marketplace, then run that release’s installer with `--target codex`, for example the [v2.0.0 installer](https://github.com/belevtsev/agent-crew/releases/tag/v2.0.0).

For later releases under the same marketplace name, refresh the marketplace to update the installed skills. Moving from `belevtsev-agents` to `agent-crew` is not a refresh. [Remove it and add it again](#plugins-and-marketplaces).

```sh
codex plugin marketplace upgrade agent-crew
```

After the plugin moves to 2.1.0, [install the matching native roles](#match-the-native-roles-to-the-plugin) again from release v2.1.0.

Check the installed version after installation or refresh.

```sh
codex plugin list --marketplace agent-crew
```

A v1.0.2 plugin is registered under `belevtsev-agents`, so this command does not show it. Run `codex plugin list` to see every installed plugin.

### Match the native roles to the plugin

The plugin supplies the skills. Use `--roles-only` to install the 14 named specialists for Codex. Download `install.sh` and `agent-crew.tar.gz` from the [release matching your installed plugin version](https://github.com/belevtsev/agent-crew/releases). For plugin version 2.1.0, use [release v2.1.0](https://github.com/belevtsev/agent-crew/releases/tag/v2.1.0). For 2.0.0, use [release v2.0.0](https://github.com/belevtsev/agent-crew/releases/tag/v2.0.0). For 1.0.2, use [release v1.0.2](https://github.com/belevtsev/agent-crew/releases/tag/v1.0.2), where the archive is `agents.tar.gz`. Repeat the role setup when upgrading the plugin. If the standalone installer previously managed loose skills, the preview shows which files it will back up and remove.

The archive and skill names depend on the version. The commands below are for v2.0.0 and v2.1.0. For v1.0.2, replace `agent-crew.tar.gz` with `agents.tar.gz` in each one.

| Plugin version | Archive | Skill |
| --- | --- | --- |
| 1.0.2 | `agents.tar.gz` | `agents:coding-team` |
| 2.0.0 | `agent-crew.tar.gz` | `agent-crew:coding-team` |
| 2.1.0 | `agent-crew.tar.gz` | `agent-crew:coding-team` |

```sh
sh install.sh --target codex --roles-only --bundle agent-crew.tar.gz --dry-run
```

```sh
sh install.sh --target codex --roles-only --bundle agent-crew.tar.gz
```

```sh
sh install.sh --target codex --roles-only --bundle agent-crew.tar.gz --check
```

Include `--balanced` in all three commands to set and verify the coordinator model and effort. Start a new Codex session and select the skill for your plugin version.

From v2.1.0, `architect` writes every plan in `coding-team` and `coding-teams`. Without the installed roles or access to its model, plan requests and changes at Standard or above in those skills stop before any edit. To continue, install the matching roles, restore access to the model or explicitly approve a substitute, then ask again.

## Install from a local marketplace

The checkout build creates `agent-crew-plugins.zip` alongside `install.sh` and `agent-crew.tar.gz`. The ZIP contains a local marketplace for both clients. Build it from the repository root with Python 3.11 or newer and the [development dependencies installed](#try-a-checkout). Use the [standalone installer](#inspect-and-install) or the [Codex release marketplace](#codex-release-marketplace) for a published release.

```sh
python3 tools/build.py --version "$(cat VERSION)" --output dist
```

Extract the ZIP into a fresh, persistent directory. Run these commands in the same shell from the repository root. Keep the extracted directory in place while either client uses the marketplace.

```sh
mkdir -p "$HOME/.local/share/agent-crew/marketplaces"
```

```sh
marketplace_dir=$(mktemp -d "$HOME/.local/share/agent-crew/marketplaces/agent-crew.XXXXXX")
```

```sh
unzip -q dist/agent-crew-plugins.zip -d "$marketplace_dir"
```

### Codex plugin and native roles

The plugin supplies the skills. The matching installer supplies the TOML definitions for the 14 named specialists. Preview the role setup first. On a profile installed with the standalone installer, the plan includes removal of previously managed loose skills so the plugin can take over. The installer backs up those files, leaves unmanaged skills alone, and reports modified managed files as conflicts unless you explicitly use `--replace`.

```sh
sh dist/install.sh --target codex --roles-only --bundle dist/agent-crew.tar.gz --dry-run
```

Register the marketplace and install the skills through Codex.

```sh
codex plugin marketplace add "$marketplace_dir/agent-crew-marketplace"
```

```sh
codex plugin add agent-crew@agent-crew
```

Apply the role setup with the installer and archive from the same build.

```sh
sh dist/install.sh --target codex --roles-only --bundle dist/agent-crew.tar.gz
```

```sh
sh dist/install.sh --target codex --roles-only --bundle dist/agent-crew.tar.gz --check
```

Add `--balanced` to the preview, install, and check commands if you want the installer to set and verify the coordinator's model and effort too. Start a fresh Codex session in a Git checkout, select the plugin's `agent-crew:coding-team` skill in the picker, and try a read-only handoff.

```text
Ask lookup to find the README title. Return its file and line without editing.
```

Check the child session for the `lookup` role and compare its observed model and effort with the [role catalog](../README.md#balanced-role-catalog).

### Claude Code plugin

The plugin supplies the skills and all 14 named specialists. Start with a clean profile or [resolve a previous standalone installation](#backups-and-recovery) before switching. The plugin's specialist definitions carry their own assignments.

```sh
claude plugin marketplace add "$marketplace_dir/agent-crew-marketplace"
```

```sh
claude plugin install agent-crew@agent-crew
```

From the target Git checkout, start a fresh session with Sonnet 5.6 High to coordinate the work.

```sh
claude --model claude-sonnet-5-6 --effort high
```

Start the namespaced skill. The coordinator assigns work to named specialists and reads their results. Each specialist uses the model and effort from its own definition.

```text
/agent-crew:coding-team Ask agent-crew:lookup to find the README title. Return its file and line without editing.
```

Check the child session for the scoped role `agent-crew:lookup` on Haiku 5.5 at low effort.

### Undo plugin and role setup

For Codex, roll back the role setup before removing the plugin. Plugin removal can edit `config.toml`, which the installer checks against the configuration saved by `--balanced`. If you edited the configuration after installation, follow [the recovery instructions](#backups-and-recovery) before continuing. Complete all three steps before starting another Codex session.

```sh
sh dist/install.sh --target codex --rollback --dry-run
```

```sh
sh dist/install.sh --target codex --rollback
```

```sh
codex plugin remove agent-crew@agent-crew
```

For Claude Code, uninstall the plugin through the client.

```sh
claude plugin uninstall agent-crew@agent-crew
```

## Lightweight Claude directory plugin

The [`claude-directory` branch](https://github.com/belevtsev/agent-crew/tree/claude-directory) supplies all six skills and 14 specialists as guidance for Claude. Availability through the Claude directory depends on Anthropic’s review.

The directory package contains no scripts, hooks, mods, MCP servers, archives, or automatic downloads. [Launch Claude Code with Sonnet 5.6 High](#claude-code-plugin) to coordinate work through the namespaced skills. The workflows use Claude’s native tools and your project’s existing checks. Git delivery pauses if the session cannot verify the exact candidate and the required Git safeguards. GitHub and Jira tasks use your existing tools and permissions and may send relevant project data to those services when authorized.

The directory listing is not live yet. The `claude-directory` branch tracks verified releases. From v2.0.0, the package is named `agent-crew`. The v1.0.2 package was named `agents-crew`. To replace it, uninstall it, install `agent-crew`, and change `agents-crew:` to `agent-crew:` in saved prompts. The directory plugin and the local Claude Code plugin share the `agent-crew` name, so enable only one.

After installing the package from the Claude directory, try a read-only handoff in a new Claude Code session.

```text
/agent-crew:coding-team Ask agent-crew:lookup to find the README title. Return its file and line without editing.
```

`agent-crew:archify` and `agent-crew:diagram-writer` draft Mermaid by default. On explicit request, they can update editable sources or use an already installed, trusted Archify renderer when available. For the bundled Archify runtime and Git and routing helpers, use the [offline installer](#try-a-checkout) or the [local Claude Code plugin](#claude-code-plugin).

## What changes

The public v2.1.0 release installs `coding-team`, `coding-teams`, `team-audit`, `archify`, `test-first`, and `clarify` plus 14 native specialist roles for each selected client. The release archive bundles Archify 3.4.0. The installer checks its files without starting Node.js. To draw a diagram, have Node.js 18 or newer available in the client’s environment. A local Chromium browser enables browser verification. See [the diagram quick check](tools.md#archify-diagrams).

If you already manage any of these skills, inspect the preview before installing. Differing files at managed paths require explicit replacement. Keep a separate copy of customizations you want to preserve. Rollback restores files the installer replaced.

The optional `--balanced` flag sets the main session’s model and effort for each selected client. Omit it to keep your current main session settings.

| Client | Skills | Specialists | With `--balanced` |
| --- | --- | --- | --- |
| Codex | `~/.agents/skills/` | `~/.codex/agents/*.toml` | `~/.codex/config.toml` gets `model = "gpt-6.1-terra"` and `model_reasoning_effort = "high"` |
| Claude Code | `~/.claude/skills/` | `~/.claude/agents/*.md` | `~/.claude/settings.json` gets `model` set to `claude-sonnet-5-6` and `modelSettings["claude-sonnet-5-6"].effortLevel` set to `high` |

The table shows default paths. The installer respects `CODEX_HOME` and `CLAUDE_CONFIG_DIR`. From v2.0.0, the installer always installs Codex skills in `~/.agents/skills/`. v1.0.2 detected the active Codex skills directory. Preview to see the actual destinations. Resolve duplicate definitions in other discovery paths before installing.

For Claude Code, `--balanced` adds [a user rule](https://code.claude.com/docs/en/memory#organize-rules-with-clauderules) in the Claude configuration directory. From v2.0.0, the installer writes `rules/agent-crew.md`. v1.0.2 wrote `rules/belevtsev-agents.md`. It tells the coordinator to use each installed role’s own assignment, even if a general instruction favors one model. It leaves `CLAUDE.md` and unrelated agents alone. The main model uses [per-model effort](https://code.claude.com/docs/en/model-config#adjust-effort-level).

## Verify in fresh sessions

1. Run `--check` and `--list-roles` as shown above. Include `--balanced` to check the coordinator settings too. These commands inspect local files without invoking models.
2. Open a new session in each installed client. Check the model and effort in the client’s status or model controls. With `--balanced` in v2.1.0, expect **Terra 6.1 High** in Codex and **Sonnet 5.6 High** in Claude Code.
3. In a Git checkout, try `$coding-team Ask lookup to find the README title. Return its file and line without editing.` In Claude Code, start with `/coding-team`. Check the child’s role and model in the client’s execution details where available.
4. Compare the observed settings with the role catalog for your installation. Project configuration, organization policy, environment variables, and explicit launch options can override user defaults. A missing observation leaves that setting unverified. [Role catalog](../README.md#balanced-role-catalog)

## Use the team by default

Start a request with `$coding-team` in Codex or `/coding-team` in Claude Code to be sure the skill runs. [Codex CLI 0.176.0 and later](https://learn.chatgpt.com/docs/build-skills) gives the model skill names and locations without descriptions, so it can miss a skill whose name does not match your request.

To avoid typing it, add this line to the project’s `AGENTS.md` for Codex or `CLAUDE.md` for Claude Code.

```markdown
In the main session, use the `coding-team` skill for any change to behavior. Specialists follow their assignment and do not start it again.
```

You can also restore the descriptions in Codex. This is optional and affects every skill you have installed. Descriptions count toward the context budget of the skill list, and Codex shortens them first when the list is too long. Add it to `~/.codex/config.toml` and restart Codex. If you installed with `--balanced`, the installer recorded that file, and [rollback](#backups-and-recovery) stops until you undo the later edit.

```toml
[features]
omit_skill_descriptions = false
```

In interactive sessions Claude Code starts specialists in the background and continues when each one finishes. While fork mode is on, the coordinator cannot wait for one. To let the coordinator wait for a named specialist, [turn off fork mode](https://code.claude.com/docs/en/sub-agents#let-claude-wait-for-a-subagent) by setting `CLAUDE_CODE_FORK_SUBAGENT=0` before starting a new session. That allows waiting but does not force it, so ask for it when you need a result first. The setting also stops Claude Code from starting forks by itself. A `claude -p` run can wait already. It stops a background specialist ten minutes after the coordinator’s last turn unless you raise [`CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS`](https://code.claude.com/docs/en/headless#background-tasks-at-exit).

These settings come from the client documentation. They have not been tested with this package.

Optional [local live evaluation](live-evaluation.md) requires separate explicit approval and consumes model quota.

## Options

| Flag | Effect |
| --- | --- |
| `--target codex`, `--target claude`, `--target both` | Choose clients explicitly. Omit the flag to detect the `codex` and `claude` executables on `PATH`. |
| `--roles-only` | Install or check Codex roles for use with the plugin. Selects Codex when the target is omitted. |
| `--balanced` | Include the selected main settings and the Claude rule when applicable. |
| `--dry-run` | Preview installation or rollback and report conflicts. |
| `--list-roles` | Show native names, model, effort, purpose, file status, and dependency hints. |
| `--check` | Compare installed files with this release. |
| `--doctor` | Diagnose local client configuration and installed skills and roles. |
| `--probe-mcp` | With `--doctor`, start selected clients to query MCP status. |
| `--bundle PATH` | Use the matching local archive with the same digest check. |
| `--replace` | Back up and replace conflicting files at the resolved destinations. Review conflicts first. |
| `--rollback` | Restore the latest saved transaction for the selected clients. |
| `--version`, `--help` | Print the installer version or usage. |

## Backups and recovery

From v2.0.0, receipts and backups are kept under `$XDG_STATE_HOME/agent-crew`, normally `~/.local/state/agent-crew`. v1.0.2 used `belevtsev-agents` in the same parent directory. **Keep these directories private.** Backups can contain sensitive settings and remain on disk after rollback. If installation is interrupted, repeat the same command to recover.

To undo an installation, use the same target selection, profile directories and state directory. Review the preview before applying the restore.

```sh
sh install.sh --target both --rollback --dry-run
```

```sh
sh install.sh --target both --rollback
```

Rollback includes the settings changed by that transaction. If you later edited Codex’s `config.toml`, Claude Code’s `settings.json` or its managed delegation rule, rollback stops before changing either selected client. Even `--replace` cannot override this protection.

For this conflict, the installer names the affected file and identifies the verified pre-install backup under the transaction’s `backup/` directory when one exists. The backup contains the preferences from **before installation**. The **installed state** is how the file looked immediately after installation. If the installer created the file, there is no prior copy and rollback removes it. If the backup is missing or damaged, preserve your edits and recover the original backup before retrying.

1. Save a separate, private copy of the edited file.
2. Undo only your later edits in place so the file matches its installed state. Keep the pre-install backup untouched. If you cannot reconstruct the installed state, stop and keep both copies.
3. Retry the rollback preview and then the rollback with the same targets and state directory.
4. Selectively reapply the changes you still want from your private copy.

### Multiple profiles

The installer keeps one receipt history per client in each state directory. For independent installations of the same client, pair each configuration directory with a distinct `XDG_STATE_HOME`. Reuse the same pair for preview, installation, update, `--check` and rollback. Each state directory can hold one Codex and one Claude Code history, so a fixed pair of client profiles can share it when using `--target both`.

Earlier versions of this guide used `$HOME/.local/state/agents-work` in this example. If you followed it, keep that path in place of `agent-crew-work`, so the installer finds your existing history.

To set up a separate Claude Code work profile, run these commands in the same shell.

```sh
export CLAUDE_CONFIG_DIR="$HOME/.claude-work"
```

```sh
export XDG_STATE_HOME="$HOME/.local/state/agent-crew-work"
```

```sh
sh install.sh --target claude --balanced --dry-run
```

Review the plan, then apply it.

```sh
sh install.sh --target claude --balanced
```

For rollback, run `sh install.sh --target claude --rollback --dry-run` and then `sh install.sh --target claude --rollback` with the same two exports. Keep the state directory from every profile you still need to restore.

The same pairing applies to `CODEX_HOME` receipts. It does not separate skills from v2.0.0 on, which always use `~/.agents/skills/`, so Codex profiles under one `HOME` share them. `--rollback` or `--roles-only` in one profile can remove those skills for every profile. Run the standalone installer for a profile that still needs them to restore them. With v1.0.2, preview each profile’s skills path, because profiles that share a directory have the same risk.

To undo an update in several of these profiles, roll back newest first across all of them. Only after the last one, run `--check` with the installer of the version you returned to. The v2.1.0 `--check` reports the restored files as different. If a rollback reports skills as changed locally, check this order before you use `--replace`. If you rolled back a profile too early, do not use `--replace`. Install the same update in that profile again, roll back the other profiles newest first, and roll that profile back last.
