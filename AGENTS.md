# Working in this repository

## Testing an installer or a client

To test an installer, `codex`, `claude` or a script that calls them, never use the real home folder. Write all the steps in one POSIX `sh` script and run it from the repository root:

```sh
sh tools/disposable.sh /absolute/path/steps.sh "$PWD"
```

The runner creates a new home, prints its folder, runs the script there and keeps everything. The script stops at the first failing command or unset variable. A failure before the last command of a pipeline does not stop it, so save output with `command > file 2>&1`, not `| tee`. For a step that may fail, write `command || echo "exit $?"`. Do not set `HOME` yourself. Only `PATH` is inherited, so pass anything else as an argument, with absolute paths. Read the results in the printed folder. To add or change a step, edit the script and run it again from the start.

The test suite and `tools/verify_public.sh` already isolate themselves, so run them directly. Also run the [live evaluation](docs/live-evaluation.md) tools directly. They isolate the installation, and an approved live run may use a login as that guide describes. Never pass a credential as an argument.

The runner cannot stop a script that writes to an absolute path, or a tool that installs next to its own binary, such as `npm install -g`, Homebrew, or `pip` in an active virtual environment. It does not isolate the network, the keychain or SSH keys.

## Documentation-only changes

This applies when a change touches only `README.md`, `PRIVACY.md`, `PUBLISHED_VERSION` and `docs/*.md`.

Do not run the full test suite locally, as writer or verifier. Say in the report that it was left to CI. First install the [development requirements](README.md#development). Name every changed path, including new and deleted files and both names of a renamed file, and run the tests that read them:

```sh
selection=$(python3 tools/ci_scope.py README.md docs/install.md) && PYTHONPATH=tests python3 -m unittest -v $(echo "$selection")
```

Replace the two example paths with yours. Keep `$(echo "$selection")`, because zsh does not split a plain `$selection` into test names. If the command exits 3, the change is not documentation-only and no test has run.

On a pull request into `main` the Validate jobs run the same selection for these files. Every other pull request, and every push to `main`, runs the full suite, so a documentation change can still fail there after merge. The release gate reads that run.

The release test modules never check the value in this repository's own `PUBLISHED_VERSION`, so they are not in the selection.

Review levels, independent verification and full review stay the same.

## Changing tests

Many tests here pin wording on purpose: sentences of skill, role and documentation text, installer messages, packaged file lists and prompt size. They are contracts. Do not delete or loosen one because it looks brittle. Change it in the same change as the text it pins.

## Skill and role text

This applies when a change adds or rewrites instructions under `skills/` or `roles/`.

Add a rule only when one of these holds, and say which in the pull request:

- The behaviour it corrects was seen in two separate runs, or an evaluation case reproduces it. Note any personal rule or session script that was in force.
- A maintainer asked for the capability by name.
- A client or model change made the shipped sentence false.

Say why a script or a test cannot enforce it and which shipped text it replaces. Prefer replacing or deleting text to adding it. If a new sentence draws a blocking finding after one repair, remove it and record the gap.

First install the [development requirements](README.md#development). Before review run these tests, which check the wording, and leave the rest of the suite to CI:

```sh
PYTHONPATH=tests python3 -m unittest -v test_build test_native_coordination test_skill_routing test_plugin_packages test_claude_directory test_integrated_plugins
```

- If `skills/agent-crew/references/review-policy.md` changed, add `test_combined_standard`.
- If `skills/agent-crew/references/skill-routing.md` changed, add `test_guidelines`.
- If one of the seven guides listed in `tools/measure_prompts.py` changed, also run `python3 tools/measure_prompts.py --check`, which needs `tiktoken==0.14.0`.
