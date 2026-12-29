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

Do not run the full test suite locally, as writer or verifier. The required Validate jobs run it on the pull request before merge, so it is not needed before review, commit or push. Say in the report that it was left to CI. First install the [development requirements](README.md#development). Run the tests that read these files:

```sh
PYTHONPATH=tests python3 -m unittest -v test_build test_native_coordination test_plugin_packages test_skill_routing
```

- If `docs/tools.md` changed, add `test_archify`.
- If `docs/custom-skills.md` changed, add `test_balanced_installer.BalancedInstallerTests.test_custom_skills_survive_install_update_and_rollback`.

The release test modules never check the value in this repository's own `PUBLISHED_VERSION`, so they are not in the list.

Review levels, independent verification and full review stay the same.
