"""Exercise the direct Git instructions from each installed guide with ordinary sh."""

import inspect
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import unittest

from git_inputs import GUIDES, SCRIPTS, clients_to_run, git_inputs
from tools import build


class DirectGitTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.payload = build.payload()
        cls.inputs = git_inputs(cls.payload)
        # For tests that take only these inputs from a client. A test that reads role text runs every client.
        cls.once = clients_to_run(cls.inputs)

    def fixture(self, client):
        temp = tempfile.TemporaryDirectory(prefix="direct git ")
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name).resolve()
        self.repo = self.root / "source"
        self.repo.mkdir()
        trap = self.root / "bin"
        trap.mkdir()
        for name in ("python", "python3"):
            script = trap / name
            script.write_text('#!/bin/sh\ntouch "$HOME/python-called"\nexit 127\n')
            script.chmod(0o755)
        self.env = dict(HOME=temp.name, TMPDIR=temp.name, PATH=f"{trap}:{os.environ['PATH']}",
                        GIT_CONFIG_NOSYSTEM="1", message="approved changes")
        helper = trap / "candidate.sh"
        helper.write_bytes(self.inputs[client]["candidate.sh"])
        self.env["helper"] = str(helper)
        self.commands = dict(zip(("definitions", "intake", "freeze", "check", "commit"),
                                 self.inputs[client]["direct-git.md"], strict=True))
        self.git("init", "-q")
        self.git("config", "user.name", "Fixture")
        self.git("config", "user.email", "fixture@example.invalid")
        for path in ("app", "config", "obsolete", "test1"):
            (self.repo / path).write_text("base")
        (self.repo / ".gitignore").write_text("build/\n")
        self.git("add", ".")
        self.git("commit", "-qm", "base")
        self.env["base"] = self.git("rev-parse", "HEAD").strip()
        self.env["task_branch"] = self.git("symbolic-ref", "--short", "HEAD").strip()
        self.store = self.root / "store"
        self.store.mkdir()
        self.env["store"] = str(self.store)
        self.index = self.repo / ".git/index"
        self.paths = ("app",)

    def git(self, *args):
        return subprocess.check_output(["git", *args], cwd=self.repo, env=self.env, text=True)

    def diff(self, client, tree):
        command, = self.inputs[client]["review.md"]
        return subprocess.check_output(["sh", "-c", command], cwd=self.repo, text=True, stderr=subprocess.PIPE,
                                       env={**self.env, "tree": tree})

    def command(self, step, *, ok=True):
        script = self.commands["definitions"] + "\n" + self.commands[step] + """
result=$?
test -z "${GIT_INDEX_FILE+x}" || exit 125
exit "$result"
"""
        run = subprocess.run(["sh", "-c", script, step, *self.paths], cwd=self.repo, env=self.env,
                             capture_output=True, text=True, timeout=20)
        self.assertFalse((self.root / "python-called").exists())
        self.assertNotEqual(run.returncode, 125, "private index escaped into the caller")
        self.assertEqual(run.returncode == 0, ok, (step, run.returncode, run.stdout, run.stderr))
        if step == "freeze" and ok:
            self.env["tree"] = run.stdout.strip()
        return run.stdout.strip()

    def test_git_inputs_are_the_same_for_both_clients(self):
        self.assertEqual(list(self.inputs), list(build.PLATFORMS))
        for name in (*SCRIPTS, *GUIDES):
            with self.subTest(name=name):
                self.assertTrue(self.inputs["codex"][name])
                for client in build.PLATFORMS:
                    self.assertEqual(self.inputs[client][name], self.inputs["codex"][name],
                                     "The Git tests now repeat for each client. Rebalance tools/ci_scope.py.")
        self.assertEqual(self.once, ["codex"])

    def test_differing_inputs_run_every_client(self):
        shared = {f"{client}/skills/agent-crew/{folder}/{name}": b"Text.\n```sh\ntrue\n```\n"
                  for client in build.PLATFORMS
                  for folder, names in (("scripts", SCRIPTS), ("references", GUIDES)) for name in names}
        self.assertEqual(clients_to_run(git_inputs(shared)), ["codex"])
        for path in shared:
            with self.subTest(path=path):
                changed = {**shared, path: shared[path].replace(b"true", b"false")}
                self.assertEqual(clients_to_run(git_inputs(changed)), list(build.PLATFORMS))
        prose = "claude/skills/agent-crew/references/review.md"
        self.assertEqual(clients_to_run(git_inputs({**shared, prose: b"Other. " + shared[prose]})), ["codex"])

    def test_clean_intake_and_exact_commit_in_place(self):
        for client in self.once:
            with self.subTest(client=client):
                self.fixture(client)
                before = self.index.read_bytes()
                (self.repo / "build").mkdir()
                (self.repo / "build/irrelevant").touch()
                with self.subTest(step="intake"):
                    base, store = self.command("intake").splitlines()
                    self.assertEqual(base, self.env["base"])
                    self.assertEqual(Path(store).resolve().parent, self.root)
                    Path(store).rmdir()
                self.paths = ("-new test", ":literal", "app", "obsolete", "test[1]")
                for name in self.paths:
                    if name == "obsolete":
                        (self.repo / name).unlink()
                    else:
                        (self.repo / name).write_text("approved")
                tree = self.command("freeze")
                self.assertTrue(tree, "freeze must produce the candidate tree")
                self.assertIn("approved", self.diff(client, tree))
                self.command("check")
                self.assertEqual(self.index.read_bytes(), before)
                self.assertEqual(set(self.root.iterdir()), {self.repo, self.root / "bin", self.store})
                self.command("commit")
                self.assertEqual(self.git("show", "-s", "--format=%P:%T", "HEAD").strip(),
                                 f"{self.env['base']}:{tree}")
                self.assertEqual(self.git("diff", "--no-renames", "--name-only", "HEAD^", "HEAD").splitlines(),
                                 list(self.paths))
                self.assertEqual(self.git("status", "--porcelain"), "")

    def test_review_diff_shows_text_that_repository_attributes_hide(self):
        for client in self.once:
            with self.subTest(client=client):
                self.fixture(client)
                (self.repo / ".gitattributes").write_text("app -diff\n")
                self.git("add", ".gitattributes")
                self.git("commit", "-qm", "attributes")
                self.env["base"] = self.git("rev-parse", "HEAD").strip()
                (self.repo / "app").write_text("approved")
                hidden = self.git("diff", "--binary")
                self.assertIn("GIT binary patch", hidden)
                self.assertNotIn("+approved", hidden)
                shown = self.diff(client, self.command("freeze"))
                version = re.search(r"(\d+)\.(\d+)", self.git("version")).groups()
                if tuple(map(int, version)) < (2, 41):
                    self.skipTest("Git before 2.41 ignores GIT_ATTR_SOURCE and still hides the text")
                self.assertIn("-base\n", shown)
                self.assertIn("+approved\n", shown)
                self.assertNotIn("GIT binary patch", shown)

    def test_exact_file_and_directory_transitions(self):
        for client in self.once:
            for to_directory in (False, True):
                for reverse in (False, True):
                    with self.subTest(client=client, to_directory=to_directory, reverse=reverse):
                        self.fixture(client)
                        app = self.repo / "app"
                        names = ("app", "app/deep/a test", "app/other")
                        app.unlink()
                        (app / "deep").mkdir(parents=True)
                        for name in names[1:]:
                            (self.repo / name).write_text("child")
                        if not to_directory:
                            self.git("add", "-A", "--", "app")
                            self.git("commit", "-qm", "start with a directory")
                            self.env["base"] = self.git("rev-parse", "HEAD").strip()
                            for name in names[1:]:
                                (self.repo / name).unlink()
                            (app / "deep").rmdir()
                            app.rmdir()
                            app.write_text("file")
                        before = self.index.read_bytes()
                        for self.paths in (names[:1], names[1:], names[:2], names + names[:1]):
                            self.command("freeze", ok=False)
                        self.paths = names[::-1] if reverse else names
                        tree = self.command("freeze")
                        self.command("check")
                        self.assertEqual(self.index.read_bytes(), before)
                        self.command("commit")
                        self.assertEqual(self.git("show", "-s", "--format=%P:%T", "HEAD").strip(),
                                         f"{self.env['base']}:{tree}")
                        self.assertEqual(self.git("diff", "--no-renames", "--name-only", "HEAD^", "HEAD")
                                         .splitlines(), list(names))
                        self.assertEqual(self.git("status", "--porcelain"), "")

    def test_reject_dirty_intake_or_inexact_selection(self):
        for client in self.once:
            for problem in ("staged", "partial", "intent to add", "hidden", "extra", "directory", "unchanged",
                            "empty", "converted"):
                with self.subTest(client=client, problem=problem):
                    self.fixture(client)
                    app = self.repo / "app"
                    app.write_text("new")
                    if problem in ("staged", "partial"):
                        self.git("add", "app")
                        if problem == "partial":
                            app.write_text("again")
                    elif problem == "intent to add":
                        (self.repo / "new").touch()
                        self.git("add", "-N", "new")
                        self.paths += ("new",)
                    elif problem == "hidden":
                        self.git("update-index", "--assume-unchanged", "config")
                    elif problem == "extra":
                        (self.repo / "config").write_text("extra")
                    elif problem == "directory":
                        self.paths = (".",)
                    elif problem == "unchanged":
                        self.paths += ("config",)
                    elif problem == "empty":
                        self.paths = ()
                    elif problem == "converted":
                        (self.repo / ".git/info/attributes").write_text("app text eol=lf\n")
                        app.write_bytes(b"new\r\n")
                    before = self.index.read_bytes()
                    for step in ("intake", "freeze"):
                        with self.subTest(step=step):
                            self.command(step, ok=False)
                    self.assertEqual(self.index.read_bytes(), before)
                    if problem == "directory":
                        # Reject a broad argument before writing unapproved blobs, even to Git's object store.
                        blob = self.git("hash-object", "app").strip()
                        self.assertNotIn(blob, self.git("cat-file", "--batch-all-objects", "--batch-check"))

    def test_reject_ambiguous_paths_and_links(self):
        for client in self.once:
            with self.subTest(client=client):
                self.fixture(client)
                before = self.index.read_bytes()
                app = self.repo / "app"
                app.write_text("new")
                for path in ("", ".", "./app", "dir/../app", str(app), "app/"):
                    with self.subTest(path=path):
                        self.paths = (path,)
                        self.command("freeze", ok=False)
                app.unlink()
                (self.root / "outside").write_text("private")
                app.symlink_to(self.root / "outside")
                self.paths = ("app",)
                self.command("freeze", ok=False)
                app.unlink()
                app.symlink_to(self.root)
                self.paths = ("app", "app/outside")
                self.command("freeze", ok=False)
                app.unlink()
                app.mkdir()
                self.paths = ("app",)
                self.command("freeze", ok=False)
                (app / "line\nbreak").touch()
                self.paths = ("app", "app/line\nbreak")
                self.command("freeze", ok=False)
                self.assertEqual(self.index.read_bytes(), before)

    def test_replaced_base_cannot_hide_an_unapproved_file(self):
        for client in self.once:
            with self.subTest(client=client):
                self.fixture(client)
                base = self.env["base"]
                (self.repo / "config").write_text("not approved")
                self.git("add", "config")
                replacement = self.git("commit-tree", self.git("write-tree").strip(), "-m", "other tree").strip()
                self.git("replace", base, replacement)
                self.git("restore", "--source=HEAD", "--staged", "--worktree", "--", ".")
                self.assertEqual(self.git("status", "--porcelain"), "")
                with self.subTest(step="intake"):
                    self.command("intake", ok=False)
                (self.repo / "app").write_text("approved")
                self.git("add", "app")
                tree = self.env["tree"] = self.git("write-tree").strip()
                self.git("restore", "--staged", "--", "app")
                self.assertEqual(self.git("diff", "--name-only", base, tree), "app\n")
                self.assertEqual(self.git("--no-replace-objects", "diff", "--name-only", base, tree),
                                 "app\nconfig\n")
                before = self.index.read_bytes()
                (self.store / "objects").mkdir()
                with self.subTest(step="review diff"):
                    with self.assertRaises(subprocess.CalledProcessError):
                        self.diff(client, tree)
                self.commands["import"] = 'candidate import "$@"'
                for step in ("import", "freeze", "check", "commit"):
                    with self.subTest(step=step):
                        self.command(step, ok=False)
                self.assertEqual(self.git("rev-parse", "HEAD").strip(), base)
                self.assertEqual(self.git("symbolic-ref", "--short", "HEAD").strip(), self.env["task_branch"])
                self.assertEqual(self.index.read_bytes(), before)
                self.assertEqual((self.repo / "config").read_text(), "not approved")
                self.assertEqual((self.repo / "app").read_text(), "approved")

    def test_history_overrides_introduced_after_freeze_hold_delivery(self):
        for client in self.once:
            for problem in ("packed replacement", "custom replacement refs", "grafts", "custom grafts"):
                with self.subTest(client=client, problem=problem):
                    self.fixture(client)
                    (self.repo / "app").write_text("approved")
                    self.command("freeze")
                    base = self.env["base"]
                    if problem == "packed replacement":
                        replacement = self.git("commit-tree", "HEAD^{tree}", "-m", "same tree").strip()
                        self.git("replace", base, replacement)
                        self.git("pack-refs", "--all")
                    elif problem == "custom replacement refs":
                        self.env["GIT_REPLACE_REF_BASE"] = "refs/local/"
                    elif problem == "grafts":
                        (self.repo / ".git/info/grafts").write_text(base + "\n")
                    else:
                        self.env["GIT_GRAFT_FILE"] = str(self.root / "custom-grafts")
                    before = self.index.read_bytes()
                    for step in ("check", "commit"):
                        with self.subTest(step=step):
                            self.command(step, ok=False)
                    self.assertEqual(self.git("rev-parse", "HEAD").strip(), base)
                    self.assertEqual(self.index.read_bytes(), before)
                    self.assertEqual((self.repo / "app").read_text(), "approved")

    def test_commit_holds_on_operations_started_after_freeze(self):
        for client in self.once:
            for name in ("MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "REBASE_HEAD",
                         "rebase-merge", "rebase-apply", "sequencer", "BISECT_START",
                         "index.lock", "HEAD.lock"):
                with self.subTest(client=client, operation=name):
                    self.fixture(client)
                    (self.repo / "app").write_text("change")
                    self.command("freeze")
                    marker = self.repo / ".git" / name
                    if name in ("rebase-merge", "rebase-apply", "sequencer"):
                        marker.mkdir()
                    else:
                        marker.write_text(self.env["base"] + "\n")
                    before = self.index.read_bytes()
                    self.command("commit", ok=False)
                    self.assertEqual(self.git("rev-parse", "HEAD").strip(), self.env["base"])
                    self.assertEqual(self.index.read_bytes(), before)
                    self.assertEqual((self.repo / "app").read_text(), "change")
                    if name in ("rebase-merge", "rebase-apply", "sequencer"):
                        self.assertTrue(marker.is_dir())
                    else:
                        self.assertEqual(marker.read_text(), self.env["base"] + "\n")

    def test_commit_uses_intended_named_branch_and_its_hook(self):
        for client in self.once:
            with self.subTest(client=client):
                self.fixture(client)
                self.git("switch", "-qc", "task")
                (self.repo / "app").write_text("change")
                self.command("freeze")
                hook = self.repo / ".git/hooks/pre-commit"
                hook.write_text('#!/bin/sh\ngit symbolic-ref -q HEAD > "$HOME/seen"\nexit 1\n')
                hook.chmod(0o755)
                seen = self.root / "seen"
                for branch in ("other", "", None):
                    if branch is None:
                        del self.env["task_branch"]
                    else:
                        self.env["task_branch"] = branch
                    self.command("commit", ok=False)
                    self.assertFalse(seen.exists())
                self.env["task_branch"] = "task"
                self.git("switch", "-q", "--detach")
                self.command("commit", ok=False)
                self.assertFalse(seen.exists())
                self.git("switch", "-q", "task")
                self.command("commit", ok=False)
                self.assertEqual(seen.read_text().strip(), "refs/heads/task")
                self.assertEqual(self.git("rev-parse", "HEAD").strip(), self.env["base"])
                self.assertEqual(self.git("diff", "--cached", "--name-only"), "")

    def test_missing_guard_inputs_hold_before_staging(self):
        for client in self.once:
            with self.subTest(client=client):
                self.fixture(client)
                (self.repo / "app").write_text("change")
                self.command("freeze")
                before = self.index.read_bytes()
                for key in ("base", "store", "tree", "message", "helper"):
                    with self.subTest(missing=key):
                        value, self.env[key] = self.env[key], ""
                        try:
                            self.command("commit", ok=False)
                        finally:
                            self.env[key] = value
                        self.assertEqual(self.index.read_bytes(), before)
                        self.assertEqual(self.git("rev-parse", "HEAD").strip(), self.env["base"])

    def test_freeze_needs_no_write_access_to_git(self):
        # Codex workspace-write keeps .git read-only.
        for client in self.once:
            with self.subTest(client=client):
                self.fixture(client)
                (self.repo / "app").write_text("new")
                before = sorted((self.repo / ".git").rglob("*"))
                folders = [path for path in [self.repo / ".git", *before] if path.is_dir()]
                try:
                    for folder in folders:
                        folder.chmod(0o555)
                    self.command("freeze")
                    self.command("check")
                    self.assertIn("+new", self.diff(client, self.env["tree"]))
                finally:
                    for folder in folders:
                        folder.chmod(0o755)
                self.assertEqual(sorted((self.repo / ".git").rglob("*")), before)

    def test_private_index_never_creates_shared_indexes_or_uses_checkout_for_scratch(self):
        for client in self.once:
            with self.subTest(client=client):
                self.fixture(client)
                metadata = self.repo / ".git"
                self.git("config", "core.splitIndex", "true")
                self.git("update-index", "--split-index")
                before = {p: p.read_bytes() for p in metadata.rglob("*") if p.is_file()}
                with self.subTest(operation="intake"):
                    self.env["TMPDIR"] = str(metadata)
                    self.command("intake", ok=False)
                self.env["TMPDIR"] = str(self.root)
                (self.repo / "app").write_text("new")
                self.command("freeze")
                self.command("check")
                self.assertEqual({p: p.read_bytes() for p in metadata.rglob("*") if p.is_file()}, before)
                linked = self.root / "linked"
                linked.symlink_to(metadata)
                for folder in (self.repo, metadata, linked):
                    self.env["store"] = str(folder)
                    self.command("freeze", ok=False)
                self.assertFalse((self.repo / "objects").exists())

    def test_ordinary_projects_can_freeze_and_commit(self):
        for client in self.once:
            for kind in ("ignored dependencies", "submodule", "converted line endings", "unsorted names"):
                with self.subTest(client=client, kind=kind):
                    self.fixture(client)
                    content = b"new\n"
                    if kind == "ignored dependencies":
                        (self.repo / "build/node_modules").mkdir(parents=True)
                        (self.repo / "build/node_modules/dep").touch()
                    elif kind == "submodule":
                        self.git("-c", "protocol.file.allow=always", "submodule", "add", "-q",
                                 str(self.repo), "sub")
                        self.git("commit", "-qm", "add submodule")
                        self.env["base"] = self.git("rev-parse", "HEAD").strip()
                    elif kind == "converted line endings":
                        self.git("config", "core.autocrlf", "true")
                        content = b"new\r\n"
                    else:
                        self.paths = ("test1", "a new test", "app")
                    for path in self.paths:
                        (self.repo / path).write_bytes(content)
                    self.command("freeze")
                    self.command("check")
                    self.command("commit")
                    self.assertEqual(self.git("status", "--porcelain"), "")

    def test_follow_up_covers_earlier_uncommitted_work(self):
        for client in self.once:
            with self.subTest(client=client):
                self.fixture(client)
                (self.repo / "app").write_text("first")
                self.command("freeze")
                self.command("check")
                self.paths = ("app", "new")
                (self.repo / "new").write_text("second")
                self.command("freeze")
                self.command("commit")
                self.assertEqual(self.git("status", "--porcelain"), "")

    def test_edit_with_the_index_timestamp_is_seen(self):
        for client in self.once:
            with self.subTest(client=client):
                self.fixture(client)
                app = self.repo / "app"
                self.git("config", "core.trustctime", "false")
                self.git("config", "core.checkStat", "minimal")
                stamp = (1_700_000_000 * 10**9,) * 2
                os.utime(app, ns=stamp)
                self.git("add", "app")
                app.write_text("same")
                os.utime(app, ns=stamp)
                os.utime(self.index, ns=stamp)
                self.command("freeze")
                self.assertIn("+same", self.diff(client, self.env["tree"]))

    def test_rejected_commit_can_be_fixed_and_retried(self):
        for client in self.once:
            with self.subTest(client=client):
                self.fixture(client)
                self.paths = ("app", "new", "obsolete")
                (self.repo / "app").write_text("bad")
                (self.repo / "new").write_text("new")
                (self.repo / "obsolete").unlink()
                hook = self.repo / ".git/hooks/pre-commit"
                hook.write_text("#!/bin/sh\n! grep -q bad app\n")
                hook.chmod(0o755)
                self.command("freeze")
                self.command("commit", ok=False)
                self.assertEqual(self.git("rev-parse", "HEAD").strip(), self.env["base"])
                self.assertEqual(self.git("diff", "--cached", "--name-only"), "")
                self.assertEqual((self.repo / "app").read_text(), "bad")
                self.assertFalse((self.repo / "obsolete").exists())
                (self.repo / "app").write_text("good")
                self.command("check", ok=False)
                self.command("freeze")
                self.command("commit")
                self.assertEqual(self.git("status", "--porcelain"), "")

    def test_drift_and_git_errors_block_check_and_commit(self):
        for client in self.once:
            for change in ("same status", "late file", "staging", "base", "git failure"):
                with self.subTest(client=client, change=change):
                    self.fixture(client)
                    (self.repo / "app").write_text("one")
                    self.command("freeze")
                    self.command("check")
                    if change == "same status":
                        (self.repo / "app").write_text("two")
                    elif change == "late file":
                        (self.repo / "new").touch()
                    elif change == "staging":
                        self.git("add", "app")
                    elif change == "base":
                        self.git("commit", "--allow-empty", "-qm", "other")
                    else:
                        self.env["real_git"] = shutil.which("git")
                        wrapper = self.root / "bin/git"
                        wrapper.write_text('#!/bin/sh\ncase " $* " in *" status "*) exit 2;; esac\n'
                                           'exec "$real_git" "$@"\n')
                        wrapper.chmod(0o755)
                    before = self.index.read_bytes()
                    head = self.git("rev-parse", "HEAD")
                    for step in ("check", "commit"):
                        with self.subTest(step=step):
                            self.command(step, ok=False)
                    self.assertEqual(self.git("rev-parse", "HEAD"), head)
                    self.assertEqual(self.index.read_bytes(), before)

    def test_hook_effects_hold_delivery_without_undoing_commit(self):
        for client in self.once:
            for name, body in (("pre-commit", "git update-index --force-remove -- new"),
                               ("post-commit", "echo drift > config && git add config"),
                               ("post-commit", "echo drift > surprise"),
                               ("post-commit", "echo drift > app")):
                with self.subTest(client=client, hook=body):
                    self.fixture(client)
                    self.paths = ("app", "new")
                    for path in self.paths:
                        (self.repo / path).write_text("change")
                    self.command("freeze")
                    hook = self.repo / ".git/hooks" / name
                    hook.write_text(f"#!/bin/sh\n{body}\n")
                    hook.chmod(0o755)
                    self.command("commit", ok=False)
                    self.assertEqual(self.git("rev-parse", "HEAD^").strip(), self.env["base"])

    def test_push_listing_names_every_unpublished_commit(self):
        for client in self.once:
            for problem in ("deleted private branch", "separate push URL"):
                with self.subTest(client=client, problem=problem):
                    self.push_fixture(client)
                    if problem == "deleted private branch":
                        self.git("push", "-q", "origin", f"{self.private}:refs/heads/private")
                        self.git("--git-dir", self.destination, "update-ref", "-d", "refs/heads/private")
                    else:
                        clone = str(self.root / "private clone")
                        self.git("init", "-q", "--bare", clone)
                        self.git("push", "-q", clone, f"{self.private}:refs/heads/private")
                        self.git("remote", "set-url", "origin", clone)
                        self.git("remote", "set-url", "--push", "origin", self.destination)
                    self.git("fetch", "-q", "origin")
                    self.assertEqual(self.git("rev-parse", "origin/private").strip(), self.private)
                    before = self.git("ls-remote", "--refs", self.destination)
                    listing = self.push_scope("main")
                    self.assertEqual(listing[1:], [self.head, self.private])
                    self.assertEqual(listing[0], f"target refs/heads/main {self.env['base']}")
                    self.assertEqual(self.git("ls-remote", "--refs", self.destination), before)
                    if problem == "separate push URL":
                        self.push_scope("main", url=clone, ok=False)

    def push_fixture(self, client):
        self.fixture(client)
        self.scope = self.root / "push-scope.sh"
        self.scope.write_bytes(self.inputs[client]["push-scope.sh"])
        self.destination = str(self.root / "public destination")
        self.git("init", "-q", "--bare", self.destination)
        self.git("remote", "add", "origin", self.destination)
        self.git("push", "-q", "origin", "HEAD:refs/heads/main")
        self.git("commit", "-q", "--allow-empty", "-m", "private work")
        self.private = self.git("rev-parse", "HEAD").strip()
        self.git("commit", "-q", "--allow-empty", "-m", "approved fix")
        self.head = self.git("rev-parse", "HEAD").strip()

    def push_scope(self, branch, *base, url=None, head=None, ok=True):
        run = subprocess.run(["sh", self.scope, "origin", url or self.destination, branch,
                              head or self.head, *base], cwd=self.repo, env=self.env,
                             capture_output=True, text=True, timeout=20)
        self.assertEqual(run.returncode == 0, ok, (run.returncode, run.stdout, run.stderr))
        self.assertFalse((self.root / "python-called").exists())
        self.assertNotIn("fixture-secret", run.stdout + run.stderr)
        if not ok:
            self.assertEqual(run.stdout, "")
            return run.stderr
        return run.stdout.splitlines()

    def test_push_scope_uses_the_confirmed_branch_or_explicit_base(self):
        for client in self.once:
            with self.subTest(client=client):
                self.push_fixture(client)
                base = self.env["base"]
                self.assertEqual(self.push_scope("main", head=base), [f"target refs/heads/main {base}"])
                self.git("push", "-q", "origin", f"{self.private}:refs/tags/review")
                self.push_scope("topic", ok=False)
                self.push_scope("topic", "review", ok=False)
                self.push_scope("topic", "refs/tags/review", ok=False)
                self.assertEqual(self.push_scope("topic", "main"),
                                 ["target refs/heads/topic absent", f"base refs/heads/main {base}",
                                  self.head, self.private])
                self.git("push", "-q", "origin", f"{self.private}:refs/heads/topic")
                self.push_scope("topic", "main", ok=False)
                self.assertEqual(self.push_scope("topic"), [f"target refs/heads/topic {self.private}", self.head])
                self.push_scope("topic", head=base, ok=False)
                self.push_scope("new", "topic", head=base, ok=False)
                empty = str(self.root / "empty")
                self.git("init", "-q", "--bare", empty)
                self.git("remote", "set-url", "--push", "origin", empty)
                self.push_scope("initial", "main", url=empty, ok=False)
                self.assertEqual(self.push_scope("initial", url=empty),
                                 ["target refs/heads/initial absent", "base empty", self.head, self.private, base])
                self.assertEqual(self.git("ls-remote", "--refs", empty), "")

    def test_push_scope_holds_incomplete_or_ambiguous_inputs(self):
        self.push_fixture("codex")
        for head in ("HEAD", self.head[:10], "0" * len(self.head), self.git("rev-parse", "HEAD^{tree}").strip()):
            with self.subTest(head=head):
                self.push_scope("main", head=head, ok=False)
        for branch in ("--all", "refs/heads/main", "main:other", "main/*"):
            with self.subTest(branch=branch):
                self.push_scope(branch, "main", ok=False)
        shallow = self.repo / ".git/shallow"
        shallow.write_text(self.head + "\n")
        self.push_scope("main", ok=False)
        shallow.unlink()
        # The live tip advanced outside this clone.
        foreign = str(self.root / "other checkout")
        self.git("clone", "-q", "-b", "main", self.destination, foreign)
        self.git("-C", foreign, "-c", "user.name=Fixture", "-c", "user.email=f@example.invalid",
                 "commit", "-qm", "remote only", "--allow-empty")
        self.git("-C", foreign, "push", "-q", "origin", "HEAD:refs/heads/main")
        self.push_scope("main", ok=False)
        self.push_scope("topic", "main", ok=False)

    def test_push_scope_rejects_destination_rewrites_and_multiple_urls(self):
        self.push_fixture("codex")
        alias = str(self.root / "fetch alias")
        self.git("remote", "set-url", "origin", alias)
        self.git("config", f"url.{self.destination}.pushInsteadOf", alias)
        self.assertEqual(self.push_scope("main")[1:], [self.head, self.private])
        key = f"url.{self.root / 'fixture-secret'}.insteadOf"
        self.git("config", key, self.destination)
        self.push_scope("main", ok=False)
        self.git("config", "--unset", key)
        self.git("remote", "set-url", "--push", "origin", self.destination)
        self.git("remote", "set-url", "--add", "--push", "origin", str(self.root / "fixture-secret"))
        self.push_scope("main", ok=False)

    def test_push_scope_includes_merge_parents_and_ignores_local_history_replacements(self):
        self.push_fixture("codex")
        side = self.git("commit-tree", "HEAD^{tree}", "-p", self.env["base"], "-m", "side").strip()
        merge = self.git("commit-tree", "HEAD^{tree}", "-p", self.head, "-p", side, "-m", "merge").strip()
        self.git("replace", self.head, side)
        self.assertCountEqual(self.push_scope("main", head=merge)[1:], [merge, self.head, self.private, side])

    def test_push_scope_holds_failed_or_ambiguous_queries_without_partial_output(self):
        self.push_fixture("codex")
        self.env["real_git"] = shutil.which("git")
        wrapper = self.root / "bin/git"
        wrapper.write_text(r"""#!/bin/sh
case "$1 $2" in
    "ls-remote --refs")
        printf 'fixture-secret\n' >&2
        case "$problem" in
            failure) printf '%s\trefs/heads/main\n' "$base"; exit 1 ;;
            duplicate) printf '%s\trefs/heads/main\n' "$base" "$base"; exit 0 ;;
            blank) printf '\n'; exit 0 ;;
            malformed) printf 'unexpected\n'; exit 0 ;;
        esac ;;
    "rev-list "*) if [ "$problem" = "partial walk" ]; then printf '%s\n' "$base"; exit 1; fi ;;
esac
exec "$real_git" "$@"
""")
        wrapper.chmod(0o755)
        for problem in ("failure", "duplicate", "blank", "malformed", "partial walk"):
            with self.subTest(problem=problem):
                self.env["problem"] = problem
                self.push_scope("main", ok=False)

    def publish(self, client, approved, branch="main", base_branch=None, head=None, approved_base_history=None):
        import tomllib

        # The role command differs by client, so a test that publishes must not use the shortened list.
        self.assertNotIn("self.once", inspect.getsource(getattr(self, self._testMethodName)))
        suffix = "toml" if client == "codex" else "md"
        role = self.payload[f"{client}/agents/github.{suffix}"].decode()
        if client == "codex":
            role = tomllib.loads(role)["developer_instructions"]
        command, = re.findall(r"For Git use\s+`([^`]+)`", role)
        env = {**self.env, "helper": str(self.scope), "remote": "origin", "url": self.destination,
               "branch": branch, "head": head or self.head}
        if approved is not None:
            env["approved_scope"] = "\n".join(approved)
        if base_branch:
            env["base_branch"] = base_branch
        if approved_base_history is not None:
            env["approved_base_history"] = approved_base_history
        return subprocess.run(["sh", "-c", command], cwd=self.repo, env=env,
                              capture_output=True, text=True, timeout=20)

    def test_push_command_targets_only_the_approved_branch_and_revision(self):
        for client in build.PLATFORMS:
            for prefix in ("refs/heads/", "refs/tags/", "refs/"):
                with self.subTest(client=client, prefix=prefix):
                    self.push_fixture(client)
                    self.git("tag", "-a", "extra", "-m", "local tag")
                    self.git("config", "push.followTags", "true")
                    self.git("config", "remote.origin.push", "HEAD:refs/heads/extra")
                    self.git("commit", "--allow-empty", "-qm", "later unapproved commit")
                    # A ref named after the approved object points at a different, private revision.
                    self.git("update-ref", prefix + self.head, "HEAD")
                    expected = [f"target refs/heads/main {self.env['base']}", self.head, self.private]
                    self.assertEqual(self.push_scope("main"), expected)
                    result = self.publish(client, expected)
                    # The porcelain check can reject a push after it already changed the destination.
                    self.assertEqual(self.git("ls-remote", "--refs", self.destination),
                                     f"{self.head}\trefs/heads/main\n")
                    result.check_returncode()

    def intervene_on_push(self, change, ref, competing_tip):
        # Intervene after any last local check, just as the transport starts.
        self.env.update(real_git=shutil.which("git"), change=change, race_ref=ref,
                        destination=self.destination, competing_tip=competing_tip)
        wrapper = self.root / "bin/git"
        wrapper.write_text(r"""#!/bin/sh
if [ "$1" = push ]; then
    if [ "$change" = delete ]; then
        "$real_git" --git-dir="$destination" update-ref -d "$race_ref" || exit 2
    else
        "$real_git" --git-dir="$destination" update-ref "$race_ref" "$competing_tip" || exit 2
    fi
    touch "$HOME/intervened"
fi
exec "$real_git" "$@"
""")
        wrapper.chmod(0o755)

    def test_push_command_holds_if_another_writer_changes_the_checked_target(self):
        for client in build.PLATFORMS:
            for change in ("delete", "rewind", "create", "same head"):
                for timing in ("after approval", "at push"):
                    with self.subTest(client=client, change=change, timing=timing):
                        self.push_fixture(client)
                        branch = "topic" if change == "create" else "main"
                        base = ["main"] if change == "create" else []
                        competing_tip = self.env["base"]
                        if change == "same head":
                            competing_tip = self.head
                            self.git("push", "-q", "origin", f"{self.head}:refs/heads/other")
                        if change != "create":
                            self.git("push", "-q", "origin", f"{self.private}:refs/heads/main")
                        approved = self.push_scope(branch, *base)
                        self.assertEqual(approved[0], f"target refs/heads/{branch} " +
                                         ("absent" if change == "create" else self.private))
                        target = f"refs/heads/{branch}"
                        if timing == "after approval":
                            args = ["-d", target] if change == "delete" else [target, competing_tip]
                            self.git("--git-dir", self.destination, "update-ref", *args)
                        else:
                            self.intervene_on_push(change, target, competing_tip)
                        history = self.env["base"] if change == "create" else None
                        result = self.publish(client, approved, branch, *base, approved_base_history=history)
                        if timing == "at push":
                            self.assertTrue((self.root / "intervened").exists(), result.stderr)
                        actual = self.git("ls-remote", "--refs", self.destination, target)
                        expected = "" if change == "delete" else f"{competing_tip}\t{target}\n"
                        self.assertEqual(actual, expected)
                        self.assertNotEqual(result.returncode, 0)

    def test_push_command_creates_only_a_confirmed_new_branch(self):
        for client in build.PLATFORMS:
            with self.subTest(client=client):
                self.push_fixture(client)
                approved = self.push_scope("topic", "main")
                self.publish(client, approved, "topic", "main",
                             approved_base_history=self.env["base"]).check_returncode()
                self.assertEqual(self.git("ls-remote", "--refs", self.destination),
                                 f"{self.env['base']}\trefs/heads/main\n{self.head}\trefs/heads/topic\n")

    def advance_main(self, *, fetch=True):
        """Another writer merges to main at the destination."""
        tip = self.git("--git-dir", self.destination, "rev-parse", "refs/heads/main").strip()
        tree = self.git("--git-dir", self.destination, "rev-parse", f"{tip}^{{tree}}").strip()
        moved = self.git("--git-dir", self.destination, "-c", "user.name=Other", "-c", "user.email=o@example.invalid",
                         "commit-tree", tree, "-p", tip, "-m", "merged elsewhere").strip()
        self.git("--git-dir", self.destination, "update-ref", "refs/heads/main", moved)
        if fetch:
            self.git("fetch", "-q", self.destination, "refs/heads/main")
        return moved

    def test_new_branch_can_be_published_after_its_base_moves(self):
        for client in build.PLATFORMS:
            with self.subTest(client=client):
                self.push_fixture(client)
                base = self.env["base"]
                self.advance_main()
                approved = self.push_scope("topic", "main")
                self.assertEqual(approved, ["target refs/heads/topic absent", f"base refs/heads/main {base}",
                                            self.head, self.private])
                # The base moves again while the user reads the list.
                moved = self.advance_main(fetch=False)
                held = self.publish(client, approved, "topic", "main", approved_base_history=base)
                self.assertNotEqual(held.returncode, 0)
                self.assertRegex(held.stderr, "(?i)fetch")
                self.git("fetch", "-q", self.destination, "refs/heads/main")
                self.assertEqual(self.push_scope("topic", "main"), approved)
                self.assertNotEqual(self.publish(client, approved, "topic", "main",
                                                 approved_base_history=moved).returncode, 0)
                self.publish(client, approved, "topic", "main", approved_base_history=base).check_returncode()
                self.assertEqual(self.git("ls-remote", "--refs", self.destination),
                                 f"{moved}\trefs/heads/main\n{self.head}\trefs/heads/topic\n")

    def test_moved_history_still_holds_where_it_matters(self):
        self.push_fixture("codex")
        self.advance_main()
        # An existing target would be rewritten.
        self.assertIn("must be an ancestor", self.push_scope("main", ok=False))
        unrelated = self.git("commit-tree", "HEAD^{tree}", "-m", "unrelated").strip()
        self.assertIn("No history shared", self.push_scope("topic", "main", head=unrelated, ok=False))
        self.assertIn("already contains", self.push_scope("topic", "main", head=self.env["base"], ok=False))
        # Merging the moved base leaves only the branch's own commits to approve.
        moved = self.git("rev-parse", "FETCH_HEAD").strip()
        merge = self.git("commit-tree", "HEAD^{tree}", "-p", self.head, "-p", moved, "-m", "merge").strip()
        listing = self.push_scope("topic", "main", head=merge)
        self.assertEqual(listing[1], f"base refs/heads/main {moved}")
        self.assertCountEqual(listing[2:], [merge, self.head, self.private])

    def test_new_branch_lists_every_commit_missing_from_a_crossed_or_rewritten_base(self):
        self.push_fixture("codex")
        base = self.env["base"]

        def commit(message, *parents):
            args = [arg for parent in parents for arg in ("-p", parent)]
            return self.git("commit-tree", "HEAD^{tree}", *args, "-m", message).strip()

        left, right = commit("left", base), commit("right", base)
        self.git("push", "-q", "origin", f"{commit('main merge', left, right)}:refs/heads/main")
        crossed = commit("task", commit("task merge", right, left))
        listing = self.push_scope("topic", "main", head=crossed)
        self.assertIn(listing[1].split()[-1], (left, right))
        missing = self.git("rev-list", crossed, "^" + self.git("rev-parse", "origin/main").strip()).split()
        self.assertEqual(len(missing), 2)
        self.assertLessEqual(set(missing), set(listing[2:]))
        # The base dropped a commit that the task branch still carries. It must be listed, never assumed public.
        self.git("--git-dir", self.destination, "update-ref", "refs/heads/main", left)
        carried = commit("task", right)
        self.assertEqual(self.push_scope("topic", "main", head=carried),
                         ["target refs/heads/topic absent", f"base refs/heads/main {base}", carried, right])

    def test_push_command_holds_missing_or_partial_approval_and_preserves_hooks(self):
        for client in build.PLATFORMS:
            with self.subTest(client=client):
                self.push_fixture(client)
                approved = self.push_scope("main")
                for missing in (None, approved[1:], approved[:-1]):
                    self.assertNotEqual(self.publish(client, missing).returncode, 0)
                hook = self.repo / ".git/hooks/pre-push"
                hook.write_text('#!/bin/sh\ntouch "$HOME/checked"\nexit 1\n')
                hook.chmod(0o755)
                self.assertNotEqual(self.publish(client, approved).returncode, 0)
                self.assertTrue((self.root / "checked").exists())
                self.assertEqual(self.git("ls-remote", "--refs", self.destination),
                                 f"{self.env['base']}\trefs/heads/main\n")

    def test_push_command_rechecks_ancestry_and_the_effective_push_destination(self):
        self.push_fixture("codex")
        base = self.env["base"]
        redirect = str(self.root / "other destination")
        self.git("init", "-q", "--bare", redirect)
        self.git("push", "-q", redirect, f"{base}:refs/heads/main")
        self.git("remote", "set-url", "--push", "origin", self.destination)
        approved = self.push_scope("main")
        self.git("remote", "set-url", "--push", "origin", redirect)
        self.assertNotEqual(self.publish("codex", approved).returncode, 0)
        self.git("remote", "set-url", "--push", "origin", self.destination)
        # A literal URL passed to git push would be redirected. The named remote has an explicit push URL.
        self.git("config", f"url.{redirect}.pushInsteadOf", self.destination)
        self.publish("codex", approved).check_returncode()
        self.assertEqual(self.git("ls-remote", "--refs", redirect), f"{base}\trefs/heads/main\n")
        forged = [f"target refs/heads/main {self.head}", self.private]
        self.assertNotEqual(self.publish("codex", forged, head=self.private).returncode, 0)
        self.assertEqual(self.git("ls-remote", "--refs", self.destination), f"{self.head}\trefs/heads/main\n")

    def test_push_command_requires_separate_base_history_approval_before_creation(self):
        for client in build.PLATFORMS:
            for change in ("delete", "rewind"):
                with self.subTest(client=client, change=change):
                    self.push_fixture(client)
                    ancestor = self.env["base"]
                    self.git("push", "-q", "origin", f"{self.private}:refs/heads/main")
                    approved = self.push_scope("topic", "main")
                    self.assertEqual(approved, ["target refs/heads/topic absent",
                                                f"base refs/heads/main {self.private}", self.head])
                    self.intervene_on_push(change, "refs/heads/main", ancestor)
                    for history in (None, "", ancestor, self.private[:12]):
                        result = self.publish(client, approved, "topic", "main", approved_base_history=history)
                        self.assertEqual(self.git("ls-remote", "--refs", self.destination),
                                         f"{self.private}\trefs/heads/main\n")
                        self.assertFalse((self.root / "intervened").exists())
                        self.assertNotEqual(result.returncode, 0)
                    # Explicit approval includes the base and all its ancestors even if main moves.
                    self.publish(client, approved, "topic", "main", approved_base_history=self.private).check_returncode()
                    self.assertTrue((self.root / "intervened").exists())
                    remaining = "" if change == "delete" else f"{ancestor}\trefs/heads/main\n"
                    self.assertEqual(self.git("ls-remote", "--refs", self.destination),
                                     remaining + f"{self.head}\trefs/heads/topic\n")
