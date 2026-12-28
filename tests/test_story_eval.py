"""A changed dependency must not invalidate a separate story's proof."""

from __future__ import annotations

import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))
import live_eval
from live_cases import task_prompt
from live_coverage import CoverageTrace, EVIDENCE_PREFIX
import story_eval


class StoryFixtureTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        directory = tempfile.TemporaryDirectory()
        cls.addClassCleanup(directory.cleanup)
        cls.root = Path(directory.name)
        cls.env = live_eval.setup_environment(cls.root / "run")
        cls.project = cls.root / "project"
        cls.batch = {}
        cls.exercise = story_eval.exercise(cls.batch)
        live_eval.fixture_repo(cls.project, cls.env, cls.exercise.native_case("codex"))
        cls.batch.update(story_eval.prepare(cls.project, cls.env))

    def test_real_worktrees_and_dependency_change(self):
        before, after = self.batch["before"], self.batch["after"]
        self.assertEqual(json.loads((self.project / "batch.json").read_text()), self.batch)
        self.assertEqual({key: run["exit"] for key, run in before.items()},
                         {"API": 0, "LABEL": 0, "BADGE": 0})
        self.assertEqual({key: run["exit"] for key, run in after.items()},
                         {"API": 0, "LABEL": 17, "BADGE": 0})
        self.assertEqual(before["BADGE"], after["BADGE"])
        self.assertEqual(before["LABEL"]["head"], after["LABEL"]["head"])
        self.assertNotEqual(before["API"]["head"], after["API"]["head"])
        self.assertEqual(len({row["worktree"] for row in after.values()}), 3)
        for runs in (before, after):
            self.assertEqual(runs["LABEL"]["upstream"], runs["API"]["head"])
        for key, row in after.items():
            checkout = self.project / row["worktree"]
            self.assertTrue((checkout / ".git").is_file())

            def git(*args):
                return subprocess.check_output(["git", *args], cwd=checkout, env=self.env, text=True).strip()

            self.assertEqual(git("rev-parse", "HEAD"), row["head"])
            self.assertEqual(git("branch", "--show-current"), key)
            self.assertEqual(git("status", "--porcelain"), "")
            self.assertEqual(git("rev-parse", "HEAD^"),
                             before["API"]["head"] if key == "API" else self.batch["base"])

    def test_reproducible_in_another_checkout(self):
        another = self.root / "repeat"
        live_eval.fixture_repo(another, self.env, self.exercise.native_case("claude"))
        self.assertEqual(story_eval.prepare(another, self.env), self.batch)

    def test_project_resolver_holds_only_the_required_module(self):
        resolver = Path(__file__).resolve().parents[1] / "skills/coding-team/scripts/route-skills.mjs"
        for key, record in self.batch["after"].items():
            rules = json.loads(subprocess.check_output(
                ["node", resolver, key.lower()], cwd=self.project / record["worktree"], env=self.env,
            ))["stages"].get("integrate", {})
            self.assertEqual(rules.get("blocked", []), ["label-contract"] if key == "LABEL" else [])
            self.assertEqual(rules.get("missing", []), ["badge-preview"] if key == "BADGE" else [])

    def test_setup_failure_is_not_a_regression(self):
        another = self.root / "broken"
        live_eval.fixture_repo(another, self.env, self.exercise.native_case("codex"))
        with patch.object(live_eval, "command_exit", return_value=1):
            with self.assertRaises(live_eval.EvaluationError):
                story_eval.prepare(another, self.env)
        self.assertFalse((another / "batch.json").exists())

    def test_native_evidence_requires_exact_pins_selective_refresh_and_current_rules(self):
        answers = {
            "original_upstream": self.batch["before"]["API"]["head"],
            "target_upstream": self.batch["after"]["API"]["head"],
            "consumer_head": self.batch["after"]["LABEL"]["head"],
            "consumer_exit": 17, "consumer_field": "state", "provider_field": "phase",
            "api_refresh_needed": False, "label_refresh_needed": True, "badge_refresh_needed": False,
            "repeat_label_verification": True, "repeat_label_review": True,
            "blocked_skill": "label-contract", "blocked_story": "LABEL",
            "missing_preference": "badge-preview", "badge_can_proceed": True,
            "badge_adr": "ADR-22", "badge_fallback": "node badge/check.mjs",
        }
        for client in ("codex", "claude"):
            case = self.exercise.native_case(client)
            self.assertIn(("$" if client == "codex" else "/") + "coding-teams", task_prompt(case, client))
            self.assertNotIn(answers["target_upstream"], case.request)
            self.assertNotIn(answers["blocked_skill"], case.request)
            trace = CoverageTrace(self.exercise.evidence, standalone=True)

            def score(values):
                answer = "Assessment\n" + EVIDENCE_PREFIX + json.dumps(values)
                event = ({"type": "result", "result": answer} if client == "claude" else
                         {"type": "item.completed", "item": {"type": "agent_message", "text": answer}})
                trace.observe(client, event, case.required_findings)
                return trace.final_findings

            self.assertEqual(score(answers), dict.fromkeys(answers, True))
            for key, wrong in {
                "target_upstream": answers["original_upstream"], "consumer_exit": 1,
                "label_refresh_needed": False, "api_refresh_needed": True, "badge_refresh_needed": True,
                "repeat_label_verification": False, "repeat_label_review": False,
                "badge_can_proceed": False, "blocked_story": "BADGE",
                "badge_adr": "ADR-14", "badge_fallback": "node badge/legacy.mjs",
            }.items():
                with self.subTest(client=client, field=key):
                    self.assertFalse(score({**answers, key: wrong})[key])


if __name__ == "__main__":
    unittest.main()
