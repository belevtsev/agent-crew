from contextlib import redirect_stdout
from dataclasses import replace
from io import StringIO
import tempfile
import unittest
from pathlib import Path
from unittest.mock import Mock, call

from scripts import mirror


TAG_SHA = "a" * 64
BRANCH_SHA = "b" * 64
DIGEST = "sha256:" + "c" * 64
PACKAGE = {
    "README.md": (
        b"# Agents\n\n/agents:clarify Ask agents:lookup for the title.\n"
        b"[Source](https://github.com/belevtsev/agents)\n"
    ),
    "LICENSE": b"MIT\n",
    "icon.png": b"\x89PNG\r\n\x1a\n",
    ".claude-plugin/plugin.json": (
        b'{\n  "name": "agents",\n  "version": "1.2.2",\n  "description": "1.2.2",\n'
        b'  "displayName": "Agents",\n  "repository": "https://github.com/belevtsev/agents"\n}\n'
    ),
    "agents/coder.md": b"---\nname: coder\nmodel: opus\n---\n\nUse `agents:verifier`.\n",
    "skills/test-first/SKILL.md": b"# Skill\n\nAssign `agents:reviewer`.\n",
    "skills/test-first/references/exceptions.md": (
        b"# Reference\n\nUse the `agents:` role name, such as `agents:architect`.\n"
        b"Keep identifiers from `other-agents:` intact.\n"
    ),
}
UPSTREAM = mirror.UPSTREAM
REF = "refs/heads/claude-directory"
BOTH_INSTALLS = {"public-install (ubuntu-latest)", "public-install (macos-latest)"}


def source(tag="v1.2.2"):
    return mirror.Source(tag, TAG_SHA, BRANCH_SHA, "100", "1", "1", DIGEST, DIGEST)


def evidence():
    run = {
        "path": ".github/workflows/release.yml", "event": "workflow_dispatch",
        "head_branch": "main", "head_sha": TAG_SHA, "id": 100, "run_attempt": 1,
        "status": "completed", "conclusion": "success",
    }
    jobs = [
        {"name": name, "status": "completed", "conclusion": "success",
         "started_at": "2026-12-28T10:01:00Z", "completed_at": "2026-12-28T10:02:00Z"}
        for name in sorted({"validate", "publish", "directory-plugins"} | BOTH_INSTALLS)
    ]
    release = {
        "id": 1, "tag_name": "v1.2.2", "draft": False, "prerelease": False,
        "immutable": True, "published_at": "2026-12-28T10:01:30Z",
        "author": {"login": "github-actions[bot]"},
        "assets": [
            {"name": name, "state": "uploaded", "digest": DIGEST, "size": 100}
            for name in ("agents.tar.gz", "install.sh")
        ],
    }
    bot = {"login": "github-actions[bot]"}
    commit = {
        "sha": BRANCH_SHA, "author": bot, "committer": bot,
        "commit": {
            "message": f"Stage Agents v1.2.2 for claude-directory\n\nReleased source at {TAG_SHA}",
            "committer": {"date": "2026-12-28T10:01:31Z"},
        },
    }
    return {
        f"repos/{UPSTREAM}/releases/latest": release,
        f"repos/{UPSTREAM}/git/ref/tags/v1.2.2":
            {"object": {"type": "commit", "sha": TAG_SHA}},
        f"repos/{UPSTREAM}/actions/workflows/release.yml/runs?event=workflow_dispatch&branch=main&per_page=1":
            {"workflow_runs": [run]},
        f"repos/{UPSTREAM}/actions/runs/100/attempts/1/jobs?per_page=100":
            {"total_count": len(jobs), "jobs": jobs},
        f"repos/{UPSTREAM}/git/ref/heads/claude-directory":
            {"object": {"type": "commit", "sha": BRANCH_SHA}},
        f"repos/{UPSTREAM}/commits/{BRANCH_SHA}": commit,
    }


class ReleaseGateTests(unittest.TestCase):
    def test_control_rejects_non_numeric_or_non_stable_version(self):
        for value in ("v1.0.0-rc.1", "v01.0.0", "1.0.0", "v1.0.0\n"):
            with self.subTest(value=value), self.assertRaises(mirror.MirrorError):
                mirror.version(value)

    def test_requires_release_tag_run_jobs_and_branch_provenance(self):
        fixture = evidence()
        self.assertEqual(mirror.upstream(fixture.__getitem__), source())
        release, tag, runs, jobs, _, commit = fixture.values()
        mutations = (
            (release, "immutable", False),
            (release, "prerelease", True),
            (release, "draft", True),
            (release, "assets", release["assets"][:1]),
            (release["assets"][0], "digest", "sha1:invalid"),
            (tag["object"], "type", "tag"),
            (runs["workflow_runs"][0], "head_sha", BRANCH_SHA),
            (runs["workflow_runs"][0], "conclusion", "failure"),
            (jobs["jobs"][0], "conclusion", "failure"),
            (jobs, "jobs", [job for job in jobs["jobs"] if "macos" not in job["name"]]),
            (commit["committer"], "login", "untrusted"),
            (commit["commit"], "message", f"Released source at {TAG_SHA}"),
            (commit["commit"]["committer"], "date", "2026-12-28T10:00:59Z"),
        )
        for mapping, field, invalid in mutations:
            with self.subTest(field=field, invalid=invalid):
                original = mapping[field]
                mapping[field] = invalid
                try:
                    with self.assertRaises(mirror.MirrorError):
                        mirror.upstream(fixture.__getitem__)
                finally:
                    mapping[field] = original


    def test_accepts_identical_package_branch_after_successful_upstream_rerun(self):
        fixture = evidence()
        run_key = next(key for key in fixture if "workflows/" in key)
        jobs_key = next(key for key in fixture if "attempts/" in key)
        fixture[run_key]["workflow_runs"][0]["run_attempt"] = 2
        jobs = fixture.pop(jobs_key)
        fixture[jobs_key.replace("/attempts/1/", "/attempts/2/")] = jobs
        for job in jobs["jobs"]:
            job["started_at"] = "2026-12-28T10:03:00Z"
            job["completed_at"] = "2026-12-28T10:04:00Z"
        self.assertEqual(mirror.upstream(fixture.__getitem__), replace(source(), attempt="2"))


class DestinationTests(unittest.TestCase):
    def test_published_legacy_package_migrates_once_and_retries_exact_tag(self):
        with tempfile.TemporaryDirectory() as temp:
            remote = mirror.Git(Path(temp) / "remote.git")
            remote.run("init", "--bare", "--object-format=sha1", "-q")
            destination = mirror.Destination(mirror.Git(Path(temp) / "mirror.git"), None)
            destination.url = str(remote.path)
            releases = {}
            destination.release = releases.get

            def publish(target):
                release = {
                    "id": len(releases), "tag_name": target.tag, "name": target.title,
                    "body": target.notes, "draft": False, "prerelease": False,
                    "author": {"login": mirror.BOT}, "published_at": "2026-12-28T10:01:30Z",
                }
                releases[f"tags/{target.tag}"] = releases["latest"] = release

            legacy = mirror.Mirror("v1.0.0", source(), legacy=True)
            legacy_package = mirror.build_package(PACKAGE, legacy)
            legacy_tip = destination.push(legacy, None, legacy_package)
            publish(legacy)
            legacy_release = releases["latest"]

            destination.publish = Mock(side_effect=RuntimeError("publication interrupted"))
            with redirect_stdout(StringIO()), self.assertRaisesRegex(RuntimeError, "interrupted"):
                mirror.sync(source, lambda _: PACKAGE, destination)

            target, tip, published = destination.state()
            self.assertEqual(target.tag, "v1.0.1")
            self.assertEqual(target.title, "Mirror Agents Crew v1.0.1")
            self.assertIn("Plugin identity: agents-crew", target.notes)
            self.assertEqual(target.source, legacy.source)
            self.assertFalse(published)
            self.assertEqual(releases["latest"], legacy_release)

            packed = {
                **PACKAGE,
                mirror.MANIFEST: (
                    b'{\n  "name": "agents-crew",\n  "version": "1.0.1",\n  "description": "1.2.2",\n'
                    b'  "displayName": "Agents Crew",\n  "repository": "https://github.com/belevtsev/agents"\n}\n'
                ),
                "README.md": (
                    b"# Agents Crew\n\n/agents-crew:clarify Ask agents-crew:lookup for the title.\n"
                    b"[Source](https://github.com/belevtsev/agents)\n"
                ),
                "agents/coder.md": b"---\nname: coder\nmodel: opus\n---\n\nUse `agents-crew:verifier`.\n",
                "skills/test-first/SKILL.md": b"# Skill\n\nAssign `agents-crew:reviewer`.\n",
                "skills/test-first/references/exceptions.md": (
                    b"# Reference\n\nUse the `agents-crew:` role name, such as `agents-crew:architect`.\n"
                    b"Keep identifiers from `other-agents:` intact.\n"
                ),
            }
            self.assertEqual(remote.value("rev-parse", f"{tip}^{{tree}}"), fixture_tree(remote, packed))
            self.assertEqual(remote.value("rev-parse", f"{tip}^"), legacy_tip)

            destination.push = Mock(side_effect=AssertionError("must not repush a staged tag"))
            destination.publish = Mock(side_effect=publish)
            with redirect_stdout(StringIO()):
                mirror.sync(lambda: replace(source(), attempt="2"), lambda _: PACKAGE, destination)
                mirror.sync(source, lambda _: PACKAGE, destination)
            destination.push.assert_not_called()
            destination.publish.assert_called_once_with(target)
            self.assertEqual(destination.state(), (target, tip, True))
            self.assertEqual(remote.value("rev-parse", "refs/tags/v1.0.0"), legacy_tip)
            self.assertEqual(releases["tags/v1.0.0"], legacy_release)
            self.assertEqual(mirror.read_tree(remote, legacy_tip), legacy_package)
            newer = source("v1.2.3")
            self.assertEqual(mirror.next_mirror(newer, target, True),
                             (mirror.Mirror("v1.0.2", newer), "push"))

    def test_legacy_package_drift_blocks_migration(self):
        destination = Mock()
        legacy = mirror.Mirror("v1.0.0", source(), legacy=True)
        destination.state.return_value = (legacy, "d" * 40, True)
        destination.check_tree.side_effect = mirror.MirrorError("mirror package contents have drifted")
        with self.assertRaisesRegex(mirror.MirrorError, "contents have drifted"):
            mirror.sync(source, lambda _: PACKAGE, destination)
        destination.check_tree.assert_called_once_with("d" * 40, mirror.build_package(PACKAGE, legacy))
        destination.push.assert_not_called()
        destination.publish.assert_not_called()

    def test_legacy_migration_requires_same_upstream_package_and_published_legacy_tag(self):
        legacy = mirror.Mirror("v1.0.0", source(), legacy=True)
        self.assertEqual(mirror.next_mirror(source(), legacy, False), (legacy, "release"))
        for changed in (replace(source(), branch="e" * 64), source("v1.2.1"), source("v1.2.3")):
            with self.subTest(changed=changed), self.assertRaises(mirror.MirrorError):
                mirror.next_mirror(changed, legacy, True)

    def test_commit_parser_rejects_rewritten_or_legacy_successor_identity(self):
        legacy = mirror.Mirror("v1.0.0", source(), legacy=True)
        self.assertEqual(mirror.Mirror.from_commit(legacy.tag, legacy.message), legacy)
        with self.assertRaisesRegex(mirror.MirrorError, "unexpected mirror commit message"):
            mirror.Mirror.from_commit("v1.0.1", replace(legacy, tag="v1.0.1").message)
        target = mirror.Mirror("v1.0.1", source())
        with self.assertRaisesRegex(mirror.MirrorError, "provenance drift"):
            mirror.Mirror.from_commit(target.tag, target.message.replace("agents-crew", "agents"))

    def test_versions_and_same_source_retry(self):
        first = mirror.Mirror("v1.0.0", source())
        self.assertEqual(mirror.next_mirror(source(), None, False), (first, "push"))
        self.assertEqual(mirror.next_mirror(source(), first, False), (first, "release"))
        self.assertEqual(mirror.next_mirror(source(), first, True), (first, "done"))
        second = mirror.Mirror("v1.0.1", source("v1.2.10"))
        self.assertEqual(mirror.next_mirror(second.source, first, True), (second, "push"))
        for candidate, published in ((source("v1.2.1"), True), (second.source, False)):
            with self.assertRaises(mirror.MirrorError):
                mirror.next_mirror(candidate, first, published)
        with self.assertRaises(mirror.MirrorError):
            mirror.next_mirror(mirror.Source(
                "v1.2.2", TAG_SHA, "e" * 64, "100", "1", "1", DIGEST, DIGEST,
            ), first, True)

    def test_successful_upstream_rerun_preserves_original_mirror_provenance(self):
        initial = mirror.Mirror("v1.0.0", source())
        same_package = replace(source(), run="101", attempt="2")
        self.assertEqual(mirror.next_mirror(same_package, initial, True), (initial, "done"))
        self.assertEqual(mirror.next_mirror(same_package, initial, False), (initial, "release"))

    def test_local_atomic_push_and_tip_lease_reject_competing_tag(self):
        with tempfile.TemporaryDirectory() as temp:
            remote = mirror.Git(Path(temp) / "remote.git")
            remote.run("init", "--bare", "--object-format=sha1", "-q")
            local = mirror.Destination(mirror.Git(Path(temp) / "mirror.git"), None)
            local.url = str(remote.path)
            local.release = Mock(return_value=None)
            self.assertEqual(local.state(), (None, None, False))
            first = mirror.Mirror("v1.0.0", source())
            package = mirror.build_package(PACKAGE, first)
            tip = local.push(first, None, package)
            self.assertEqual(local.state(), (first, tip, False))
            local.check_tree(tip, package)

            second = mirror.Mirror("v1.0.1", source("v1.2.3"))
            remote.run("update-ref", "refs/tags/v1.0.1", tip)
            with self.assertRaises(mirror.MirrorError):
                local.push(second, tip, package)
            self.assertEqual(remote.value("rev-parse", REF), tip)
            self.assertEqual(remote.value("rev-parse", "refs/tags/v1.0.1"), tip)
            with self.assertRaisesRegex(mirror.MirrorError, "ancestry differs"):
                local.state()

    def test_lost_publish_acknowledgement_only_retries_missing_release(self):
        expected = mirror.Mirror("v1.0.0", source())
        destination = Mock()
        destination.state.side_effect = [
            (None, None, False),
            (expected, "d" * 40, False),
            (expected, "d" * 40, False),
            (expected, "d" * 40, False),
            (expected, "d" * 40, True),
            (expected, "d" * 40, True),
        ]
        destination.push.return_value = "d" * 40
        destination.publish.side_effect = [RuntimeError("write acknowledgement lost"), None]
        upstream = Mock(return_value=source())
        with redirect_stdout(StringIO()):
            with self.assertRaisesRegex(RuntimeError, "acknowledgement lost"):
                mirror.sync(upstream, lambda _: PACKAGE, destination)
            mirror.sync(upstream, lambda _: PACKAGE, destination)
            mirror.sync(upstream, lambda _: PACKAGE, destination)
        destination.push.assert_called_once()
        self.assertEqual(destination.publish.call_args_list, [call(expected)] * 2)

    def test_upstream_race_leaves_no_new_refs_or_release(self):
        destination = Mock()
        destination.state.return_value = (None, None, False)
        upstream = Mock(side_effect=[source(), source("v1.2.3")])
        with self.assertRaisesRegex(mirror.MirrorError, "upstream"):
            mirror.sync(upstream, lambda _: PACKAGE, destination)
        destination.push.assert_not_called()
        destination.publish.assert_not_called()


def fixture_tree(git, package):
    git.run("read-tree", "--empty")
    entries = []
    for path, content in package.items():
        blob = git.run("hash-object", "-w", "--stdin", data=content).strip()
        entries.append(b"100644 " + blob + b"\t" + path.encode() + b"\0")
    git.run("update-index", "-z", "--index-info", data=b"".join(entries))
    return git.run("write-tree").decode().strip()


class PackageTests(unittest.TestCase):
    def test_control_uses_a_real_parentless_git_tree(self):
        with tempfile.TemporaryDirectory() as temp:
            git = mirror.Git(Path(temp) / "package.git")
            git.run("init", "--bare", "--object-format=sha1", "-q")
            tree = fixture_tree(git, PACKAGE)
            commit = git.run("commit-tree", tree, "-m", "control").decode().strip()
            self.assertEqual(len(commit), 40)
            self.assertIn(b"\n\ncontrol\n", git.run("cat-file", "-p", commit))
            self.assertNotIn(b"\nparent ", git.run("cat-file", "-p", commit))

    def test_only_manifest_version_changes_for_legacy_readback(self):
        legacy = mirror.Mirror("v1.0.0", source(), legacy=True)
        packed = mirror.build_package(PACKAGE, legacy)
        self.assertEqual(
            packed[".claude-plugin/plugin.json"],
            PACKAGE[".claude-plugin/plugin.json"].replace(
                b'"version": "1.2.2"', b'"version": "1.0.0"',
            ),
        )
        self.assertEqual({**packed, mirror.MANIFEST: PACKAGE[mirror.MANIFEST]}, PACKAGE)
        for manifest in (
            b'{"name":"agents","version":"1.0.0"}',
            b'{"name":"agents","version":"1.2.2","version":"1.2.2"}',
        ):
            with self.assertRaises(mirror.MirrorError):
                mirror.build_package({**PACKAGE, mirror.MANIFEST: manifest}, legacy)

    def test_parentless_branch_tree_rejects_surprises(self):
        with tempfile.TemporaryDirectory() as temp:
            git = mirror.Git(Path(temp) / "package.git")
            git.run("init", "--bare", "--object-format=sha1", "-q")
            tree = fixture_tree(git, PACKAGE)
            commit = git.run("commit-tree", tree, "-m", "control").decode().strip()
            self.assertEqual(mirror.read_tree(git, commit), PACKAGE)
            raw_commit = git.run("cat-file", "-p", commit)
            self.assertNotIn(b"\nparent ", raw_commit)
            for bad in ("agents/ReadMe.md", "skills/test-first/script.sh",
                        "skills/orphan/references/x.md", ".github/workflows/evil.yml"):
                with self.subTest(path=bad), self.assertRaises(mirror.MirrorError):
                    mirror.read_tree(git, fixture_tree(git, dict(PACKAGE, **{bad: b"bad"})))

    def test_written_tree_matches_exact_fixture(self):
        with tempfile.TemporaryDirectory() as temp:
            git = mirror.Git(Path(temp) / "package.git")
            git.run("init", "--bare", "--object-format=sha1", "-q")
            self.assertEqual(mirror.write_tree(git, PACKAGE), fixture_tree(git, PACKAGE))

    def test_rejects_executable_and_symlink_blobs(self):
        with tempfile.TemporaryDirectory() as temp:
            git = mirror.Git(Path(temp) / "package.git")
            git.run("init", "--bare", "--object-format=sha1", "-q")
            tree = fixture_tree(git, PACKAGE)
            git.run("read-tree", tree)
            blob = git.run("hash-object", "-w", "--stdin", data=b"outside").strip()
            for mode in (b"100755", b"120000"):
                git.run("update-index", "-z", "--index-info",
                        data=mode + b" " + blob + b"\tagents/coder.md\0")
                unsafe = git.run("write-tree").decode().strip()
                with self.subTest(mode=mode), self.assertRaises(mirror.MirrorError):
                    mirror.read_tree(git, unsafe)


if __name__ == "__main__":
    unittest.main()
