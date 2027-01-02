"""End-to-end offline tests for the opt-in governed learning addon and evaluation preflight."""

from __future__ import annotations

import contextlib
import importlib.util
import io
import json
import os
from pathlib import Path
import sqlite3
import stat
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "tools"))

import check_evidence
import live_eval
import release_gate
from test_installer import BUILD, FIRST, SH, SYSTEM_PATH, path_snapshot

CLI = ROOT / "addons/learning/bin/crew-lessons.py"


def _load_cli_module():
    spec = importlib.util.spec_from_file_location("crew_lessons_cli", CLI)
    assert spec is not None and spec.loader is not None
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


CREW_LESSONS = _load_cli_module()


class LearningAddonCLITests(unittest.TestCase):
    def setUp(self) -> None:
        tmp = tempfile.TemporaryDirectory(prefix="agent-crew-learning-")
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name).resolve()
        self.home = self.root / "home"
        self.state = self.root / "state"
        self.repo = self.root / "repo-a" / "service"
        self.other_repo = self.root / "repo-b" / "service"
        for d in (self.home, self.state, self.repo, self.other_repo):
            d.mkdir(parents=True)
        self.env = {
            "HOME": str(self.home),
            "XDG_STATE_HOME": str(self.state),
            "PATH": SYSTEM_PATH,
            "LC_ALL": "C",
        }

    def run_cli(self, *args: str, ok: bool = True, now: int | None = None) -> dict:
        if now is not None:
            stdout, stderr = io.StringIO(), io.StringIO()
            with patch.dict(os.environ, self.env, clear=True), \
                 contextlib.redirect_stdout(stdout), contextlib.redirect_stderr(stderr):
                code = CREW_LESSONS.main(list(args), now=now)
            if ok:
                self.assertEqual(code, 0, f"{args}\n{stdout.getvalue()}\n{stderr.getvalue()}")
                return json.loads(stdout.getvalue())
            self.assertNotEqual(code, 0, f"Expected failure for {args}\n{stdout.getvalue()}")
            return json.loads(stderr.getvalue())

        proc = subprocess.run(
            [sys.executable, str(CLI), *args],
            cwd=self.root,
            env=self.env,
            capture_output=True,
            text=True,
            timeout=20,
        )
        if ok:
            self.assertEqual(proc.returncode, 0, f"{args}\n{proc.stdout}\n{proc.stderr}")
            return json.loads(proc.stdout)
        self.assertNotEqual(proc.returncode, 0, f"Expected failure for {args}\n{proc.stdout}")
        return json.loads(proc.stderr)

    def test_disabled_by_default_and_read_only_lookup_makes_zero_writes(self) -> None:
        before_state = path_snapshot(self.state)
        before_repo = path_snapshot(self.repo)

        res = self.run_cli("retrieve", "--repo", str(self.repo), "--risk", "critical", "--path", "src/app.py")
        self.assertFalse(res["enabled"])
        self.assertEqual(res["lessons"], [])
        self.assertEqual(path_snapshot(self.state), before_state)
        self.assertEqual(path_snapshot(self.repo), before_repo)

        err = self.run_cli(
            "draft", "--repo", str(self.repo), "--title", "Avoid nil", "--risk", "routine",
            "--scope", "src/", "--summary", "Nil deref", "--guidance", "Check nil", "--check-cmd", "pytest",
            ok=False,
        )
        self.assertEqual(err["error"], "learning_disabled")
        self.assertEqual(path_snapshot(self.state), before_state)

        # enable/disable also honor --read-only.
        err = self.run_cli("enable", "--repo", str(self.repo), "--read-only", ok=False)
        self.assertEqual(err["error"], "read_only_mode")
        self.assertEqual(path_snapshot(self.repo), before_repo)

    def test_full_governed_lifecycle_risk_tiers_and_project_isolation(self) -> None:
        enabled = self.run_cli("enable", "--repo", str(self.repo))
        self.assertTrue(enabled["enabled"])
        db_file = self.state / "agent-crew/addons/learning/projects" / enabled["project_id"] / "lessons.sqlite3"
        self.assertEqual(stat.S_IMODE(db_file.stat().st_mode), 0o600)

        # --now is not exposed on the public CLI.
        bad_now = subprocess.run(
            [sys.executable, str(CLI), "prune-expired", "--repo", str(self.repo), "--now", "1"],
            cwd=self.root, env=self.env, capture_output=True, text=True, timeout=20,
        )
        self.assertEqual(bad_now.returncode, 2)
        self.assertIn("unrecognized arguments: --now", bad_now.stderr)

        # Read-only flag refuses writes even when project is enabled.
        err = self.run_cli(
            "draft", "--repo", str(self.repo), "--title", "RO test", "--risk", "routine",
            "--scope", "src/", "--summary", "Summary", "--guidance", "Guidance", "--check-cmd", "pytest",
            "--read-only", ok=False,
        )
        self.assertEqual(err["error"], "read_only_mode")

        # Draft + deduplication by incident_key.
        t0 = 1_700_000_000
        d1 = self.run_cli(
            "draft", "--repo", str(self.repo), "--title", "Quote CSV headers", "--risk", "routine",
            "--scope", "src/csv", "--summary", "Quoted commas split headers",
            "--guidance", "Use csv.reader before header validation", "--check-cmd", "pytest tests/test_csv.py",
            "--author", "coder", "--incident-key", "inc-csv-1", now=t0,
        )
        self.assertFalse(d1["deduplicated"])
        d1_dup = self.run_cli(
            "draft", "--repo", str(self.repo), "--title", "Quote CSV headers", "--risk", "routine",
            "--scope", "src/csv", "--summary", "Quoted commas split headers",
            "--guidance", "Use csv.reader before header validation", "--check-cmd", "pytest tests/test_csv.py",
            "--author", "coder", "--incident-key", "inc-csv-1", now=t0 + 10,
        )
        self.assertTrue(d1_dup["deduplicated"])
        self.assertEqual(d1_dup["id"], d1["id"])

        # Unapproved draft is invisible to retrieve.
        res = self.run_cli("retrieve", "--repo", str(self.repo), "--risk", "routine", "--path", "src/csv/parser.py")
        self.assertEqual(res["lessons"], [])

        # Cannot approve before passing verification receipt.
        err = self.run_cli(
            "approve", "--repo", str(self.repo), "--id", d1["id"], "--reviewer", "reviewer",
            now=t0 + 20, ok=False,
        )
        self.assertEqual(err["error"], "unverified_lesson")

        # Failing verification (exit 1) still blocks approval.
        self.run_cli(
            "verify", "--repo", str(self.repo), "--id", d1["id"], "--exit-code", "1",
            "--evidence", "failed", now=t0 + 25,
        )
        err = self.run_cli(
            "approve", "--repo", str(self.repo), "--id", d1["id"], "--reviewer", "reviewer",
            now=t0 + 30, ok=False,
        )
        self.assertEqual(err["error"], "unverified_lesson")

        # Passing verification + case-insensitive independent reviewer check.
        self.run_cli(
            "verify", "--repo", str(self.repo), "--id", d1["id"], "--exit-code", "0",
            "--evidence", "12 passed", now=t0 + 35,
        )
        err = self.run_cli(
            "approve", "--repo", str(self.repo), "--id", d1["id"], "--reviewer", "Coder",
            now=t0 + 40, ok=False,
        )
        self.assertEqual(err["error"], "reviewer_required")
        approved = self.run_cli(
            "approve", "--repo", str(self.repo), "--id", d1["id"], "--reviewer", "reviewer",
            now=t0 + 45,
        )
        self.assertEqual(approved["status"], "approved")

        # Retrieve returns approved lesson for matching path; unrelated repo with same basename sees nothing.
        res = self.run_cli("retrieve", "--repo", str(self.repo), "--risk", "routine", "--path", "src/csv/parser.py")
        self.assertEqual([item["id"] for item in res["lessons"]], [d1["id"]])

        self.run_cli("enable", "--repo", str(self.other_repo))
        other_res = self.run_cli(
            "retrieve", "--repo", str(self.other_repo), "--risk", "critical", "--path", "src/csv/parser.py",
        )
        self.assertEqual(other_res["lessons"], [])

        # Critical lesson requires 2 distinct reviewers + distinct human approver.
        d_crit = self.run_cli(
            "draft", "--repo", str(self.repo), "--title", "Idempotent retry key", "--risk", "critical",
            "--scope", "src/orders", "--summary", "Duplicate charge on retry",
            "--guidance", "Deduplicate by idempotency key before capture",
            "--check-cmd", "pytest tests/test_orders.py", "--author", "coder_pro", now=t0,
        )
        self.run_cli(
            "verify", "--repo", str(self.repo), "--id", d_crit["id"], "--exit-code", "0",
            "--evidence", "orders ok", now=t0 + 10,
        )
        err = self.run_cli(
            "approve", "--repo", str(self.repo), "--id", d_crit["id"], "--reviewer", "reviewer",
            now=t0 + 15, ok=False,
        )
        self.assertEqual(err["error"], "second_reviewer_required")
        err = self.run_cli(
            "approve", "--repo", str(self.repo), "--id", d_crit["id"], "--reviewer", "reviewer",
            "--second-reviewer", "risk_reviewer", now=t0 + 20, ok=False,
        )
        self.assertEqual(err["error"], "human_authority_required")
        # Human approver must be distinct from author and reviewers (case-insensitively).
        for duplicate_human in ("coder_pro", "Reviewer", "RISK_REVIEWER"):
            err = self.run_cli(
                "approve", "--repo", str(self.repo), "--id", d_crit["id"], "--reviewer", "reviewer",
                "--second-reviewer", "risk_reviewer", "--human-approver", duplicate_human,
                now=t0 + 22, ok=False,
            )
            self.assertEqual(err["error"], "human_authority_required")
        crit_ok = self.run_cli(
            "approve", "--repo", str(self.repo), "--id", d_crit["id"], "--reviewer", "reviewer",
            "--second-reviewer", "risk_reviewer", "--human-approver", "maintainer", now=t0 + 25,
        )
        self.assertEqual(crit_ok["status"], "approved")

        # Outcome tracking + superseding validation + withdrawal + re-drafting same incident_key.
        out = self.run_cli("record-outcome", "--repo", str(self.repo), "--id", d1["id"], "--result", "helped")
        self.assertEqual(out["helped_count"], 1)
        err = self.run_cli(
            "withdraw", "--repo", str(self.repo), "--id", d1["id"], "--reason", "Self",
            "--superseded-by", d1["id"], ok=False,
        )
        self.assertEqual(err["error"], "invalid_superseder")
        err = self.run_cli(
            "withdraw", "--repo", str(self.repo), "--id", d1["id"], "--reason", "Missing",
            "--superseded-by", "L-missing", ok=False,
        )
        self.assertEqual(err["error"], "invalid_superseder")
        self.run_cli(
            "withdraw", "--repo", str(self.repo), "--id", d1["id"],
            "--reason", "Replaced by new parser", "--superseded-by", d_crit["id"],
        )
        # Re-withdrawing already superseded lesson is rejected.
        err = self.run_cli(
            "withdraw", "--repo", str(self.repo), "--id", d1["id"], "--reason", "Again", ok=False,
        )
        self.assertEqual(err["error"], "invalid_state")
        after_withdraw = self.run_cli(
            "retrieve", "--repo", str(self.repo), "--risk", "routine", "--path", "src/csv/parser.py",
        )
        self.assertEqual(after_withdraw["lessons"], [])
        # A fresh draft reusing a withdrawn incident_key is allowed.
        d1_redraft = self.run_cli(
            "draft", "--repo", str(self.repo), "--title", "Quote CSV headers v2", "--risk", "routine",
            "--scope", "src/csv", "--summary", "Updated parser rule",
            "--guidance", "Use strict dialect", "--check-cmd", "pytest tests/test_csv.py",
            "--author", "coder", "--incident-key", "inc-csv-1", now=t0 + 60,
        )
        self.assertFalse(d1_redraft["deduplicated"])
        self.assertNotEqual(d1_redraft["id"], d1["id"])

        # Boundary-clock 30-day draft expiry.
        d_exp = self.run_cli(
            "draft", "--repo", str(self.repo), "--title", "Stale draft", "--risk", "routine",
            "--scope", "*", "--summary", "Old", "--guidance", "Old", "--check-cmd", "true", now=t0,
        )
        err = self.run_cli(
            "verify", "--repo", str(self.repo), "--id", d_exp["id"], "--exit-code", "0",
            "--evidence", "late", now=t0 + 30 * 24 * 3600, ok=False,
        )
        self.assertEqual(err["error"], "draft_expired")

        # Tampering with immutable content OR lifecycle metadata (status, reviewer, counters) is caught.
        for column, value in (
            ("guidance", "Tampered!"),
            ("status", "withdrawn"),
            ("reviewer_1", "spoofed"),
            ("helped_count", 99),
            ("verified_exit", 1),
        ):
            with self.subTest(tampered_column=column):
                backup = db_file.read_bytes()
                try:
                    conn = sqlite3.connect(str(db_file))
                    conn.execute(f"UPDATE lessons SET {column} = ? WHERE id = ?", (value, d_crit["id"]))
                    conn.commit()
                    conn.close()
                    doc_err = self.run_cli("doctor", "--repo", str(self.repo), ok=False)
                    self.assertEqual(doc_err["error"], "integrity_error")
                    if column != "status":
                        ret_err = self.run_cli(
                            "retrieve", "--repo", str(self.repo), "--risk", "critical",
                            "--path", "src/orders/pay.py", ok=False,
                        )
                        self.assertEqual(ret_err["error"], "integrity_error")
                finally:
                    db_file.write_bytes(backup)

        # Direct SQLite flip of draft -> approved is caught by retrieve & doctor.
        backup = db_file.read_bytes()
        try:
            conn = sqlite3.connect(str(db_file))
            conn.execute("UPDATE lessons SET status = 'approved' WHERE id = ?", (d1_redraft["id"],))
            conn.commit()
            conn.close()
            self.assertEqual(
                self.run_cli("retrieve", "--repo", str(self.repo), "--risk", "critical", "--path", "src/csv/a.py", ok=False)["error"],
                "integrity_error",
            )
        finally:
            db_file.write_bytes(backup)

        # Disable & delete data cleanly without affecting other_repo.
        disabled = self.run_cli("disable", "--repo", str(self.repo), "--delete-data")
        self.assertTrue(disabled["deleted"])
        self.assertFalse(db_file.exists())

    def test_scope_bypasses_dot_paths_symlinks_uri_chars_limit_and_corrupt_db(self) -> None:
        enabled = self.run_cli("enable", "--repo", str(self.repo))

        # Scope guard rejects normalization, case, backslash, and parent-dir bypasses.
        for bad_scope in (
            "skills/agent-crew/SKILL.md",
            "skills//agent-crew/SKILL.md",
            "skills/./agent-crew/SKILL.md",
            "SKILLS/agent-crew/SKILL.md",
            "skills",
            "roles//coder.md",
            "roles/./coder.md",
            "Roles/coder.md",
            "skills\\agent-crew\\SKILL.md",
            "../outside",
            "/etc/passwd",
        ):
            with self.subTest(bad_scope=bad_scope):
                err = self.run_cli(
                    "draft", "--repo", str(self.repo), "--title", "Bad scope", "--risk", "routine",
                    "--scope", bad_scope, "--summary", "S", "--guidance", "G", "--check-cmd", "true",
                    ok=False,
                )
                self.assertIn(err["error"], ("core_prompt_mutation_forbidden", "invalid_scope"))

        # Legitimate dot-directories (e.g. .github/workflows) are preserved, not stripped by lstrip("./").
        d_dot = self.run_cli(
            "draft", "--repo", str(self.repo), "--title", "Pin actions", "--risk", "routine",
            "--scope", "./.github/workflows", "--summary", "Unpinned action",
            "--guidance", "Pin action SHA", "--check-cmd", "true",
        )
        self.run_cli("verify", "--repo", str(self.repo), "--id", d_dot["id"], "--exit-code", "0", "--evidence", "ok")
        self.run_cli("approve", "--repo", str(self.repo), "--id", d_dot["id"], "--reviewer", "reviewer")
        res = self.run_cli("retrieve", "--repo", str(self.repo), "--risk", "routine", "--path", ".github/workflows/ci.yml")
        self.assertEqual(len(res["lessons"]), 1)
        self.assertEqual(res["lessons"][0]["scope"], ".github/workflows")

        # Negative --limit is rejected.
        err = self.run_cli("retrieve", "--repo", str(self.repo), "--limit", "-1", ok=False)
        self.assertEqual(err["error"], "invalid_limit")

        # Relative XDG_STATE_HOME is rejected.
        orig_state = self.env["XDG_STATE_HOME"]
        self.env["XDG_STATE_HOME"] = "relative/state"
        err = self.run_cli("retrieve", "--repo", str(self.repo), ok=False)
        self.assertEqual(err["error"], "invalid_state_home")

        # URI special characters (?, #, %) in XDG_STATE_HOME work cleanly in read-only retrieve/doctor.
        special_state = self.root / "state?a=1#frag%20"
        special_state.mkdir()
        self.env["XDG_STATE_HOME"] = str(special_state)
        self.run_cli("enable", "--repo", str(self.other_repo))
        d_uri = self.run_cli(
            "draft", "--repo", str(self.other_repo), "--title", "URI test", "--risk", "routine",
            "--scope", "*", "--summary", "S", "--guidance", "G", "--check-cmd", "true",
        )
        self.run_cli("verify", "--repo", str(self.other_repo), "--id", d_uri["id"], "--exit-code", "0", "--evidence", "ok")
        self.run_cli("approve", "--repo", str(self.other_repo), "--id", d_uri["id"], "--reviewer", "reviewer")
        uri_res = self.run_cli("retrieve", "--repo", str(self.other_repo), "--risk", "routine")
        self.assertEqual([item["id"] for item in uri_res["lessons"]], [d_uri["id"]])
        self.assertTrue(self.run_cli("doctor", "--repo", str(self.other_repo))["ok"])
        self.env["XDG_STATE_HOME"] = orig_state

        # Corrupted SQLite file yields structured JSON error, never an unhandled traceback.
        db_file = self.state / "agent-crew/addons/learning/projects" / enabled["project_id"] / "lessons.sqlite3"
        db_file.write_bytes(b"not a sqlite database")
        corrupt = self.run_cli("retrieve", "--repo", str(self.repo), ok=False)
        self.assertEqual(corrupt["error"], "storage_error")

        # Symlinked .agent-crew directory inside a repository is refused.
        sym_repo = self.root / "sym-repo"
        outside = self.root / "outside-dir"
        sym_repo.mkdir()
        outside.mkdir()
        (sym_repo / ".agent-crew").symlink_to(outside, target_is_directory=True)
        sym_err = self.run_cli("enable", "--repo", str(sym_repo), ok=False)
        self.assertEqual(sym_err["error"], "symlink_forbidden")
        self.assertEqual(list(outside.iterdir()), [])


class LearningAddonPackagingAndEvalTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        tmp = tempfile.TemporaryDirectory(prefix="agent-crew-learning-dist-")
        cls.addClassCleanup(tmp.cleanup)
        cls.dist = Path(tmp.name).resolve() / "dist"
        subprocess.run(
            [sys.executable, str(BUILD), "--version", FIRST, "--output", str(cls.dist)],
            cwd=ROOT,
            env={"HOME": tmp.name, "TMPDIR": tmp.name, "PATH": SYSTEM_PATH, "LC_ALL": "C"},
            check=True,
            capture_output=True,
            text=True,
            timeout=40,
        )

    def test_learning_addon_installs_companion_skill_and_rolls_back_without_touching_core(self) -> None:
        with tempfile.TemporaryDirectory(prefix="agent-crew-learning-home-") as tmp:
            root = Path(tmp).resolve()
            home = root / "home"
            state = root / "state"
            data = root / "data"
            for d in (home, state, data):
                d.mkdir()
            env = {
                "HOME": str(home),
                "XDG_STATE_HOME": str(state),
                "XDG_DATA_HOME": str(data),
                "PATH": f"{Path(sys.executable).parent}:{SYSTEM_PATH}",
                "LC_ALL": "C",
            }
            installer = self.dist / "install.sh"
            core_bundle = self.dist / "agent-crew.tar.gz"
            learn_bundle = self.dist / "agent-crew-addon-learning.tar.gz"
            self.assertTrue(learn_bundle.is_file())

            # Install Core first.
            subprocess.run(
                [SH, str(installer), "--target", "both", "--bundle", str(core_bundle)],
                cwd=root, env=env, check=True, capture_output=True, text=True,
            )
            core_home = path_snapshot(home)
            self.assertFalse((home / ".claude/skills/agent-crew-learning/SKILL.md").exists())

            # Install learning addon offline: installs shared CLI + companion skill in codex & claude.
            subprocess.run(
                [SH, str(installer), "--target", "both", "--addon", "learning",
                 "--addon-bundle", str(learn_bundle)],
                cwd=root, env=env, check=True, capture_output=True, text=True,
            )
            self.assertTrue((data / "agent-crew/addons/learning/bin/crew-lessons.py").is_file())
            self.assertTrue((home / ".agents/skills/agent-crew-learning/SKILL.md").is_file())
            self.assertTrue((home / ".claude/skills/agent-crew-learning/SKILL.md").is_file())

            # --check and --doctor both succeed offline (including on macOS via Python 3.11+ on PATH).
            subprocess.run(
                [SH, str(installer), "--target", "both", "--addon", "learning",
                 "--addon-bundle", str(learn_bundle), "--check"],
                cwd=root, env=env, check=True, capture_output=True, text=True,
            )
            doc = subprocess.run(
                [SH, str(installer), "--target", "both", "--doctor"],
                cwd=root, env=env, check=True, capture_output=True, text=True,
            )
            self.assertIn("PASS [addon:learning] ADDON_OK", doc.stdout)

            # Isolated addon rollback removes learning CLI & companion skill while Core remains intact.
            subprocess.run(
                [SH, str(installer), "--target", "both", "--addon", "learning", "--rollback"],
                cwd=root, env=env, check=True, capture_output=True, text=True,
            )
            self.assertEqual(path_snapshot(home), core_home)
            self.assertFalse((data / "agent-crew/addons/learning").exists())
            subprocess.run(
                [SH, str(installer), "--target", "both", "--bundle", str(core_bundle), "--check"],
                cwd=root, env=env, check=True, capture_output=True, text=True,
            )

    def test_live_eval_preflight_and_release_gate_support_addons_strictly(self) -> None:
        with tempfile.TemporaryDirectory(prefix="agent-crew-eval-addon-") as tmp:
            root = Path(tmp).resolve()
            installer = self.dist / "install.sh"
            bundle = self.dist / "agent-crew.tar.gz"
            learn_bundle = self.dist / "agent-crew-addon-learning.tar.gz"

            core_env = live_eval.setup_environment(root / "core-only")
            self.assertIn("XDG_DATA_HOME", core_env)
            core_roles = live_eval.preflight("claude", core_env, installer, bundle, "balanced")
            self.assertEqual(len(core_roles), 14)

            addon_env = live_eval.setup_environment(root / "core-plus-learning")
            addon_roles = live_eval.preflight(
                "claude", addon_env, installer, bundle, "balanced",
                addon_bundles=(("learning", learn_bundle),),
            )
            self.assertEqual(addon_roles, core_roles)
            skill_dir, _ = live_eval.package_layout("claude", addon_env)
            self.assertTrue((skill_dir / "agent-crew/SKILL.md").is_file())
            self.assertTrue((skill_dir / "agent-crew-learning/SKILL.md").is_file())

            # Unexpected stray skill is still rejected even when addons are supplied.
            stray = skill_dir / "unexpected-skill/SKILL.md"
            stray.parent.mkdir(parents=True)
            stray.write_text("---\nname: unexpected-skill\ndescription: stray\n---\n", encoding="utf-8")
            with self.assertRaisesRegex(live_eval.EvaluationError, "expected skill catalog"):
                live_eval.preflight(
                    "claude", addon_env, installer, bundle, "balanced",
                    addon_bundles=(("learning", learn_bundle),),
                )

            # release_gate accepts valid report['assets']['balanced']['addons'] and rejects invalid ones.
            policies = check_evidence.source_roles()["claude"]
            sample_report = {
                "schema_version": 2,
                "producer_commit": "a" * 40,
                "client": "claude",
                "client_version": "2.1.0",
                "suite": "supplemental",
                "live_requested": False,
                "status": "unverified",
                "runtime_limit": 2,
                "assets": {
                    "balanced": {
                        "installer_sha256": "1" * 64,
                        "bundle_sha256": "2" * 64,
                        "installed_roles": sorted(policies["balanced"][1]),
                        "installed_skills": sorted(check_evidence.SKILLS),
                        "addons": {"learning": "3" * 64},
                    },
                },
                "runs": [],
            }
            release_gate.report_strings(sample_report, "claude", policies, {})
            sample_report["assets"]["balanced"]["addons"] = {"learning": "not-a-sha"}
            with self.assertRaises(release_gate.GateError):
                release_gate.report_strings(sample_report, "claude", policies, {})


if __name__ == "__main__":
    unittest.main()
