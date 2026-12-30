"""Hold the other half of the opt-in profile tests, split so that CI parts take equal time."""

from __future__ import annotations

import os
import subprocess
import time

from balanced_fixture import CLAUDE_MODEL, CODEX_MODEL, EFFORT, SECRET, BalancedFixture
from test_installer import executable, kill_group, path_snapshot


class BalancedInstallerMoreTests(BalancedFixture):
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

    def test_claude_only_does_not_access_unselected_codex_profile(self) -> None:
        self.env["CODEX_HOME"] = "unrelated relative Codex path"
        self.install(target="claude")
        self.install("--check", target="claude")
        self.assert_claude_settings()
        self.assertTrue(self.claude_rule.is_file())
        self.assertFalse(self.codex_home.exists())
        self.assertFalse((self.home / ".agents").exists())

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
