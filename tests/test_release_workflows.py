"""Exercise release decisions with local GitHub, client, and download substitutes."""

from copy import deepcopy
import errno
from hashlib import sha256
import io
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

import yaml

from test_release_evidence import ReleaseFixture, built_assets, gate

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "tools"))
import collect_release
import live_coverage
import live_eval
import report_output
import accounting


PLUGIN_RELEASE = dict(id=501135988, tag_name="v1.0.1", draft=False, prerelease=False,
                      published_at="2026-12-27T00:00:00Z", assets=[])
PLUGIN_SHA = "99dc74b891148a5e491b1bebbd157ccc6ec9cfbb"
LEGACY_PINS = (
    "belevtsev/agents@v1.2.2",
    "794f7b1b89395ab8be293621428c67fa9d5b5147810137dc08e9d0a1be6e1b05",
    "03b33ceeb92dc7ce1a107ce9917cd66bd5d8e2195656aa46a5614ae18259ed93",
)


def workflow(name):
    return yaml.safe_load((ROOT / ".github/workflows" / f"{name}.yml").read_text())


class WorkflowTests(unittest.TestCase):
    def test_spend_receipts_are_prefixes_of_the_real_release_schedule(self):
        scheduled = [(case if case in ("standard", "high-risk") else "other", profile)
                     for case, _, profile in live_eval.trials("full", None, ["balanced", "premium"])]
        scheduled.extend(("other", "balanced") for _ in live_coverage.SUPPLEMENTAL)
        self.assertEqual(tuple(scheduled), accounting.TRIAL_ORDER)

    def test_hosted_workflows_do_not_request_provider_access_or_live_runs(self):
        self.assertEqual(workflow("ci")["jobs"]["test"]["timeout-minutes"], 20)
        self.assertNotIn("secrets.", str(workflow("ci")))
        workflows = ROOT / ".github/workflows"
        self.assertFalse((workflows / "evaluate.yml").exists())
        for path in workflows.glob("*.y*ml"):
            with self.subTest(workflow=path.name):
                text = path.read_text()
                self.assertNotRegex(text, r"\b(?:CODEX_API_KEY|OPENAI_API_KEY|ANTHROPIC_API_KEY|CLAUDE_CODE_OAUTH_TOKEN)\b")
                self.assertNotIn("--live", text)
                self.assertNotIn("collect_release.py", text)

    def test_release_needs_only_the_approved_commit_and_validates_both_builds(self):
        release = workflow("release")
        inputs = release[True]["workflow_dispatch"]["inputs"]
        self.assertEqual(set(inputs), {"commit"})
        self.assertTrue(inputs["commit"]["required"])
        self.assertEqual(inputs["commit"]["type"], "string")
        self.assertNotIn("evidence", str(release).lower())
        jobs = release["jobs"]
        self.assertEqual(jobs["publish"]["needs"], "validate")
        steps = jobs["validate"]["steps"]
        main = next(step for step in steps if "release_context.py main" in step.get("run", ""))
        self.assertEqual(main["env"]["APPROVED"], "${{ inputs.commit }}")
        assets = next(step for step in steps if step.get("id") == "assets")
        self.assertLess(steps.index(main), steps.index(assets))
        self.assertIn("release_gate.py preflight", assets["run"])
        self.assertIn('--commit "$GITHUB_SHA"', assets["run"])
        self.assertIn('--candidate "$RUNNER_TEMP/dist"', assets["run"])
        self.assertIn('--baseline "$RUNNER_TEMP/control"', assets["run"])
        self.assertNotIn("release_gate.py verify", str(steps))
        self.assertNotIn("continue-on-error", assets)

    def test_rehearse_upgrade_with_pinned_predecessor_before_upload(self):
        steps = workflow("release")["jobs"]["validate"]["steps"]
        checks = [step for step in steps if "verify_public.sh --local" in step.get("run", "")]
        self.assertEqual(len(checks), 1)
        check = checks[0]
        self.assertNotIn("continue-on-error", check)
        self.assertNotIn("if", check)
        for name in ("previous", "previous_script", "previous_archive"):
            self.assertEqual(check["env"][name.upper()], "${{ steps.prior.outputs." + name + " }}")
            self.assertIn(f'"${name.upper()}"', check["run"])
        self.assertIn('verify_public.sh --local "$RUNNER_TEMP/dist"', check["run"])
        self.assertIn("env -i", check["run"])
        uploads = [s for s in steps if s.get("uses", "").startswith("actions/upload-artifact@")]
        self.assertEqual(len(uploads), 1)
        for name in ("prior", "assets"):
            self.assertLess(next(i for i, s in enumerate(steps) if s.get("id") == name), steps.index(check))
        self.assertLess(steps.index(check), steps.index(uploads[0]))

    def test_release_writers_and_public_jobs_use_validated_predecessor(self):
        jobs = workflow("release")["jobs"]
        self.assertEqual([name for name, job in jobs.items() if job["permissions"]["contents"] == "write"],
                         ["publish", "directory-plugins"])
        self.assertIn("release_context.py previous", str(jobs["validate"]))
        self.assertEqual(jobs["public-install"]["needs"], ["validate", "publish"])
        for name in ("previous", "previous_script", "previous_archive"):
            self.assertIn(name, jobs["validate"]["outputs"])
            for job in ("publish", "public-install"):
                self.assertIn(f"needs.validate.outputs.{name} }}", str(jobs[job]))
        self.assertNotIn("v1.2.0", str(jobs))
        self.assertNotIn("always()", str(jobs["public-install"]))

    def test_directories_run_only_after_release_and_both_public_checks(self):
        release = workflow("release")
        self.assertEqual(set(release[True]), {"workflow_dispatch"})
        job = release["jobs"]["directory-plugins"]
        self.assertEqual(job["needs"], ["validate", "publish", "public-install"])
        self.assertNotIn("always()", str(job))
        steps = job["steps"]
        codex = next(i for i, step in enumerate(steps)
                     if step.get("uses", "").startswith("actions/upload-artifact@"))
        self.assertEqual(steps[codex - 1]["run"], "python tools/release_context.py published")
        stage = steps[-1]["run"]
        self.assertIn("python tools/release_context.py published\ngit -C", stage)
        self.assertIn("refs/heads/codex-marketplace", stage)
        self.assertIn("refs/heads/claude-directory", stage)
        self.assertIn("push --atomic", stage)
        self.assertNotIn("--force", stage)


class RunTests(ReleaseFixture):
    def setUp(self):
        super().setUp()
        self.enterContext(patch.object(collect_release.check_evidence, "ROOT", self.checkout))
        self.launch = self.enterContext(patch.object(live_eval, "evaluate", return_value=0))
        self.supplement = self.enterContext(patch.object(live_coverage, "execute", return_value=0))
        self.destination = self.root / "new"
        self.cli = [
            "--client", "codex", "--commit", self.commit, "--reports", str(self.destination),
            "--candidate", str(self.args.candidate), "--baseline", str(self.args.baseline),
            "--limit", "2", "--live", "--auth", "env", "--main-timeout", "420", "--coverage-timeout", "360",
        ]

    def rejected(self):
        self.assertEqual(collect_release.main(self.cli), 2)
        self.launch.assert_not_called()
        self.supplement.assert_not_called()

    def test_rejected_checkout_or_assets_never_launch_either_client(self):
        self.cli[3] = "0" * 40
        self.rejected()
        self.cli[3] = self.commit
        for name in ("untracked", "tools/ignored.py"):
            path = self.checkout / name
            try:
                path.write_text("new")
                self.rejected()
            finally:
                path.unlink()
        self.cli[7], self.cli[9] = self.cli[9], self.cli[7]
        self.rejected()
        self.cli[7], self.cli[9] = self.cli[9], self.cli[7]
        installer = self.args.candidate / "install.sh"
        installer.write_bytes(b"changed")
        self.rejected()
        installer.write_bytes(built_assets("balanced")["install.sh"])
        files = gate.build.payload()
        files["manifest.tsv"] += b"extra"
        (self.args.candidate / "agents.tar.gz").write_bytes(gate.build.archive(files))
        self.rejected()
        with patch.object(collect_release.check_evidence, "ROOT", self.root):
            self.rejected()

    def check_hidden_edit(self, flag):
        name = "tools/role_eval.py"
        path = self.checkout / name
        original = path.read_bytes()
        subprocess.run(["git", "update-index", f"--{flag}", name], cwd=self.checkout, check=True)
        try:
            path.write_bytes(original + b"\n# edited evaluator\n")
            self.assertEqual(subprocess.check_output(["git", "status", "--porcelain"], cwd=self.checkout), b"")
            self.rejected()
            self.assertFalse(self.destination.exists())
        finally:
            path.write_bytes(original)
            subprocess.run(["git", "update-index", f"--no-{flag}", name], cwd=self.checkout, check=True)

    def test_assume_unchanged_edit_blocks_both_suites(self):
        self.check_hidden_edit("assume-unchanged")

    def test_skip_worktree_edit_blocks_both_suites(self):
        self.check_hidden_edit("skip-worktree")

    def test_reserved_pair_and_interruption(self):
        def interrupt(args, report):
            self.assertFalse(args.output.exists())
            self.assertTrue((self.destination / "codex-coverage.partial.jsonl").exists())
            args.checkpoint({"case": "standard"})
            raise KeyboardInterrupt

        self.launch.side_effect = interrupt
        with self.assertRaises(KeyboardInterrupt):
            collect_release.main(self.cli)
        self.assertEqual(list(self.destination.glob("*.json")), [])
        self.assertIn("standard", (self.destination / "codex.partial.jsonl").read_text())
        self.launch.reset_mock()
        self.rejected()

    def test_failure_after_main_keeps_only_the_bounded_spend_record_for_export(self):
        def successful_main(args, report):
            row = self.run_record("codex", "balanced", "standard", 1)
            row["observed"]["usage"] = {"input_tokens": 100, "output_tokens": 20}
            args.attempt.start("standard", "balanced")
            args.attempt.finish(row)
            return 0

        def interrupted_coverage(args, report):
            args.attempt.start("audit-all-eight", "balanced")
            args.checkpoint({"case": "audit-all-eight", "private": "stay local"})
            raise KeyboardInterrupt

        self.launch.side_effect = successful_main
        self.supplement.side_effect = interrupted_coverage
        with self.assertRaises(KeyboardInterrupt):
            collect_release.main(self.cli)
        self.assertFalse((self.destination / "codex.json").exists())
        receipt = (self.destination / "codex-attempt.json").read_text()
        self.assertNotIn("stay local", receipt)
        self.assertNotIn("audit-all-eight", receipt)
        data = json.loads(receipt)
        self.assertEqual(data["producer_commit"], self.commit)
        self.assertEqual([row["amount"] for row in data["runs"]], [0.25, None])

    def test_fresh_pair_then_refuse_reuse(self):
        self.assertEqual(collect_release.main(self.cli), 0)
        self.assertEqual(sorted(p.name for p in self.destination.iterdir()), ["codex-coverage.json", "codex.json"])
        self.assertEqual(json.loads((self.destination / "codex.json").read_text())["producer_commit"], self.commit)
        self.launch.reset_mock()
        self.supplement.reset_mock()
        self.rejected()

    def test_unwritable_or_occupied_destinations_block_both_suites(self):
        self.destination.write_text("existing")
        self.rejected()
        self.destination.unlink()
        with patch.object(Path, "mkdir", side_effect=PermissionError):
            self.rejected()

    def test_unsupported_hard_links_block_both_suites_without_stale_files(self):
        with patch.object(report_output.os, "link", side_effect=OSError(errno.EOPNOTSUPP, "unsupported")):
            self.rejected()
        self.assertEqual(list(self.destination.iterdir()), [])

    def test_concurrent_writer_cannot_replace_a_report(self):
        path = self.root / "report.json"
        with report_output.reserve(path) as (_, publish):
            with self.assertRaises(FileExistsError), report_output.reserve(path):
                self.fail("second writer acquired reservation")
            path.write_text("another writer")
            with self.assertRaises(FileExistsError):
                publish({"status": "complete"})
        self.assertEqual(path.read_text(), "another writer")


class ContextTests(unittest.TestCase):
    sha = "a" * 40

    def setUp(self):
        import release_context
        self.context = release_context
        temp = self.enterContext(TemporaryDirectory())
        self.root = Path(temp)
        self.enterContext(patch.object(self.context, "ROOT", self.root))
        self.environment = {
            "GITHUB_REPOSITORY": "belevtsev/agents-crew", "GITHUB_REF": "refs/heads/main",
            "APPROVED": self.sha, "GITHUB_SHA": self.sha,
        }
        self.enterContext(patch.dict(os.environ, self.environment))
        (self.root / "VERSION").write_text("v1.10.0\n")
        (self.root / "PUBLISHED_VERSION").write_text("v1.9.0\n")
        self.run_record = dict(event="push", head_branch="main", head_sha=self.sha,
                               status="completed", conclusion="success")
        self.prior = dict(tag_name="v1.9.0", draft=False, prerelease=False, immutable=True, assets=[
            dict(name="install.sh", state="uploaded", digest="sha256:" + "b" * 64),
            dict(name="agents.tar.gz", state="uploaded", digest="sha256:" + "c" * 64),
        ])
        self.responses = {
            "": {"visibility": "public"},
            "/git/ref/heads/main": {"object": {"sha": self.sha}},
            "/git/ref/tags/v1.10.0": {"object": {"sha": self.sha}},
            f"/actions/workflows/ci.yml/runs?event=push&branch=main&head_sha={self.sha}": {
                "workflow_runs": [self.run_record, deepcopy(self.run_record)],
            },
            "/releases/tags/v1.9.0": self.prior,
            "/releases/latest": deepcopy(self.prior),
        }
        self.enterContext(patch.object(self.context, "api", side_effect=self.responses.__getitem__))
        self.enterContext(patch.object(subprocess, "check_output", return_value=self.sha))

    def test_exact_main_and_latest_push_ci_required_even_after_setup(self):
        check = self.context.main
        self.assertEqual(check(["main"]), 0)
        for record, key, value in (
            (os.environ, "GITHUB_REF", "refs/tags/main"),
            (os.environ, "GITHUB_REPOSITORY", "other/agents"),
            (os.environ, "APPROVED", self.sha[:8]),
            (self.responses["/git/ref/heads/main"]["object"], "sha", "b" * 40),
            (self.responses[""], "visibility", "private"),
            (self.run_record, "status", "in_progress"),
            (self.run_record, "conclusion", "failure"),
            (self.run_record, "event", "pull_request"),
            (self.run_record, "head_sha", "b" * 40),
        ):
            with self.subTest(key=key), patch.dict(record, {key: value}):
                self.assertEqual(check(["main"]), 2)
        with patch.object(subprocess, "check_output", return_value="b" * 40):
            self.assertEqual(check(["main"]), 2)

    def test_dispatch_requires_a_full_sha1_or_sha256_object_id(self):
        for length in (7, 39, 40, 41, 63, 64, 65):
            sha = "a" * length
            runs = f"/actions/workflows/ci.yml/runs?event=push&branch=main&head_sha={sha}"
            replies = {runs: {"workflow_runs": [{**self.run_record, "head_sha": sha}]},
                       "/git/ref/heads/main": {"object": {"sha": sha}}}
            with (self.subTest(length=length), patch.dict(self.responses, replies),
                  patch.dict(os.environ, {"GITHUB_SHA": sha, "APPROVED": sha}),
                  patch.object(subprocess, "check_output", return_value=sha)):
                self.assertEqual(self.context.main(["main"]), 0 if length in (40, 64) else 2)

    def test_later_release_and_rerun_preserve_pins(self):
        output = io.StringIO()
        with patch.object(sys, "stdout", output):
            self.assertEqual(self.context.main(["previous"]), 0)
        self.assertEqual(output.getvalue(), "previous=v1.9.0\nprevious_script=" + "b" * 64 +
                         "\nprevious_archive=" + "c" * 64 + "\n")
        latest = self.responses["/releases/latest"]
        latest.update(tag_name="v1.10.0", body="Previous release v1.9.0 " + "b" * 64 + " " + "c" * 64)
        rerun = io.StringIO()
        with patch.object(sys, "stdout", rerun):
            self.assertEqual(self.context.main(["previous"]), 0)
        self.assertEqual(output.getvalue(), rerun.getvalue())
        for source, key, value in (
            (latest, "body", ""),
            (self.responses["/git/ref/tags/v1.10.0"]["object"], "sha", "d" * 40),
            (self.prior["assets"][0], "digest", "sha256:" + "d" * 64),
        ):
            with self.subTest(key=key), patch.dict(source, {key: value}):
                self.assertEqual(self.context.main(["previous"]), 2)

    def test_only_first_full_release_uses_pinned_legacy_installer(self):
        (self.root / "VERSION").write_text("v1.0.2\n")
        (self.root / "PUBLISHED_VERSION").write_text("v1.0.2\n")
        tag = self.responses["/git/ref/tags/v1.0.1"] = {"object": {"sha": PLUGIN_SHA}}
        prior = self.responses["/releases/tags/v1.0.1"] = deepcopy(PLUGIN_RELEASE)
        latest = self.responses["/releases/latest"] = deepcopy(PLUGIN_RELEASE)
        expected = "previous={}\nprevious_script={}\nprevious_archive={}\n".format(*LEGACY_PINS)
        with patch.object(sys, "stdout", io.StringIO()) as output:
            self.assertEqual(self.context.main(["previous"]), 0)
            self.assertEqual(output.getvalue(), expected)
        for source, key, value in (
            (tag["object"], "sha", "d" * 40),
            (prior, "id", 42),
            (prior, "published_at", None),
            (prior, "assets", self.prior["assets"]),
            (latest, "id", 42),
            (latest, "tag_name", "v1.0.0"),
            (latest, "draft", True),
            (latest, "prerelease", True),
            (latest, "assets", self.prior["assets"]),
        ):
            with self.subTest(key=key), patch.dict(source, {key: value}):
                self.assertEqual(self.context.main(["previous"]), 2)

        # Rechecking a publication still binds the original upgrade source and both digests.
        ref = self.responses["/git/ref/tags/v1.0.2"] = {"object": {"sha": self.sha}}
        latest.update(tag_name="v1.0.2", id=43, immutable=True, assets=self.prior["assets"],
                      body="Previous release " + " ".join(LEGACY_PINS))
        with patch.object(sys, "stdout", io.StringIO()) as output:
            self.assertEqual(self.context.main(["previous"]), 0)
            self.assertEqual(output.getvalue(), expected)
        for source, key, value in (
            (latest, "body", latest["body"].replace("belevtsev/agents@", "")),
            (latest, "body", latest["body"][:-1]),
            (latest, "immutable", False),
            (ref["object"], "sha", "d" * 40),
            (prior, "draft", True),
        ):
            with self.subTest(key=key), patch.dict(source, {key: value}):
                self.assertEqual(self.context.main(["previous"]), 2)

        (self.root / "VERSION").write_text("v1.0.3\n")
        self.responses.clear()
        self.responses.update({"/releases/tags/v1.0.2": latest, "/releases/latest": latest})
        with patch.object(sys, "stdout", io.StringIO()) as output:
            self.assertEqual(self.context.main(["previous"]), 0)
            self.assertEqual(output.getvalue(), "previous=v1.0.2\nprevious_script=" + "b" * 64 +
                             "\nprevious_archive=" + "c" * 64 + "\n")

    def test_directory_publication_requires_exact_stable_release_and_assets(self):
        latest = self.responses["/releases/latest"]
        latest.update(tag_name="v1.10.0", published_at="2026-12-27T00:00:00Z")
        with patch.dict(os.environ, VERSION="v1.10.0", INSTALLER_SHA="b" * 64, ARCHIVE_SHA="c" * 64):
            self.assertEqual(self.context.main(["published"]), 0)
            for source, key, value in (
                (self.responses[""], "visibility", "private"),
                (latest, "draft", True),
                (latest, "prerelease", True),
                (latest, "immutable", False),
                (latest, "immutable", "true"),
                (latest, "published_at", None),
                (latest, "tag_name", "v1.11.0"),
                (latest["assets"][0], "digest", "sha256:" + "d" * 64),
                (self.responses["/git/ref/tags/v1.10.0"]["object"], "sha", "d" * 64),
            ):
                with self.subTest(key=key), patch.dict(source, {key: value}):
                    self.assertEqual(self.context.main(["published"]), 2)
            del latest["immutable"]
            self.assertEqual(self.context.main(["published"]), 2)

    def test_missing_newer_or_mismatched_predecessor_stops(self):
        for source, key, value in (
            (self.responses["/releases/latest"], "tag_name", "v1.8.0"),
            (self.prior, "prerelease", True),
            (self.prior, "draft", True),
            (self.prior, "immutable", False),
            (self.prior, "assets", []),
            (self.prior["assets"][1], "digest", "sha256:" + "d" * 64),
            (self.prior["assets"][0], "state", "new"),
            (self.prior["assets"][0], "name", "agents.tar.gz"),
        ):
            with self.subTest(key=key), patch.dict(source, {key: value}):
                self.assertEqual(self.context.main(["previous"]), 2)
        prior = self.root / "PUBLISHED_VERSION"
        for value in ("v1.10.0", "v2.0.0", "v1.9.0-rc", ""):
            prior.write_text(value)
            self.assertEqual(self.context.main(["previous"]), 2)
        prior.unlink()
        self.assertEqual(self.context.main(["previous"]), 2)


class PublicationTests(unittest.TestCase):
    def setUp(self):
        self.root = Path(self.enterContext(TemporaryDirectory()))
        commands = self.root / "bin"
        commands.mkdir()
        # Allow local checksums and JSON parsing while keeping real API clients out of PATH.
        for name in ("jq", "shasum"):
            executable = shutil.which(name)
            self.assertIsNotNone(executable, f"publication tests require {name}")
            (commands / name).symlink_to(executable)
        dist = self.root / "dist"
        dist.mkdir()
        self.version = "v1.10.0"
        self.previous = dict(id=41, tag_name="v1.9.0", draft=False, prerelease=False, immutable=True, assets=[])
        self.candidate = dict(id=42, tag_name=self.version, draft=True, prerelease=False, assets=[])
        self.env = {"PATH": str(commands), "GH_REPO": "belevtsev/agents-crew", "GITHUB_SHA": "a" * 40,
                    "VERSION": self.version, "PREVIOUS": self.previous["tag_name"]}
        for name, pin, old_pin in (("install.sh", "INSTALLER_SHA", "PREVIOUS_SCRIPT"),
                                   ("agents.tar.gz", "ARCHIVE_SHA", "PREVIOUS_ARCHIVE")):
            payload = name.encode()
            (dist / name).write_bytes(payload)
            for release, key, content in ((self.candidate, pin, payload), (self.previous, old_pin, b"old " + payload)):
                self.env[key] = sha256(content).hexdigest()
                release["assets"].append(dict(name=name, state="uploaded", digest="sha256:" + self.env[key]))
        self.candidate["body"] = "Previous release {PREVIOUS} {PREVIOUS_SCRIPT} {PREVIOUS_ARCHIVE}".format(**self.env)

    def publish(self, latest, *, published=None):
        if published is None:
            published = dict(self.candidate, draft=False, immutable=True)
        env = {**self.env, "CANDIDATE": json.dumps(self.candidate), "LATEST": json.dumps(latest),
               "PUBLISHED": json.dumps(published)}
        substitute = r'''
sha256sum() { shasum -a 256 "$@"; }
sleep() { :; }
curl() { echo upload >>calls; return 1; }
gh() {
    if [ "$1" != api ]; then return 1; fi
    shift
    echo "$*" >>calls
    case "$*" in
        '--method PATCH repos/belevtsev/agents-crew/releases/42 -F draft=false -f make_latest=true --jq .html_url')
            echo published >promoted ;;
        *'--jq .visibility') echo public ;;
        'repos/belevtsev/agents-crew/git/ref/tags/v1.0.1 --jq .object.sha') echo "$PLUGIN_SHA" ;;
        *'/git/ref/heads/main --jq .object.sha'|*'/git/ref/tags/'*' --jq .object.sha') echo "$GITHUB_SHA" ;;
        *'/actions/workflows/ci.yml/runs?'*)
            jq -nc --arg sha "$GITHUB_SHA" '{workflow_runs:[{head_sha:$sha,status:"completed",conclusion:"success"}]}' ;;
        *'/git/matching-refs/tags/'*) jq -nc --arg ref "refs/tags/$VERSION" '[{ref:$ref}]' ;;
        '--paginate repos/belevtsev/agents-crew/releases') jq -nc --argjson c "$CANDIDATE" '[$c]' ;;
        'repos/belevtsev/agents-crew/releases/42') echo "$CANDIDATE" ;;
        'repos/belevtsev/agents-crew/releases/latest')
            if [ -e promoted ]; then echo "$PUBLISHED"; else echo "$LATEST"; fi ;;
        *) echo "unexpected GitHub command: $*" >&2; return 1 ;;
    esac
}
'''
        for name in ("calls", "promoted"):
            (self.root / name).unlink(missing_ok=True)
        step = next(step for step in workflow("release")["jobs"]["publish"]["steps"] if "run" in step)
        result = subprocess.run(["/bin/bash", "-c", substitute + step["run"]], env=env, cwd=self.root,
                                capture_output=True, text=True, timeout=15)
        calls = (self.root / "calls").read_text().splitlines()
        writes = [call for call in calls if call.startswith(("--method ", "upload"))]
        return result, calls, writes

    def test_first_full_release_rechecks_the_exact_plugin_release_before_promotion(self):
        self.env.update(VERSION="v1.0.2", PLUGIN_SHA=PLUGIN_SHA, PREVIOUS=LEGACY_PINS[0],
                        PREVIOUS_SCRIPT=LEGACY_PINS[1], PREVIOUS_ARCHIVE=LEGACY_PINS[2])
        self.candidate.update(tag_name="v1.0.2", body="Previous release " + " ".join(LEGACY_PINS))
        for changes in ({"tag_name": "v1.0.0"}, {"id": 41}, {"draft": True}, {"prerelease": True},
                        {"published_at": None}, {"assets": self.previous["assets"]}):
            with self.subTest(key=next(iter(changes))):
                result, _, writes = self.publish({**PLUGIN_RELEASE, **changes})
                self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)
                self.assertEqual(writes, [])
        with patch.dict(self.env, PLUGIN_SHA="d" * 40):
            result, _, writes = self.publish(PLUGIN_RELEASE)
            self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)
            self.assertEqual(writes, [])
        result, calls, writes = self.publish(PLUGIN_RELEASE)
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertEqual(len(writes), 1)
        self.assertEqual(calls[calls.index(writes[0]) - 1], "repos/belevtsev/agents-crew/releases/latest")
        self.candidate.update(draft=False, immutable=True)
        result, _, writes = self.publish(self.candidate)
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertEqual(writes, [])

    def test_new_latest_or_changed_predecessor_digest_blocks_promotion(self):
        for tag, asset in (("v1.11.0", None), ("v1.9.0", 0), ("v1.9.0", 1)):
            with self.subTest(tag=tag, asset=asset):
                latest = deepcopy(self.previous)
                latest["tag_name"] = tag
                if asset is not None:
                    latest["assets"][asset]["digest"] = "sha256:" + "f" * 64
                result, calls, writes = self.publish(latest)
                self.assertEqual(writes, [])
                self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)
                self.assertEqual(calls[-1], "repos/belevtsev/agents-crew/releases/latest")

    def test_mutable_or_unknown_standalone_release_blocks_promotion_or_readback(self):
        for fields in ({}, {"immutable": False}):
            with self.subTest(fields=fields):
                prior = dict(self.previous)
                del prior["immutable"]
                result, _, writes = self.publish({**prior, **fields})
                self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)
                self.assertEqual(writes, [])
                published = dict(self.candidate, draft=False, **fields)
                result, _, writes = self.publish(self.previous, published=published)
                self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)
                self.assertIn("Timed out waiting for release readback (read_latest)", result.stderr)
                self.assertEqual(len(writes), 1)
                self.assertIn("make_latest=true", writes[0])
                with patch.object(self, "candidate", published):
                    result, _, writes = self.publish(published)
                    self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)
                    self.assertEqual(writes, [])

    def test_unchanged_predecessor_promotes_and_matching_rerun_avoids_writes(self):
        result, calls, writes = self.publish(self.previous)
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertEqual(len(writes), 1)
        self.assertIn("make_latest=true", writes[0])
        self.assertEqual(calls[calls.index(writes[0]) - 1], "repos/belevtsev/agents-crew/releases/latest")
        self.candidate.update(draft=False, immutable=True)
        result, _, writes = self.publish(self.candidate)
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertEqual(writes, [])


class DirectoryPublicationTests(unittest.TestCase):
    def setUp(self):
        self.root = Path(self.enterContext(TemporaryDirectory())).resolve()
        self.remote = self.root / "remote.git"
        self.script = workflow("release")["jobs"]["directory-plugins"]["steps"][-1]["run"]
        self.env = {
            "PATH": f"{self.root}:{os.environ['PATH']}", "GITHUB_REPOSITORY": "belevtsev/agents-crew",
            "GITHUB_REF": "refs/heads/main", "GITHUB_SHA": "a" * 40,
            "INSTALLER_SHA": "b" * 64, "ARCHIVE_SHA": "c" * 64, "GIT_ALLOW_PROTOCOL": "file",
            "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": os.devnull,
            "GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": f"url.{self.remote.as_uri()}.insteadOf",
            "GIT_CONFIG_VALUE_0": "https://github.com/belevtsev/agents-crew.git",
        }
        self.git("init", "--bare", str(self.remote))
        self.git("init", str(self.root))
        (self.root / "tools").symlink_to(ROOT / "tools", target_is_directory=True)
        (self.root / "python").symlink_to(sys.executable)
        gh = self.root / "gh"
        gh.write_text(r'''#!/bin/sh
case "$2" in
    repos/belevtsev/agents-crew) echo '{"visibility":"public"}' ;;
    */releases/latest)
        if [ -e "$RUNNER_TEMP/checked" ]; then
            echo "$FINAL_RELEASE"
        else
            touch "$RUNNER_TEMP/checked"
            echo "$RELEASE"
        fi ;;
    */git/ref/tags/*) printf '{"object":{"sha":"%s"}}\n' "$GITHUB_SHA" ;;
    *) exit 2 ;;
esac
''')
        gh.chmod(0o755)

    def git(self, *args):
        return subprocess.check_output(["git", *args], env=self.env, cwd=self.root,
                                       text=True, stderr=subprocess.PIPE).strip()

    def stage(self, version, *, change_before_push=False, final_immutable=True, success=True):
        runner = Path(self.enterContext(TemporaryDirectory())).resolve()
        for client, path in (("codex", ".agents/plugins/marketplace.json"),
                             ("claude", ".claude-plugin/plugin.json")):
            target = runner / "directories" / client / path
            target.parent.mkdir(parents=True)
            target.write_text(version + "\n")
        release = dict(tag_name=version, draft=False, prerelease=False, immutable=True, published_at="2026-12-27", assets=[
            dict(name="install.sh", state="uploaded", digest="sha256:" + self.env["INSTALLER_SHA"]),
            dict(name="agents.tar.gz", state="uploaded", digest="sha256:" + self.env["ARCHIVE_SHA"]),
        ])
        final = dict(release, prerelease=change_before_push, immutable=final_immutable)
        if final_immutable is None:
            del final["immutable"]
        env = dict(self.env, VERSION=version, RUNNER_TEMP=str(runner),
                   RELEASE=json.dumps(release), FINAL_RELEASE=json.dumps(final))
        result = subprocess.run(["/bin/bash", "-c", self.script], env=env, cwd=self.root,
                                text=True, capture_output=True, timeout=30)
        self.assertEqual(result.returncode == 0, success, result.stdout + result.stderr)
        refs = self.git("ls-remote", "--heads", str(self.remote))
        return {ref: sha for sha, ref in (line.split() for line in refs.splitlines())}

    def test_new_and_existing_branches_advance_together_only_for_the_current_release(self):
        codex = "refs/heads/codex-marketplace"
        claude = "refs/heads/claude-directory"
        self.assertEqual(self.stage("v1.0.1", success=False), {})
        self.assertEqual(self.stage("v1.0.2", change_before_push=True, success=False), {})
        self.assertEqual(self.stage("v1.0.2", final_immutable=False, success=False), {})
        first = self.stage("v1.0.2")
        self.assertEqual(set(first), {codex, claude})
        self.assertEqual(self.stage("v1.0.2"), first)
        self.assertEqual(self.stage("v1.0.3", change_before_push=True, success=False), first)
        self.assertEqual(self.stage("v1.0.3", final_immutable=None, success=False), first)
        hook = self.remote / "hooks/update"
        hook.write_text('#!/bin/sh\n[ "$1" != refs/heads/claude-directory ]\n')
        hook.chmod(0o755)
        self.assertEqual(self.stage("v1.0.3", success=False), first)
        hook.unlink()
        updated = self.stage("v1.0.3")
        for ref, path in ((codex, ".agents/plugins/marketplace.json"), (claude, ".claude-plugin/plugin.json")):
            self.assertEqual(self.git("-C", str(self.remote), "rev-parse", updated[ref] + "^"), first[ref])
            self.assertEqual(self.git("-C", str(self.remote), "ls-tree", "-r", "--name-only", ref), path)
            self.assertEqual(self.git("-C", str(self.remote), "show", f"{ref}:{path}"), "v1.0.3")


class RehearsalTests(unittest.TestCase):
    def test_only_first_full_rehearsals_use_legacy_downloads_and_reject_changed_bytes(self):
        import test_installer as installer
        root = Path(self.enterContext(TemporaryDirectory()))
        calls = root / "calls"
        installer.executable(root / "curl", """#!/bin/sh
set -eu
while [ "$#" -gt 0 ]; do
    case "$1" in
        https://*) echo "$1" >> "$CALLS" ;;
        -o) printf bad > "$2" ;;
    esac
    shift
done
""")
        for name in ("install.sh", "agents.tar.gz"):
            (root / name).write_bytes(b"bad")
        env = {"PATH": f"{root}:{installer.SYSTEM_PATH}", "TMPDIR": str(root), "CALLS": str(calls)}
        check = [installer.SH, str(ROOT / "tools/verify_public.sh")]
        digest = sha256(b"bad").hexdigest()
        releases = installer.REPOSITORY + "/releases"
        legacy = ["https://github.com/belevtsev/agents/releases/download/v1.2.2/" + name
                  for name in ("install.sh", "agents.tar.gz")]
        for args, expected in (
            (["--local", str(root), "v1.0.2", *LEGACY_PINS], legacy),
            (["v1.0.2", digest, digest, *LEGACY_PINS], [
                releases + "/latest/download/install.sh",
                releases + "/download/v1.0.2/install.sh",
                releases + "/download/v1.0.2/agents.tar.gz",
                *legacy,
            ]),
            (["--local", str(root), "v1.0.3", *LEGACY_PINS], []),
            (["--local", str(root), "v1.0.2", "v1.0.1", digest, digest], []),
            (["--local", str(root), "v1.0.3", "v1.0.2", *LEGACY_PINS[1:]], [
                releases + "/download/v1.0.2/install.sh",
                releases + "/download/v1.0.2/agents.tar.gz",
            ]),
        ):
            with self.subTest(args=args[:4]):
                calls.write_text("")
                result = subprocess.run([*check, *args], env=env, capture_output=True, timeout=10)
                self.assertNotEqual(result.returncode, 0)
                self.assertEqual(calls.read_text().splitlines(), expected)

    def test_local_candidate_uses_only_pinned_previous_downloads(self):
        import test_installer as installer
        fake = installer.InstallerTests()
        fake.setUp()
        self.addCleanup(fake.doCleanups)
        self.addCleanup(fake.tearDown)
        fake.env["PATH"] = f"{fake.commands}:{Path(sys.executable).parent}:{installer.SYSTEM_PATH}"
        # macOS commonly exposes /tmp as an alias of /private/tmp. The
        # recovery probe must target the same physical path as the installer.
        temporary = fake.root / "temporary"
        temporary.mkdir()
        alias = fake.root / "temporary alias"
        alias.symlink_to(temporary, target_is_directory=True)
        fake.env["TMPDIR"] = str(alias)
        output = fake.root / "candidate"
        gate.build.build(installer.SECOND, output, "balanced")
        prior = fake.fixture(installer.FIRST, skills=("coding-agent-team", "multi-story-coding", "repo-health-audit"))
        calls = fake.fake_curl((output / "install.sh", output / "agents.tar.gz", {}),
                               version=installer.SECOND, previous=prior)
        command = [
            installer.SH, str(ROOT / "tools/verify_public.sh"), "--local", str(output), installer.SECOND,
            installer.FIRST, *(installer.digest(path.read_bytes()) for path in prior[:2]),
        ]
        for index, value in ((-1, "f" * 64), (-2, "f" * 64), (-3, installer.SECOND)):
            altered = command[:]
            altered[index] = value
            run = fake.run_command(altered)
            self.assertNotEqual(run.returncode, 0)
            self.assertNotIn("Verified upgrade", run.stdout)
        calls.write_text("")
        # These installs take 69 to more than 120 seconds on hosted macOS runners.
        run = fake.run_command(command, timeout=300)
        self.assertEqual(run.returncode, 0, run.stdout + run.stderr)
        self.assertIn("Verified upgrade", run.stdout)
        self.assertEqual(calls.read_text().splitlines(), [
            f"{installer.REPOSITORY}/releases/download/{installer.FIRST}/{name}"
            for name in ("install.sh", "agents.tar.gz")
        ])
        self.assertEqual(installer.path_snapshot(fake.home), {})


if __name__ == "__main__":
    unittest.main()
