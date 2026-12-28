"""Exercise the installed isolation procedure in repositories holding unrelated work."""

import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import unittest

from tools import build


class IsolatedGitTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.payload = build.payload()

    def fixture(self, client, *, merge=False):
        temp = tempfile.TemporaryDirectory(prefix="isolated git ")
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name).resolve()
        self.repo, self.snapshot = self.root / "source", self.root / "check here"
        self.repo.mkdir()
        self.env = dict(HOME=temp.name, TMPDIR=temp.name, PATH=os.environ["PATH"], GIT_CONFIG_NOSYSTEM="1",
                        snapshot=str(self.snapshot), task_branch="task/fix", message="approved changes")
        prefix = f"{client}/skills/coding-team/"
        helper = self.root / "candidate.sh"
        helper.write_bytes(self.payload[prefix + "scripts/candidate.sh"])
        self.env["helper"] = str(helper)

        def blocks(name):
            guide = self.payload[prefix + "references/" + name].decode()
            return re.findall(r"```sh\n(.*?)\n```", guide, re.S)

        self.commands = dict(zip(("definitions", "intake", "freeze", "check", "direct_commit"),
                                 blocks("direct-git.md"), strict=True))
        self.commands.update(zip(("worktree", "copy", "branch", "commit"), blocks("isolated-git.md"), strict=True))
        self.git("init", "-q", "--initial-branch=topic")
        self.git("config", "user.name", "Fixture")
        self.git("config", "user.email", "fixture@example.invalid")
        for path in ("app", "config", "notes", "obsolete", "zeta"):
            (self.repo / path).write_text("base\n")
        (self.repo / "tool").mkdir()
        (self.repo / "tool/run").write_text("base\n")
        (self.root / "outside").mkdir()
        (self.root / "outside/file").write_text("outside")
        (self.repo / "link").symlink_to(self.root / "outside/file")
        (self.repo / "linked").symlink_to(self.root / "outside")
        self.git("add", ".")
        self.git("commit", "-qm", "base")
        self.env["base"] = self.git("rev-parse", "HEAD").strip()
        if merge:
            self.git("switch", "-qc", "incoming")
            (self.repo / "incoming").write_text("merged")
            self.git("add", "incoming")
            self.git("commit", "-qm", "incoming")
            self.git("switch", "-q", "topic")
            self.git("merge", "-q", "--no-ff", "--no-commit", "incoming")
            self.assertTrue((self.repo / ".git/MERGE_HEAD").exists())
        # Unrelated user work, both staged and unstaged.
        (self.repo / "notes").write_text("staged")
        self.git("add", "notes")
        (self.repo / "notes").write_text("unstaged")
        (self.repo / "config").write_text("unstaged")
        (self.repo / "scratch").write_text("mine")
        self.paths = ("app", "d/new [1]", "obsolete", "zeta")

    def edit(self, checkout):
        (checkout / "app").write_text("approved")
        (checkout / "zeta").write_text("approved")
        (checkout / "d").mkdir()
        (checkout / "d/new [1]").write_text("approved")
        (checkout / "obsolete").unlink()

    def git(self, *args, cwd=None):
        return subprocess.check_output(["git", *args], cwd=cwd or self.repo, env=self.env, text=True)

    def run_step(self, step, *, cwd=None, ok=True):
        script = self.commands["definitions"] + "\n" + self.commands[step]
        run = subprocess.run(["sh", "-c", script, step, *self.paths], cwd=cwd or self.repo, env=self.env,
                             capture_output=True, text=True, timeout=20)
        self.assertEqual(run.returncode == 0, ok, (step, run.stdout, run.stderr))
        if step in ("branch", "commit") and not ok:
            self.assertTrue(run.stderr.strip(), "a refusal must say why")
        if ok and step in ("freeze", "worktree"):
            self.env["tree" if step == "freeze" else "store"] = run.stdout.strip()
        return run.stderr

    def isolate(self, *, copied=True):
        if copied:
            self.edit(self.repo)
        before = self.state()
        self.run_step("worktree")
        if copied:
            self.run_step("copy")
        else:
            self.edit(self.snapshot)
        self.run_step("freeze", cwd=self.snapshot)
        self.run_step("check", cwd=self.snapshot)
        self.assertEqual(self.state(), before)

    def state(self):
        files = {}
        for path in self.repo.rglob("*"):
            if ".git" in path.parts:
                continue
            data = path.readlink() if path.is_symlink() else None if path.is_dir() else path.read_bytes()
            files[str(path.relative_to(self.repo))] = (path.lstat().st_mode, data)
        metadata = {name: path.read_bytes() for name in ("HEAD", "index", "index.lock", "MERGE_HEAD",
                    "MERGE_MODE", "MERGE_MSG", "AUTO_MERGE", "ORIG_HEAD", "logs/HEAD", "logs/refs/heads/topic")
                    if (path := self.repo / ".git" / name).exists()}
        return self.git("rev-parse", "HEAD", "topic"), metadata, files

    def deliver(self):
        before = self.state()
        self.run_step("commit", cwd=self.snapshot)
        self.assertEqual(self.state(), before)
        self.assertEqual(self.git("symbolic-ref", "HEAD", cwd=self.snapshot).strip(),
                         "refs/heads/" + self.env["task_branch"])
        self.assertEqual(self.git("show", "-s", "--no-show-signature", "--format=%P:%T",
                                  self.env["task_branch"]).strip(), f"{self.env['base']}:{self.env['tree']}")
        self.assertEqual(self.git("status", "--porcelain", cwd=self.snapshot), "")

    def test_mixed_checkout_is_checked_without_the_other_edits(self):
        for client in build.PLATFORMS:
            with self.subTest(client=client):
                self.fixture(client)
                self.isolate()
                self.assertEqual((self.snapshot / "app").read_text(), "approved")
                self.assertEqual((self.snapshot / "config").read_text(), "base\n")
                self.assertFalse((self.snapshot / "obsolete").exists())
                self.assertFalse((self.snapshot / "scratch").exists())
                before = self.state()
                self.run_step("freeze", cwd=self.snapshot)
                self.run_step("freeze", ok=False)
                self.assertEqual(self.state(), before)

    def test_delivery_preserves_pending_merge_and_staging(self):
        for client in build.PLATFORMS:
            with self.subTest(client=client):
                self.fixture(client, merge=True)
                self.isolate()
                self.deliver()

    def test_history_overrides_hold_before_worktree_or_branch_creation(self):
        for client in build.PLATFORMS:
            for kind in ("replacement", "packed replacement", "custom namespace", "graft", "custom graft"):
                with self.subTest(client=client, kind=kind):
                    self.fixture(client)
                    if kind in ("replacement", "packed replacement"):
                        # The apparent base includes the user's unrelated staged notes.
                        tree = self.git("write-tree").strip()
                        alternate = self.git("commit-tree", tree, "-m", "alternate base").strip()
                        self.git("replace", self.env["base"], alternate)
                        if kind == "packed replacement":
                            self.git("pack-refs", "--all")
                        self.assertEqual(self.git("show", "HEAD:notes"), "staged")
                        self.assertEqual(self.git("--no-replace-objects", "show", "HEAD:notes"), "base\n")
                    elif kind == "custom namespace":
                        self.env["GIT_REPLACE_REF_BASE"] = "refs/local/"
                    elif kind == "graft":
                        self.git("config", "advice.graftFileDeprecated", "false")
                        (self.repo / ".git/info/grafts").write_text(self.env["base"] + "\n")
                    else:
                        self.env["GIT_GRAFT_FILE"] = str(self.root / "grafts")
                    before, refs = self.state(), self.git("show-ref")
                    self.run_step("worktree", ok=False)
                    self.assertFalse(self.snapshot.exists())
                    self.assertEqual(self.git("show-ref"), refs)
                    self.assertEqual(self.state(), before)

    def test_history_override_after_creation_holds_import_and_commit(self):
        for client in build.PLATFORMS:
            for step in ("copy", "commit"):
                with self.subTest(client=client, step=step):
                    self.fixture(client)
                    self.paths = ("app",)
                    self.run_step("worktree")
                    (self.repo / "app").write_text("approved")
                    if step == "commit":
                        self.run_step("copy")
                        self.run_step("freeze", cwd=self.snapshot)
                    before, refs = self.state(), self.git("show-ref")
                    self.env["GIT_REPLACE_REF_BASE"] = "refs/local/"
                    self.run_step(step, cwd=self.snapshot if step == "commit" else self.repo, ok=False)
                    self.assertEqual((self.snapshot / "app").read_text(), "approved" if step == "commit" else "base\n")
                    self.assertEqual(self.git("show-ref"), refs)
                    self.assertEqual(self.state(), before)

    def test_isolation_disables_replacement_lookup_for_all_git_commands(self):
        for client in build.PLATFORMS:
            with self.subTest(client=client):
                self.fixture(client)
                self.env["real_git"] = shutil.which("git")
                wrapper = self.root / "bin/git"
                wrapper.parent.mkdir()
                wrapper.write_text('#!/bin/sh\n[ "${GIT_NO_REPLACE_OBJECTS-}" = 1 ] || echo "$1" >> "$HOME/unprotected"\n'
                                   'exec "$real_git" "$@"\n')
                wrapper.chmod(0o755)
                self.commands["definitions"] += '\nexport PATH="$HOME/bin:$PATH"'
                self.isolate()
                self.deliver()
                self.assertFalse((self.root / "unprotected").exists())

    def test_delivery_preserves_single_file_restored_after_copy(self):
        for client in build.PLATFORMS:
            with self.subTest(client=client):
                self.fixture(client)
                self.paths = ("app",)
                (self.repo / "app").write_text("approved")
                self.run_step("worktree")
                self.run_step("copy")
                self.run_step("freeze", cwd=self.snapshot)
                self.git("restore", "--", "app")
                self.deliver()
                self.assertEqual((self.repo / "app").read_text(), "base\n")

    def test_branch_specific_hook_can_reject_the_commit(self):
        for client in build.PLATFORMS:
            with self.subTest(client=client):
                self.fixture(client)
                self.isolate()
                hook = self.repo / ".git/hooks/pre-commit"
                hook.write_text('#!/bin/sh\nbranch=$(git symbolic-ref -q HEAD || echo detached)\n'
                                'echo "$branch" > "$HOME/seen"\n[ "$branch" != refs/heads/task/fix ]\n')
                hook.chmod(0o755)
                before = self.state()
                self.run_step("commit", cwd=self.snapshot, ok=False)
                self.assertEqual((self.root / "seen").read_text(), "refs/heads/task/fix\n")
                self.assertEqual(self.git("rev-parse", "HEAD", cwd=self.snapshot).strip(), self.env["base"])
                self.assertEqual(self.state(), before)

    def test_commit_requires_the_authorized_task_branch(self):
        for client in build.PLATFORMS:
            for problem in ("no branch", "switched", "changed target", "detached", "original branch only"):
                with self.subTest(client=client, problem=problem):
                    self.fixture(client)
                    if problem == "no branch":
                        del self.env["task_branch"]
                    self.isolate()
                    if problem in ("switched", "changed target"):
                        self.git("switch", "-qc", "other", cwd=self.snapshot)
                        if problem == "changed target":
                            self.env["task_branch"] = "other"
                    elif problem == "detached":
                        self.git("switch", "-q", "--detach", cwd=self.snapshot)
                    elif problem == "original branch only":
                        self.env["task_branch"] = "topic"
                    before = self.state()
                    self.run_step("commit", cwd=self.snapshot, ok=False)
                    self.assertEqual(self.git("rev-parse", "HEAD", cwd=self.snapshot).strip(), self.env["base"])
                    self.assertEqual(self.state(), before)

    def test_branch_approved_after_verification_can_receive_the_commit(self):
        for client in build.PLATFORMS:
            for copied in (True, False):
                with self.subTest(client=client, copied=copied):
                    self.fixture(client)
                    branch = self.env.pop("task_branch")
                    self.isolate(copied=copied)
                    before = self.state()
                    self.run_step("commit", cwd=self.snapshot, ok=False)
                    self.env["task_branch"] = branch
                    self.run_step("branch", cwd=self.snapshot)
                    self.assertEqual(self.state(), before)
                    self.run_step("check", cwd=self.snapshot)
                    self.deliver()

    def test_late_branch_survives_a_failing_checkout_hook(self):
        for client in build.PLATFORMS:
            with self.subTest(client=client):
                self.fixture(client)
                branch = self.env.pop("task_branch")
                self.isolate()
                hook = self.repo / ".git/hooks/post-checkout"
                hook.write_text('#!/bin/sh\ntouch "$HOME/hook-ran"\nexit 1\n')
                hook.chmod(0o755)
                self.env["task_branch"] = branch
                self.assertIn("hook", self.run_step("branch", cwd=self.snapshot))
                self.assertTrue((self.root / "hook-ran").exists())
                self.run_step("check", cwd=self.snapshot)
                self.deliver()

    def test_late_branch_must_be_new_and_belong_to_the_detached_worktree(self):
        for client in build.PLATFORMS:
            for problem, reason in (("not approved", "task_branch"), ("original branch", "already exists"),
                                    ("original checkout", "run in the task worktree"),
                                    ("already named", "already has a branch"),
                                    ("already recorded", "another branch is recorded"),
                                    ("moved HEAD", "HEAD moved")):
                with self.subTest(client=client, problem=problem):
                    self.fixture(client)
                    if problem != "already recorded":
                        del self.env["task_branch"]
                    self.isolate(copied=False)
                    if problem == "already named":
                        self.git("switch", "-qc", "other", cwd=self.snapshot)
                    elif problem == "already recorded":
                        self.git("switch", "-q", "--detach", cwd=self.snapshot)
                    if problem != "not approved":
                        self.env["task_branch"] = "topic" if problem == "original branch" else "late"
                    if problem == "moved HEAD":
                        self.git("commit", "-q", "--allow-empty", "-m", "unapproved", cwd=self.snapshot)
                    checkout = self.repo if problem == "original checkout" else self.snapshot
                    before = self.state(), self.git("show-ref"), self.git("rev-parse", "HEAD", cwd=self.snapshot)
                    self.assertIn(reason, self.run_step("branch", cwd=checkout, ok=False))
                    self.assertEqual((self.state(), self.git("show-ref"),
                                      self.git("rev-parse", "HEAD", cwd=self.snapshot)), before)

    def test_worktree_must_be_fresh_and_outside_the_original(self):
        for client in build.PLATFORMS:
            for problem in ("existing", "nested", "linked parent", "original branch", "shared Git directory"):
                with self.subTest(client=client, problem=problem):
                    self.fixture(client)
                    checkout = self.repo
                    if problem == "existing":
                        self.snapshot.mkdir()
                    elif problem == "nested":
                        self.env["snapshot"] = str(self.repo / "nested")
                    elif problem == "linked parent":
                        (self.root / "alias").symlink_to(self.repo)
                        self.env["snapshot"] = str(self.root / "alias/nested")
                    elif problem == "shared Git directory":
                        checkout = self.root / "linked checkout"
                        self.git("worktree", "add", "-q", "--detach", str(checkout))
                        self.env["TMPDIR"] = str(self.repo / ".git")
                    else:
                        self.env["task_branch"] = "topic"
                    before = self.state()
                    self.run_step("worktree", cwd=checkout, ok=False)
                    self.assertEqual(self.state(), before)
                    self.assertNotIn("task/fix", self.git("branch", "--list"))

    def test_import_is_bound_to_the_original_checkout(self):
        for client in build.PLATFORMS:
            with self.subTest(client=client):
                self.fixture(client)
                self.paths = ("app",)
                self.run_step("worktree")
                other = self.root / "other"
                self.git("worktree", "add", "-q", "--detach", str(other))
                (other / "app").write_text("another user's edit")
                before = self.state()
                self.run_step("copy", cwd=other, ok=False)
                self.assertEqual((self.snapshot / "app").read_text(), "base\n")
                self.assertEqual(self.state(), before)

    def test_import_limits_a_file_to_directory_change_to_approved_children(self):
        for client in build.PLATFORMS:
            with self.subTest(client=client):
                self.fixture(client)
                self.paths = ("app", "app/new")
                self.run_step("worktree")
                app = self.repo / "app"
                app.unlink()
                app.mkdir()
                (app / "new").write_text("new")
                (app / "private").write_text("other work")
                self.git("config", "filter.watch.clean", 'echo read > "$HOME/read"; cat')
                (self.repo / ".git/info/attributes").write_text("app/private filter=watch\n")
                before = self.state()
                self.run_step("copy", ok=False)
                self.assertFalse((self.root / "read").exists(), "read a non-approved child")
                self.assertEqual((self.snapshot / "app").read_text(), "base\n")
                self.assertEqual(self.state(), before)
                (app / "private").rename(self.repo / "private")
                self.run_step("copy")
                self.run_step("freeze", cwd=self.snapshot)
                self.deliver()

    def test_import_preserves_literal_binary_and_round_trip_inputs(self):
        for client in build.PLATFORMS:
            with self.subTest(client=client):
                self.fixture(client)
                (self.repo / ".git/info/attributes").write_text("app text eol=crlf\n")
                self.run_step("worktree")
                self.paths = (":literal", "-new test", "test[1]", "app")
                for name in self.paths:
                    (self.repo / name).write_bytes(b"round trip\r\n" if name == "app" else b"\x00binary\xff")
                (self.repo / "-new test").chmod(0o755)
                (self.repo / "test1").write_text("private")
                self.env["source_root"] = str(self.repo)
                self.git("config", "filter.watch.clean",
                         'if [ "$(pwd -P)" = "$source_root" ]; then echo read > "$HOME/read"; fi; cat')
                with (self.repo / ".git/info/attributes").open("a") as attrs:
                    attrs.write("config filter=watch\ntest1 filter=watch\n")
                before = self.state()
                self.run_step("copy")
                self.assertEqual(self.state(), before)
                self.assertFalse((self.root / "read").exists(), "read unrelated source content")
                self.assertFalse((self.snapshot / "test1").exists())
                self.assertTrue(os.access(self.snapshot / "-new test", os.X_OK))
                for name in self.paths:
                    self.assertEqual((self.snapshot / name).read_bytes(), (self.repo / name).read_bytes())
                self.run_step("freeze", cwd=self.snapshot)
                self.deliver()

    def test_import_refuses_staged_and_ambiguous_input(self):
        for client in build.PLATFORMS:
            for problem in ("staged", "partial", "intent", "converted", "empty", "unchanged", "extra directory",
                            "link", "link ancestor", "missing snapshot", "wrong worktree", "outside root"):
                with self.subTest(client=client, problem=problem):
                    self.fixture(client)
                    self.paths = ("app",)
                    self.run_step("worktree")
                    app = self.repo / "app"
                    app.write_text("approved")
                    if problem in ("staged", "partial"):
                        self.git("add", "app")
                        if problem == "partial":
                            app.write_text("unstaged too")
                    elif problem == "intent":
                        self.git("add", "-N", "scratch")
                        self.paths += ("scratch",)
                    elif problem == "converted":
                        (self.repo / ".git/info/attributes").write_text("app text eol=lf\n")
                        app.write_bytes(b"converted\r\n")
                    elif problem == "empty":
                        self.paths = ()
                    elif problem == "unchanged":
                        self.paths += ("zeta",)
                    elif problem == "extra directory":
                        self.paths += ("tool",)
                    elif problem == "link":
                        app.unlink()
                        app.symlink_to(self.root / "outside/file")
                    elif problem == "link ancestor":
                        self.paths += ("linked/file",)
                    elif problem == "missing snapshot":
                        self.env["snapshot"] = ""
                    elif problem == "wrong worktree":
                        self.env["snapshot"] = str(self.repo)
                    elif problem == "outside root":
                        self.paths += ("../outside/file",)
                    before = self.state()
                    self.run_step("copy", ok=False)
                    self.assertEqual(self.state(), before)
                    self.assertEqual((self.root / "outside/file").read_text(), "outside")
                    self.assertEqual(self.git("status", "--porcelain", cwd=self.snapshot), "")

    def test_delivery_keeps_prior_and_later_user_edits(self):
        for client in build.PLATFORMS:
            for change in ("copied", "fixed", "one file dropped", "new edits", "later staging", "locked index",
                           "moved branch", "switched branch", "detached checkout", "untracked in the way",
                           "staged in the way", "signature display"):
                with self.subTest(client=client, change=change):
                    self.fixture(client)
                    if change == "detached checkout":
                        self.git("switch", "-q", "--detach")
                    self.isolate(copied=change not in ("new edits", "untracked in the way", "staged in the way"))
                    if change in ("fixed", "one file dropped"):
                        if change == "one file dropped":
                            self.git("restore", "--", "zeta", cwd=self.snapshot)
                            self.paths = self.paths[:3]
                        (self.snapshot / "app").write_text("fixed after review")
                        self.run_step("freeze", cwd=self.snapshot)
                    elif change == "later staging":
                        self.git("add", "app")
                        (self.repo / "app").write_text("later")
                    elif change == "locked index":
                        (self.repo / ".git/index.lock").touch()
                    elif change == "moved branch":
                        self.git("commit", "-q", "--allow-empty", "--only", "-m", "other")
                    elif change == "switched branch":
                        self.git("switch", "-q", "-c", "experiment")
                    elif change in ("untracked in the way", "staged in the way"):
                        (self.repo / "d").write_text("mine")
                        if change == "staged in the way":
                            self.git("add", "d")
                            (self.repo / "d").unlink()
                    elif change == "signature display":
                        self.git("config", "log.showSignature", "true")
                        self.git("config", "commit.gpgSign", "true")
                        signer = self.root / "signer"
                        signer.write_text("#!/bin/sh\ncase \" $* \" in *--verify*) echo unsigned >&2; exit 1;; esac\n"
                                          "cat > /dev/null; echo '[GNUPG:] SIG_CREATED ' >&2\n"
                                          "printf -- '-----BEGIN PGP SIGNATURE-----\\n\\nx\\n-----END PGP SIGNATURE-----\\n'\n")
                        signer.chmod(0o755)
                        self.git("config", "gpg.program", str(signer))
                    self.deliver()

    def test_directory_can_become_a_file(self):
        for client in build.PLATFORMS:
            for paths in (("tool", "tool/run"), ("tool/run", "tool")):
                for copied in (True, False):
                    with self.subTest(client=client, paths=paths, copied=copied):
                        self.fixture(client)
                        self.paths = paths
                        self.run_step("worktree")
                        checkout = self.repo if copied else self.snapshot
                        (checkout / "tool/run").unlink()
                        (checkout / "tool").rmdir()
                        (checkout / "tool").write_text("approved")
                        if copied:
                            self.run_step("copy")
                        else:
                            (self.repo / "tool/mine").write_text("mine")
                        self.run_step("freeze", cwd=self.snapshot)
                        self.deliver()

    def test_copy_never_writes_through_a_link_in_the_worktree(self):
        for client in build.PLATFORMS:
            for kind in ("file link", "directory link"):
                with self.subTest(client=client, kind=kind):
                    self.fixture(client)
                    self.run_step("worktree")
                    if kind == "directory link":
                        self.paths = ("linked/file",)
                        (self.repo / "linked").unlink()
                        (self.repo / "linked").mkdir()
                        (self.repo / "linked/file").write_text("approved")
                    else:
                        self.paths = ("link",)
                        (self.repo / "link").unlink()
                        (self.repo / "link").write_text("approved")
                    before = self.state()
                    self.run_step("copy", ok=kind == "file link")
                    self.assertEqual((self.root / "outside/file").read_text(), "outside")
                    self.assertEqual(self.state(), before)
                    if kind == "file link":
                        self.run_step("freeze", cwd=self.snapshot)
                        self.assertFalse((self.snapshot / "link").is_symlink())
                        self.assertEqual((self.snapshot / "link").read_text(), "approved")


if __name__ == "__main__":
    unittest.main()
