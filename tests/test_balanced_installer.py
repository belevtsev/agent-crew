"""Exercise the built installer's opt-in profile in disposable client homes."""

from __future__ import annotations

import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tarfile
import tempfile
import time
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


class BalancedInstallerTests(unittest.TestCase):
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

    def test_clean_install_and_repeat_preserve_bytes_modes_and_mtime(self) -> None:
        python_marker = self.root / "unexpected python invocation"
        self.env["AGENTS_TEST_PYTHON_MARKER"] = str(python_marker)
        executable(
            self.commands / "python3",
            '#!/bin/sh\nprintf "unexpected python\\n" > "$AGENTS_TEST_PYTHON_MARKER"\nexit 44\n',
        )
        self.install("--dry-run")
        self.assertEqual(path_snapshot(self.home), {})
        self.assertEqual(path_snapshot(self.state), {})
        listed = self.install("--list-roles")
        for model in (CODEX_MODEL, CLAUDE_MODEL):
            with self.subTest(model=model):
                self.assertTrue(
                    any("main" in line and model in line and EFFORT in line
                        for line in listed.stdout.splitlines()),
                    listed.stdout,
                )
        self.assertEqual(path_snapshot(self.home), {})
        self.assertEqual(path_snapshot(self.state), {})

        self.install()
        self.assert_codex_settings()
        self.assert_claude_settings()
        self.assertFalse((self.home / ".codex").exists())
        self.assertFalse((self.home / ".claude").exists())
        self.assertFalse((self.claude_home / "CLAUDE.md").exists())
        for directory, pattern in ((self.codex_home, "*.toml"), (self.claude_home, "*.md")):
            self.assertEqual(len(list((directory / "agents").glob(pattern))), 14)
        rule = self.claude_rule.read_text(encoding="utf-8")
        for role in (self.claude_home / "agents").glob("*.md"):
            with self.subTest(role=role.stem):
                self.assertRegex(rule, rf"(?<![a-z0-9-]){role.stem}(?![a-z0-9-])")

        managed_settings = (self.codex_config, self.claude_settings, self.claude_rule)
        known_mtime = 1_650_000_000_000_000_000
        for path in managed_settings:
            os.utime(path, ns=(known_mtime, known_mtime))
        before = path_snapshot(self.home), path_snapshot(self.state)
        self.install()
        self.install("--check")
        self.assertEqual((path_snapshot(self.home), path_snapshot(self.state)), before)
        for path in managed_settings:
            self.assertEqual(path.stat().st_mtime_ns, known_mtime, f"Rewrote {path.name}")
        self.assertFalse(python_marker.exists(), "Stock installation invoked Python")

    def test_archify_hints_do_not_invoke_external_tools_or_require_them_to_install(self):
        def hints():
            rows = (line.split("\t") for line in self.install("--list-roles").stdout.splitlines())
            return {row[1]: row[5] for row in rows if row[1] in ("diagram_writer", "diagram-writer")}

        self.install()
        self.install("--check")
        names = {"diagram_writer", "diagram-writer"}
        absent = hints()
        self.assertEqual(set(absent), names)
        expected = "-" if shutil.which("node", path=self.env["PATH"]) else "node unavailable for bundled Archify"
        self.assertEqual(absent, dict.fromkeys(names, expected))
        skill = self.root / "external skill"
        self.env["ARCHIFY_HOME"] = str(skill)
        self.put(skill / "bin/archify.mjs", "throw Error('must not run')\n")
        trap = '#!/bin/sh\ntouch "$AGENTS_TEST_BLOCKED_NETWORK"\nexit 55\n'
        executable(self.commands / "node", trap)
        executable(self.commands / "archify", trap)
        self.assertEqual(hints(), dict.fromkeys(names, "-"))
        del self.env["ARCHIFY_HOME"]
        self.assertEqual(hints(), dict.fromkeys(names, "-"))

    def test_custom_skills_survive_install_update_and_rollback(self) -> None:
        guide = (ROOT / "docs/custom-skills.md").read_text(encoding="utf-8")
        example = guide.split("```markdown\n", 1)[1].split("```", 1)[0]
        self.assertIn("name: api-review\n", example)
        roots = [self.home / ".agents", self.claude_home]
        for root in roots:
            self.put(root / "skills/api-review/SKILL.md", example)
            self.put(root / "skills/api-review/references/checklist.md", "Local checks\n")

        def personal_files():
            return [path_snapshot(root / "skills/api-review") for root in roots]

        original = personal_files()
        self.install()
        self.assertEqual(personal_files(), original)
        self.put(roots[0] / "skills/api-review/references/checklist.md", "Extra caller check\n")
        edited = personal_files()
        self.install(release=self.upgrade)
        self.assertEqual(personal_files(), edited)
        self.install("--rollback", release=self.upgrade)
        self.assertEqual(personal_files(), edited)
        self.install("--rollback")
        self.assertEqual(personal_files(), edited)

    def test_custom_profile_changes_only_requested_settings_and_preserves_claude_md(self) -> None:
        config, settings = self.custom_settings()
        claude_md = self.claude_home / "CLAUDE.md"
        personal_rule = self.claude_home / "rules/personal.md"
        instructions = f"# Personal instructions\n\nKeep this content: {SECRET}\n"
        self.put(claude_md, instructions)
        self.put(personal_rule, "# Personal rule\n")
        before = path_snapshot(self.home), path_snapshot(self.state)
        self.install("--dry-run")
        self.install("--list-roles")
        self.assertEqual((path_snapshot(self.home), path_snapshot(self.state)), before)

        self.install()
        config.update(model=CODEX_MODEL, model_reasoning_effort=EFFORT)
        settings["model"] = CLAUDE_MODEL
        settings["modelSettings"][CLAUDE_MODEL]["effortLevel"] = EFFORT
        self.assertEqual(self.assert_codex_settings(), config)
        self.assertEqual(self.assert_claude_settings(), settings)
        self.assertIn("# Keep my personal settings.", self.codex_config.read_text(encoding="utf-8"))
        self.assertEqual(claude_md.read_bytes(), instructions.encode())
        self.assertEqual(personal_rule.read_bytes(), b"# Personal rule\n")
        self.assertTrue(SECRET not in self.claude_rule.read_text(encoding="utf-8"))
        applied = path_snapshot(self.home), path_snapshot(self.state)
        for name, (kind, contents, _) in applied[1].items():
            if kind == "file" and SECRET.encode() in contents:
                parent = (self.state / name).parent
                self.assertEqual(parent.name, "backup", f"Private settings persisted in {name}")
                self.assertEqual(parent.stat().st_mode & 0o077, 0, "Backup is not owner-only")
        self.install("--check")
        self.install()
        self.assertEqual((path_snapshot(self.home), path_snapshot(self.state)), applied)

    def test_first_same_release_opt_in_can_roll_back_to_plain(self) -> None:
        self.custom_settings()
        original_settings = (self.codex_config.read_bytes(), self.claude_settings.read_bytes())
        self.install(balanced=False)
        self.assertEqual((self.codex_config.read_bytes(), self.claude_settings.read_bytes()), original_settings)
        self.assertFalse(self.claude_rule.exists())
        plain_home, plain_heads = path_snapshot(self.home), self.heads.read_bytes()
        self.install("--check", success=False)
        self.install("--dry-run")
        self.assertEqual(path_snapshot(self.home), plain_home)
        self.assertEqual(self.heads.read_bytes(), plain_heads)

        self.install()
        self.assert_codex_settings()
        self.assert_claude_settings()
        self.assertNotEqual(self.heads.read_bytes(), plain_heads)
        applied = path_snapshot(self.home), path_snapshot(self.state)
        self.install("--rollback", "--dry-run")
        self.assertEqual((path_snapshot(self.home), path_snapshot(self.state)), applied)
        self.install("--rollback")
        self.assertEqual(path_snapshot(self.home), plain_home)
        self.assertEqual(self.heads.read_bytes(), plain_heads)
        self.install("--check", balanced=False)

    def test_both_target_rollback_keeps_client_already_using_balanced_preferences(self) -> None:
        self.put(self.codex_config, f'model = "{CODEX_MODEL}"\nmodel_reasoning_effort = "{EFFORT}"\n')
        self.install(balanced=False)
        plain_home, plain_heads = path_snapshot(self.home), self.heads.read_bytes()

        self.install()
        self.assert_codex_settings()
        self.assert_claude_settings()
        self.assertTrue(self.claude_rule.is_file())
        self.install("--rollback", balanced=False)
        self.assertEqual(self.heads.read_bytes(), plain_heads)
        self.assertEqual(path_snapshot(self.home), plain_home)
        self.install("--check", balanced=False)

    def test_plain_expansion_rollback_preserves_prior_balanced_client(self) -> None:
        self.install(target="codex")
        prior, heads = path_snapshot(self.home), self.heads.read_bytes()
        self.install(balanced=False)
        self.assertTrue(self.claude_home.is_dir())
        self.install("--rollback", balanced=False)
        self.assertEqual(path_snapshot(self.home), prior)
        self.assertEqual(self.heads.read_bytes(), heads)
        self.install("--check", target="codex")

    def test_partial_plain_repair_rollback_preserves_both_profiles(self) -> None:
        self.install()
        heads = self.heads.read_bytes()
        role = self.codex_home / "agents/architect.toml"
        role.unlink()
        before_repair = path_snapshot(self.home)
        self.install(balanced=False)
        self.assertTrue(role.is_file())
        self.install("--rollback", balanced=False)
        self.assertEqual(self.heads.read_bytes(), heads)
        self.assertEqual(path_snapshot(self.home), before_repair)
        self.install("--check", target="claude")

    def test_plain_version_upgrade_leaves_balanced_preferences_alone(self) -> None:
        self.install()
        self.put(self.codex_config, 'model = "user-selected"\n')
        self.put(self.claude_rule, "# Local edits to the delegation rule\n")
        self.claude_settings.unlink()
        before = path_snapshot(self.home)
        heads = self.heads.read_bytes()

        self.install(balanced=False, release=self.upgrade)
        self.install("--check", balanced=False, release=self.upgrade)
        self.assertNotEqual(self.heads.read_bytes(), heads)
        self.assertEqual(path_snapshot(self.home), before)
        self.install("--rollback", balanced=False, release=self.upgrade)
        self.assertEqual(self.heads.read_bytes(), heads)
        self.assertEqual(path_snapshot(self.home), before)

    def test_balanced_upgrade_updates_an_untouched_rule_after_a_plain_release(self) -> None:
        release, rule = self.release_with_changed_rule()
        self.install(target="claude")
        original = self.claude_rule.read_bytes()
        self.install(target="claude", balanced=False, release=self.upgrade)

        self.install(target="claude", release=release)
        self.assertEqual(self.claude_rule.read_bytes(), rule)
        self.install("--check", target="claude", release=release)
        self.install("--rollback", target="claude", release=release)
        self.assertEqual(self.claude_rule.read_bytes(), original)

    def test_balanced_upgrade_refuses_an_edited_rule_without_explicit_replacement(self) -> None:
        release, rule = self.release_with_changed_rule()
        self.install(target="claude")
        edited = self.claude_rule.read_bytes() + b"\nKeep my local delegation instructions.\n"
        self.claude_rule.write_bytes(edited)
        before = path_snapshot(self.home), path_snapshot(self.state)
        refusal = self.install(target="claude", release=release, success=False)
        self.assertIn(f"Claude delegation rule differs at {self.claude_rule}", refusal.stderr)
        self.assertEqual((path_snapshot(self.home), path_snapshot(self.state)), before)

        self.install("--replace", target="claude", release=release)
        self.assertEqual(self.claude_rule.read_bytes(), rule)
        self.install("--rollback", target="claude", release=release)
        self.assertEqual(self.claude_rule.read_bytes(), edited)

    def test_balanced_install_refuses_a_rule_it_has_never_written(self) -> None:
        release, _ = self.release_with_changed_rule()
        self.install(target="claude", balanced=False)
        with tarfile.open(self.release / "agent-crew.tar.gz") as bundle:
            original = bundle.extractfile("settings/claude-rules.md").read().decode()
        self.put(self.claude_rule, original)
        self.install(target="claude")
        before = path_snapshot(self.home), path_snapshot(self.state)

        refusal = self.install(target="claude", release=release, success=False)
        self.assertIn(f"Claude delegation rule differs at {self.claude_rule}", refusal.stderr)
        self.assertEqual((path_snapshot(self.home), path_snapshot(self.state)), before)

    def test_balanced_replaces_an_untouched_old_rule_and_plain_leaves_it(self) -> None:
        release, rule = self.release_with_changed_rule()
        self.install(release=self.predecessor())
        self.assertTrue(self.old_rule.is_file())
        self.assertFalse(self.claude_rule.exists())
        self.move_state()
        original = self.old_rule.read_bytes()

        self.install(balanced=False, release=self.upgrade)
        self.install("--check", balanced=False, release=self.upgrade)
        self.assertEqual(self.old_rule.read_bytes(), original)
        self.assertFalse(self.claude_rule.exists())

        before, heads = path_snapshot(self.home), self.heads.read_bytes()
        stale = self.install("--check", release=release, success=False)
        self.assertIn(str(self.old_rule), stale.stderr)
        preview = self.install("--dry-run", release=release).stdout.splitlines()
        self.assertIn(f"remove\t{self.old_rule}", preview)
        self.assertIn(f"install\t{self.claude_rule}", preview)
        self.assertEqual(path_snapshot(self.home), before)

        self.install(release=release)
        self.assertEqual(self.claude_rule.read_bytes(), rule)
        self.assertFalse(self.old_rule.exists())
        self.install("--check", release=release)
        applied = path_snapshot(self.home), path_snapshot(self.state)
        self.install(release=release)
        self.assertEqual((path_snapshot(self.home), path_snapshot(self.state)), applied)
        self.install("--rollback", release=release)
        self.assertEqual(path_snapshot(self.home), before)
        self.assertEqual(self.heads.read_bytes(), heads)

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

    def test_rolled_back_current_state_does_not_strand_an_old_installation(self) -> None:
        self.install(release=self.upgrade)
        self.install("--rollback", release=self.upgrade)
        self.assertEqual(self.heads.read_bytes(), b"")
        self.upgrade_past_inactive_state("agent-crew.inactive")

    def test_locks_only_current_state_does_not_strand_an_old_installation(self) -> None:
        self.put(self.codex_config, "[broken")
        self.use_python()
        self.install(release=self.upgrade, success=False)
        self.codex_config.unlink()
        self.assertEqual(set(path_snapshot(self.state / "agent-crew")), {"locks"})
        # Earlier directories that were set aside must survive.
        kept = [self.state / name for name in ("agent-crew.inactive", "agent-crew.inactive.1")]
        for directory in kept:
            self.put(directory / "backup", "Earlier private backup\n")
        before = [path_snapshot(directory) for directory in kept]
        self.upgrade_past_inactive_state("agent-crew.inactive.2")
        self.assertEqual([path_snapshot(directory) for directory in kept], before)

    def test_balanced_refuses_an_edited_or_unrecorded_old_rule(self) -> None:
        old = self.predecessor()
        for recorded in (True, False):
            with self.subTest(recorded=recorded):
                self.install(target="claude", balanced=recorded, release=old)
                self.move_state()
                personal = b"# Personal delegation notes\n"
                self.old_rule.parent.mkdir(exist_ok=True)
                self.old_rule.write_bytes(personal)
                before = path_snapshot(self.home), path_snapshot(self.state)
                refusal = self.install(target="claude", release=self.upgrade, success=False)
                self.assertIn(f"Claude delegation rule differs at {self.old_rule}", refusal.stderr)
                self.assertEqual((path_snapshot(self.home), path_snapshot(self.state)), before)

                self.install("--replace", target="claude", release=self.upgrade)
                self.assertFalse(self.old_rule.exists())
                self.install("--rollback", target="claude", release=self.upgrade)
                self.assertEqual(path_snapshot(self.home), before[0])
                shutil.rmtree(self.claude_home)
                shutil.rmtree(self.state / "agent-crew")

    def test_old_rule_that_returns_after_its_recorded_removal_is_a_conflict(self) -> None:
        self.install(target="claude", release=self.predecessor())
        self.move_state()
        original = self.old_rule.read_bytes()
        self.install(target="claude", release=self.upgrade)
        self.assertFalse(self.old_rule.exists())
        self.old_rule.write_bytes(original)
        before = path_snapshot(self.home), path_snapshot(self.state)
        refusal = self.install(target="claude", release=self.upgrade, success=False)
        self.assertIn(f"Claude delegation rule differs at {self.old_rule}", refusal.stderr)
        self.assertNotIn("history", refusal.stderr)
        self.assertEqual((path_snapshot(self.home), path_snapshot(self.state)), before)

        # A different rule there is a later edit, which rollback must not overwrite.
        self.old_rule.write_bytes(b"# Mine now\n")
        message = self.refused_rollback("--replace", "--target", "claude")
        self.assertIn(f"Preferences changed after installation: {self.old_rule}", message)
        self.old_rule.write_bytes(original)
        self.install("--replace", target="claude", release=self.upgrade)
        self.assertFalse(self.old_rule.exists())
        self.install("--check", target="claude", release=self.upgrade)

    def test_codex_only_does_not_access_unselected_claude_profile(self) -> None:
        self.env["CLAUDE_CONFIG_DIR"] = "unrelated relative Claude path"
        self.install(target="codex")
        self.install("--check", target="codex")
        self.assert_codex_settings()
        self.assertFalse(self.claude_home.exists())

    def test_claude_only_does_not_access_unselected_codex_profile(self) -> None:
        self.env["CODEX_HOME"] = "unrelated relative Codex path"
        self.install(target="claude")
        self.install("--check", target="claude")
        self.assert_claude_settings()
        self.assertTrue(self.claude_rule.is_file())
        self.assertFalse(self.codex_home.exists())
        self.assertFalse((self.home / ".agents").exists())

    def test_check_reports_each_balanced_destination_drift_without_writes(self) -> None:
        self.use_python()
        self.install()
        for path, old, new in (
            (self.codex_config, f'"{CODEX_MODEL}"'.encode(), b'"personal-model"'),
            (self.claude_settings, b'"high"', b'"medium"'),
            (self.claude_rule, b"", b"\n# Appended local instructions\n"),
        ):
            with self.subTest(path=path.name):
                original = path.read_bytes()
                drifted = original.replace(old, new, 1) if old else original + new
                self.assertNotEqual(drifted, original)
                path.write_bytes(drifted)
                try:
                    before = path_snapshot(self.home), path_snapshot(self.state)
                    result = self.install("--check", success=False)
                    self.assertIn(path.name, result.stdout + result.stderr)
                    self.assertEqual((path_snapshot(self.home), path_snapshot(self.state)), before)
                finally:
                    path.write_bytes(original)
        self.install("--check")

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

    def test_rollback_refuses_later_edits_even_with_replace(self) -> None:
        self.custom_settings()
        for base in (self.home / ".agents", self.claude_home):
            self.put(base / "skills/local/SKILL.md", "Keep this local skill\n")
        self.install(balanced=False)
        plain_home = path_snapshot(self.home)
        self.install()
        for path, suffix in (
            (self.codex_config, f"\n# {SECRET}\n".encode()),
            (self.claude_settings, b"\n "),
            (self.claude_rule, b"\n# Appended local instructions\n"),
        ):
            with self.subTest(path=path.name):
                original = path.read_bytes()
                path.write_bytes(original + suffix)
                try:
                    backup = self.preference_backup(path)
                    for args in ((), ("--replace",)):
                        message = self.refused_rollback(*args)
                        self.assertIn(str(path), message)
                        if path == self.claude_rule:
                            self.assertFalse(backup.exists())
                            self.assertIn("no prior file was saved", message.lower())
                            self.assertNotIn(str(backup), message)
                        else:
                            self.assertEqual(backup.read_bytes(), plain_home[str(path.relative_to(self.home))][1])
                            self.assertIn("pre-install backup", message.lower())
                            self.assertIn(str(backup), message)
                        for step in ("separate copy", "undo only", "installed state", "retry", "reapply"):
                            self.assertIn(step, message.lower())
                finally:
                    path.write_bytes(original)
        self.install("--rollback")
        self.assertEqual(path_snapshot(self.home), plain_home)

    def test_rollback_cannot_recommend_or_use_an_invalid_preference_backup(self) -> None:
        self.custom_settings()
        self.put(self.claude_rule, f"Personal rule {SECRET}\n")
        before = path_snapshot(self.home)
        self.install("--replace")
        path = self.claude_rule
        installed = path.read_bytes()
        backup = self.preference_backup(path)
        saved = backup.read_bytes()
        for problem in ("missing", "damaged"):
            if problem == "missing":
                backup.unlink()
            else:
                backup.write_bytes(b"damaged")
            for suffix in (b"\nEdited\n", b""):
                with self.subTest(problem=problem, edited=bool(suffix)):
                    path.write_bytes(installed + suffix)
                    message = self.refused_rollback("--replace")
                    self.assertIn(str(path), message)
                    self.assertIn(str(backup), message)
                    self.assertIn("cannot verify", message.lower())
                    self.assertNotIn("undo only", message.lower())
        backup.write_bytes(saved)
        self.install("--rollback")
        self.assertEqual(path_snapshot(self.home), before)

    def test_malformed_settings_fail_without_partial_install_or_private_values_in_output(self) -> None:
        self.custom_settings()
        for path, malformed in (
            (self.codex_config, f'model = "broken\n# {SECRET}\n'),
            (self.claude_settings, f'{{"private": "{SECRET}", '),
            (self.claude_settings, f'{{"env": {{"SECRET": "{SECRET}"}}, "modelSettings": []}}'),
        ):
            with self.subTest(path=path.name, malformed_type=malformed[:10]):
                original = path.read_bytes()
                self.put(path, malformed)
                try:
                    before = path_snapshot(self.home)
                    self.install(success=False)
                    self.assertEqual(path_snapshot(self.home), before)
                    self.assertFalse(self.heads.exists())
                finally:
                    path.write_bytes(original)
        self.install()
        self.install("--check")

    def test_symlinked_settings_and_rule_paths_fail_without_partial_install(self) -> None:
        self.custom_settings()
        targets = (self.codex_config, self.claude_settings, self.claude_rule, self.claude_rule.parent)
        for path in targets:
            with self.subTest(path=path.name):
                source = self.root / "outside profile"
                original = path.is_file()
                if original:
                    path.rename(source)
                elif path == self.claude_rule.parent:
                    source.mkdir()
                else:
                    path.parent.mkdir(exist_ok=True)
                    self.put(source, "Outside the profile\n")
                outside = path_snapshot(source) if source.is_dir() else source.read_bytes()
                path.symlink_to(source, target_is_directory=source.is_dir())
                try:
                    before = path_snapshot(self.home)
                    self.install("--replace", success=False)
                    self.assertEqual(path_snapshot(self.home), before)
                    after = path_snapshot(source) if source.is_dir() else source.read_bytes()
                    self.assertEqual(after, outside)
                    self.assertFalse(self.heads.exists())
                finally:
                    path.unlink()
                    if original:
                        source.rename(path)
                    elif source.is_dir():
                        source.rmdir()
                    else:
                        source.unlink()
                        path.parent.rmdir()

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

    def test_commit_failure_restores_plain_profile_and_allows_retry(self) -> None:
        self.custom_settings()
        self.install(balanced=False)
        before = path_snapshot(self.home), self.heads.read_bytes()
        marker = self.intercept_head_publication(pause=False)
        self.install(success=False)
        self.assertTrue(marker.is_file(), "Installer did not exercise the injected commit failure")
        self.assertEqual((path_snapshot(self.home), self.heads.read_bytes()), before)
        self.install("--check", balanced=False)
        self.install()
        self.install("--check")

    def test_hard_stop_before_commit_can_recover_to_plain_profile(self) -> None:
        self.custom_settings()
        self.install(balanced=False)
        before = path_snapshot(self.home), self.heads.read_bytes()
        marker = self.intercept_head_publication(pause=True)
        with subprocess.Popen(
            self.command(), cwd=self.root, env=self.env, start_new_session=True,
            stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True,
        ) as process:
            try:
                deadline = time.monotonic() + 20
                while not marker.exists() and process.poll() is None and time.monotonic() < deadline:
                    time.sleep(0.02)
                self.assertTrue(marker.is_file(), "Installer did not reach the commit boundary")
                self.assert_codex_settings()
                self.assert_claude_settings()
                self.assertTrue(self.claude_rule.is_file())
                self.assertEqual(self.heads.read_bytes(), before[1])
            finally:
                kill_group(process)
                stdout, stderr = process.communicate(timeout=5)
        self.assertTrue(SECRET not in stdout + stderr, "Installer printed a private settings value")
        self.install(balanced=False)
        self.assertEqual((path_snapshot(self.home), self.heads.read_bytes()), before)
        self.install("--check", balanced=False)
        self.install()
        self.install("--check")
