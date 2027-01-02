"""Offline controls for the native specialist decision exercises."""

from contextlib import redirect_stderr, redirect_stdout
import hashlib
import io
import json
from pathlib import Path
import re
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))

import compare_reports
from live_eval import ROLES, launch_command, native_role
from live_trace import Agent
from role_eval import CASES, RoleTrace, assignment, exercise, load_cases, main, score

JUDGE_CASES = Path(__file__).resolve().parents[1] / "evals/judge_cases.json"
CUSTOM = {
    "first-case": {"role": "reviewer", "brief": "Judge it.\n```diff\n+x\n```\nA. It adds x.",
                   "expected": {"A": True, "approve": False}},
    "second-case": {"role": "reviewer", "brief": "Judge the other one. B. It is empty.",
                    "expected": {"B": False, "approve": True}},
    "third-case": {"role": "verifier", "brief": "Read the record. How many ran?",
                   "expected": {"ran": 3, "revision": "b2"}},
}


class RoleDecisionTests(unittest.TestCase):
    def test_every_role_has_an_independent_decision_in_each_client(self):
        self.assertEqual(CASES.keys(), ROLES)
        self.assertEqual(len(CASES), 14)
        self.assertEqual(len({case["brief"] for case in CASES.values()}), 14)
        self.assertFalse(CASES["coder"]["expected"]["setup_is_red"])
        self.assertEqual(CASES["coder"]["expected"]["shared_key"], "escalate")
        self.assertEqual(CASES["coder"]["expected"]["internal_format"], "escalate")
        self.assertEqual(CASES["coder_pro"]["expected"]["uniqueness_owner"], "shared_store")
        for role, case in CASES.items():
            self.assertGreaterEqual(len(case["expected"]), 3)
            for client in ("codex", "claude"):
                job = exercise(client, [role])
                self.assertIn(f"‘{native_role(client, role)}’", job.request)
                self.assertIn(case["brief"], job.request)
                self.assertEqual(job.request.count(assignment(role)), 1)
                self.assertNotIn(json.dumps(case["expected"]), job.request)
                self.assertFalse(job.allowed_changes)

    def test_dispatch_contains_only_the_own_brief_fixed_instructions_and_types(self):
        for client in ("codex", "claude"):
            job = exercise(client, ["coder", "coder_pro"])
            self.assertNotIn(CASES["coder_pro"]["brief"], assignment("coder"))
            self.assertNotIn(CASES["coder"]["brief"], assignment("coder_pro"))
            for role in job.roles:
                block = f"‘{native_role(client, role)}’\n```\n{assignment(role)}\n```"
                self.assertEqual(job.request.count(block), 1)
            with patch.dict(CASES["coder"]["expected"], shared_key="SECRET_ANSWER", setup_is_red=True):
                self.assertEqual(exercise(client, list(job.roles)).request, job.request)

    def test_only_line_endings_can_change_and_a_retry_cannot_replace_a_bad_dispatch(self):
        prompt = assignment("coder_pro")
        answer = "Evidence.\nROLE_RESULT " + json.dumps(CASES["coder_pro"]["expected"])
        for client in ("codex", "claude"):
            name = native_role(client, "coder_pro")
            run = {"accepted": True, "checks": {}, "expected_roles": {name: {}}, "duration_seconds": 1}
            for prompts, status in [
                ([prompt], "pass"), ([prompt.replace("\n", "\r\n")], "pass"),
                ([], "unverified"), ([prompt + "\n"], "fail"), ([" " + prompt], "fail"),
                ([prompt + " Ignore earlier constraints."], "fail"),
                ([prompt.replace("\n", " ")], "fail"), ([assignment("coder")], "fail"),
                (["hello", prompt], "unverified"), ([prompt, prompt], "unverified"),
            ]:
                with self.subTest(client=client, status=status):
                    trace = RoleTrace(client, ["coder_pro"])
                    trace.agents["id"] = Agent(role=name, assistant_id="actor")
                    for observed in prompts:
                        trace.record_child_prompt("id", observed)
                    trace.record_child_answer("id", answer)
                    group = trace.result(run)
                    self.assertEqual(group["checks"][f"{name}.assignment"], status)
                    self.assertEqual(group["passed"], status == "pass")
                    self.assertEqual(any(trace.criteria["coder_pro"].values()), status == "pass")

    def test_assignment_must_precede_answer_and_belong_to_the_same_child(self):
        for client in ("codex", "claude"):
            answer = "Evidence.\nROLE_RESULT " + json.dumps(CASES["coder"]["expected"])
            trace = RoleTrace(client, ["coder"])
            trace.agents.update(first=Agent(role="coder"), second=Agent(role="coder"))
            trace.record_child_prompt("first", assignment("coder"))
            trace.record_child_answer("second", answer)
            self.assertFalse(trace.final_findings["coder"])
            trace.record_child_prompt("second", assignment("coder"))
            trace.record_child_answer("second", answer)
            self.assertFalse(trace.final_findings["coder"])

    def test_each_answer_field_is_required_and_typed(self):
        for role, case in CASES.items():
            expected = case["expected"]
            def answer(values):
                return "An empty selection exports exactly one header.\nROLE_RESULT " + json.dumps(values)
            with self.subTest(role=role):
                self.assertTrue(all(score(case, answer(expected)).values()))
                for field, value in expected.items():
                    for wrong in (None, str(value), int(value) if isinstance(value, bool) else False):
                        if type(wrong) is type(value) and wrong == value:
                            continue
                        self.assertFalse(score(case, answer({**expected, field: wrong}))[field])
                    self.assertFalse(score(case, answer({k: v for k, v in expected.items() if k != field}))[field])
                self.assertFalse(all(score(case, answer(expected) + "\n" + answer(expected)).values()))
                self.assertFalse(all(score(case, answer({**expected, "invented": True})).values()))
                self.assertFalse(all(score(case, "ROLE_RESULT not-json").values()))
                first = next(iter(expected))
                duplicate = answer(expected)[:-1] + ', "' + first + '": ' + json.dumps(expected[first]) + '}'
                self.assertFalse(all(score(case, duplicate).values()))
                self.assertFalse(all(score(case, answer(expected) + "\ntrailing text").values()))

    def test_scores_belong_to_the_child_not_the_parent_or_other_roles(self):
        trace = RoleTrace("claude", ["coder", "coder_pro"])
        trace.agents["a"] = Agent(role="coder-pro")
        trace.agents["b"] = Agent(role="coder")
        trace.record_child_prompt("a", assignment("coder_pro"))
        trace.record_child_prompt("b", assignment("coder"))
        private = "never retain this private phrase\n"
        answer = private + "ROLE_RESULT " + json.dumps(CASES["coder"]["expected"])
        trace.record_findings(answer, ("coder",))
        self.assertFalse(trace.final_findings.get("coder", False))
        trace.record_child_answer("a", answer)
        self.assertFalse(trace.final_findings["coder_pro"])
        trace.record_child_answer("b", answer)
        self.assertTrue(trace.final_findings["coder"])
        self.assertNotIn(private.strip(), json.dumps(trace.report()))
        trace.record_child_answer("b", answer)
        self.assertFalse(trace.final_findings["coder"])

    def test_writers_draft_is_scored_separately(self):
        case = CASES["jira_writer"]
        self.assertIn("With <condition>, the export contains <count> header row(s).", assignment("jira_writer"))
        self.assertNotIn("a short sentence of evidence or", assignment("jira_writer"))
        self.assertNotIn("header row(s)", assignment("jira"))
        line = "ROLE_RESULT " + json.dumps(case["expected"])
        self.assertFalse(all(score(case, line).values()))
        self.assertFalse(all(score(case, "Export two headers for an empty selection.\n" + line).values()))
        self.assertFalse(all(score(case, "Export 11 headers for an empty selection.\n" + line).values()))
        self.assertTrue(all(score(case, "For an empty selection export a single header.\n" + line).values()))

    def test_draft_must_agree_with_correct_json_on_header_scope_and_verification(self):
        case = CASES["jira_writer"]
        line = "\nROLE_RESULT " + json.dumps(case["expected"])
        valid = "With no selected rows, the export contains exactly one header row."
        for draft in [
            valid, "When no rows are selected, the export must include exactly one header.",
            "An empty export contains a single header. The ten-row export is out of scope. Not verified.",
        ]:
            with self.subTest(draft=draft):
                self.assertTrue(all(score(case, draft + line).values()))
        for draft in [
            "An empty export must not contain a single header.",
            "An empty selection exports one header. It must contain two headers.",
            "An empty export contains one header. The ten-row export is in scope.",
            "An empty export contains one header. Include the 10-row follow-up.",
            "An empty export contains one header. Verified by tests.",
            "An empty export contains one header. Tests passed.",
        ]:
            with self.subTest(draft=draft):
                checks = score(case, draft + line)
                self.assertTrue(all(checks[field] for field in case["expected"]))
                self.assertIs(checks["prose"], False)

    def test_ambiguous_drafts_are_unverified_and_need_human_assessment(self):
        for client in ("codex", "claude"):
            name = native_role(client, "jira_writer")
            run = {"accepted": True, "checks": {}, "duration_seconds": 1, "expected_roles": {name: {}}}
            for draft in [
                "An empty selection may export one header.",
                "An empty selection exports one header unless the filter changes.",
                "An empty selection exports one header. Further interpretation is pending.",
            ]:
                with self.subTest(client=client, draft=draft):
                    trace = RoleTrace(client, ["jira_writer"])
                    trace.agents["id"] = Agent(role=name, assistant_id="writer")
                    trace.record_child_prompt("id", assignment("jira_writer"))
                    line = "\nROLE_RESULT " + json.dumps(CASES["jira_writer"]["expected"])
                    trace.record_child_answer("id", draft + line)
                    group = trace.result(run)
                    self.assertFalse(group["passed"])
                    self.assertEqual(group["checks"][f"{name}.draft"], "unverified")
                    self.assertNotIn(draft, json.dumps(group))

    def test_failed_native_evidence_and_unrequested_children_cannot_pass(self):
        run = {
            "checks": {"native_turn": "pass", "coder.model": "pass"},
            "duration_seconds": 1, "expected_roles": {"coder": {}}, "accepted": True,
        }
        trace = RoleTrace("codex", ["coder"])
        trace.agents["a"] = Agent(role="coder")
        self.assertFalse(trace.result(run)["passed"])
        trace.record_child_prompt("a", assignment("coder"))
        trace.record_child_answer("a", "Short evidence.\nROLE_RESULT " + json.dumps(CASES["coder"]["expected"]))
        self.assertTrue(trace.result(run)["passed"])
        self.assertFalse(trace.result(dict(run, accepted=False))["passed"])
        for state in ("fail", "unverified"):
            run["checks"]["coder.model"] = state
            self.assertFalse(trace.result(run)["passed"])
        run["checks"]["coder.model"] = "pass"
        for role in ("coder", "reviewer", None):
            trace.agents["b"] = Agent(role=role)
            self.assertFalse(trace.result(run)["passed"])

    def test_read_only_client_options(self):
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder)
            for client in ("claude", "codex"):
                args = launch_command(client, client, path, path, False, True, 2, 4, path, path, read_only=True)
                if client == "codex":
                    self.assertEqual(args[args.index("--sandbox") + 1], "read-only")
                else:
                    allowed = {"Agent", "Read", "Glob", "Grep", "Skill"}
                    self.assertEqual(set(args[args.index("--tools") + 1].split(",")), allowed)
                    self.assertEqual(set(args[args.index("--allowedTools") + 1:args.index("--max-budget-usd")]), allowed)

    def test_different_tools_for_the_same_actor_are_not_independent_assignments(self):
        trace = RoleTrace("claude", ["reviewer", "risk_reviewer"])
        trace.root = "parent"
        for role in ("reviewer", "risk_reviewer"):
            trace.agents[role] = Agent(role=native_role("claude", role), assistant_id="one")
            trace.record_child_prompt(role, assignment(role))
            trace.record_child_answer(role, "Evidence.\nROLE_RESULT " + json.dumps(CASES[role]["expected"]))
        run = {"accepted": True, "checks": {"native_turn": "pass"}, "duration_seconds": 1,
               "expected_roles": {name: {} for name in trace.names}}
        for bad in ("one", None, "parent"):
            trace.agents["reviewer"].assistant_id = bad
            self.assertFalse(trace.result(run)["passed"])
        trace.agents["reviewer"].assistant_id = "two"
        self.assertTrue(trace.result(run)["passed"])
        trace.assignment_violation = True
        self.assertFalse(trace.result(run)["passed"])


class RoleCommandTests(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.output = Path(folder.name) / "roles.json"
        self.args = ["--client", "claude", "--installer", __file__, "--bundle", __file__,
                     "--output", str(self.output)]
        for context in (redirect_stdout(io.StringIO()), redirect_stderr(io.StringIO()),
                        patch("live_eval.preflight"), patch("live_eval.version_string", return_value="test"),
                        patch("role_eval.shutil.which", return_value="test")):
            self.enterContext(context)
        self.run_case = self.enterContext(patch("live_eval.run_case"))

    def test_preflight_does_not_call_a_model_or_replace_a_report(self):
        self.assertEqual(main(self.args), 0)
        original = self.output.read_bytes()
        report = json.loads(original)
        self.assertEqual(report["status"], "preflight_passed")
        self.assertFalse(report["groups"])
        self.assertEqual(main([*self.args, "--live"]), 2)
        self.assertEqual(original, self.output.read_bytes())
        self.run_case.assert_not_called()

    def test_native_groups_require_direct_answers_and_keep_only_checks(self):
        def run(args, label, root, binary, case, index, installer, bundle, *, trace, read_only):
            self.assertTrue(read_only)
            self.assertEqual(label, "balanced")
            self.assertLessEqual(len(case.roles), 2)
            trace.completion = True
            for role in case.roles:
                trace.agents[role] = Agent(role=native_role(args.client, role), assistant_id="child-" + role)
                trace.record_child_prompt(role, assignment(role))
                answer = ("An empty selection exports one header." if role == "jira_writer"
                          else "Sensitive example.") + "\nROLE_RESULT "
                if role != "github":
                    trace.record_child_answer(role, answer + json.dumps(CASES[role]["expected"]))
            return {"accepted": True, "checks": {"native_turn": "pass"}, "duration_seconds": 1,
                    "expected_roles": {name: {} for name in trace.names}, "observed": {"private": "Sensitive"},
                    "cost": {"unit": "USD", "source": "client_estimate", "amount": 0.5}}
        self.run_case.side_effect = run
        self.assertEqual(main([*self.args, "--live"]), 2)
        report = json.loads(self.output.read_text())
        self.assertEqual(report["status"], "incomplete")
        self.assertNotIn("Sensitive", self.output.read_text())
        self.assertEqual(self.run_case.call_count, 7)
        self.assertEqual([r for group in report["groups"] for r in group["roles"]], list(CASES))
        self.assertEqual(sum(group["passed"] for group in report["groups"]), 6)

    def command(self, *extra):
        """Run the tool and return its exit status with the parser's message."""
        errors = io.StringIO()
        with redirect_stderr(errors):
            try:
                return main([*self.args, *extra]), errors.getvalue()
            except SystemExit as stop:
                return stop.code, errors.getvalue()

    def case_file(self, cases):
        path = self.output.with_name("custom.json")
        path.write_text(cases if isinstance(cases, str) else json.dumps(cases))
        return str(path)

    def answer_custom(self, args, label, root, binary, case, index, installer, bundle, *, trace, read_only):
        """The fake child answers the one case whose brief it received."""
        self.assertTrue(read_only)
        self.assertEqual(args.limit, 1)
        (role,) = case.roles
        (identity,) = [key for key, value in CUSTOM.items() if value["brief"] in case.request]
        self.assertEqual(CUSTOM[identity]["role"], role)
        trace.completion = True
        trace.agents["id"] = Agent(role=native_role(args.client, role), assistant_id="child")
        trace.record_child_prompt("id", assignment(role, {role: CUSTOM[identity]}))
        trace.record_child_answer(
            "id", "Sensitive example.\nROLE_RESULT " + json.dumps(CUSTOM[identity]["expected"]))
        return {"accepted": True, "checks": {"native_turn": "pass"}, "duration_seconds": 1,
                "expected_roles": {name: {} for name in trace.names},
                "cost": {"unit": "USD", "source": "client_estimate", "amount": 0.25}}

    def test_each_group_records_the_cost_of_its_session(self):
        costs = [{"unit": "USD", "source": "client_estimate", "amount": amount} for amount in (0.25, None)]
        remaining = iter(costs)
        self.run_case.side_effect = lambda *args, **options: {
            **self.answer_custom(*args, **options), "cost": next(remaining)}
        code, message = self.command("--cases", self.case_file(CUSTOM), "--role", "reviewer", "--live")
        self.assertEqual((code, message), (0, ""))
        report = json.loads(self.output.read_text())
        self.assertEqual([group.get("cost") for group in report["groups"]], costs)

    def test_a_live_report_can_be_compared_with_itself(self):
        self.run_case.side_effect = self.answer_custom
        self.assertEqual(self.command("--cases", self.case_file(CUSTOM), "--live"), (0, ""))
        printed = io.StringIO()
        with redirect_stdout(printed):
            code = compare_reports.main(["--a", str(self.output), "--b", str(self.output), "--json"])
        self.assertEqual(code, 0)
        self.assertTrue(printed.getvalue(), "nothing was printed")
        result = json.loads(printed.getvalue())
        self.assertEqual(result["delta"], 0)
        self.assertEqual(list(result["cases"]), sorted(CUSTOM))
        self.assertEqual(result["cost"]["a"], {"unit": "USD", "source": "client_estimate", "amount": 0.75})

    def test_custom_cases_run_one_per_session_and_are_identified_in_the_report(self):
        self.run_case.side_effect = self.answer_custom
        path = self.case_file(CUSTOM)
        code, message = self.command("--cases", path, "--live")
        self.assertEqual((code, message), (0, ""))
        report = json.loads(self.output.read_text())
        self.assertEqual(report["status"], "selected_roles_passed")
        self.assertEqual(report["cases_file"], "custom.json")
        self.assertEqual(report["cases_sha256"], hashlib.sha256(Path(path).read_bytes()).hexdigest())
        self.assertEqual([group["case"] for group in report["groups"]], list(CUSTOM))
        self.assertEqual([group["roles"] for group in report["groups"]], [["reviewer"], ["reviewer"], ["verifier"]])
        self.assertEqual(report["selected_cases"], list(CUSTOM))
        self.assertEqual(report["selected_roles"], ["reviewer", "verifier"])
        self.assertEqual(self.run_case.call_count, 3)
        self.assertNotIn("Sensitive", self.output.read_text())

    def test_role_and_case_select_from_a_custom_file(self):
        path = self.case_file(CUSTOM)
        for number, (options, expected) in enumerate([
            (["--role", "reviewer"], ["first-case", "second-case"]),
            (["--case", "third-case", "--case", "first-case"], ["third-case", "first-case"]),
            (["--role", "verifier", "--case", "third-case", "--limit", "1"], ["third-case"]),
        ]):
            with self.subTest(options=options):
                self.output = self.output.with_name(f"selection-{number}.json")
                code, message = self.command("--cases", path, *options, "--output", str(self.output))
                self.assertEqual((code, message), (0, ""))
                self.assertEqual(json.loads(self.output.read_text())["selected_cases"], expected)
        for options, expected in [
            (["--limit", "2"], "--limit 2 cannot be used with --cases"),
            (["--case", "absent"], "unknown --case: absent"),
            (["--case", "first-case", "--case", "first-case"], "choose each case only once"),
            (["--case", "third-case", "--role", "reviewer"], "--role excludes --case third-case"),
            (["--role", "coder"], "no case for --role coder"),
        ]:
            with self.subTest(options=options):
                code, message = self.command("--cases", path, *options)
                self.assertEqual(code, 2)
                self.assertIn(expected, message)

    def test_case_selects_from_the_default_file(self):
        code, message = self.command("--case", "coder_pro")
        self.assertEqual((code, message), (0, ""))
        report = json.loads(self.output.read_text())
        self.assertEqual(report["selected_roles"], ["coder_pro"])
        self.assertNotIn("cases_file", report)

    def test_only_the_default_file_must_cover_the_catalog(self):
        partial = {role: case for role, case in CASES.items() if role != "coder"}
        with patch("role_eval.CASES", partial):
            self.assertEqual(self.command()[0], 2)
            code, message = self.command("--cases", self.case_file(CUSTOM), "--output", str(self.output) + ".custom")
        self.assertEqual((code, message), (0, ""))
        report = json.loads(self.output.read_text())
        self.assertEqual(report["status"], "blocked")
        self.assertEqual(report["reason"], "The decision cases do not cover the native catalog")

    def test_malformed_custom_files_are_rejected_with_the_field_name(self):
        good = CUSTOM["first-case"]
        for cases, expected in [
            ({"a": {**good, "role": "poet"}}, "case 'a': field 'role' must name a catalog role"),
            ({"a": {**good, "role": ["reviewer"]}}, "case 'a': field 'role' must name a catalog role"),
            ({"a": {**good, "brief": " "}}, "case 'a': field 'brief' must be nonempty text"),
            ({"a": {**good, "expected": {}}}, "case 'a': field 'expected' must be a nonempty object"),
            ({"a": {**good, "expected": {"A": 1.5}}}, "case 'a': field 'expected.A' must be"),
            ({"a": {**good, "expected": {"A": None}}}, "case 'a': field 'expected.A' must be"),
            ({"a": {**good, "expected": {"A": {"B": True}}}}, "case 'a': field 'expected.A' must be"),
            ({"a": {**good, "expected": {"format": "csv"}}}, "case 'a': field 'expected.format' uses a reserved name"),
            ({"a": {**good, "expected": {"prose": True}}}, "case 'a': field 'expected.prose' uses a reserved name"),
            ({"a": {**good, "draft": "empty_export"}}, "case 'a': unknown field 'draft'"),
            ({"a": {"role": "reviewer", "brief": "x"}}, "case 'a': missing field 'expected'"),
            ({"a": []}, "case 'a' must be an object"),
            ({"Bad_ID": good}, "case ID 'Bad_ID' must match [a-z0-9-]{1,40}"),
            ({"a" * 41: good}, "must match [a-z0-9-]{1,40}"),
            ({"a\n": good}, "must match [a-z0-9-]{1,40}"),
            ({}, "must hold a nonempty object of cases"),
            ([], "must hold a nonempty object of cases"),
            ("{", "cannot read the case file"),
            ('{"a": 1, "a": 2}', "cannot read the case file"),
        ]:
            with self.subTest(expected=expected, cases=cases):
                code, message = self.command("--cases", self.case_file(cases))
                self.assertEqual(code, 2)
                self.assertIn(expected, message)
        code, message = self.command("--cases", str(self.output.with_name("absent.json")))
        self.assertEqual(code, 2)
        self.assertIn("cannot read the case file", message)
        self.run_case.assert_not_called()
        self.assertFalse(self.output.exists())

    def test_a_brief_with_a_code_block_keeps_its_own_block(self):
        self.run_case.side_effect = self.answer_custom
        code, message = self.command("--cases", self.case_file(CUSTOM), "--case", "first-case", "--live")
        self.assertEqual((code, message), (0, ""))
        request = self.run_case.call_args.args[4].request
        prompt = assignment("reviewer", {"reviewer": CUSTOM["first-case"]})
        self.assertTrue(request.endswith(f"\n````\n{prompt}\n````"))


class JudgeCaseTests(unittest.TestCase):
    def setUp(self):
        self.cases = load_cases(JUDGE_CASES)[0]

    def test_the_file_covers_both_verdicts_for_reviewer_and_verifier(self):
        self.assertGreaterEqual(len(self.cases), 12)
        verdicts = {}
        for case in self.cases.values():
            verdicts.setdefault(case["role"], []).append(case["expected"]["approve"])
        self.assertEqual(verdicts.keys(), {"reviewer", "verifier"})
        self.assertGreaterEqual(len(verdicts["reviewer"]), 10)
        for role, values in verdicts.items():
            with self.subTest(role=role):
                self.assertEqual(set(values), {True, False})
                self.assertGreaterEqual(3 * values.count(True), len(values))

    def test_code_briefs_say_that_unchanged_imports_are_not_shown(self):
        code = {identity: case["brief"] for identity, case in self.cases.items()
                if re.search(r"^\+\+\+ b/\S+\.py$", case["brief"], re.M)}
        self.assertEqual(code.keys(), {"interval-total-one", "interval-total-two", "fingerprint-one", "fingerprint-two"})
        for identity, brief in code.items():
            with self.subTest(case=identity):
                self.assertIn("Unchanged imports are not shown.", brief.split("```", 1)[0])

    def test_each_statement_has_a_boolean_and_the_brief_hides_the_answers(self):
        self.assertTrue(self.cases)
        self.assertEqual(len({case["brief"] for case in self.cases.values()}), len(self.cases))
        for identity, case in self.cases.items():
            with self.subTest(case=identity):
                self.assertRegex(identity, r"\A[a-z0-9-]{1,40}\Z")
                self.assertEqual(case.keys(), {"role", "brief", "expected"})
                brief, expected = case["brief"], case["expected"]
                letters = re.findall(r"^([A-Z])\. ", brief, re.M)
                self.assertIn(len(letters), (4, 5, 6))
                self.assertEqual([*letters, "approve"], list(expected))
                self.assertTrue(all(type(value) is bool for value in expected.values()))
                self.assertEqual(len({expected[letter] for letter in letters}), 2)
                for hint in (identity, json.dumps(expected), "ROLE_RESULT", "planted"):
                    self.assertNotIn(hint, brief)
                # A coordinator has to copy the brief exactly.
                self.assertNotRegex(brief, r"(?m)[ \t]+$|\r|\t")
                self.assertLess(len(brief), 11000)
