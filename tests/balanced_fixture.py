"""Build and drive the installer's opt-in profile in disposable client homes."""

from __future__ import annotations

import json
from pathlib import Path
import shutil
import subprocess
import sys
import tarfile
import tempfile
import tomllib
import unittest

from test_installer import (
    BUILD, ROOT, SH, SYSTEM_PATH, as_predecessor, digest, executable, kill_group, move_command, path_snapshot,
    run_printed_move,
)
from tools import build


CODEX_MODEL = "gpt-6.1-terra"
CLAUDE_MODEL = "claude-sonnet-5-6"
EFFORT = "high"
SECRET = "fake-credential-that-must-stay-in-settings"


class BalancedFixture(unittest.TestCase):
    """Hold no tests, because every class that inherits this would repeat them."""

    @classmethod
    def setUpClass(cls) -> None:
        release = tempfile.TemporaryDirectory(prefix="agent-crew balanced release ")
        cls.addClassCleanup(release.cleanup)
        root = Path(release.name).resolve()
        cls.release = root / "current"
        cls.upgrade = root / "upgrade"
        for directory, version in ((cls.release, "v1.0.0"), (cls.upgrade, "v1.1.0")):
            subprocess.run(
                [sys.executable, str(BUILD), "--version", version, "--output", str(directory)],
                cwd=ROOT, check=True, capture_output=True, text=True, timeout=30,
            )

    def setUp(self) -> None:
        temp = tempfile.TemporaryDirectory(prefix="agent-crew balanced profile ")
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name).resolve()
        self.home = self.root / "home"
        self.codex_home = self.home / "custom codex"
        self.claude_home = self.home / "custom claude"
        self.codex_config = self.codex_home / "config.toml"
        self.claude_settings = self.claude_home / "settings.json"
        self.claude_rule = self.claude_home / "rules/agent-crew.md"
        self.old_rule = self.claude_home / "rules/belevtsev-agents.md"
        self.state = self.root / "state"
        self.heads = self.state / "agent-crew/heads.tsv"
        self.commands = self.root / "commands"
        for directory in (self.home, self.state, self.commands):
            directory.mkdir()
        self.network_marker = self.root / "unexpected network attempt"
        self.env = {
            "HOME": str(self.home),
            "CODEX_HOME": str(self.codex_home),
            "CLAUDE_CONFIG_DIR": str(self.claude_home),
            "XDG_STATE_HOME": str(self.state),
            "TMPDIR": str(self.root),
            "PATH": f"{self.commands}:{SYSTEM_PATH}",
            "LC_ALL": "C",
            "AGENTS_TEST_BLOCKED_NETWORK": str(self.network_marker),
        }
        executable(
            self.commands / "curl",
            '#!/bin/sh\nprintf "unexpected curl\\n" > "$AGENTS_TEST_BLOCKED_NETWORK"\nexit 43\n',
        )

    def tearDown(self) -> None:
        self.assertFalse(self.network_marker.exists(), "Installer attempted a network download")

    def use_python(self) -> None:
        self.env["PATH"] = f"{self.commands}:{Path(sys.executable).parent}:{SYSTEM_PATH}"

    def put(self, path: Path, content: str) -> None:
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(content, encoding="utf-8")

    def release_with_changed_rule(self) -> tuple[Path, bytes]:
        release = self.root / "changed rule release"
        release.mkdir()
        with tarfile.open(self.upgrade / "agent-crew.tar.gz") as bundle:
            files = {
                member.name: bundle.extractfile(member).read()
                for member in bundle if member.name != "manifest.tsv"
            }
        rule_path = "settings/claude-rules.md"
        files[rule_path] += b"\nChoose the smallest role team that covers the task.\n"
        files["manifest.tsv"] = "".join(
            f"{digest(data)}\t{path}\n" for path, data in sorted(files.items())
        ).encode()
        installer, archive = build.render("v1.2.0", files)
        (release / "agent-crew.tar.gz").write_bytes(archive)
        executable(release / "install.sh", installer.decode())
        return release, files[rule_path]

    def predecessor(self) -> Path:
        """Act as v1.0.2, whose rule and state directory used the old name."""
        release = self.root / "predecessor"
        release.mkdir()
        shutil.copyfile(self.release / "agent-crew.tar.gz", release / "agent-crew.tar.gz")
        executable(release / "install.sh", as_predecessor((self.release / "install.sh").read_text()))
        return release

    def move_state(self) -> None:
        run_printed_move(move_command(self.state))

    def command(
        self, *args: str, target: str = "both", balanced: bool = True, release: Path | None = None,
    ) -> list[str]:
        release = self.release if release is None else release
        command = [SH, str(release / "install.sh"), "--target", target]
        if balanced:
            command.append("--balanced")
        if "--rollback" not in args:
            command.extend(("--bundle", str(release / "agent-crew.tar.gz")))
        command.extend(args)
        return command

    def install(
        self, *args: str, target: str = "both", balanced: bool = True, success: bool = True,
        release: Path | None = None,
    ) -> subprocess.CompletedProcess[str]:
        command = self.command(*args, target=target, balanced=balanced, release=release)
        with subprocess.Popen(
            command, cwd=self.root, env=self.env, start_new_session=True,
            stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True,
        ) as process:
            try:
                stdout, stderr = process.communicate(timeout=40)
            except subprocess.TimeoutExpired:
                kill_group(process)
                process.communicate(timeout=5)
                self.fail(f"Installer timed out with arguments {args!r}")
        output = stdout + stderr
        self.assertTrue(SECRET not in output, "Installer printed a private settings value")
        if success:
            self.assertEqual(process.returncode, 0, output)
        else:
            self.assertNotEqual(process.returncode, 0, output)
        return subprocess.CompletedProcess(command, process.returncode, stdout, stderr)

    def custom_settings(self) -> tuple[dict, dict]:
        self.use_python()
        config = f'''# Keep my personal settings.
model = "personal-codex"
model_reasoning_effort = "medium" # local choice
approval_policy = "on-request"

[profiles.personal]
model = "separate-profile"
model_reasoning_effort = "low"

[mcp_servers.custom.env]
API_KEY = "{SECRET}"
'''
        settings = {
            "model": "personal-claude",
            "modelSettings": {
                "personal-claude": {"effortLevel": "medium"},
                CLAUDE_MODEL: {"effortLevel": "low", "customProperty": {"nested": [1, True]}},
            },
            "env": {"CUSTOM_KEY": SECRET},
            "permissions": {"deny": ["Read(.env)"]},
        }
        self.put(self.codex_config, config)
        self.put(self.claude_settings, json.dumps(settings, indent=2) + "\n")
        return tomllib.loads(config), settings

    def assert_codex_settings(self) -> dict:
        settings = tomllib.loads(self.codex_config.read_text(encoding="utf-8"))
        self.assertEqual(settings["model"], CODEX_MODEL)
        self.assertEqual(settings["model_reasoning_effort"], EFFORT)
        return settings

    def assert_claude_settings(self) -> dict:
        settings = json.loads(self.claude_settings.read_text(encoding="utf-8"))
        self.assertEqual(settings["model"], CLAUDE_MODEL)
        self.assertEqual(settings["modelSettings"][CLAUDE_MODEL]["effortLevel"], EFFORT)
        return settings

    def upgrade_past_inactive_state(self, aside: str) -> None:
        """Follow the printed steps from an old installation whose rollback is no longer possible."""
        old = self.predecessor()
        self.use_python()
        current, previous = self.state / "agent-crew", self.state / "belevtsev-agents"
        self.install(release=old)
        self.codex_config.write_text(self.codex_config.read_text() + '\napproval_policy = "never"\n')
        blocked = self.install("--rollback", balanced=False, release=old, success=False)
        self.assertIn("Preferences changed after installation", blocked.stderr)
        home, history = path_snapshot(self.home), path_snapshot(previous)
        inactive = path_snapshot(current)

        first = self.install(release=self.upgrade, success=False).stderr
        self.assertIn("holds no active installation", first)
        self.assertNotIn("--rollback", first)
        self.assertIn(move_command(self.state, "agent-crew", aside), first.splitlines())
        run_printed_move(first)
        self.assertEqual(path_snapshot(self.state / aside), inactive)
        second = self.install(release=self.upgrade, success=False).stderr
        self.assertIn(move_command(self.state), second.splitlines())
        run_printed_move(second)
        self.assertEqual(path_snapshot(current), history)
        self.assertEqual(path_snapshot(self.home), home)

        heads = self.heads.read_bytes()
        self.install(release=self.upgrade)
        self.install("--check", release=self.upgrade)
        self.install("--rollback", release=self.upgrade)
        self.assertEqual(path_snapshot(self.home), home)
        self.assertEqual(self.heads.read_bytes(), heads)

    def preference_backup(self, path: Path) -> Path:
        client = "codex" if path == self.codex_config else "claude"
        heads = dict(line.split("\t") for line in self.heads.read_text().splitlines())
        txn = self.heads.parent / heads[client]
        operations = (txn / "operations.tsv").read_text().splitlines()
        index, = [row.split("\t")[0] for row in operations if row.split("\t")[2] == str(path)]
        return txn / "backup" / index

    def refused_rollback(self, *args: str) -> str:
        before = path_snapshot(self.home), path_snapshot(self.state)
        result = self.install("--rollback", *args, success=False)
        self.assertEqual((path_snapshot(self.home), path_snapshot(self.state)), before)
        return result.stderr

    def intercept_head_publication(self, *, pause: bool) -> Path:
        move = shutil.which("mv", path=SYSTEM_PATH)
        self.assertIsNotNone(move)
        marker = self.root / "commit reached"
        self.env.update({
            "AGENTS_TEST_REAL_MOVE": move,
            "AGENTS_TEST_HEADS": str(self.heads),
            "AGENTS_TEST_COMMIT_MARKER": str(marker),
            "AGENTS_TEST_COMMIT_PAUSE": "yes" if pause else "no",
        })
        executable(
            self.commands / "mv",
            """#!/bin/sh
set -eu
destination=
for arg do destination=$arg; done
if [ "$destination" = "$AGENTS_TEST_HEADS" ] && [ ! -e "$AGENTS_TEST_COMMIT_MARKER" ]; then
    : > "$AGENTS_TEST_COMMIT_MARKER"
    if [ "$AGENTS_TEST_COMMIT_PAUSE" = yes ]; then
        while :; do sleep 1; done
    fi
    exit 42
fi
exec "$AGENTS_TEST_REAL_MOVE" "$@"
""",
        )
        return marker
