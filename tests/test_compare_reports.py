"""Offline controls for the paired comparison of role-evaluation reports."""

from contextlib import redirect_stderr, redirect_stdout
from fractions import Fraction
import io
import json
from pathlib import Path
import random
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))

from accounting import COST
from compare_reports import compare, main

UNMEASURED = "noise floor not measured, repeat the unchanged version"


def group(case, passed, **extra):
    return {"case": case, "roles": ["reviewer"], "passed": passed, **extra}


def report(passes, **extra):
    """A report whose case N passed when character N is 1."""
    return {
        "suite": "role-prompts", "live_requested": True, "client": "claude", "cases_sha256": "c" * 64,
        "status": "incomplete" if "0" in passes else "selected_roles_passed",
        "groups": [group(f"case-{number:03}", mark == "1") for number, mark in enumerate(passes)], **extra,
    }


def without(field):
    value = report("10")
    del value[field]
    return value


class CompareTests(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.folder = Path(folder.name)
        self.count = 0

    def file(self, value):
        self.count += 1
        path = self.folder / f"report-{self.count}.json"
        path.write_text(value if isinstance(value, str) else json.dumps(value))
        return str(path)

    def command(self, *arguments):
        output, errors = io.StringIO(), io.StringIO()
        with redirect_stdout(output), redirect_stderr(errors):
            try:
                code = main(list(arguments))
            except SystemExit as stop:
                code = stop.code
        return code, output.getvalue(), errors.getvalue()

    def sides(self, a, b):
        return ["--a", *map(self.file, a), "--b", *map(self.file, b)]

    def json(self, *arguments, code=0):
        actual, output, errors = self.command(*arguments, "--json")
        self.assertEqual((actual, errors), (code, ""))
        self.assertTrue(output.startswith("{"), "no JSON object was printed")
        return json.loads(output)

    def test_mcnemar_matches_a_textbook_example(self):
        a = report("1" * 59 + "1" * 6 + "0" * 16 + "0" * 80)
        b = report("1" * 59 + "0" * 6 + "1" * 16 + "0" * 80)
        result = compare([a], [b], seed=0, boot=100)
        self.assertEqual(result.get("mcnemar_p"), Fraction(13757, 262144))
        self.assertEqual(result["delta"], Fraction(10, 161))
        self.assertIsNone(result["interval"])
        self.assertEqual((len(result["regressed"]), len(result["improved"])), (6, 16))

    def test_identical_reports_give_no_result(self):
        arguments = self.sides([report("110")], [report("110")])
        result = self.json(*arguments)
        self.assertEqual((result["delta"], result["mcnemar_p"], result["verdict"]), (0, 1, "no result"))
        self.assertIsNone(result["noise_floor"])
        self.assertEqual(result["conditions_differ"], [])
        code, output, _ = self.command(*arguments)
        self.assertEqual(code, 0)
        self.assertIn("no result", output)

    def test_one_report_per_side_has_no_noise_floor(self):
        result = self.json(*self.sides([report("100")], [report("110")]))
        self.assertEqual(result["verdict"], UNMEASURED)
        self.assertIsNone(result["noise_floor"])
        self.assertEqual(result["pass_rate"], {"a": 1 / 3, "b": 2 / 3})
        self.assertEqual(result["cases"]["case-001"], {"a": 0, "b": 1})
        self.assertEqual((result["regressed"], result["improved"]), ([], ["case-001"]))

    def test_delta_must_exceed_the_noise_floor(self):
        a = [report("110000"), report("111100")]
        for passes, delta, verdict in (("111110", Fraction(1, 3), "no result"),
                                       ("111111", Fraction(1, 2), "difference")):
            with self.subTest(passes=passes):
                result = compare(a, [report(passes)], seed=0, boot=100)
                self.assertEqual(result.get("delta"), delta)
                self.assertEqual(result["noise_floor"], Fraction(1, 3))
                self.assertEqual(result["verdict"], verdict)
                self.assertIsNone(result["mcnemar_p"])

    def test_the_noisier_side_sets_the_floor(self):
        quiet, noisy = [report("1100"), report("1100")], [report("1110"), report("0000")]
        for a, b in ((quiet, noisy), (noisy, quiet)):
            self.assertEqual(compare(a, b, seed=0, boot=100).get("noise_floor"), Fraction(3, 4))

    def test_interval_resamples_whole_cases_and_ignores_input_order(self):
        a = [report("110100"), report("100110")]
        b = [report("011111"), report("111001")]
        result = self.json(*self.sides(a, b), "--seed", "17068", "--boot", "200")
        differences = [Fraction(count, 2) for count in (-1, 1, 2, -1, 0, 2)]
        # With this seed the neighbours of both percentile positions hold other values.
        generator = random.Random(17068)
        draws = sorted(sum(generator.choices(differences, k=6)) / 6 for _ in range(200))
        self.assertEqual(result["interval"], [float(draws[5]), float(draws[194])])

        def turned(reports):
            return [{**value, "groups": value["groups"][::-1]} for value in reports[::-1]]
        again = self.json(*self.sides(turned(a), turned(b)), "--seed", "17068", "--boot", "200")
        self.assertEqual(again, result)

    def test_a_complete_reversal_has_a_point_interval(self):
        result = self.json(*self.sides([report("000")] * 2, [report("111")] * 2))
        self.assertEqual(result["interval"], [1, 1])
        self.assertEqual(result["verdict"], "difference")

    def test_no_regression_fails_on_one_worse_case_even_when_the_rate_is_equal(self):
        arguments = self.sides([report("10")], [report("01")])
        result = self.json(*arguments, "--no-regression", code=1)
        self.assertEqual((result["delta"], result["regressed"], result["improved"]), (0, ["case-000"], ["case-001"]))
        self.json(*arguments)
        self.json(*self.sides([report("10")], [report("11")]), "--no-regression")

    def test_cost_is_a_total_only_when_every_session_is_priced_alike(self):
        def priced(*costs):
            return {**report("11"), "groups": [
                group(f"case-{n}", True, **({} if cost is None else {"cost": cost})) for n, cost in enumerate(costs)]}

        def usd(amount, **change):
            return {"unit": "USD", "source": "client_estimate", "amount": amount, **change}
        whole = priced(usd(0.25), usd(1))
        for name, other in {
            "null amount": priced(usd(0.25), usd(None)), "no field": priced(usd(0.25), None),
            "older report": priced(None, None), "other unit": priced(usd(1), usd(1, unit="credits")),
            "other source": priced(usd(1), usd(1, source="invoice")), "negative": priced(usd(1), usd(-1)),
            "boolean": priced(usd(1), usd(True)), "not finite": priced(usd(1), usd(float("nan"))),
            "infinite": priced(usd(1), usd(float("inf"))), "text": priced(usd(1), usd("1")),
            "not an object": priced(usd(1), 1), "unit is not text": priced(usd(1, unit=[]), usd(1, unit=[])),
        }.items():
            with self.subTest(name=name):
                arguments = self.sides([whole, whole], [other])
                result = self.json(*arguments)
                self.assertEqual(result["cost"], {
                    "a": {"amount": 2.5, "unit": "USD", "source": "client_estimate"}, "b": None})
                output = self.command(*arguments)[1]
                self.assertIn("2.5", output)
                self.assertIn("unverified", output)

    def test_the_cost_labels_of_each_client_are_accepted(self):
        for client, (unit, source) in COST.items():
            with self.subTest(client=client):
                cost = {"unit": unit, "source": source, "amount": 0.5}
                value = report("1", client=client, groups=[group("case-000", True, cost=cost)])
                self.assertEqual(self.json(*self.sides([value], [value]))["cost"], {"a": cost, "b": cost})

    def test_differing_conditions_are_noted_and_not_refused(self):
        one = dict(client_version="1", evaluation_source_sha256="1", auth_scope="env",
                   bundle_sha256="1", installer_sha256="1")
        two = {field: "other" for field in one}
        shared = ["auth_scope", "client_version", "evaluation_source_sha256"]
        arguments = self.sides([report("1", **one)], [report("1", **two)])
        self.assertEqual(self.json(*arguments)["conditions_differ"], shared)
        self.assertIn("client_version", self.command(*arguments)[1])
        arguments = self.sides([report("1", **one), report("1", **two)], [report("1", **one)])
        self.assertEqual(self.json(*arguments)["conditions_differ"],
                         [*shared, "bundle_sha256 within A", "installer_sha256 within A"])

    def test_sessions_without_a_case_are_keyed_by_their_roles(self):
        value = report("", groups=[{"roles": ["coder", "coder_pro"], "passed": True}])
        self.assertEqual(self.json(*self.sides([value], [value]))["cases"], {"coder+coder_pro": {"a": 1, "b": 1}})

    def test_repeated_options_keep_every_report(self):
        first, second, other = map(self.file, (report("10"), report("11"), report("11")))
        result = self.json("--a", first, "--a", second, "--b", other)
        self.assertEqual(result["reports"], {"a": 2, "b": 1})
        self.assertEqual(result["pass_rate"]["a"], 0.75)
        # The same file can stand for two repeats.
        self.assertEqual(self.json("--a", first, first, "--b", other)["reports"], {"a": 2, "b": 1})

    def test_other_report_fields_are_never_printed(self):
        value = report("10", observed="Sensitive", reason="Sensitive", client_version="Sensitive")
        value["groups"] = [{**item, "observed": "Sensitive", "criteria": {"Sensitive": True},
                            "cost": {"unit": "Sensitive\x1b", "source": "x", "amount": 1}} for item in value["groups"]]
        arguments = self.sides([value], [report("11")])
        for extra in ([], ["--json"]):
            code, output, errors = self.command(*arguments, *extra)
            self.assertEqual((code, errors), (0, ""))
            self.assertIn("case-001", output)
            self.assertNotIn("Sensitive", output)

    def test_unusable_reports_are_refused(self):
        good = report("10")
        for name, reason, a, b in [
            ("empty file", "as JSON", [""], [good]),
            ("not JSON", "as JSON", ["{"], [good]),
            ("not an object", "JSON object", [[]], [good]),
            ("too deep", "as JSON", ["[" * 200000], [good]),
            ("suite", "role evaluation report", [report("10", suite="other")], [good]),
            ("not live", "live run", [report("10", live_requested=False)], [good]),
            ("live is not a boolean", "live run", [report("10", live_requested=1)], [good]),
            ("blocked", "--b report 1: the run did not finish", [good], [report("10", status="blocked")]),
            ("preflight", "did not finish", [report("10", status="preflight_passed")], [good]),
            ("unknown status", "did not finish", [report("10", status=[])], [good]),
            ("client missing on both sides", "client is missing", [without("client")], [without("client")]),
            ("client is not text", "client is missing", [report("10", client=1)], [report("10", client=1)]),
            ("digest missing on both sides", "cases_sha256 is missing",
             [without("cases_sha256")], [without("cases_sha256")]),
            ("client differs across", "--b report 1: client differs", [good], [report("10", client="codex")]),
            ("client differs within", "--a report 2: client differs", [good, report("10", client="codex")], [good]),
            ("digest differs across", "--b report 1: cases_sha256 differs", [good], [report("10", cases_sha256="d")]),
            ("digest differs within", "--b report 2: cases_sha256 differs",
             [good], [good, report("10", cases_sha256="d")]),
            ("no groups", "no sessions", [report("")], [report("")]),
            ("groups missing", "no sessions", [without("groups")], [good]),
            ("groups are not a list", "no sessions", [report("10", groups={"a": 1})], [good]),
            ("group is not an object", "boolean result", [report("10", groups=[1])], [good]),
            ("passed is not a boolean", "boolean result",
             [report("10", groups=[group("case-000", 1), group("case-001", 0)])], [good]),
            ("case name", "valid case ID", [report("1", groups=[group("Bad case", True)])] * 2, [good]),
            ("case is null", "valid case ID", [report("1", groups=[group(None, True)])], [good]),
            ("case with a line break", "valid case ID", [report("1", groups=[group("case-000\n", True)])], [good]),
            ("role name", "valid case ID", [report("1", groups=[{"roles": ["Bad-Role"], "passed": True}])], [good]),
            ("no roles", "valid case ID", [report("1", groups=[{"roles": [], "passed": True}])], [good]),
            ("roles missing", "valid case ID", [report("1", groups=[{"passed": True}])], [good]),
            ("repeated case", "case-000 appears twice", [report("10", groups=[group("case-000", True)] * 2)], [good]),
            ("cases differ across", "--b report 1: the cases differ", [good], [report("101")]),
            ("cases differ within", "--a report 2: the cases differ", [good, report("1")], [good]),
        ]:
            arguments = self.sides(a, b)
            for extra in ([], ["--json"]):
                with self.subTest(name=name, extra=extra):
                    code, output, errors = self.command(*arguments, *extra)
                    self.assertEqual((code, output), (2, ""))
                    self.assertTrue(errors.startswith("Refused: "), errors)
                    self.assertIn(reason, errors)
        with self.subTest(name="absent file"):
            code, output, errors = self.command("--a", str(self.folder / "absent"), "--b", self.file(good), "--json")
            self.assertEqual((code, output), (2, ""))
            self.assertTrue(errors.startswith("Refused: "), errors)

    def test_bad_usage_is_refused(self):
        arguments = self.sides([report("1")], [report("1")])
        for wrong in (arguments[:2], arguments[2:], [*arguments, "--boot", "99"], [*arguments, "--boot", "100001"],
                      [*arguments, "--seed", "x"], [*arguments, "--no-reg"]):
            with self.subTest(wrong=wrong[2:]):
                code, output, errors = self.command(*wrong)
                self.assertEqual((code, output), (2, ""))
                self.assertIn("usage:", errors)


if __name__ == "__main__":
    unittest.main()
