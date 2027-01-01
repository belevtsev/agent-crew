"""Exercise multi-client build emission, installer lifecycle, and doctor checks."""

from __future__ import annotations

import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

import yaml

ROOT = Path(__file__).resolve().parents[1]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))

from tools import build

NEW_CLIENTS = ("gemini", "cursor", "antigravity")
ALL_CLIENTS = ("codex", "claude", "gemini", "cursor", "antigravity")
SYSTEM_PATH = "/usr/bin:/bin:/usr/sbin:/sbin"


def parse_frontmatter(text: str) -> tuple[dict, str]:
    assert text.startswith("---\n"), "expected YAML frontmatter"
    raw, body = text[4:].split("\n---\n", 1)
    return yaml.safe_load(raw), body


class MultiClientBuildTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.files = build.payload("balanced")
        cls.catalog = build.roles()

    def test_all_five_clients_emit_fourteen_roles_and_skill_tree(self) -> None:
        self.assertEqual(tuple(build.PLATFORMS), ALL_CLIENTS)
        for client in ALL_CLIENTS:
            ext = build.role_ext(client)
            agents = [p for p in self.files if p.startswith(f"{client}/agents/") and p.endswith(ext)]
            self.assertEqual(len(agents), 14, client)
            self.assertIn(f"{client}/skills/agent-crew/SKILL.md", self.files)
            self.assertIn(f"{client}/skills/agent-crew/references/roles.tsv", self.files)
            self.assertIn(f"{client}/skills/agent-crew/archify/runtime.tar.gz", self.files)
            self.assertEqual(
                build.digest(self.files[f"{client}/skills/agent-crew/archify/runtime.tar.gz"]),
                build.ARCHIFY_SHA256,
            )

    def test_gemini_agent_frontmatter_and_tool_isolation(self) -> None:
        settings = build.platform("gemini")
        for role, spec in self.catalog.items():
            name = build.native("gemini", role)
            meta, body = parse_frontmatter(self.files[f"gemini/agents/{name}.md"].decode())
            self.assertEqual(meta["name"], name)
            self.assertEqual(meta["description"], spec["description"])
            self.assertEqual(meta["kind"], "local")
            self.assertEqual(meta["model"], settings["assignments"][role][0])
            self.assertNotIn("effort", meta)
            self.assertEqual(meta["tools"], settings["tools"][spec["capability"]])
            if spec["capability"] in {"inspect", "draft"}:
                self.assertNotIn("run_shell_command", meta["tools"])
                self.assertNotIn("write_file", meta["tools"])
                self.assertNotIn("replace", meta["tools"])
            if spec["capability"] == "execute":
                self.assertIn("run_shell_command", meta["tools"])
                self.assertNotIn("write_file", meta["tools"])
            self.assertTrue(body.strip())

    def test_cursor_agent_frontmatter_and_readonly_boundaries(self) -> None:
        settings = build.platform("cursor")
        for role, spec in self.catalog.items():
            name = build.native("cursor", role)
            meta, body = parse_frontmatter(self.files[f"cursor/agents/{name}.md"].decode())
            self.assertEqual(meta["name"], name)
            self.assertEqual(meta["description"], spec["description"])
            self.assertEqual(meta["model"], settings["assignments"][role][0])
            self.assertIn(meta["model"], {"inherit", "fast"})
            self.assertIs(meta["readonly"], spec["capability"] in {"inspect", "draft"})
            self.assertIs(meta["is_background"], False)
            self.assertNotIn("effort", meta)
            self.assertNotIn("tools", meta)
            self.assertTrue(body.strip())

    def test_antigravity_agent_frontmatter_tiers_and_policies(self) -> None:
        settings = build.platform("antigravity")
        for role, spec in self.catalog.items():
            name = build.native("antigravity", role)
            meta, body = parse_frontmatter(self.files[f"antigravity/agents/{name}.md"].decode())
            self.assertEqual(meta["name"], name)
            self.assertEqual(meta["description"], spec["description"])
            self.assertIs(meta["subagent"], True)
            self.assertIs(meta["mainAgent"], False)
            self.assertIn(meta["model"], {"pro", "flash"})
            self.assertEqual(meta["model"], settings["assignments"][role][0])
            self.assertEqual(meta["tools"], settings["tools"][spec["capability"]])
            expected_policy = "off" if spec["capability"] == "draft" else "sandbox"
            self.assertEqual(meta["commandExecutionPolicy"], expected_policy)
            if spec["capability"] == "draft":
                self.assertNotIn("run_command", meta["tools"])
            else:
                self.assertIn("run_command", meta["tools"])
            if spec["capability"] != "edit":
                self.assertNotIn("edit_file", meta["tools"])
                self.assertNotIn("write_file", meta["tools"])
            self.assertTrue(body.strip())

    def test_native_dispatch_instructions_match_each_client(self) -> None:
        expected = {
            "codex": "Use Codex `spawn_agent` or Claude Code `Agent`.",
            "claude": "Use Codex `spawn_agent` or Claude Code `Agent`.",
            "gemini": "Use the installed Gemini CLI subagent tool.",
            "cursor": "Use the installed Cursor subagent.",
            "antigravity": "Use `invoke_subagent` with the role's model.",
        }
        for client, phrase in expected.items():
            handoff = self.files[f"{client}/skills/agent-crew/references/assignments.md"].decode()
            self.assertIn(phrase, handoff, client)

    def test_gemini_default_settings_template(self) -> None:
        gemini_json = json.loads(self.files["settings/gemini.json"].decode())
        self.assertEqual(gemini_json, {"model": {"name": build.platform("gemini")["main"][0]}})

    def test_premium_profile_builds_cleanly_for_all_five_clients(self) -> None:
        premium = build.payload("premium")
        self.assertEqual(len(premium["roles.tsv"].decode().splitlines()), 5 * 14)
        self.assertEqual(
            json.loads(premium["settings/gemini.json"].decode()),
            {"model": {"name": build.platform("gemini", "balanced")["main"][0]}},
        )


class MultiClientInstallerAndDoctorTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls._build_dir = tempfile.TemporaryDirectory(prefix="agent-crew-multi-build-")
        cls.addClassCleanup(cls._build_dir.cleanup)
        cls.dist = Path(cls._build_dir.name)
        build.build("v3.0.0", cls.dist, "balanced")
        cls.installer = cls.dist / "install.sh"
        cls.bundle = cls.dist / "agent-crew.tar.gz"

    def setUp(self) -> None:
        temp = tempfile.TemporaryDirectory(prefix="agent-crew-multi-home-")
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name).resolve()
        self.home = self.root / "home"
        self.state = self.root / "state"
        self.commands = self.root / "bin"
        for directory in (self.home, self.state, self.commands):
            directory.mkdir()
        # Provide real python3 so --balanced merge and --doctor work offline without network.
        python_link = self.commands / "python3"
        python_link.symlink_to(sys.executable)
        curl = self.commands / "curl"
        curl.write_text("#!/bin/sh\necho unexpected network >&2\nexit 43\n", encoding="utf-8")
        curl.chmod(0o755)
        self.env = {
            "HOME": str(self.home),
            "XDG_STATE_HOME": str(self.state),
            "PATH": f"{self.commands}:{SYSTEM_PATH}",
            "LANG": "C",
            "LC_ALL": "C",
            "TMPDIR": str(self.root),
        }

    def run_installer(self, *args: str, env: dict[str, str] | None = None,
                      expect_ok: bool = True) -> subprocess.CompletedProcess[str]:
        result = subprocess.run(
            ["/bin/sh", str(self.installer), *args],
            env=self.env if env is None else env,
            text=True, capture_output=True, timeout=60,
        )
        if expect_ok:
            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        else:
            self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)
        return result

    def test_individual_install_check_doctor_and_rollback_for_new_clients(self) -> None:
        roots = {
            "gemini": self.home / ".gemini",
            "cursor": self.home / ".cursor",
            "antigravity": self.home / ".gemini/config",
        }
        for client, root in roots.items():
            with self.subTest(client=client):
                preview = self.run_installer(
                    "--target", client, "--balanced", "--bundle", str(self.bundle), "--dry-run",
                )
                self.assertIn(f"install\t{root}/skills/agent-crew/SKILL.md", preview.stdout)
                self.assertFalse(root.exists())

                self.run_installer("--target", client, "--balanced", "--bundle", str(self.bundle))
                self.assertTrue((root / "skills/agent-crew/SKILL.md").is_file())
                self.assertEqual(len(list((root / "agents").glob("*.md"))), 14)

                self.run_installer("--target", client, "--balanced", "--bundle", str(self.bundle), "--check")
                listed = self.run_installer(
                    "--target", client, "--balanced", "--bundle", str(self.bundle), "--list-roles",
                )
                self.assertIn(f"{client}\tmain\t", listed.stdout)
                if client in ("cursor", "antigravity"):
                    self.assertIn("\tclient-ui\t", listed.stdout)

                doctor = self.run_installer("--doctor", "--target", client, "--balanced")
                self.assertIn("Warnings 0 | Errors 0", doctor.stdout)
                self.assertIn(f"INFO [{client}] MCP_OFFLINE - Login status not tested. Check MCP servers directly in {client}.", doctor.stdout)
                self.assertNotIn("--probe-mcp", doctor.stdout)
                if client == "gemini":
                    self.assertIn("PASS [gemini] MAIN_SETTINGS", doctor.stdout)
                else:
                    self.assertIn(f"INFO [{client}] MAIN_SETTINGS", doctor.stdout)

                probe = self.run_installer("--doctor", "--target", client, "--probe-mcp")
                self.assertIn("MCP_PROBE_UNSUPPORTED", probe.stdout)

                # Rollback cleanly removes the installed files for that client.
                self.run_installer("--target", client, "--rollback")
                self.assertFalse((root / "skills/agent-crew/SKILL.md").exists())
                self.assertFalse((root / "agents/reviewer.md").exists())

    def test_gemini_and_antigravity_coinstall_without_path_collision(self) -> None:
        self.run_installer(
            "--target", "gemini,antigravity", "--balanced", "--bundle", str(self.bundle),
        )
        self.assertTrue((self.home / ".gemini/skills/agent-crew/SKILL.md").is_file())
        self.assertTrue((self.home / ".gemini/config/skills/agent-crew/SKILL.md").is_file())
        self.assertTrue((self.home / ".gemini/settings.json").is_file())
        self.assertFalse((self.home / ".gemini/config/settings.json").exists())

        doctor = self.run_installer("--doctor", "--target", "gemini,antigravity", "--balanced")
        self.assertIn("Warnings 0 | Errors 0", doctor.stdout)

        # Colliding env override in a fresh state dir must be refused cleanly.
        fresh_state = self.root / "colliding-state"
        fresh_state.mkdir()
        colliding = {
            **self.env,
            "XDG_STATE_HOME": str(fresh_state),
            "GEMINI_HOME": str(self.home / "shared-gemini"),
            "ANTIGRAVITY_CONFIG_DIR": str(self.home / "shared-gemini"),
        }
        refused = self.run_installer(
            "--target", "gemini,antigravity", "--bundle", str(self.bundle),
            env=colliding, expect_ok=False,
        )
        self.assertIn("Several files target the same destination", refused.stderr)

    def test_target_all_installs_checks_doctors_and_rolls_back_all_five_clients(self) -> None:
        self.run_installer("--target", "all", "--balanced", "--bundle", str(self.bundle))
        self.run_installer("--target", "all", "--balanced", "--bundle", str(self.bundle), "--check")
        doctor = self.run_installer("--doctor", "--target", "all", "--balanced")
        self.assertIn("Warnings 0 | Errors 0", doctor.stdout)
        for client in ALL_CLIENTS:
            self.assertIn(f"PASS [{client}] ROLES - 14 role assignments match.", doctor.stdout)
        self.run_installer("--target", "all", "--rollback")
        self.assertFalse((self.home / ".gemini/skills/agent-crew/SKILL.md").exists())
        self.assertFalse((self.home / ".cursor/skills/agent-crew/SKILL.md").exists())
        self.assertFalse((self.home / ".gemini/config/skills/agent-crew/SKILL.md").exists())

    def test_gemini_balanced_merges_existing_settings_and_detects_env_override(self) -> None:
        gemini_dir = self.home / ".gemini"
        gemini_dir.mkdir(parents=True)
        settings_path = gemini_dir / "settings.json"
        settings_path.write_text(
            '{\n  "theme": "dark",\n  "model": {"maxSessionTurns": 50},\n  "mcpServers": {"github": {"command": "gh"}}\n}\n',
            encoding="utf-8",
        )
        self.run_installer("--target", "gemini", "--balanced", "--bundle", str(self.bundle))
        merged = json.loads(settings_path.read_text(encoding="utf-8"))
        self.assertEqual(merged["theme"], "dark")
        self.assertEqual(merged["model"]["maxSessionTurns"], 50)
        self.assertEqual(merged["model"]["name"], build.platform("gemini")["main"][0])
        self.assertIn("github", merged["mcpServers"])

        env_override = {**self.env, "GEMINI_MODEL": "gemini-2.5-flash"}
        warned = self.run_installer("--doctor", "--target", "gemini", "--balanced",
                                    env=env_override, expect_ok=False)
        self.assertIn("WARN [gemini] MODEL_OVERRIDE", warned.stdout)

    def test_gemini_malformed_settings_does_not_report_zero_mcp_servers(self) -> None:
        self.run_installer("--target", "gemini", "--bundle", str(self.bundle))
        (self.home / ".gemini/settings.json").write_text("{not valid json", encoding="utf-8")
        result = self.run_installer("--doctor", "--target", "gemini", expect_ok=False)
        self.assertIn("ERROR [gemini] MAIN_SETTINGS", result.stdout)
        self.assertNotIn("MCP_CONFIG", result.stdout)

    def test_gemini_cli_home_resolves_dot_gemini_profile(self) -> None:
        cli_home = self.root / "gemini-cli-home"
        cli_home.mkdir()
        env = {**self.env, "GEMINI_CLI_HOME": str(cli_home)}
        self.run_installer("--target", "gemini", "--balanced", "--bundle", str(self.bundle), env=env)
        self.assertTrue((cli_home / ".gemini/skills/agent-crew/SKILL.md").is_file())
        self.assertTrue((cli_home / ".gemini/settings.json").is_file())
        self.assertFalse((self.home / ".gemini").exists())
        doctor = self.run_installer("--doctor", "--target", "gemini", "--balanced", env=env)
        self.assertIn("Warnings 0 | Errors 0", doctor.stdout)

    def test_antigravity_check_recognizes_agy_executable(self) -> None:
        agy = self.commands / "agy"
        agy.write_text("#!/bin/sh\nexit 0\n", encoding="utf-8")
        agy.chmod(0o755)
        self.run_installer("--target", "antigravity", "--bundle", str(self.bundle))
        checked = self.run_installer("--target", "antigravity", "--bundle", str(self.bundle), "--check")
        self.assertNotIn("client executable unavailable", checked.stderr)

    def test_antigravity_nested_agent_md_duplicate_detected_by_install_and_doctor(self) -> None:
        nested = self.home / ".gemini/config/agents/architect"
        nested.mkdir(parents=True)
        (nested / "agent.md").write_text(
            "---\nname: architect\ndescription: Custom personal architect\n---\n\nCustom body\n",
            encoding="utf-8",
        )
        refused = self.run_installer(
            "--target", "antigravity", "--bundle", str(self.bundle), expect_ok=False,
        )
        self.assertIn("Duplicate agents name architect", refused.stderr)

        # Even if installed without the conflict first and a nested duplicate appears later,
        # --doctor must catch it.
        (nested / "agent.md").unlink()
        nested.rmdir()
        self.run_installer("--target", "antigravity", "--bundle", str(self.bundle))
        nested.mkdir(parents=True)
        (nested / "agent.md").write_text(
            "---\nname: architect\ndescription: Custom personal architect\n---\n\nCustom body\n",
            encoding="utf-8",
        )
        doctor = self.run_installer("--doctor", "--target", "antigravity", expect_ok=False)
        self.assertIn("ERROR [antigravity] ROLE_DUPLICATE", doctor.stdout)

    def test_codex_gemini_overlapping_profile_skills_refused(self) -> None:
        shared = self.home / "shared-codex-gemini"
        env = {**self.env, "CODEX_HOME": str(shared), "GEMINI_HOME": str(shared)}
        refused = self.run_installer(
            "--target", "codex,gemini", "--bundle", str(self.bundle), env=env, expect_ok=False,
        )
        self.assertIn("Destination overlaps Codex profile skills directory", refused.stderr)

    def test_autodetects_gemini_cursor_and_agy_on_path(self) -> None:
        for exe in ("gemini", "cursor", "agy"):
            stub = self.commands / exe
            stub.write_text("#!/bin/sh\nexit 0\n", encoding="utf-8")
            stub.chmod(0o755)
        preview = self.run_installer("--bundle", str(self.bundle), "--dry-run")
        self.assertIn("Dry run for install (v3.0.0): gemini cursor antigravity", preview.stderr)


if __name__ == "__main__":
    unittest.main()
