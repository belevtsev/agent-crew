"""Run tools/disposable.sh against a simulated home, never the caller's real one."""

import os
import subprocess
import tempfile
import unittest
from pathlib import Path

from tools import build

RUNNER = build.ROOT / "tools/disposable.sh"


class DisposableTests(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.root = Path(folder.name).resolve()
        self.home = self.root / "simulated home"
        self.tmp = self.root / "tmp with spaces"
        self.cwd = self.root / "cwd"
        for path in (self.home / "work", self.tmp, self.cwd):
            path.mkdir(parents=True)
        (self.home / "work/keep.txt").write_text("keep\n")

    def script(self, text):
        path = self.cwd / "steps.sh"
        path.write_text(text)
        return path

    def run_script(self, *args, cwd=None, **env):
        # HOME is always the simulated home, so even a broken runner cannot reach the real one.
        env = {"PATH": os.environ["PATH"], "HOME": str(self.home), "TMPDIR": str(self.tmp), **env}
        env = {name: value for name, value in env.items() if value is not None}
        return subprocess.run(["sh", str(RUNNER), *map(str, args)], cwd=cwd or self.cwd, env=env,
                              stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=60)

    def folder(self, result):
        first = result.stderr.partition("\n")[0]
        self.assertRegex(first, r"^Disposable folder: /")
        return Path(first.removeprefix("Disposable folder: "))

    def snapshot(self):
        return {str(path.relative_to(self.home)): path.read_bytes() if path.is_file() else None
                for path in self.home.rglob("*")}

    def replay_incident(self, prefix):
        before = self.snapshot()
        result = self.run_script(self.script(prefix + "cd $SCRATCH\necho data > written.txt\nrm -rf work\n"))
        self.assertEqual(self.snapshot(), before)
        return result, self.folder(result) / "home/written.txt"

    def test_unset_folder_variable_stops_the_script(self):
        result, written = self.replay_incident("")
        self.assertNotEqual(result.returncode, 0)
        self.assertFalse(written.exists())

    def test_unset_folder_variable_without_the_check_stays_in_the_new_home(self):
        result, written = self.replay_incident("set +u\n")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(written.read_text(), "data\n")

    def test_first_failing_command_stops_the_script(self):
        result = self.run_script(self.script("echo ran > before.txt\nfalse\necho ran > after.txt\n"))
        self.assertNotEqual(result.returncode, 0)
        home = self.folder(result) / "home"
        self.assertTrue((home / "before.txt").exists())
        self.assertFalse((home / "after.txt").exists())

    def test_callers_environment_does_not_reach_the_script(self):
        result = self.run_script(self.script("env\n"), CODEX_HOME=str(self.home / ".codex"),
                                 GH_TOKEN="fake-token")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertNotRegex(result.stdout, r"CODEX_HOME|GH_TOKEN|fake-token")
        root = self.folder(result)
        self.assertIn(f"HOME={root}/home\n", result.stdout)
        self.assertIn(f"PATH={os.environ['PATH']}\n", result.stdout)
        self.assertIn(f"TMPDIR={root}/tmp\n", result.stdout)

    def test_folder_is_printed_first_and_kept_and_status_passes_through(self):
        for status in (0, 7):
            with self.subTest(status=status):
                result = self.run_script(self.script(f"echo script >&2\necho kept > result.txt\nexit {status}\n"))
                self.assertEqual(result.returncode, status, result.stderr)
                root = self.folder(result)
                self.assertEqual(root.parent, self.tmp)
                self.assertEqual((root / "home/result.txt").read_text(), "kept\n")

    def test_folder_goes_under_tmp_when_tmpdir_is_unset(self):
        # The stub records its arguments and fails, so no folder is left in the real /tmp.
        stub = self.root / "bin/mktemp"
        stub.parent.mkdir()
        stub.write_text('#!/bin/sh\nprintf "%s\\n" "$@" > "$0.args"\nexit 1\n')
        stub.chmod(0o755)
        result = self.run_script(self.script("echo ran\n"), TMPDIR=None,
                                 PATH=f"{stub.parent}{os.pathsep}{os.environ['PATH']}")
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual(result.stdout, "")
        self.assertEqual(Path(f"{stub}.args").read_text().splitlines(),
                         ["-d", f"{os.path.realpath('/tmp')}/disposable.XXXXXXXX"])

    def test_git_does_not_find_a_repository_around_the_folder(self):
        env = {"PATH": os.environ["PATH"], "HOME": str(self.home), "GIT_CONFIG_NOSYSTEM": "1"}
        repo = self.root / "repo"
        subprocess.run(["git", "init", "-q", str(repo)], env=env, check=True, capture_output=True)
        result = self.run_script(self.script("git rev-parse --show-toplevel\n"), cwd=repo, TMPDIR=str(repo))
        self.assertNotEqual(result.returncode, 0, result.stdout)
        self.assertRegex(result.stderr, "(?i)not a git repository")

    def test_relative_script_and_spaces_work(self):
        self.script('printf "%s\\n" "$#" "$1" "$2"\necho ok > "$TMPDIR/probe"\ncat "$TMPDIR/probe"\n')
        result = self.run_script("steps.sh", "one argument", "two")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, "2\none argument\ntwo\nok\n")

    def test_empty_script_name_is_refused(self):
        before = self.snapshot()
        result = self.run_script("")
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual(result.stdout, "")
        self.assertEqual(self.snapshot(), before)


if __name__ == "__main__":
    unittest.main()
