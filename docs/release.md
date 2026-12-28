# Releasing the skills

A maintainer authorizes a release of one reviewed commit on `main`. The deliverables are `install.sh` and `agents.tar.gz`. The script pins the versioned archive URL and its SHA-256 digest. Keep the verification records and the tested pair together until public verification succeeds. Release validation runs without model calls or evaluation reports.

## 1. Review the candidate

1. Set `VERSION` to a new stable tag such as `v1.0.3`. Leave `PUBLISHED_VERSION` and the public examples unchanged until the new release passes public verification. Inspect the role table from `python3 tools/build.py --roster`.
2. Review the source, publishable paths and history. Check for private paths, accounts, transcripts, issue content, credentials and build output. Use separate correctness and failure-mode reviewers for changes affecting installation, publication, permissions or shared contracts. Both assess the same final tree. Record findings and resolutions.
3. Use a reviewed pull request. Require the **Validate** workflow to pass on both macOS and Linux for the final pull request revision and the exact release commit on `main`.
4. Confirm public visibility and immutable releases. Check the repository, workflow logs and artifacts for private data. If a tag or asset points elsewhere, preserve it and investigate.

For a bundled Archify update, verify the [pinned upstream source](../skills/archify/UPSTREAM.md), licenses, launcher digest, and clean installation on both clients. Check the output with the bundled renderer and a supported browser. Verify that custom skills, locally changed files, and rollback remain safe.

## 2. Verify the release candidate

Use a clean checkout of the reviewed commit and a Python environment outside that checkout. Install the development requirements and keep all build output outside the checkout. Run the offline suite and obtain independent verification and the applicable correctness and risk reviews on the final candidate. Resolve material findings and repeat the affected checks and reviews after changes.

```sh
python3 -m unittest discover -s tests -v
```

Run these commands in the same shell from the repository root. Confirm that the full commit SHA matches the approved candidate and that the latest push run of **Validate** passed for that SHA on `main`.

```sh
commit=$(git rev-parse HEAD)
```

```sh
version=$(cat VERSION)
```

```sh
out=$(mktemp -d)
```

```sh
python3 tools/build.py --version "$version" --output "$out/dist"
```

```sh
python3 tools/build.py --version "$version" --profile premium --output "$out/control"
```

```sh
python3 tools/release_gate.py preflight --commit "$commit" \
  --candidate "$out/dist" --baseline "$out/control"
```

Preflight requires the exact repository root and full SHA. It checks the index, working tree, untracked files and ignored evaluator inputs. It rebuilds both profiles from a clean export of that revision using its `VERSION`. Every member name and byte must match, including the license, role table, manifest, skill files and both pinned runtimes. Installer and archive SHA-256 digests must match too.

Each archive may contain at most 500 regular members, 14,000,000 compressed bytes and 16,000,000 expanded bytes. Duplicate entries are rejected. The installer and ordinary files each have a 1,000,000-byte limit, the role table 100,000 bytes and each pinned Archify runtime 6,000,000 bytes.

## 3. Publish and verify

After release approval, confirm the working tree, reviewed commit and remote `main` tip still agree. Restrict dispatch and the `release` environment to trusted maintainers. Submit the full approved commit SHA.

```sh
gh workflow run release.yml --repo belevtsev/agents-crew --ref main -f commit="$commit"
```

For each release after `v1.0.2`, validation pins the previous Agents Crew tag from `PUBLISHED_VERSION` and both SHA-256 digests. It rejects missing, equal, newer or mismatched inputs. The draft records the previous installer source and digests in its release notes. When latest already names the candidate, a rerun must match the candidate tag commit and the previously recorded pins. Both public jobs receive the same pins and verify the previous downloads before running them.

**First standalone release.** Agents Crew `v1.0.0` and `v1.0.1` shipped only the Claude plugin. The first full checkout sets both version files to `v1.0.2`. For that release alone, validation and promotion check that the latest stable release is the published, asset-free `v1.0.1` release with ID `501135988` and tag commit `99dc74b891148a5e491b1bebbd157ccc6ec9cfbb`. The local rehearsal and both public checks use the last standalone installer from `belevtsev/agents@v1.2.2`, with both digests pinned in [the release checks](../tools/release_context.py). The two repositories use independent version sequences. Keep the former repository available through all verification and any reruns of this first release. Later releases download both versions from Agents Crew.

The workflow matches the approved SHA to the dispatch SHA and current `main` tip, then checks the latest push validation for that commit. Validation rebuilds both profiles and runs deterministic preflight on that full SHA. Before uploading the candidate, it downloads and checks the pinned predecessor's installer and bundle. In disposable homes it rehearses default and balanced upgrades, repeat installs, preservation of custom preferences, missing Python, failed commit recovery, retry and rollback against the local candidate. [Predecessor rehearsal](../tools/verify_public.sh)

The publishing job checks the tag and uses the draft's release ID for uploads and readback. It allows time for GitHub to expose that ID, both server digests and the latest release. A rerun can finish an incomplete draft or recheck a matching release. The workflow preserves existing assets and requires both uploaded digests before publication. Immediately before making a draft public it rereads the latest stable release and checks its tag and both digests against the pinned predecessor, using the plugin release check above for `v1.0.2`. Resolve any drift before retrying. Use a single release path because GitHub reads and promotion are separate calls. Rerun all jobs together so each attempt uses its own validated artifact.

After promotion, GitHub must report `immutable: true` on the published release before the public checks can start. The workflow also requires this flag on standalone predecessors. The historical plugin-only `v1.0.1` release is exempt.

Separate macOS and Linux jobs check the latest and versioned URLs and both SHA-256 digests. In disposable profiles, they install both clients with and without `--balanced` and repeat both installs to verify idempotence. The balanced check verifies the native Codex and Claude Code model and reasoning settings, including the rule under `$CLAUDE_CONFIG_DIR/rules/belevtsev-agents.md`. The jobs use stubs for client detection and fail if the installer starts a client or Python. [Public installation check](../tools/verify_public.sh)

Confirm both public jobs, the tag commit, release URL and download links before announcing a verified release. [Publication workflow](../.github/workflows/release.yml)

If public verification fails, identify the release as published with verification pending. Preserve the failed evidence and avoid further promotion. Changing which release is marked latest requires authorization. Publish a corrected version if the assets are wrong. Never move a published tag or silently replace its contents.

## 4. Update the public instructions

After both public jobs pass, use a separate documentation change to set `PUBLISHED_VERSION` to the verified tag. Update the release link, skill count and public skill table in the [README](../README.md) together with the pinned curl command and public skill inventory in the [install guide](install.md). Move newly shipped skills out of the checkout-only section. Keep the latest download link stable.

Run `python3 -m unittest discover -s tests -p test_build.py -v` and check the public examples against the verified bundle. This change advances the instructions for the next checkout. Keep the published tag and evidence attached to their original commit.

## 5. Update the plugin directories

The `directory-plugins` job rebuilds the balanced packages after publication and both public installer checks pass. Before exposing the Codex ZIP and again before pushing the plugin branches, it verifies public visibility, the latest published stable version, its immutable status, the tag commit and both installer asset digests.

The job transforms only the Claude directory package into the [guidance-only variant](install.md#lightweight-claude-directory-plugin) named `agents-crew`. Keep text files below 256 KiB each and the PNG icon below 5 MiB. Review the package against Anthropic’s submission checklist and pass Claude Code’s `plugin validate --strict --profile directory` before pushing. Portal acceptance depends on Anthropic’s review. [Anthropic pre-submission checklist](https://claude.com/docs/plugins/pre-submission-checklist)

After Claude validation, one atomic push updates `codex-marketplace` and `claude-directory`. The workflow creates missing branches from the generated files and reuses the existing commit when a branch already matches. A rejected push leaves both branches at their previous versions. Resolve the cause and rerun the same verified release.

**Claude.** Set the submission source to `belevtsev/agents-crew` on branch `claude-directory` and leave the plugin path empty to select the branch root. If an existing submission tracks `main`, update the branch after the first verified release. Complete the portal's GitHub ownership and compliance steps. After first publication, Claude scans the tracked branch on a schedule. Only the manually dispatched release workflow advances the branch after confirming the new release is the current public stable version. Claude offers a separate opt-in to auto-publish passing updates. [Claude directory instructions](https://claude.com/docs/plugins/submit)

**Codex.** The [Git marketplace](install.md#codex-release-marketplace) serves the catalog at `.agents/plugins/marketplace.json` and the plugin at `plugins/codex/`. Users who register the branch can refresh it after each release. For the public OpenAI directory, upload the matching ZIP from the `codex-directory-<version>` workflow artifact through the Plugins dashboard. [OpenAI directory instructions](https://developers.openai.com/plugins/deploy/submission)
