"""Tests for addon manifest discovery, validation, deterministic builds, installer transactions, and doctor checks."""

from __future__ import annotations

import hashlib
import os
from pathlib import Path
import stat
import subprocess
import sys
import tarfile
from tempfile import TemporaryDirectory
import unittest

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "tools"))
import addons
from test_installer import BUILD, FIRST, SH, SYSTEM_PATH, path_snapshot


def write_sample_addon(base: Path, addon_id: str = "sample", *, extra_toml: str = "", skill: bool = False) -> Path:
    root = base / addon_id
    (root / "bin").mkdir(parents=True)
    (root / "references").mkdir(parents=True)
    (root / "bin" / "tool.sh").write_text("#!/bin/sh\necho ok\n", encoding="utf-8")
    (root / "references" / "guide.md").write_text("# Guide\n", encoding="utf-8")
    skill_line = ""
    if skill:
        skill_dir = root / "skills" / f"agent-crew-{addon_id}"
        skill_dir.mkdir(parents=True)
        (skill_dir / "SKILL.md").write_text(
            f"---\nname: agent-crew-{addon_id}\ndescription: Sample skill.\n---\n\nUse sample.\n",
            encoding="utf-8",
        )
        skill_line = f'skill_dir = "skills/agent-crew-{addon_id}"\n'
    (root / "addon.toml").write_text(
        f'api_version = 1\n'
        f'id = "{addon_id}"\n'
        f'name = "Sample Addon"\n'
        f'description = "Sample optional addon for unit testing."\n'
        f'clients = ["codex", "claude"]\n'
        f'platforms = ["linux", "darwin"]\n\n'
        f'[capabilities]\n'
        f'opt_in_required = true\n'
        f'mcp_server = false\n'
        f'hooks = ["review.completed", "repair.succeeded"]\n\n'
        f'[install]\n'
        f'kind = "archive"\n'
        f'shared_dir = "addons/{addon_id}"\n'
        f'{skill_line}'
        f'{extra_toml}\n'
        f'[doctor]\n'
        f'command = "bin/tool.sh"\n',
        encoding="utf-8",
    )
    return root


class AddonManifestAndBuildTests(unittest.TestCase):
    def test_valid_addon_loads_and_builds_deterministically(self):
        with TemporaryDirectory() as tmp:
            tmp_path = Path(tmp)
            addons_dir = tmp_path / "addons"
            sample = write_sample_addon(addons_dir, "sample", skill=True)
            # Filenames containing '..' inside a single segment (not parent traversal) are valid.
            (sample / "references" / "note..v1.md").write_text("# Note\n", encoding="utf-8")
            spec = addons.load_addon("sample", addons_dir=addons_dir, repo_root=ROOT)
            self.assertEqual(spec.id, "sample")
            self.assertEqual(spec.api_version, 1)
            self.assertEqual(spec.clients, ("codex", "claude"))
            self.assertEqual(spec.hooks, ("review.completed", "repair.succeeded"))
            self.assertEqual(spec.skill_dir, "skills/agent-crew-sample")
            self.assertTrue(spec.opt_in_required)

            out1 = tmp_path / "dist1"
            out2 = tmp_path / "dist2"
            path1, sha1 = addons.build_addon("sample", "v1.2.3", out1, addons_dir=addons_dir, repo_root=ROOT)
            path2, sha2 = addons.build_addon("sample", "v1.2.3", out2, addons_dir=addons_dir, repo_root=ROOT)
            self.assertEqual(path1.name, "agent-crew-addon-sample.tar.gz")
            self.assertEqual(sha1, sha2)
            self.assertEqual(path1.read_bytes(), path2.read_bytes())

            with tarfile.open(path1, "r:gz") as tar:
                members = {m.name: m for m in tar.getmembers()}
                self.assertIn("addon.toml", members)
                self.assertIn("LICENSE", members)
                self.assertIn("manifest.tsv", members)
                self.assertIn("bin/tool.sh", members)
                self.assertIn("references/note..v1.md", members)
                self.assertIn("skills/agent-crew-sample/SKILL.md", members)
                self.assertEqual(members["bin/tool.sh"].mode, 0o755)
                self.assertEqual(members["addon.toml"].mode, 0o644)

                manifest = tar.extractfile("manifest.tsv").read().decode("utf-8").splitlines()
                for line in manifest:
                    expected_sha, name = line.split("\t")
                    actual_sha = hashlib.sha256(tar.extractfile(name).read()).hexdigest()
                    self.assertEqual(actual_sha, expected_sha, name)

    def test_invalid_manifests_are_rejected(self):
        with TemporaryDirectory() as tmp:
            addons_dir = Path(tmp) / "addons"

            # Unknown lifecycle hook
            bad_hook = addons_dir / "bad-hook"
            bad_hook.mkdir(parents=True)
            (bad_hook / "addon.toml").write_text(
                'api_version = 1\nid = "bad-hook"\nname = "Bad"\ndescription = "Bad hook."\n'
                'clients = ["claude"]\nplatforms = ["linux"]\n'
                '[capabilities]\nopt_in_required = false\nmcp_server = false\nhooks = ["unknown.event"]\n'
                '[install]\nkind = "archive"\nshared_dir = "addons/bad-hook"\n',
                encoding="utf-8",
            )
            with self.assertRaisesRegex(ValueError, "capabilities.hooks"):
                addons.load_addon("bad-hook", addons_dir=addons_dir, repo_root=ROOT)

            # Wrong API version
            bad_ver = addons_dir / "bad-ver"
            bad_ver.mkdir(parents=True)
            (bad_ver / "addon.toml").write_text(
                'api_version = 2\nid = "bad-ver"\nname = "Bad"\ndescription = "Bad version."\n'
                'clients = ["claude"]\nplatforms = ["linux"]\n'
                '[capabilities]\nopt_in_required = false\nmcp_server = false\nhooks = []\n'
                '[install]\nkind = "archive"\nshared_dir = "addons/bad-ver"\n',
                encoding="utf-8",
            )
            with self.assertRaisesRegex(ValueError, "api_version"):
                addons.load_addon("bad-ver", addons_dir=addons_dir, repo_root=ROOT)

            # Mismatched shared_dir
            bad_dir = addons_dir / "bad-dir"
            bad_dir.mkdir(parents=True)
            (bad_dir / "addon.toml").write_text(
                'api_version = 1\nid = "bad-dir"\nname = "Bad"\ndescription = "Bad dir."\n'
                'clients = ["claude"]\nplatforms = ["linux"]\n'
                '[capabilities]\nopt_in_required = false\nmcp_server = false\nhooks = []\n'
                '[install]\nkind = "archive"\nshared_dir = "addons/other"\n',
                encoding="utf-8",
            )
            with self.assertRaisesRegex(ValueError, "shared_dir"):
                addons.load_addon("bad-dir", addons_dir=addons_dir, repo_root=ROOT)

            # Carriage return / control char in description rejected
            bad_ctrl = addons_dir / "bad-ctrl"
            bad_ctrl.mkdir(parents=True)
            (bad_ctrl / "addon.toml").write_text(
                'api_version = 1\nid = "bad-ctrl"\nname = "Bad"\ndescription = "Line\\rbreak"\n'
                'clients = ["claude"]\nplatforms = ["linux"]\n'
                '[capabilities]\nopt_in_required = false\nmcp_server = false\nhooks = []\n'
                '[install]\nkind = "archive"\nshared_dir = "addons/bad-ctrl"\n',
                encoding="utf-8",
            )
            with self.assertRaisesRegex(ValueError, "control characters"):
                addons.load_addon("bad-ctrl", addons_dir=addons_dir, repo_root=ROOT)

            # Non-existent install.source_dir rejected
            bad_src = addons_dir / "bad-src"
            bad_src.mkdir(parents=True)
            (bad_src / "addon.toml").write_text(
                'api_version = 1\nid = "bad-src"\nname = "Bad"\ndescription = "Missing source."\n'
                'clients = ["claude"]\nplatforms = ["linux"]\n'
                '[capabilities]\nopt_in_required = false\nmcp_server = false\nhooks = []\n'
                '[install]\nkind = "plugin-bundle"\nshared_dir = "addons/bad-src"\nsource_dir = "does-not-exist"\n',
                encoding="utf-8",
            )
            with self.assertRaisesRegex(ValueError, "source_dir"):
                addons.load_addon("bad-src", addons_dir=addons_dir, repo_root=ROOT)

            # Symlink inside addon payload rejected
            sym_addon = write_sample_addon(addons_dir, "sym-addon")
            (sym_addon / "references" / "link.md").symlink_to("/etc/hosts")
            with self.assertRaisesRegex(ValueError, "symlink"):
                addons.addon_payload("sym-addon", addons_dir=addons_dir, repo_root=ROOT)

    def test_repo_addons_discover_cleanly(self):
        specs = addons.discover_addons()
        self.assertIn("archify", specs)
        self.assertIn("pixel-office", specs)
        self.assertIn("learning", specs)
        archify = specs["archify"]
        self.assertEqual(archify.install_kind, "archive")
        self.assertFalse(archify.opt_in_required)
        self.assertFalse(archify.mcp_server)

        pixel = specs["pixel-office"]
        self.assertEqual(pixel.install_kind, "plugin-bundle")
        self.assertEqual(pixel.source_dir, "visualizer")
        self.assertEqual(pixel.platforms, ("darwin-arm64",))
        self.assertEqual(pixel.clients, ("codex", "claude"))
        self.assertTrue(pixel.opt_in_required)
        self.assertTrue(pixel.mcp_server)
        self.assertEqual(pixel.hooks, ("workflow.enrolled", "plan.published"))

        learning = specs["learning"]
        self.assertEqual(learning.install_kind, "archive")
        self.assertTrue(learning.opt_in_required)
        self.assertFalse(learning.mcp_server)
        self.assertEqual(learning.skill_dir, "skills/agent-crew-learning")
        self.assertEqual(learning.hooks, ("review.completed", "repair.succeeded"))
        for addon_id, spec in specs.items():
            self.assertEqual(addon_id, spec.id)
            self.assertEqual(spec.api_version, 1)


class AddonInstallerHardeningTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        tmp = TemporaryDirectory(prefix="agent-crew-addon-dist-")
        cls.addClassCleanup(tmp.cleanup)
        cls.dist = Path(tmp.name).resolve() / "dist"
        subprocess.run(
            [sys.executable, str(BUILD), "--version", FIRST, "--output", str(cls.dist)],
            cwd=ROOT,
            env={"HOME": tmp.name, "TMPDIR": tmp.name, "PATH": SYSTEM_PATH, "LC_ALL": "C"},
            check=True, capture_output=True, text=True, timeout=40,
        )

    def _new_env(self) -> tuple[Path, dict[str, str]]:
        tmp = TemporaryDirectory(prefix="agent-crew-addon-env-")
        self.addCleanup(tmp.cleanup)
        root = Path(tmp.name).resolve()
        home, state, data = root / "home", root / "state", root / "data"
        for d in (home, state, data):
            d.mkdir()
        env = {
            "HOME": str(home),
            "XDG_STATE_HOME": str(state),
            "XDG_DATA_HOME": str(data),
            "PATH": f"{Path(sys.executable).parent}:{SYSTEM_PATH}",
            "LC_ALL": "C",
        }
        return root, env

    def _run(self, args: list[str], root: Path, env: dict[str, str], *, ok: bool = True) -> subprocess.CompletedProcess[str]:
        proc = subprocess.run(
            [SH, str(self.dist / "install.sh"), *args],
            cwd=root, env=env, capture_output=True, text=True, timeout=30,
        )
        if ok:
            self.assertEqual(proc.returncode, 0, proc.stdout + proc.stderr)
        else:
            self.assertNotEqual(proc.returncode, 0, proc.stdout + proc.stderr)
        return proc

    def test_prevalidation_prevents_core_mutation_and_rejects_bad_addon_names(self) -> None:
        root, env = self._new_env()
        before = path_snapshot(root / "home")
        # Unknown addon must fail before Core installs anything.
        self._run(
            ["--target", "both", "--bundle", str(self.dist / "agent-crew.tar.gz"), "--addon", "nonexistent"],
            root, env, ok=False,
        )
        self.assertEqual(path_snapshot(root / "home"), before)
        # Leading digit addon name is rejected.
        self._run(["--target", "both", "--addon", "0bad"], root, env, ok=False)
        # Rollback on uninstalled addon does not create state locks dir.
        self._run(["--target", "both", "--addon", "learning", "--rollback"], root, env, ok=False)
        self.assertFalse((root / "state/agent-crew/addons/learning/locks").exists())

    def test_target_subset_and_roles_only_preserve_other_targets_companion_skills(self) -> None:
        root, env = self._new_env()
        learn = str(self.dist / "agent-crew-addon-learning.tar.gz")
        self._run(["--target", "both", "--addon", "learning", "--addon-bundle", learn], root, env)
        codex_skill = root / "home/.agents/skills/agent-crew-learning/SKILL.md"
        claude_skill = root / "home/.claude/skills/agent-crew-learning/SKILL.md"
        self.assertTrue(codex_skill.is_file())
        self.assertTrue(claude_skill.is_file())

        # Single-target --check and reinstall must NOT retire or delete Codex's companion skill.
        self._run(["--target", "claude", "--addon", "learning", "--addon-bundle", learn, "--check"], root, env)
        res = self._run(["--target", "claude", "--addon", "learning", "--addon-bundle", learn], root, env)
        self.assertIn("already up to date", res.stderr + res.stdout)
        self.assertTrue(codex_skill.is_file())
        self.assertTrue(claude_skill.is_file())

        # --target gemini or --roles-only must also leave existing companion skills untouched.
        self._run(["--target", "gemini", "--addon", "learning", "--addon-bundle", learn], root, env)
        self._run(["--roles-only", "--addon", "learning", "--addon-bundle", learn], root, env)
        self.assertTrue(codex_skill.is_file())
        self.assertTrue(claude_skill.is_file())

    def test_permission_preservation_on_rollback_and_exec_bit_drift_detection(self) -> None:
        root, env = self._new_env()
        learn = str(self.dist / "agent-crew-addon-learning.tar.gz")
        dest_cli = root / "data/agent-crew/addons/learning/bin/crew-lessons.py"
        dest_cli.parent.mkdir(parents=True)
        dest_cli.write_text("#!/bin/sh\necho custom\n", encoding="utf-8")
        dest_cli.chmod(0o700)

        # Without --replace, unmanaged file conflict blocks install.
        self._run(["--target", "claude", "--addon", "learning", "--addon-bundle", learn], root, env, ok=False)
        # With --replace, addon installs with 0o755.
        self._run(["--target", "claude", "--addon", "learning", "--addon-bundle", learn, "--replace"], root, env)
        self.assertEqual(stat.S_IMODE(dest_cli.stat().st_mode), 0o755)

        # Stripping +x is caught by --check and repaired by reinstall.
        dest_cli.chmod(0o644)
        chk = self._run(["--target", "claude", "--addon", "learning", "--addon-bundle", learn, "--check"], root, env, ok=False)
        self.assertIn("missing executable bit", chk.stderr + chk.stdout)
        self._run(["--target", "claude", "--addon", "learning", "--addon-bundle", learn], root, env)
        self.assertEqual(stat.S_IMODE(dest_cli.stat().st_mode), 0o755)

        # Roll back the permission-repair transaction, then the initial --replace install,
        # restoring the original unmanaged file with its exact 0o700 mode intact.
        self._run(["--target", "claude", "--addon", "learning", "--rollback"], root, env)
        self._run(["--target", "claude", "--addon", "learning", "--rollback"], root, env)
        self.assertEqual(dest_cli.read_text(encoding="utf-8"), "#!/bin/sh\necho custom\n")
        self.assertEqual(stat.S_IMODE(dest_cli.stat().st_mode), 0o700)

    def test_pending_addon_transaction_recovers_on_retry(self) -> None:
        root, env = self._new_env()
        learn = str(self.dist / "agent-crew-addon-learning.tar.gz")
        astate = root / "state/agent-crew/addons/learning"
        ptxn = astate / "txn.12345678"
        (ptxn / "backup").mkdir(parents=True)
        partial_file = root / "data/agent-crew/addons/learning/addon.toml"
        partial_file.parent.mkdir(parents=True)
        partial_bytes = b"partial-write\n"
        partial_file.write_bytes(partial_bytes)
        partial_sha = hashlib.sha256(partial_bytes).hexdigest()
        (ptxn / "before").write_text("\n", encoding="utf-8")
        (ptxn / "after-head").write_text("txn.12345678\n", encoding="utf-8")
        (ptxn / "created-dirs").write_text(f"{partial_file.parent}\n", encoding="utf-8")
        (ptxn / "operations.tsv").write_text(f"1\t{partial_file}\t-\t{partial_sha}\t644\n", encoding="utf-8")
        (astate / "pending").write_text("txn.12345678\n", encoding="utf-8")

        # --check and --dry-run refuse while a pending addon transaction exists.
        self._run(["--target", "claude", "--addon", "learning", "--addon-bundle", learn, "--check"], root, env, ok=False)
        self._run(["--target", "claude", "--addon", "learning", "--addon-bundle", learn, "--dry-run"], root, env, ok=False)

        # Retrying install recovers the pending transaction cleanly and then installs the addon.
        res = self._run(["--target", "claude", "--addon", "learning", "--addon-bundle", learn], root, env)
        self.assertIn("Recovered pending addon transaction txn.12345678", res.stderr + res.stdout)
        self.assertFalse((astate / "pending").exists())
        self._run(["--target", "claude", "--addon", "learning", "--addon-bundle", learn, "--check"], root, env)

    def test_doctor_detects_relative_data_home_missing_addon_toml_in_manifest_and_tampered_archify(self) -> None:
        root, env = self._new_env()
        self._run(["--target", "claude", "--bundle", str(self.dist / "agent-crew.tar.gz")], root, env)
        self._run(
            ["--target", "claude", "--addon", "archify", "--addon-bundle",
             str(self.dist / "agent-crew-addon-archify.tar.gz")],
            root, env,
        )
        # Relative XDG_DATA_HOME reports ERROR [addons] ADDONS_DIR.
        rel_env = {**env, "XDG_DATA_HOME": "relative/data"}
        rel_doc = self._run(["--target", "claude", "--doctor"], root, rel_env, ok=False)
        self.assertIn("ERROR [addons] ADDONS_DIR", rel_doc.stdout)

        # Removing addon.toml from manifest.tsv triggers ADDON_CORRUPT.
        manifest_path = root / "data/agent-crew/addons/archify/manifest.tsv"
        original_manifest = manifest_path.read_text(encoding="utf-8")
        manifest_path.write_text(
            "\n".join(line for line in original_manifest.splitlines() if not line.endswith("\taddon.toml")) + "\n",
            encoding="utf-8",
        )
        corrupt = self._run(["--target", "claude", "--doctor"], root, env, ok=False)
        self.assertIn("ERROR [addon:archify] ADDON_CORRUPT", corrupt.stdout)

        # Replacing runtime.tar.gz AND updating manifest.tsv still fails pinned ARCHIFY_SHA check.
        runtime = root / "data/agent-crew/addons/archify/runtime.tar.gz"
        runtime.write_bytes(b"tampered runtime")
        fake_sha = hashlib.sha256(b"tampered runtime").hexdigest()
        rewritten = []
        for line in original_manifest.splitlines():
            if line.endswith("\truntime.tar.gz"):
                rewritten.append(f"{fake_sha}\truntime.tar.gz")
            else:
                rewritten.append(line)
        manifest_path.write_text("\n".join(rewritten) + "\n", encoding="utf-8")
        bad_rt = self._run(["--target", "claude", "--doctor"], root, env, ok=False)
        self.assertIn("ERROR [addon:archify] ADDON_CORRUPT", bad_rt.stdout)


if __name__ == "__main__":
    unittest.main()
