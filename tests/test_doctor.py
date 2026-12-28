"""Standalone, offline behavior of the two generated installers."""

from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

from test_installer import SH, SYSTEM_PATH, executable, path_snapshot
from tools import build


class DoctorTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.releases = {}
        for profile in ("balanced", "premium"):
            files = build.payload(profile)
            script, _ = build.render("v1.2.0", files)
            cls.releases[profile] = (script, files)

    def setUp(self):
        tmp = tempfile.TemporaryDirectory(prefix="doctor setup ")
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name).resolve()
        self.home = self.root / "home"
        self.bin = self.root / "bin"
        self.home.mkdir()
        self.bin.mkdir()
        self.env = {
            "HOME": str(self.home),
            "CODEX_HOME": str(self.home / "custom codex"),
            "CLAUDE_CONFIG_DIR": str(self.home / "custom claude"),
            "XDG_STATE_HOME": str(self.root / "no state"),
            "TMPDIR": str(self.root),
            "PATH": f"{self.bin}:{SYSTEM_PATH}",
        }
        for command in ("curl", "tar", "codex", "claude"):
            executable(self.bin / command, '#!/bin/sh\ntouch "$HOME/invoked"\nexit 81\n')
        (self.bin / "python3").symlink_to(sys.executable)
        self.installer = self.root / "standalone installer"
        self.profile("balanced")

    def profile(self, profile):
        script, files = self.releases[profile]
        self.installer.write_bytes(script)
        for client, variable, settings in (("codex", "CODEX_HOME", "config.toml"),
                                           ("claude", "CLAUDE_CONFIG_DIR", "settings.json")):
            root = Path(self.env[variable])
            for member, data in files.items():
                if not member.startswith(f"{client}/"):
                    continue
                base = self.home / ".agents" if member.startswith("codex/skills/") else root
                path = base / member.split("/", 1)[1]
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_bytes(data)
            suffix = "toml" if client == "codex" else "json"
            (root / settings).write_bytes(files[f"settings/{client}.{suffix}"])
        rule = Path(self.env["CLAUDE_CONFIG_DIR"]) / "rules/agent-crew.md"
        rule.parent.mkdir(exist_ok=True)
        rule.write_bytes(files["settings/claude-rules.md"])

    def invoke(self, *args, code=0, inline=False):
        cmd = [SH, "-c", self.installer.read_text(), "install.sh"] if inline else [SH, self.installer]
        before = path_snapshot(self.root)
        proc = subprocess.run([*cmd, *args], cwd=self.root, env=self.env, capture_output=True,
                              text=True, stdin=subprocess.DEVNULL, timeout=15)
        self.assertTrue(path_snapshot(self.root) == before,
                        "doctor changed the fixture or launched a client/download")
        text = proc.stdout + proc.stderr
        self.assertEqual(proc.returncode, code, text[:800])
        return text

    def test_standalone_and_inline_no_download_state_or_client_launch(self):
        self.assertIn("--check", self.invoke("--help"))
        self.assertIn("--doctor", self.invoke("--help"))
        for profile in self.releases:
            with self.subTest(profile=profile):
                self.profile(profile)
                # Prove diagnostics need neither the archive nor writable installer state.
                self.env["XDG_STATE_HOME"] = str(self.installer)
                for inline in (False, True):
                    report = self.invoke("--doctor", "--balanced", inline=inline)
                    for client in ("codex", "claude"):
                        self.assertIn(f"PASS [{client}]", report)
                    self.assertIn("--probe-mcp", report)
                    self.assertNotIn("Traceback", report)

    def test_conflicting_modes_and_unrequested_probes_never_install(self):
        for extra in (("--replace",), ("--dry-run",), ("--rollback",), ("--list-roles",),
                      ("--check",), ("--bundle", "local.tar.gz"), ("--doctor",)):
            with self.subTest(extra=extra):
                result = self.invoke("--doctor", *extra, code=1)
                self.assertNotIn("Unknown argument", result)
        self.assertIn("Use --roles-only --check", self.invoke("--doctor", "--roles-only", code=1))
        self.assertIn("requires --doctor", self.invoke("--probe-mcp", code=1))

    def test_python_dependency_is_explained_before_any_side_effect(self):
        for binary in ("python3", "python3.11", "python3.12", "python3.13", "python3.14", "python3.15"):
            path = self.bin / binary
            path.unlink(missing_ok=True)
            executable(path, "#!/bin/sh\nexit 1\n")
        self.assertIn("Python 3.11", self.invoke("--doctor", "--target", "both", code=1))
        self.assertEqual(self.invoke("--version").strip(), "v1.2.0")

    def test_relative_search_paths_cannot_launch_programs_from_the_checkout(self):
        self.env["PATH"] = ".::" + self.env["PATH"]
        for name in ("python3", "uname"):
            executable(self.root / name, '#!/bin/sh\ntouch "$HOME/invoked"\nexit 67\n')
        self.assertIn("PASS [codex]", self.invoke("--doctor", "--target", "codex"))

    def test_target_isolation_and_combined_diagnosis(self):
        (Path(self.env["CODEX_HOME"]) / "config.toml").write_text("[broken")
        self.assertNotIn("[codex]", self.invoke("--target", "claude", "--doctor"))
        report = self.invoke("--target", "both", "--doctor", code=1)
        self.assertIn("ERROR [codex]", report)
        self.assertIn("PASS [claude]", report)
        self.env["CLAUDE_CONFIG_DIR"] = "not-an-absolute-root"
        self.assertNotIn("[claude]", self.invoke("--doctor", "--target", "codex", code=1))

    def test_unsafe_settings_hold_the_native_probe(self):
        for client, key, file in (("codex", "CODEX_HOME", "config.toml"),
                                  ("claude", "CLAUDE_CONFIG_DIR", "settings.json")):
            with self.subTest(client=client):
                path = Path(self.env[key]) / file
                saved = self.root / (client + "-saved")
                path.rename(saved)
                path.symlink_to(saved)
                result = self.invoke("--doctor", "--target", client, "--probe-mcp", code=1)
                self.assertIn(f"ERROR [{client}] MAIN_SETTINGS", result)
                self.assertIn(f"INFO [{client}] MCP_SKIPPED", result)
