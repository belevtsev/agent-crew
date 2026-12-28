"""Exercise the optional local evaluation report format and asset preflight."""

from copy import deepcopy
import base64
import json
import shutil
from pathlib import Path
import subprocess
import sys
import unittest
from unittest.mock import patch
import zlib

import test_release_evidence as fixture
from native_cost_fixture import seed_codex_cost
from tools import release_gate
from tools.accounting import Attempt


class ReleaseGateTests(fixture.ReleaseFixture):
    def setUp(self):
        super().setUp()
        self.arguments = self.args
        self.entrypoint = self.checkout / "tools/release_gate.py"
        tools = Path(release_gate.__file__).parent
        with patch.object(sys, "path", [str(tools), *sys.path]):
            coverage = release_gate.coverage_module()
        main_reports, self.reports = self.reports, {}
        for client, main in main_reports.items():
            main["cost_per_accepted_by_case"] = []
            self.reports[f"{client}.json"] = main
            supplemental = deepcopy(main)
            del supplemental["prior_attempts"]
            supplemental["schema_version"] = coverage.COVERAGE_VERSION
            supplemental["suite"] = "supplemental"
            supplemental["assets"].pop("premium")
            supplemental["observed_supplemental_roles"] = sorted({
                fixture.gate.native(client, role)
                for case in coverage.SUPPLEMENTAL.values() for role in case.roles
            })
            supplemental["main_matrix_roles"] = sorted(
                fixture.gate.native(client, role) for role in coverage.MAIN_MATRIX_ROLES
            )
            supplemental["all_eight_audit_checks_passed"] = True
            supplemental["runs"] = [
                self.coverage_run(client, case, coverage.VERIFY_AND_GITHUB.name)
                for case in coverage.SUPPLEMENTAL.values()
            ]
            self.reports[f"{client}-coverage.json"] = supplemental
        self.write_reports()

    def coverage_run(self, client, case, verification):
        run = self.run_record(client, "balanced", "audit", 1)
        run["case"] = case.name
        run["expected_supplemental_outcomes"] = sorted(case.evidence)
        run["checks"]["supplemental_git_read_only"] = "pass"
        run["checks"] = {key: value for key, value in run["checks"].items()
                         if key in release_gate.CHECKS}
        observed = run["observed"]
        observed.pop("reported_fixture_facts", None)
        seed = observed["agents"][0]
        observed["agents"] = []
        if not case.roles:
            observed["peak_bound_from_stream"] = 0
        observed["reported_fixture_findings"] = dict.fromkeys(case.evidence, True)
        for logical_role in case.roles:
            role = fixture.gate.native(client, logical_role)
            assignment = self.settings[client]["balanced"][1][role]
            observed["agents"].append({
                **seed, "role": role, "observed_models": [assignment["model"]],
                "observed_effort": assignment["effort"],
                "verification_command_observed": case.name == verification and logical_role == "verifier",
            })
            for suffix in (".invocation", ".model", ".effort"):
                run["checks"][role + suffix] = "pass"
        if client == "codex":
            seed_codex_cost(run)
        else:
            observed["codex_threads_with_usage"] = 0
        if case.name == verification:
            observed["verification_command_exit"] = 0
            observed["verification_candidate_sha256"] = run["final_candidate_sha256"]
            run["checks"]["supplemental_verification_command"] = "pass"
        return run

    def write_reports(self):
        for name, report in self.reports.items():
            (self.arguments.reports / name).write_text(json.dumps(report))

    def run_cli(self, action, *, payload=b"", commit=None, prior=()):
        args = [
            sys.executable, str(self.entrypoint), action, "--commit", commit or self.commit,
            "--candidate", str(self.arguments.candidate), "--baseline", str(self.arguments.baseline),
        ]
        if action == "pack":
            args.extend(("--reports", str(self.arguments.reports)))
            for item in prior:
                args.extend(("--prior-attempt", str(item)))
        return subprocess.run(args, input=payload, capture_output=True, check=False)

    def packed(self) -> bytes:
        result = self.run_cli("pack")
        self.assertEqual(result.returncode, 0, result.stderr.decode())
        self.assertFalse(result.stderr)
        self.assertLess(len(result.stdout), 60_000)
        return result.stdout

    def rejected(self, result, reason):
        self.assertEqual(result.returncode, 2)
        self.assertEqual(result.stdout, b"")
        self.assertIn(reason.encode(), result.stderr)
        self.assertNotIn(fixture.SENSITIVE.encode(), result.stderr)

    def encode_raw(self, value):
        return base64.b64encode(zlib.compress(value))

    def test_roundtrip_is_bounded_and_prints_only_approved_summary(self):
        (self.arguments.reports / "ignored.ndjson").write_text(fixture.SENSITIVE)
        wire = self.packed()
        self.assertEqual(release_gate.decode(wire, self.commit), self.reports)
        checked = self.run_cli("verify", payload=wire)
        self.assertEqual(checked.returncode, 0, checked.stderr.decode())
        result = json.loads(checked.stdout)
        self.assertTrue(result["accepted"])
        self.assertEqual(result["commit"], self.commit)
        self.assertEqual(result["coverage"], {"codex": True, "claude": True})
        self.assertEqual(result["candidate"]["bundle_sha256"],
                         fixture.gate.digest(self.arguments.candidate / "agent-crew.tar.gz"))
        self.assertNotIn(b'"runs"', checked.stdout)
        self.assertNotIn(fixture.SENSITIVE.encode(), checked.stdout)

    def test_no_supplemental_spend_cannot_qualify_on_either_path(self):
        for client in ("codex", "claude"):
            supplemental = self.reports[client + "-coverage.json"]
            original = deepcopy(supplemental)
            for run in supplemental["runs"]:
                run["cost"]["amount"] = None
                run["observed"]["usage"] = {}
                run.pop("duration_seconds")
            self.write_reports()
            self.rejected(self.run_cli("pack"), client + "_coverage_rejected")
            self.rejected(self.run_cli("verify", payload=release_gate.encode(self.reports, self.commit)),
                          client + "_coverage_rejected")
            self.reports[client + "-coverage.json"] = original

    def test_failed_attempt_is_bound_costed_once_and_distinct_from_matched_trials(self):
        main = self.reports["claude.json"]
        identity = {k: main[k] for k in ("producer_commit", "evaluation_source_sha256")}
        attempt = Attempt(self.root, "claude", identity)
        failed = deepcopy(main["runs"][0])
        failed.update(accepted=False, exit_code=1)
        attempt.start("standard", "balanced")
        self.rejected(self.run_cli("pack", prior=[attempt.path]), "report_prior_attempts")
        attempt.finish(failed)
        for _ in range(2):
            attempt.start("standard", "premium")
            attempt.finish(self.run_record("claude", "premium", "standard", 1))
        packed = self.run_cli("pack", prior=[attempt.path])
        self.assertEqual(packed.returncode, 0, packed.stderr)
        checked = self.run_cli("verify", payload=packed.stdout)
        self.assertEqual(checked.returncode, 0, checked.stderr)
        summary = json.loads(checked.stdout)["clients"]["claude"]
        self.assertEqual(summary["prior_collections"], 1)
        self.assertEqual(summary["prior_trials"], 3)
        self.assertEqual(summary["prior_total"], "1.25")
        self.assertEqual(summary["supplemental_total"], "2.50")
        self.assertEqual(summary["qualification_total"], "9.25")
        cost = summary["comparison"]["balanced"]
        self.assertEqual(cost["estimated_cost_per_accepted_change"], "0.25")
        self.assertAlmostEqual(float(cost["including_retries_per_accepted_change"]), 1.75 / 6)
        self.rejected(self.run_cli("pack", prior=[attempt.path, attempt.path]), "report_prior_attempts")
        for corrupt in (
            lambda a: a["runs"].pop(0),
            lambda a: a["runs"].pop(),
            lambda a: a["runs"][1].update(category="other"),
            lambda a: a["runs"][0].update(configuration="premium"),
            lambda a: a["runs"].reverse(),
            lambda a: a.update(producer_commit="d" * 40),
            lambda a: a.update(evaluation_source_sha256="d" * 64),
            lambda a: a.update(unit="unrelated"),
            lambda a: a["runs"][0].update(amount=None),
            lambda a: a["runs"][0].update(duration_seconds=False),
            lambda a: a["runs"][0].update(extra=fixture.SENSITIVE),
        ):
            reports = release_gate.decode(packed.stdout, self.commit)
            corrupt(reports["claude.json"]["prior_attempts"][0])
            self.rejected(self.run_cli("verify", payload=release_gate.encode(reports, self.commit)),
                          "report_prior_attempts")
        reports = release_gate.decode(packed.stdout, self.commit)
        reports["claude.json"]["prior_attempts"][0]["runs"][0]["amount"] = 3
        self.rejected(self.run_cli("verify", payload=release_gate.encode(reports, self.commit)),
                      "native_evidence_rejected")

    def test_read_only_fact_contradictions_fail_pack_and_verify(self):
        wire = self.packed()
        checked = self.run_cli("verify", payload=wire)
        self.assertEqual(checked.returncode, 0, checked.stderr.decode())
        self.assertNotIn(b"reported_fixture_facts", checked.stdout)
        for case, client, contradiction in (
            ("audit", "codex", {"keep_dependency": False, "import_kind": "none"}),
            ("jira-read", "claude", {"status": "Done", "zero_quantity": "accept", "validation_error": "none"}),
        ):
            with self.subTest(case=case, client=client):
                self.reports = release_gate.decode(wire, self.commit)
                rows = self.reports[client + ".json"]["runs"]
                row = next(run for run in rows if run["case"] == case)
                row["observed"]["reported_fixture_facts"].update(contradiction)
                self.write_reports()
                self.rejected(self.run_cli("pack"), "native_evidence_rejected")
                forged = release_gate.encode(self.reports, self.commit)
                self.rejected(self.run_cli("verify", payload=forged), "native_evidence_rejected")

    def test_corrected_candidates_roundtrip_without_private_fields(self):
        for client in ("codex", "claude"):
            self.add_history(self.reports[client + ".json"]["runs"][0], client, corrected=True)
        self.write_reports()
        wire = self.packed()
        self.assertEqual(self.run_cli("verify", payload=wire).returncode, 0)
        for group in ("attempts", "withdrawals"):
            reports = release_gate.decode(wire, self.commit)
            reports["claude.json"]["runs"][0]["test_first"][group].append({"raw": fixture.SENSITIVE})
            self.rejected(self.run_cli("verify", payload=release_gate.encode(reports, self.commit)), "report_fields")

    def test_old_main_reports_and_implementation_ids_on_other_suites_are_rejected(self):
        wire = self.packed()
        for client in ("codex", "claude"):
            reports = release_gate.decode(wire, self.commit)
            reports[client + ".json"]["schema_version"] = 3
            self.rejected(self.run_cli("verify", payload=release_gate.encode(reports, self.commit)),
                          "report_requires_schema_5")
            for suffix in ("", "-coverage"):
                reports = release_gate.decode(wire, self.commit)
                runs = reports[client + suffix + ".json"]["runs"]
                run = next(r for r in runs if "test_first" not in r and r["observed"]["agents"])
                run["observed"]["agents"][0]["actor_id"] = 1
                self.rejected(self.run_cli("verify", payload=release_gate.encode(reports, self.commit)),
                              "report_fields")

    def test_preflight_checks_both_profiles_without_any_reports(self):
        args = [
            sys.executable, str(self.entrypoint), "preflight",
            "--candidate", str(self.arguments.candidate), "--baseline", str(self.arguments.baseline),
        ]
        passed = subprocess.run(args, capture_output=True)
        self.assertEqual(passed.returncode, 0, passed.stderr)
        (self.arguments.baseline / "agent-crew.tar.gz").write_bytes(b"invalid")
        self.rejected(subprocess.run(args, capture_output=True), "assets_unreadable_or_invalid")

    def test_commit_preflight_binds_checkout_and_both_packages(self):
        result = self.run_cli("preflight")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(json.loads(result.stdout)["producer_commit"], self.commit)
        self.rejected(self.run_cli("preflight", commit="de" * 20), "producer_commit")
        self.arguments.candidate, self.arguments.baseline = self.arguments.baseline, self.arguments.candidate
        self.rejected(self.run_cli("preflight"), "asset_")
        self.arguments.candidate, self.arguments.baseline = self.arguments.baseline, self.arguments.candidate
        (self.arguments.candidate / "install.sh").write_text(fixture.SENSITIVE)
        self.rejected(self.run_cli("preflight"), "asset_installer_digest")
        self.rejected(self.run_cli("pack"), "native_evidence_rejected")

    def test_dirty_checkout_refuses_preflight_pack_and_verify(self):
        wire = self.packed()
        for name, staged in (("VERSION", False), ("roles/common.md", True),
                             ("new-input", False), ("tools/ignored.py", False)):
            path = self.checkout / name
            original = path.read_bytes() if path.exists() else None
            with self.subTest(name=name):
                if name == "tools/ignored.py":
                    exclude = self.checkout / ".git/info/exclude"
                    previous = exclude.read_bytes()
                    self.addCleanup(exclude.write_bytes, previous)
                    exclude.write_text("tools/ignored.py\n")
                try:
                    path.write_text(fixture.SENSITIVE)
                    if staged:
                        subprocess.run(["git", "add", name], cwd=self.checkout, check=True)
                    for command in ("preflight", "pack", "verify"):
                        self.rejected(self.run_cli(command, payload=wire),
                                      "producer_commit" if name.endswith(".py") else "checkout_dirty")
                finally:
                    if original is None:
                        path.unlink()
                    else:
                        path.write_bytes(original)
                    if staged:
                        subprocess.run(["git", "add", name], cwd=self.checkout, check=True)

    def test_source_copy_and_in_tree_outputs_cannot_qualify(self):
        local = self.checkout / "dist"
        shutil.copytree(self.arguments.candidate, local)
        self.addCleanup(shutil.rmtree, local)
        self.arguments.candidate = local
        self.rejected(self.run_cli("preflight"), "release_path")
        copy = self.root / "copy"
        shutil.copytree(self.checkout, copy, ignore=shutil.ignore_patterns(".git"))
        self.entrypoint = copy / "tools/release_gate.py"
        self.rejected(self.run_cli("preflight"), "producer_commit")

    def test_verify_rejects_stale_or_absent_producer_fields_in_each_report(self):
        for name in release_gate.SUBJECTS:
            for field, stale in (("producer_commit", "de" * 20), ("evaluation_source_sha256", "de" * 32)):
                for missing in (True, False):
                    with self.subTest(name=name, field=field, missing=missing):
                        reports = deepcopy(self.reports)
                        reports[name].pop(field, None)
                        if not missing:
                            reports[name][field] = stale
                        self.rejected(self.run_cli("verify", payload=release_gate.encode(reports, self.commit)),
                                      "report_provenance")

    def test_repacking_cannot_relabel_a_report_or_use_an_unrelated_checkout(self):
        stale = "de" * 20
        self.rejected(self.run_cli("pack", commit=stale), "producer_commit")
        for report in self.reports.values():
            report["producer_commit"] = stale
        self.write_reports()
        self.rejected(self.run_cli("pack", commit=stale), "producer_commit")

    def test_pack_rechecks_verification_completion_and_review_decisions(self):
        run = self.reports["codex.json"]["runs"][0]
        review = run["review_candidate_evidence"][0]
        review["verdict"] = "pending"
        self.write_reports()
        self.rejected(self.run_cli("pack"), "native_evidence_rejected")
        review["verdict"] = "approve"
        run["test_first"]["verifier_completed_event"] = review["launch_event"]
        self.write_reports()
        self.rejected(self.run_cli("pack"), "native_evidence_rejected")

    def test_codex_review_delay_roundtrip_and_scope(self):
        run = self.reports["codex.json"]["runs"][0]
        self.inferred(run, 42)
        self.write_reports()
        wire = self.packed()
        self.assertEqual(self.run_cli("verify", payload=wire).returncode, 0)
        run["review_candidate_evidence"][0]["verifier_to_launch_ms"] = 0
        self.rejected(self.run_cli("verify", payload=release_gate.encode(self.reports, self.commit)),
                      "native_evidence_rejected")
        for name in ("codex-coverage.json", "claude.json"):
            reports = release_gate.decode(wire, self.commit)
            rows = reports[name]["runs"][0]["review_candidate_evidence"]
            rows.append({"verifier_to_launch_ms": 42})
            self.rejected(self.run_cli("verify", payload=release_gate.encode(reports, self.commit)),
                          "report_fields")

    def test_reviewed_candidate_is_a_digest_only_on_implementation_reviews(self):
        wire = self.packed()
        for name in ("codex.json", "claude-coverage.json"):
            reports = release_gate.decode(wire, self.commit)
            runs = reports[name]["runs"]
            run = next(r for r in runs if r["case"] == "audit") if name == "codex.json" else runs[0]
            run["review_candidate_evidence"].append({"reviewed_candidate_sha256": fixture.SENSITIVE})
            self.rejected(self.run_cli("verify", payload=release_gate.encode(reports, self.commit)),
                          "report_fields")
        reports = release_gate.decode(wire, self.commit)
        row = reports["codex.json"]["runs"][0]["review_candidate_evidence"][0]
        row["reviewed_candidate_sha256"] = fixture.SENSITIVE
        self.rejected(self.run_cli("verify", payload=release_gate.encode(reports, self.commit)),
                      "report_hash")
        del row["reviewed_candidate_sha256"]
        self.rejected(self.run_cli("verify", payload=release_gate.encode(reports, self.commit)),
                      "native_evidence_rejected")

    def test_git_sha256_and_sha1_require_full_object_ids(self):
        for size in (40, 64):
            self.assertIsNotNone(fixture.gate.COMMIT.fullmatch("b" * size))
            self.rejected(self.run_cli("pack", commit="b" * size), "producer_commit")
        for size in (7, 39, 41, 63, 65):
            self.rejected(self.run_cli("pack", commit="b" * size), "commit_sha")

    def test_pack_rejects_missing_reports_and_symlink_input(self):
        expected = self.arguments.reports / "claude-coverage.json"
        original = expected.read_bytes()
        expected.unlink()
        self.rejected(self.run_cli("pack"), "evidence_unavailable_or_invalid")
        other = self.root / "other"
        other.write_bytes(original)
        expected.symlink_to(other)
        self.rejected(self.run_cli("pack"), "report_file")

    def test_pack_rejects_extra_text_or_keys(self):
        observed = self.reports["claude.json"]["runs"][0]["observed"]
        observed["raw_transcript"] = fixture.SENSITIVE
        self.write_reports()
        self.rejected(self.run_cli("pack"), "report_fields")
        observed.pop("raw_transcript")
        observed["usage_scope"] = fixture.SENSITIVE
        self.write_reports()
        self.rejected(self.run_cli("pack"), "report_text")

    def test_test_first_evidence_cannot_carry_logs_or_waive_a_rerun(self):
        proof = self.reports["codex.json"]["runs"][0]["test_first"]
        proof["output"] = fixture.SENSITIVE
        self.write_reports()
        self.rejected(self.run_cli("pack"), "report_fields")
        del proof["output"]
        proof["verifier_event"] = proof["green_event"]
        self.write_reports()
        self.rejected(self.run_cli("pack"), "native_evidence_rejected")

    def test_verify_rechecks_stale_commit_and_exact_assets(self):
        wire = self.packed()
        self.rejected(self.run_cli("verify", payload=wire, commit="de" * 20), "envelope_commit")
        (self.arguments.candidate / "install.sh").write_text("installer changed")
        self.rejected(self.run_cli("verify", payload=wire), "native_evidence_rejected")

    def test_verify_rejects_missing_coverage_and_unverified_native_matrix(self):
        wire = self.packed()
        decoded = release_gate.decode(wire, self.commit)
        decoded["claude-coverage.json"]["runs"].pop()
        tampered = release_gate.encode(decoded, self.commit)
        self.rejected(self.run_cli("verify", payload=tampered), "claude_coverage_rejected")
        decoded = release_gate.decode(wire, self.commit)
        decoded["codex.json"]["runs"][0]["checks"]["native_turn"] = "unverified"
        tampered = release_gate.encode(decoded, self.commit)
        self.rejected(self.run_cli("verify", payload=tampered), "native_evidence_rejected")

    def test_verify_rejects_substituted_coverage_version(self):
        reports = release_gate.decode(self.packed(), self.commit)
        reports["claude-coverage.json"]["client_version"] = "99.0.0"
        self.rejected(self.run_cli("verify", payload=release_gate.encode(reports, self.commit)),
                      "claude_coverage_rejected")

    def test_verify_rejects_unqualified_extra_coverage_agent(self):
        reports = release_gate.decode(self.packed(), self.commit)
        run = reports["claude-coverage.json"]["runs"][0]
        run["observed"]["agents"].append({
            "role": "jira", "observed_models": ["claude-opus-5-6"],
            "observed_effort": "high", "source": "claude_child_assistant_message",
            "completion_observed": True,
        })
        self.rejected(self.run_cli("verify", payload=release_gate.encode(reports, self.commit)),
                      "claude_coverage_child_evidence")

    def test_verify_rejects_paths_unknown_keys_and_duplicate_keys(self):
        wire = self.packed()
        decoded = release_gate.decode(wire, self.commit)
        decoded["../unexpected.json"] = decoded.pop("claude-coverage.json")
        self.rejected(self.run_cli("verify", payload=release_gate.encode(decoded, self.commit)),
                      "envelope_reports")
        payload = b'{"schema_version":1,"schema_version":1,"commit":"example","reports":{}}'
        self.rejected(self.run_cli("verify", payload=self.encode_raw(payload)), "duplicate_json_key")

    def test_verify_rejects_compression_bombs_and_trailing_members(self):
        bomb = self.encode_raw(b"A" * (release_gate.MAX_EXPANDED + 1))
        self.rejected(self.run_cli("verify", payload=bomb), "envelope_expansion")
        trailing = base64.b64encode(zlib.compress(b"{}") + zlib.compress(b"{}"))
        self.rejected(self.run_cli("verify", payload=trailing), "envelope_stream")

    def test_verify_rejects_invalid_wire_and_truncated_compression(self):
        self.rejected(self.run_cli("verify", payload=b"bad*input"), "envelope_encoding")
        self.rejected(self.run_cli("verify", payload=b"A" * (release_gate.MAX_WIRE + 1)), "envelope_size")
        partial = base64.b64encode(zlib.compress(b"{}")[:-1])
        self.rejected(self.run_cli("verify", payload=partial), "envelope_stream")


if __name__ == "__main__":
    unittest.main()
