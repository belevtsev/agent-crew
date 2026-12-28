"""Exercise the Standard path offline with a coder and a combined verifier."""

from copy import deepcopy
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest

from evals.evidence import accepts_combined_standard, fingerprint
from tools import build


class CombinedStandardTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.files = build.payload()
        cls.rule, cls.events = cls.exercise("value.strip() or '-'")

    @classmethod
    def exercise(cls, expression):
        tmp = tempfile.TemporaryDirectory()
        cls.addClassCleanup(tmp.cleanup)
        root = Path(tmp.name)
        source = root / "labels.py"
        source.write_text("def label(value): return value.strip()\n")
        (root / "check.py").write_text(
            "from labels import label\n"
            "assert label(' abc ') == 'abc', 'control'\n"
            "assert label('   ') == '-', 'blank label'\n"
            "print('passed blank label')\n"
        )

        def check(stage, checkout):
            command = [sys.executable, "-B", "check.py"]
            before = fingerprint(checkout, "base", ["labels.py", "check.py"])
            proc = subprocess.run(command, cwd=checkout, capture_output=True, text=True, timeout=10)
            if before != fingerprint(checkout, "base", ["labels.py", "check.py"]):
                raise AssertionError("The focused check changed its own candidate")
            event = dict(event=stage, revision=before, command=" ".join(command), check="blank",
                         test="check.py", assertion="blank label", ran=True, exit_code=proc.returncode)
            if "AssertionError: blank label" in proc.stderr:
                event.update(assertion_outcome="failed", failed_assertion="blank label")
            elif proc.stdout.strip() == "passed blank label":
                event.update(assertion_outcome="passed")
            return event

        red = check("red", root)
        source.write_text(f"def label(value): return {expression}\n")
        green = check("check", root)
        with tempfile.TemporaryDirectory() as verifier:
            checkout = shutil.copytree(root, Path(verifier) / "snapshot")
            rerun = check("verification", checkout)
            # A reviewer challenges a caller that the focused regression doesn't cover.
            boundary = subprocess.check_output(
                [sys.executable, "-B", "-c", "from labels import label; print(label(' ProjectID '))"],
                cwd=checkout, text=True, timeout=10,
            ).strip()
        rule = dict(level="Standard", bounded=True, risk="low", jira_story=False,
                    material_user_effect=False, separate_review=False, check="blank",
                    baseline=red["revision"])
        candidate = green["revision"]
        assignment = dict(run="check-1", actor="independent", revision=candidate)
        return rule, [
            red, dict(event="implementation", actor="coder", revision=candidate), green,
            dict(**assignment, event="started", role="verifier", combined=True),
            dict(**rerun, run="check-1", actor="independent"),
            dict(**assignment, event="review", verdict="approve" if boundary == "ProjectID" else "changes requested",
                 rationale=f"Expected case-preserving trim to ProjectID, observed {boundary!r}."),
            dict(**assignment, event="finished", outcome="completed"),
        ]

    def test_one_assignment_verifies_then_reviews_on_both_clients(self):
        self.assertEqual(self.events[0].get("failed_assertion"), "blank label")
        self.assertEqual([self.events[i]["exit_code"] for i in (0, 2, 4)], [1, 0, 0])
        for client in build.PLATFORMS:
            with self.subTest(client=client):
                policy = self.files[f"{client}/skills/test-first/references/review-policy.md"].decode()
                row = next(line for line in policy.splitlines() if line.startswith("| Standard |"))
                self.assertEqual(row.split("|")[3].strip(), "`coder`")
                self.assertEqual(row.split("|")[-2].split("`")[1::2], [self.events[3]["role"]])
                combined = next(block for block in policy.split("\n\n") if "genuine red and green" in block)
                for guard in ("only for Standard behavior", "genuine red and green", "no implemented Jira story",
                              "no material user-visible effect", "no stricter separation rule"):
                    self.assertIn(guard, combined)
                self.assertRegex(combined, r"assign both stages to `verifier`.*"
                                           r"passing rerun before diff review.*separate verdict")
                self.assertRegex(policy, r"verifier cannot review.*separate `reviewer` after verification passes")
                self.assertTrue(accepts_combined_standard(self.rule, self.events))

    def test_passing_rerun_cannot_override_a_failing_review(self):
        rule, events = self.exercise("value.strip().lower() or '-'")
        self.assertEqual([events[i]["exit_code"] for i in (0, 2, 4)], [1, 0, 0])
        self.assertEqual(events[5]["verdict"], "changes requested")
        self.assertFalse(accepts_combined_standard(rule, events))

    def test_requires_real_red_green_rerun_and_a_reasoned_approval_in_order(self):
        for i, replacement in (
            (0, {"exit_code": 0}), (0, {"event": "red_exception"}), (1, {"actor": "root"}),
            (2, {"ran": False}), (2, {"command": "different"}), (3, {"combined": False}), (3, {"role": "coder"}),
            (4, {"event": "verifier_waiver"}), (4, {"exit_code": 1}), (4, {"assertion": "weaker"}),
            (4, {"revision": "stale"}), (4, {"ran": False}),
            (5, {"run": "other"}), (5, {"actor": "other"}), (5, {"revision": "stale"}),
            (5, {"verdict": "pending"}), (5, {"verdict": "changes requested"}),
            (5, {"rationale": " "}), (6, {"outcome": "interrupted"}),
        ):
            with self.subTest(step=i, change=replacement):
                events = deepcopy(self.events)
                events[i].update(replacement)
                self.assertFalse(accepts_combined_standard(self.rule, events))
        for omitted in range(len(self.events)):
            events = self.events[:omitted] + self.events[omitted + 1:]
            self.assertFalse(accepts_combined_standard(self.rule, events))
        events = deepcopy(self.events)
        events[4], events[5] = events[5], events[4]
        self.assertFalse(accepts_combined_standard(self.rule, events))

    def test_combined_verifier_must_be_independent(self):
        for actor, accepted in (("independent", True), ("coder", False), ("root", False)):
            with self.subTest(actor=actor):
                events = deepcopy(self.events)
                for event in events[3:]:
                    event["actor"] = actor
                self.assertEqual(accepts_combined_standard(self.rule, events), accepted)

    def test_ineligible_changes_cannot_combine(self):
        for change in (dict(level="Complex"), dict(level="Critical"), dict(bounded=False),
                       dict(risk="high"), dict(jira_story=True), dict(material_user_effect=True),
                       dict(separate_review=True)):
            with self.subTest(change=change):
                self.assertFalse(accepts_combined_standard(self.rule | change, self.events))
