"""Exercise the standalone doctor's file checks in disposable client profiles."""

import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest

from test_installer import SH, SYSTEM_PATH, executable, path_snapshot
from tools import build


PRIVATE = "private-value-should-never-appear"


class DoctorProfiles(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.files = build.payload()
        cls.script, cls.bundle = build.render("v1.0.0", cls.files)

    def setUp(self):
        work = tempfile.TemporaryDirectory(prefix="doctor profiles ")
        self.addCleanup(work.cleanup)
        self.home = Path(work.name).resolve()
        self.codex = self.home / "custom codex"
        self.claude = self.home / "custom claude"
        self.skills = self.home / ".agents/skills"
        self.config = self.codex / "config.toml"
        self.settings = self.claude / "settings.json"
        self.rule = self.claude / "rules/belevtsev-agents.md"
        self.installer = self.home / "install.sh"
        self.installer.write_bytes(self.script)
        self.env = {
            "HOME": str(self.home), "CODEX_HOME": str(self.codex),
            "CLAUDE_CONFIG_DIR": str(self.claude),
            "PATH": f"{self.home}:{Path(sys.executable).parent}:{SYSTEM_PATH}",
        }
        for name in ("codex", "claude", "curl", "gh", "acli", "jbcontext", "node"):
            executable(self.home / name, '#!/bin/sh\ntouch "$HOME/ran-command"\nexit 47\n')
        for file, data in self.files.items():
            if file.startswith(("codex/agents/", "claude/agents/")) or file.endswith("/SKILL.md"):
                client, relative = file.split("/", 1)
                root = self.claude if client == "claude" else self.codex
                if file.startswith("codex/skills/"):
                    root = self.skills.parent
                path = root / relative
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_bytes(data)
        self.config.write_bytes(self.files["settings/codex.toml"])
        self.settings.write_bytes(self.files["settings/claude.json"])
        self.rule.parent.mkdir()
        self.rule.write_bytes(self.files["settings/claude-rules.md"])

    def doctor(self, target, *findings, balanced=False):
        args = [SH, self.installer, "--doctor", "--target", target]
        if balanced:
            args.append("--balanced")
        result = subprocess.run(args, cwd=self.home, env=self.env, capture_output=True,
                                text=True, timeout=10)
        output = result.stdout + result.stderr
        self.assertNotIn(PRIVATE, output)
        self.assertNotIn(str(self.home), output)
        self.assertNotIn("Traceback", output)
        self.assertFalse((self.home / "ran-command").exists())
        missing = [finding for finding in findings if finding not in output]
        self.assertFalse(missing, output)
        issue = any(item.startswith(("WARN ", "ERROR ")) for item in findings)
        self.assertEqual(result.returncode, int(issue), output)
        return output

    def test_balanced_and_legacy_locations(self):
        self.skills.rename(self.codex / "skills")
        (self.codex / "agents/context_explorer.toml").rename(
            self.codex / "agents/context-explorer.toml")
        before = path_snapshot(self.home)
        output = self.doctor("both", "PASS [codex] MAIN_SETTINGS", "PASS [claude] MAIN_SETTINGS",
                             "PASS [codex] ROLES", "PASS [claude] ROLES",
                             "PASS [codex] SKILLS", "PASS [claude] SKILLS", balanced=True)
        self.assertEqual(output.count("14 role assignments match."), 2)
        self.assertEqual(output.count("6 skill entry points found."), 2)
        # The README passes the whole script to sh -c. Linux allows 128 KiB for one argument.
        self.assertLess(len(self.script), 128 * 1024)
        self.assertEqual(before, path_snapshot(self.home))

    def test_legacy_role_requires_legacy_skills_and_no_canonical_file(self):
        current = self.codex / "agents/context_explorer.toml"
        legacy = current.with_name("context-explorer.toml")
        current.rename(legacy)
        with self.subTest(location="current"):
            self.doctor("codex", "WARN [codex] ROLE_MISSING - context_explorer")
        self.skills.rename(self.codex / "skills")
        self.doctor("codex", "PASS [codex] ROLES")
        with self.subTest(link=True):  # The installer never adopts a linked legacy role.
            legacy.rename(self.home / "linked.toml")
            legacy.symlink_to(self.home / "linked.toml")
            output = self.doctor("codex", "WARN [codex] ROLE_MISSING - context_explorer")
            self.assertNotIn("PASS [codex] ROLES", output)
            (self.home / "linked.toml").replace(legacy)
        shutil.copyfile(legacy, current)
        self.doctor("codex", "ERROR [codex] ROLE_DUPLICATE - context_explorer")
        legacy.write_text(f'name = "{PRIVATE}"')
        self.doctor("codex", "PASS [codex] ROLES")

    def test_occupied_second_skill_root_blocks_a_clean_report_until_removed(self):
        other = self.codex / "skills/clarify"
        other.parent.mkdir()
        for entry in ("empty", "file", "dangling"):
            with self.subTest(entry=entry):
                if entry == "empty":
                    other.mkdir()
                elif entry == "file":
                    other.write_text(PRIVATE)
                else:
                    other.symlink_to(self.home / PRIVATE)
                try:
                    result = self.doctor("codex", "ERROR [codex] SKILL_ROOTS")
                    self.assertNotIn("PASS [codex] SKILLS", result)
                finally:
                    other.rmdir() if entry == "empty" else other.unlink()
        self.doctor("codex", "PASS [codex] SKILLS")

    def test_mixed_case_second_root_matches_installer_on_this_filesystem(self):
        archive = self.home / "agents.tar.gz"
        archive.write_bytes(self.bundle)
        legacy = self.codex / "skills"
        # Exercise both directions. Ask the fixture volume, not the OS name.
        for other in (legacy, self.skills):
            if other == self.skills:
                self.skills.rename(legacy)
            alias = other / "Clarify"
            alias.mkdir(parents=True)
            conflict = (other / "clarify").exists()
            with self.subTest(other=other.name, legacy=other == legacy, conflict=conflict):
                before = path_snapshot(self.home)
                preview = subprocess.run(
                    [SH, self.installer, "--target", "codex", "--bundle", archive, "--dry-run"],
                    cwd=self.home, env=self.env, capture_output=True, text=True, timeout=30,
                )
                self.assertEqual(preview.returncode, int(conflict), preview.stderr)
                self.assertEqual("duplicate discovery roots" in preview.stderr, conflict)
                expected = "ERROR [codex] SKILL_ROOTS" if conflict else "PASS [codex] SKILLS"
                output = self.doctor("codex", expected)
                self.assertEqual("PASS [codex] SKILLS" in output, not conflict)
                self.assertEqual(before, path_snapshot(self.home))
            alias.rmdir()
            if other == legacy:
                other.rmdir()
            self.doctor("codex", "PASS [codex] SKILLS")

    def test_mixed_case_file_and_dangling_link_count_only_when_the_slot_resolves(self):
        alias = self.codex / "skills/CLARIFY"
        alias.parent.mkdir()
        for link in (False, True):
            with self.subTest(link=link):
                if link:
                    alias.symlink_to(self.home / PRIVATE)
                else:
                    alias.write_text(PRIVATE)
                try:
                    before = path_snapshot(self.home)
                    conflict = os.path.lexists(alias.with_name("clarify"))
                    if conflict:
                        expected = "ERROR [codex] SKILL_ROOTS"
                    else:
                        expected = "PASS [codex] SKILLS"  # A dangling link declares nothing.
                    output = self.doctor("codex", expected)
                    self.assertEqual("SKILL_ROOTS" in output, conflict)
                    self.assertEqual(before, path_snapshot(self.home))
                finally:
                    alias.unlink()

    def test_ordinary_yaml_in_a_managed_role_reports_the_changed_field(self):
        role = self.claude / "agents/coder.md"
        text = role.read_text()
        model = next(line for line in text.splitlines() if line.startswith("model:"))
        role.write_text(text.replace(model, "model: opus[1m]\nskills:\n- private", 1))
        output = self.doctor("claude", "WARN [claude] ROLE_MODEL - coder")
        self.assertNotIn("ROLE_INVALID", output)

    def test_equal_overrides_and_empty_settings_are_not_findings(self):
        model = json.loads(self.settings.read_text())["model"]
        codex = next(line for line in self.config.read_text().splitlines() if line.startswith("model ="))
        self.env["ANTHROPIC_MODEL"] = model
        self.config.write_text(f"profile = 'active'\n{self.config.read_text()}\n[profiles.active]\n{codex}\n")
        self.doctor("both", "PASS [codex] MAIN_SETTINGS", "PASS [claude] MAIN_SETTINGS", balanced=True)
        self.settings.write_text("")
        self.doctor("claude", "INFO [claude] MAIN_SETTINGS")
        self.settings.write_text("\n")  # The installer cannot merge this one.
        self.doctor("claude", "ERROR [claude] MAIN_SETTINGS")
        self.settings.write_text('{"env": {"CLAUDE_CODE_EFFORT_LEVEL": 3}}')
        self.assertNotIn("Cannot", self.doctor("claude", "WARN [claude] MODEL_OVERRIDE"))

    @unittest.skipUnless(hasattr(os, "O_PATH") and os.geteuid(), "needs O_PATH and a regular user")
    def test_searchable_parent_directory_need_not_be_listable(self):
        self.home.chmod(0o311)
        try:
            self.doctor("both", "PASS [codex] ROLES", "PASS [claude] ROLES", balanced=True)
        finally:
            self.home.chmod(0o700)

    def test_main_settings_optional_unless_balanced(self):
        self.config.unlink()
        self.settings.unlink()
        for balanced, level in ((False, "INFO"), (True, "WARN")):
            with self.subTest(balanced=balanced):
                self.doctor("both", f"{level} [codex] MAIN_SETTINGS",
                            f"{level} [claude] MAIN_SETTINGS", balanced=balanced)

    def test_empty_install(self):
        for root in (self.codex, self.claude, self.skills):
            shutil.rmtree(root)
        before = path_snapshot(self.home)
        self.doctor("both", "WARN [codex] ROLE_MISSING", "WARN [claude] ROLE_MISSING",
                    "WARN [codex] SKILL_MISSING", "WARN [claude] SKILL_MISSING")
        self.assertEqual(before, path_snapshot(self.home))

    def test_balanced_claude_rule(self):
        for state, level in (("installed", "PASS"), ("changed", "WARN"),
                             ("missing", "WARN"), ("symlink", "ERROR")):
            with self.subTest(state=state):
                if state == "changed":
                    self.rule.write_text(PRIVATE)
                    self.doctor("claude", "PASS [claude] MAIN_SETTINGS")
                elif state == "missing":
                    self.rule.unlink()
                elif state == "symlink":
                    self.rule.symlink_to(self.settings)
                self.doctor("claude", f"{level} [claude] CLAUDE_RULE", balanced=True)

    def test_codex_parses_native_settings_and_ignores_comments_and_inactive_profiles(self):
        self.config.write_text(self.config.read_text() + f"""
# experimental_use_rmcp_client = false
[profiles.other]
model = "{PRIVATE}"
[profiles.other.features]
multi_agent = true
""")
        self.doctor("codex", "PASS [codex] MAIN_SETTINGS")

    def test_codex_active_profile_and_legacy_keys(self):
        self.config.write_text(f"""
model = "{PRIVATE}"
model_reasoning_effort = 'low'
experimental_use_rmcp_client = false
profile = 'active'
features.multi_agent = true
[agents]
enabled = false
[profiles.active]
model = "{PRIVATE}"
""")
        result = self.doctor("codex", "WARN [codex] MAIN_MODEL", "WARN [codex] MAIN_EFFORT",
                             "WARN [codex] MODEL_OVERRIDE", "WARN [codex] AGENTS_DISABLED",
                             "WARN [codex] LEGACY_SETTING", balanced=True)
        self.assertIn("experimental_use_rmcp_client", result)
        self.assertIn("features.multi_agent", result)

    def test_claude_model_effort_and_overrides(self):
        self.env["CLAUDE_CODE_EFFORT_LEVEL"] = PRIVATE
        self.settings.write_text(json.dumps({
            "model": PRIVATE,
            "modelSettings": {PRIVATE: {"effortLevel": "low"}},
            "env": {"ANTHROPIC_MODEL": PRIVATE, "CLAUDE_CODE_SUBAGENT_MODEL": PRIVATE},
        }))
        self.doctor("claude", "INFO [claude] MAIN_MODEL", "INFO [claude] MAIN_EFFORT",
                    "WARN [claude] MODEL_OVERRIDE")
        result = self.doctor("claude", "WARN [claude] MAIN_MODEL", "WARN [claude] MAIN_EFFORT",
                             "WARN [claude] MODEL_OVERRIDE", balanced=True)
        for key in ("CLAUDE_CODE_EFFORT_LEVEL", "ANTHROPIC_MODEL", "CLAUDE_CODE_SUBAGENT_MODEL"):
            self.assertIn(key, result)

    def test_custom_main_model_is_fine_without_balanced(self):
        self.config.write_text(f'model = "{PRIVATE}"\nmodel_reasoning_effort = "low"\n')
        self.settings.write_text(json.dumps({"model": PRIVATE, "effortLevel": "low"}))
        self.doctor("both", "INFO [codex] MAIN_MODEL", "INFO [claude] MAIN_MODEL")
        self.config.write_text(f'profile = "work"\n[profiles.work]\nmodel = "{PRIVATE}"\n')
        self.settings.write_text("{}")
        self.env["ANTHROPIC_MODEL"] = PRIVATE
        self.doctor("both", "INFO [codex] MODEL_OVERRIDE", "INFO [claude] MODEL_OVERRIDE")
        self.doctor("both", "WARN [codex] MODEL_OVERRIDE", "WARN [claude] MODEL_OVERRIDE", balanced=True)
        self.env["CLAUDE_CODE_SUBAGENT_MODEL"] = PRIVATE  # Changes every role, so it always counts.
        self.doctor("claude", "WARN [claude] MODEL_OVERRIDE")

    def test_huge_linked_tree_is_reported_as_unchecked(self):
        tree = self.home / "tree"
        tree.mkdir()
        for number in range(20001):
            (tree / str(number)).touch()
        (self.claude / "agents/tree").symlink_to(tree)
        self.assertNotIn("PASS [claude] ROLES", self.doctor("claude", "ERROR [claude] SCAN_INCOMPLETE"))

    def test_environment_and_claude_effort_fallback(self):
        self.env["CODEX_MODEL"] = PRIVATE  # Codex reads no such variable.
        self.env["CLAUDE_CODE_SUBAGENT_MODEL"] = PRIVATE
        self.settings.write_text(json.dumps({"model": "claude-sonnet-5-6", "effortLevel": "low"}))
        output = self.doctor("both", "PASS [codex] MAIN_SETTINGS", "WARN [claude] MODEL_OVERRIDE",
                             "WARN [claude] MAIN_EFFORT", "CLAUDE_CODE_SUBAGENT_MODEL", balanced=True)
        self.assertNotIn("CODEX_MODEL", output)

    def test_empty_environment_values_do_not_abort_other_checks(self):
        self.env.update(CLAUDE_CODE_EFFORT_LEVEL="", ANTHROPIC_MODEL=" ")
        self.doctor("both", "PASS [codex] ROLES", "PASS [claude] ROLES")

    def test_malformed_and_ambiguous_settings(self):
        self.config.write_text(f'model = "{PRIVATE}"\nmodel = 1')
        for invalid in (f'{{"model":"{PRIVATE}","model":"other"}}', '{"env":[]}',
                        '{"modelSettings":false}', '{"bad":NaN}', 'null', '{'):
            with self.subTest(invalid=invalid):
                self.settings.write_text(invalid)
                self.doctor("both", "ERROR [codex] MAIN_SETTINGS", "ERROR [claude] MAIN_SETTINGS",
                            "PASS [codex] ROLES", "PASS [claude] ROLES")

    def test_mcp_distinguishes_disabled_missing_and_unverified(self):
        self.config.write_text(self.config.read_text() + f"""
[mcp_servers.{PRIVATE}]
url = "https://invalid.example/{PRIVATE}"
bearer_token_env_var = "TEST_MCP_TOKEN"
[mcp_servers.off]
enabled = false
bearer_token_env_var = "UNSET"
""")
        (self.claude / ".claude.json").write_text(json.dumps({
            "mcpServers": {PRIVATE: {"command": PRIVATE}},
        }))
        (self.home / ".claude.json").write_text("{")  # Different profile.
        with self.subTest(token=False):
            self.doctor("both", "WARN [codex] MCP_TOKEN", "INFO [codex] MCP_DISABLED",
                        "INFO [claude] MCP_CONFIG")
        self.env["TEST_MCP_TOKEN"] = PRIVATE
        self.doctor("codex", "INFO [codex] MCP_CONFIG", "INFO [codex] MCP_DISABLED")

    def test_mcp_default_claude_profile_and_broken_inputs(self):
        self.claude.rename(self.home / ".claude")
        del self.env["CLAUDE_CONFIG_DIR"]
        (self.home / ".claude.json").write_text('{"mcpServers": []}')
        self.config.write_text("mcp_servers = false")
        self.doctor("both", "ERROR [codex] MCP_CONFIG", "ERROR [claude] MCP_CONFIG")

    def test_only_enabled_claude_user_sse_transport_is_deprecated(self):
        self.claude.rename(self.home / ".claude")
        del self.env["CLAUDE_CONFIG_DIR"]
        server = {"type": "sse", "url": "https://invalid.example/" + PRIVATE}
        for enabled in (False, True):
            with self.subTest(enabled=enabled):
                (self.home / ".claude.json").write_text(json.dumps({
                    "mcpServers": {PRIVATE: dict(server, enabled=enabled)},
                }))
                (self.home / ".mcp.json").write_text("{")
                if enabled:
                    self.doctor("claude", "WARN [claude] LEGACY_SETTING", "SSE")
                else:
                    self.doctor("claude", "INFO [claude] MCP_DISABLED")

    def test_each_specialist_uses_its_own_assignment(self):
        for path in (self.codex / "agents/lookup.toml", self.claude / "agents/lookup.md"):
            if path.suffix == ".toml":
                path.write_text(f"name = 'lookup'\nmodel = '{PRIVATE}'\nmodel_reasoning_effort = 'high'")
            else:
                path.write_text(f"---\nname: 'lookup'\nmodel: {PRIVATE}\neffort: high\n---\nmodel: other")
        self.doctor("both", "WARN [codex] ROLE_MODEL - lookup", "WARN [codex] ROLE_EFFORT - lookup",
                    "WARN [claude] ROLE_MODEL - lookup", "WARN [claude] ROLE_EFFORT - lookup")

    def test_invalid_definitions_and_missing_entries(self):
        (self.codex / "agents/github.toml").write_text(f'name = "github"\nmodel = {PRIVATE}')
        (self.claude / "agents/jira.md").write_text(
            f"---\nname: jira\nmodel: '{PRIVATE}'\nmodel: other\n---\n")
        (self.skills / "clarify/SKILL.md").unlink()
        (self.claude / "skills/team-audit/SKILL.md").write_text("---\nname: wrong\n---\n")
        self.doctor("both", "ERROR [codex] ROLE_INVALID - github", "ERROR [claude] ROLE_INVALID - jira",
                    "WARN [codex] SKILL_MISSING - clarify", "ERROR [claude] SKILL_INVALID - team-audit")

    def test_duplicate_declarations_and_split_roots(self):
        (self.codex / f"agents/{PRIVATE}.toml").write_text("'name' = 'coder'")
        nested = self.claude / "agents/subdir"
        nested.mkdir()
        (nested / f"{PRIVATE}.md").write_text('---\n"name": "coder-pro" # quoted\n---\n')
        (self.codex / "skills").mkdir()
        (self.skills / "archify").rename(self.codex / "skills/archify")
        extra = self.skills / PRIVATE
        extra.mkdir()
        (extra / "SKILL.md").write_text("---\nname: 'coding-team'\n---\n")
        self.doctor("both", "ERROR [codex] ROLE_DUPLICATE - coder",
                    "ERROR [claude] ROLE_DUPLICATE - coder-pro",
                    "ERROR [codex] SKILL_DUPLICATE - coding-team", "ERROR [codex] SKILL_ROOTS")

    def test_refuses_symlinks_and_special_files(self):
        self.config.unlink()
        os.mkfifo(self.config)
        role = self.claude / "agents/coder.md"
        role.rename(self.home / PRIVATE)
        role.symlink_to(self.home / PRIVATE)
        self.skills.rename(self.home / "external")
        self.skills.symlink_to(self.home / "external")
        output = self.doctor("both", "ERROR [codex] MAIN_SETTINGS", "ERROR [claude] ROLE_INVALID - coder",
                             "ERROR [codex] SCAN_INCOMPLETE")
        self.assertIn("symbolic links", output)
        self.assertNotIn("SKILL_MISSING", output)  # Nobody looked behind the link.

    def test_links_to_personal_definitions_are_read_by_name(self):
        external = self.home / "dotfiles"
        (external / "roles/deep").mkdir(parents=True)
        (external / "skill").mkdir()
        (external / "roles/loop").symlink_to(external / "roles")
        (external / "roles/profile").symlink_to(self.claude)  # Reaches the managed roles again.
        role, deep, skill = external / "mine.md", external / "roles/deep/mine.md", external / "skill/SKILL.md"
        (self.claude / f"agents/{PRIVATE}.md").symlink_to(role)
        (self.claude / f"agents/{PRIVATE}").symlink_to(external / "roles")
        (self.claude / f"skills/{PRIVATE}").symlink_to(external / "skill")
        (self.claude / "skills/dangling").symlink_to(self.home / PRIVATE)
        (self.claude / "skills/plain-file").symlink_to(self.settings)
        files = (role, deep, skill)

        def write(**names):
            for path in files:
                path.write_text(f"---\nname: {names.get(path.parent.name, 'harmless')}\n---\n{PRIVATE}")

        write()
        before = path_snapshot(self.home)
        self.doctor("claude", "PASS [claude] ROLES", "PASS [claude] SKILLS")
        self.assertEqual(before, path_snapshot(self.home))
        write(dotfiles="coder")
        self.doctor("claude", "ERROR [claude] ROLE_DUPLICATE - coder is", "PASS [claude] SKILLS")
        write(deep="debugger")
        self.doctor("claude", "ERROR [claude] ROLE_DUPLICATE - debugger is", "PASS [claude] SKILLS")
        write(skill="clarify")
        self.doctor("claude", "ERROR [claude] SKILL_DUPLICATE - clarify is", "PASS [claude] ROLES")

    def test_unreadable_aliases_prevent_clean_discovery(self):
        nested = self.claude / "agents/nested"
        nested.mkdir()
        for client, kind, alias, target in (
            ("codex", "ROLES", self.codex / f"agents/{PRIVATE}.toml", "coder.toml"),
            ("claude", "ROLES", nested / f"{PRIVATE}.md", "../coder.md"),
            ("codex", "SKILLS", self.skills / PRIVATE, "coding-team"),
            ("claude", "SKILLS", self.claude / "skills" / PRIVATE, "clarify"),
            ("codex", "ROLES", self.codex / f"agents/{PRIVATE}.toml", None),
        ):
            with self.subTest(client=client, kind=kind, target=target):
                if target is None:
                    os.mkfifo(alias)
                else:
                    alias.symlink_to(target)
                try:
                    code = "SCAN_INCOMPLETE" if target is None else kind[:-1] + "_DUPLICATE"
                    result = self.doctor(client, f"ERROR [{client}] {code}")
                    self.assertNotIn(f"PASS [{client}] {kind}", result)
                finally:
                    alias.unlink()

    def test_rich_unmanaged_metadata_does_not_hide_duplicate_names(self):
        extra = self.claude / f"agents/{PRIVATE}.md"
        metadata = "description: |\n  My personal agent\nmodel: 'provider:custom'\n"
        extra.write_text(f"---\nname: other\n{metadata}---\n")
        (self.claude / "agents/README.md").write_text("A private note")
        (self.claude / "agents/notes.md").write_text("---\nA rule, then text without a closing line")
        self.doctor("claude", "PASS [claude] ROLES")
        extra.write_text(f"---\nname: coder\n{metadata}---\n")
        self.doctor("claude", "ERROR [claude] ROLE_DUPLICATE - coder")
