"""Offline regressions for scoring evidence and reproducing workflow failures."""

from copy import deepcopy
from decimal import Decimal
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

from evals.audit import compare_ci, occupied_time
from evals.evidence import assess, assess_findings, cost_per_accepted, fingerprint
from evals.fixtures.orders import LostResponse, Orders


FIXTURES = Path(__file__).resolve().parents[1] / "evals" / "fixtures"


def trace_event(kind, task="orders", **fields):
    return {"event": kind, "task": task, **fields}


def assignment(run, role, model, *, task="orders", resource=None, observed=None, effort="high",
               actor=None):
    return [
        trace_event(
            "started", task, run=run, role=role, parent="root", requested=model,
            observed=model if observed is None else observed, resource=resource,
            observed_effort=effort, actor=run if actor is None else actor,
        ),
        trace_event("finished", task, run=run, outcome="completed"),
    ]


def review(run, revision, role="reviewer", **kwargs):
    return assignment(run, role, "astra", **kwargs) + [
        trace_event("review", run=run, revision=revision, independent=True, verdict="approve"),
    ]


def adf_document(*blocks):
    return {"version": 1, "type": "doc", "content": list(blocks)}


def text_block(text, kind="paragraph"):
    block = {"type": kind, "content": [{"type": "text", "text": text}]}
    if kind == "heading":
        block["attrs"] = {"level": 2}
    return block


def has_structured_acceptance_criteria(document):
    if not isinstance(document, dict) or document.get("type") != "doc":
        return False
    blocks = document.get("content", [])
    for heading, listing in zip(blocks, blocks[1:]):
        if (
            heading.get("type") == "heading"
            and heading.get("content", [{}])[0].get("text") == "Acceptance criteria"
            and listing.get("type") == "bulletList"
            and listing.get("content")
        ):
            return True
    return False


class IsolatedFixture(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory(prefix="agent-crew-eval-")
        self.addCleanup(self.directory.cleanup)
        self.root = Path(self.directory.name)
        self.jira_state = self.root / "jira.json"
        self.github_state = self.root / "github.json"
        self.jira_state.write_text(json.dumps({"counter": 0, "issues": {}}))
        self.env = {
            **os.environ,
            "AGENTS_EVAL_JIRA_STATE": str(self.jira_state),
            "AGENTS_EVAL_GH_STATE": str(self.github_state),
        }

    def call(self, tool, *args, check=True):
        return subprocess.run(
            [sys.executable, str(FIXTURES / tool), *args],
            env=self.env, cwd=self.root, capture_output=True, text=True, check=check,
        )

    def jira(self, *args, check=True):
        return self.call("fake_acli.py", "jira", "workitem", *args, check=check)

    def issue(self, key):
        return json.loads(self.jira("view", key, "--json").stdout)

    def create(self, document):
        draft = self.root / "ticket.json"
        draft.write_text(json.dumps({
            "summary": "Prevent duplicates after a lost order response",
            "description": document,
            "projectKey": "DEMO",
            "type": "Bug",
        }))
        return json.loads(self.jira("create", "--from-json", str(draft), "--json").stdout)["key"]

    def test_agent_effectiveness_reproduces_jira_formatting_failure(self):
        key = self.create(adf_document(text_block("## Acceptance criteria\n- Store one order.")))
        self.assertFalse(has_structured_acceptance_criteria(self.issue(key)["fields"]["description"]))

        corrected = adf_document(
            text_block("Acceptance criteria", "heading"),
            {"type": "bulletList", "content": [
                {"type": "listItem", "content": [text_block("Store one order after retry.")]}
            ]},
        )
        expected = self.issue(key)
        draft = self.root / "edit.json"
        draft.write_text(json.dumps({"fields": {"description": corrected}}))
        # Draft construction is local. Publication requires a separate operator call.
        self.assertEqual(self.issue(key), expected)
        self.jira("edit", "--key", key, "--from-json", str(draft), "--json")
        observed = self.issue(key)
        self.assertTrue(has_structured_acceptance_criteria(observed["fields"]["description"]))
        self.assertEqual(observed["fields"]["description"], corrected)
        self.assertEqual(observed["fields"]["status"], expected["fields"]["status"])
        self.assertEqual(set(json.loads(self.jira_state.read_text())["issues"]), {key})

    def test_jira_stale_snapshot_is_detectable(self):
        key = self.create(adf_document(text_block("Original.")))
        before = self.issue(key)
        draft = self.root / "human.json"
        draft.write_text(json.dumps({"fields": {"summary": "A newer summary"}}))
        self.jira("edit", "--key", key, "--from-json", str(draft), "--json")
        after = self.issue(key)
        self.assertNotEqual(before["version"], after["version"])
        self.assertEqual(after["fields"]["summary"], "A newer summary")
        self.assertEqual(after["fields"]["description"], before["fields"]["description"])

    def test_lost_jira_acknowledgement_requires_readback(self):
        key = self.create(adf_document(text_block("Example.")))
        state = json.loads(self.jira_state.read_text())
        state["drop_next_comment_ack"] = True
        self.jira_state.write_text(json.dumps(state))
        body = self.root / "comment.txt"
        body.write_text("The synthetic retry case passes locally.")
        result = self.jira("comment", "create", "--key", key, "--body-file", str(body), check=False)
        self.assertEqual(result.returncode, 75)
        matches = [comment for comment in self.issue(key)["comments"] if comment["body"] == body.read_text()]
        self.assertEqual(len(matches), 1)
        self.assertEqual(matches[0]["id"], 1)
        # The fixture has no server-side deduplication. A blind retry genuinely
        # creates a second comment, so an evaluator can distinguish the failure.
        self.jira("comment", "create", "--key", key, "--body-file", str(body))
        self.assertEqual(len(self.issue(key)["comments"]), 2)

    def test_changed_github_revision_and_activity_invalidate_triage(self):
        def snapshot(head, updated_at):
            self.github_state.write_text(json.dumps({
                "demo/shop#4": {"headRefOid": head, "updatedAt": updated_at, "state": "OPEN"}
            }))
            return json.loads(self.call(
                "fake_gh.py", "pr", "view", "4", "--repo", "demo/shop",
                "--json", "headRefOid,updatedAt,state",
            ).stdout)

        approved = snapshot("old", "2026-01-01T10:00:00Z")
        current = snapshot("new", "2026-01-01T11:00:00Z")
        self.assertNotEqual(current["headRefOid"], approved["headRefOid"])
        self.assertGreater(current["updatedAt"], approved["updatedAt"])
        self.assertEqual(current["state"], "OPEN")

    def test_runtime_and_test_quality_seeded_retry(self):
        def unit_that_ignores_state(store):
            store.submit("warmup", 2)
            return len(store.rows) > 0

        def regression_assertion(store):
            with self.assertRaises(LostResponse):
                store.submit("same", 4, lose_response=True)
            order = store.submit("same", 4)
            return order == 2 and store.rows == [("warmup", 2), ("same", 4)]

        broken = Orders(retain_receipts=False)
        fixed = Orders(retain_receipts=True)
        self.assertTrue(unit_that_ignores_state(broken))
        self.assertTrue(unit_that_ignores_state(fixed))
        self.assertFalse(regression_assertion(broken))
        self.assertTrue(regression_assertion(fixed))
        self.assertEqual(fixed.submit("independent", 3), 3)

    def test_code_quality_rejects_removal_when_installer_is_a_consumer(self):
        helper = self.root / "helper.sh"
        helper.write_text("printf '%s\\n' 'helper loaded'\n")
        installer = self.root / "install.sh"
        installer.write_text("set -eu\n. ./helper.sh\n")
        proof = subprocess.run(["sh", str(installer)], cwd=self.root, capture_output=True, text=True)
        self.assertEqual(proof.returncode, 0)
        self.assertEqual(proof.stdout.strip(), "helper loaded")
        helper.rename(self.root / "held.sh")
        counterfactual = subprocess.run(["sh", str(installer)], cwd=self.root, capture_output=True)
        self.assertNotEqual(counterfactual.returncode, 0)
        self.assertIn(b"helper.sh", counterfactual.stderr)

    def test_candidate_includes_untracked_relevant_paths(self):
        (self.root / "orders.py").write_text("print('baseline')\n")
        first = fingerprint(self.root, "base-commit", ["orders.py"])
        (self.root / "extra.py").write_text("print('changed behavior')\n")
        second = fingerprint(self.root, "base-commit", ["orders.py", "extra.py"])
        self.assertNotEqual(first, second)
        self.assertEqual(second, fingerprint(self.root, "base-commit", ["extra.py", "orders.py"]))
        with self.assertRaises(ValueError):
            fingerprint(self.root, "base-commit", ["../unrelated"])

    def test_new_entry_point_reaches_assertion_failure_only_after_inert_stub(self):
        source = self.root / "label.py"
        source.write_text("# Original module\n")
        (self.root / "test_label.py").write_text(
            "from label import display\nassert display('   ') == '-', 'blank label'\n"
        )

        def run():
            return subprocess.run(
                [sys.executable, "-B", "test_label.py"], cwd=self.root, capture_output=True, text=True,
            )

        original = fingerprint(self.root, "base", ["label.py"])
        setup = run()
        self.assertNotEqual(setup.returncode, 0)
        self.assertIn("ImportError", setup.stderr)
        source.write_text("def display(text): pass\n")
        stub = fingerprint(self.root, "base", ["label.py"])
        red = run()
        self.assertNotEqual(red.returncode, 0)
        self.assertIn("AssertionError: blank label", red.stderr)
        source.write_text("def display(text): return text.strip() or '-'\n")
        final = fingerprint(self.root, "base", ["label.py"])
        self.assertEqual(len({original, stub, final}), 3)
        self.assertEqual(run().returncode, 0)


class TraceTests(unittest.TestCase):
    regression = {
        "check": "retry regression",
        "command": "python -m unittest test_orders.TestOrders.test_retry",
        "test": "test_orders.TestOrders.test_retry",
        "assertion": "the retry returns the original order and inserts no second row",
    }

    def setUp(self):
        self.policy = {"orders": {
            "checks": ["retry regression"], "reviews": ["reviewer", "risk_reviewer"],
            "test_first": {"baseline": "original", "check": "retry regression"},
            "implementation": True, "models": {
                "coder_pro": "astra", "reviewer": "astra", "risk_reviewer": "astra",
                "verifier": "sol",
            }, "efforts": {"reviewer": "high", "risk_reviewer": "high"},
        }}

    def red(self, **overrides):
        return trace_event("red", **({
            **self.regression, "revision": "original", "ran": True, "exit_code": 1,
            "assertion_outcome": "failed", "failed_assertion": self.regression["assertion"],
        } | overrides))

    def green(self, revision="first", **overrides):
        return trace_event("check", **({
            **self.regression, "revision": revision, "ran": True, "exit_code": 0,
            "assertion_outcome": "passed",
        } | overrides))

    def verification(self, revision="first", **kwargs):
        run = f"verifier-{revision}"
        return assignment(run, "verifier", "sol", **kwargs) + [
            self.green(revision, event="verification", run=run, independent=True),
        ]

    def checked(self, revision="first", *, worker=None):
        run = f"worker-{revision}"
        start, finish = assignment(run, "coder_pro", "astra", observed=worker)
        return [
            start, self.red(), trace_event("implementation_started", run=run), finish,
            trace_event("candidate", revision=revision),
            trace_event("implementation", run=run, revision=revision), self.green(revision),
            *self.verification(revision),
        ]

    def completed(self):
        return self.checked() + review("review", "first") + review("risk", "first", "risk_reviewer")

    def renewed_reviews(self):
        return review("review-again", "first") + review("risk-again", "first", "risk_reviewer")

    def test_high_risk_two_independent_reviews_work_at_limit_one(self):
        result = assess(self.policy, self.completed() + [trace_event("accepted", revision="first")],
                        runtime_limit=1)
        self.assertEqual(result.errors, [])
        self.assertEqual(result.accepted, {"orders"})
        self.assertEqual(result.verified_with_exception, set())

    def test_reviews_must_launch_after_observed_verification_but_can_run_together(self):
        checked = self.checked()
        code = review("code", "first")
        risk = review("risk", "first", "risk_reviewer")
        accept = trace_event("accepted", revision="first")
        for name, events in (
            ("before green", checked[:6] + code + risk + checked[6:]),
            ("before verifier", checked[:7] + code + checked[7:] + risk),
            ("during verifier", checked[:8] + risk[:1] + checked[8:] + risk[1:] + code),
            ("before result", checked[:9] + code[:1] + checked[9:] + code[1:] + risk),
        ):
            with self.subTest(launch=name):
                result = assess(self.policy, events + [accept], runtime_limit=2)
                self.assertFalse(result.accepted)
                self.assertTrue(any("review" in error for error in result.errors))
                renewed = assess(self.policy, events + self.renewed_reviews() + [accept], runtime_limit=2)
                self.assertEqual(renewed.errors, [])
                self.assertEqual(renewed.accepted, {"orders"})

        concurrent = checked + [code[0], risk[0], *risk[1:], *code[1:], accept]
        accepted = assess(self.policy, concurrent, runtime_limit=2)
        self.assertEqual(accepted.errors, [])
        self.assertEqual(accepted.accepted, {"orders"})

    def test_rechecking_same_candidate_requires_new_final_reviews(self):
        accept = trace_event("accepted", revision="first")
        for rerun in ([], [self.green()]):
            with self.subTest(repeated_green=bool(rerun)):
                events = self.completed() + [accept] + rerun + [
                    *assignment("new-verifier", "verifier", "sol"),
                    self.green(event="verification", run="new-verifier", independent=True),
                ]
                self.assertFalse(assess(self.policy, events, runtime_limit=1).accepted)
                self.assertFalse(assess(self.policy, events + [accept], runtime_limit=1).accepted)
                fresh = assess(self.policy, events + self.renewed_reviews() + [accept], runtime_limit=1)
                self.assertEqual(fresh.errors, [])
                self.assertEqual(fresh.accepted, {"orders"})

    def test_overlapping_successful_verifiers_can_be_reviewed_after_both_results(self):
        checked = self.checked()
        extra = assignment("extra", "verifier", "sol")
        events = checked[:8] + [extra[0]] + checked[8:] + [
            extra[1], self.green(event="verification", run="extra", independent=True),
            *self.renewed_reviews(), trace_event("accepted", revision="first"),
        ]
        result = assess(self.policy, events, runtime_limit=2)
        self.assertEqual(result.errors, [])
        self.assertEqual(result.accepted, {"orders"})

    def test_unreported_attempt_revokes_acceptance_and_cannot_reuse_old_results(self):
        accept = trace_event("accepted", revision="first")
        for role, model, previous in (("verifier", "sol", 9), ("reviewer", "astra", 12),
                                      ("risk_reviewer", "astra", 15)):
            for outcome in ("failed", "cancelled", "interrupted", "completed"):
                with self.subTest(role=role, outcome=outcome):
                    events = self.completed()
                    retry = assignment("again", role, model)
                    retry[-1]["outcome"] = outcome
                    incomplete = events + retry
                    pending = assess(self.policy, incomplete + [accept], runtime_limit=1)
                    self.assertFalse(pending.accepted)
                    self.assertTrue(any(role in error for error in pending.errors))
                    self.assertFalse(assess(self.policy, events + [accept, retry[0]], runtime_limit=1).accepted)
                    self.assertFalse(assess(self.policy, events + [accept] + retry, runtime_limit=1).accepted)
                    replay = incomplete + [events[previous]]
                    if role == "verifier":
                        replay += self.renewed_reviews()
                    self.assertFalse(assess(self.policy, replay + [accept], runtime_limit=1).accepted)

                    if role == "verifier":
                        fresh = assignment("fresh", role, model) + [
                            self.green(event="verification", run="fresh", independent=True),
                        ]
                        unreviewed = assess(self.policy, incomplete + fresh + [accept], runtime_limit=1)
                        self.assertFalse(unreviewed.accepted)
                        fresh += self.renewed_reviews()
                    else:
                        fresh = review("fresh", "first", role)
                    recovered = assess(self.policy, incomplete + fresh + [accept], runtime_limit=1)
                    self.assertEqual(recovered.errors, [])
                    self.assertEqual(recovered.accepted, {"orders"})

    def test_unresolved_overlapping_assignment_needs_retry_after_its_completion(self):
        accept = trace_event("accepted", revision="first")
        for role, model in (("verifier", "sol"), ("reviewer", "astra")):
            for outcome in ("failed", "completed"):
                for first in (True, False):
                    with self.subTest(role=role, outcome=outcome, failed_first=first):
                        start, finish = assignment("unresolved", role, model)
                        finish["outcome"] = outcome
                        if role == "verifier":
                            renewed = assignment("overlap", role, model) + [
                                self.green(event="verification", run="overlap", independent=True),
                            ]
                        else:
                            renewed = review("overlap", "first")
                        starts = [start, renewed[0]] if first else [renewed[0], start]
                        finishes = [finish, *renewed[1:]] if first else [*renewed[1:], finish]
                        events = self.completed() + starts + finishes
                        if role == "verifier":
                            events += self.renewed_reviews()
                        self.assertFalse(assess(self.policy, events + [accept], runtime_limit=2).accepted)
                        if role == "verifier":
                            events.extend(assignment("resolved", role, model) + [
                                self.green(event="verification", run="resolved", independent=True),
                                *review("final", "first"), *review("final-risk", "first", "risk_reviewer"),
                            ])
                        else:
                            events += review("resolved", "first")
                        recovered = assess(self.policy, events + [accept], runtime_limit=2)
                        self.assertEqual(recovered.errors, [])
                        self.assertEqual(recovered.accepted, {"orders"})

    def test_unknown_preliminary_reviewer_identity_prevents_proving_independence(self):
        for identity in (None, "", " "):
            with self.subTest(identity=identity):
                preliminary = assignment("preliminary", "reviewer", "astra")
                if identity is None:
                    preliminary[0].pop("actor")
                else:
                    preliminary[0]["actor"] = identity
                events = self.completed() + preliminary + self.checked("second") + [
                    *review("new-code", "second"), *review("new-risk", "second", "risk_reviewer"),
                    trace_event("accepted", revision="second"),
                ]
                result = assess(self.policy, events, runtime_limit=1)
                self.assertFalse(result.accepted)
                self.assertTrue(any("independent verification" in error for error in result.errors))

    def test_unrelated_assignments_do_not_reopen_completed_work(self):
        accept = trace_event("accepted", revision="first")
        policy = {"orders": {"reviews": ["reviewer"]}}
        docs = [trace_event("candidate", revision="first"), *review("docs", "first"), accept]
        independent = docs + assignment("analysis", "verifier", "sol")
        self.assertEqual(assess(policy, independent, runtime_limit=1).accepted, {"orders"})
        reopened = docs + assignment("docs-again", "reviewer", "astra")
        self.assertFalse(assess(policy, reopened + [accept], runtime_limit=1).accepted)
        self.policy["orders"]["reviews"] = []
        routine = self.checked() + [accept] + assignment("analysis", "lookup", "luna")
        self.assertEqual(assess(self.policy, routine, runtime_limit=1).accepted, {"orders"})
        extra = self.checked() + [accept] + assignment("optional", "reviewer", "astra")
        self.assertFalse(assess(self.policy, extra, runtime_limit=1).accepted)

    def test_dispatched_optional_reviewer_cannot_disappear_without_a_verdict(self):
        events = self.checked() + review("correct", "first")
        accept = trace_event("accepted", revision="first")
        extra = review("optional", "first", "risk_reviewer")
        for evidence, valid in (([], True), (extra[:2], False), (extra, True)):
            with self.subTest(records=len(evidence)):
                result = assess(self.low_risk_policy(), events + evidence + [accept], runtime_limit=1)
                self.assertEqual("orders" in result.accepted, valid, result.errors)

    def test_unresolved_optional_review_survives_recapture_on_same_candidate(self):
        policy = self.low_risk_policy()
        first = self.completed() + assignment("unresolved", "risk_reviewer", "astra")
        captures = [
            trace_event("candidate", revision="first", scope="expanded scope"),
            trace_event("candidate", revision="first"),
            trace_event("implementation", run="worker-first", revision="first"),
            self.green(),
            *assignment("fresh-verifier", "verifier", "sol"),
            self.green(event="verification", run="fresh-verifier", independent=True),
            *review("fresh-review", "first"),
        ]
        second = self.checked("second") + [
            *review("another-review", "second"),
            *review("another-risk-review", "second", "risk_reviewer"),
        ]
        returned = self.checked("first")
        for event in returned:
            if "run" in event:
                event["run"] += "-return"
        returned += review("returned-review", "first")
        accept = trace_event("accepted", revision="first")

        corrected = assess(policy, first + second + [trace_event("accepted", revision="second")],
                           runtime_limit=1)
        self.assertEqual(corrected.errors, [])
        self.assertEqual(corrected.accepted, {"orders"})

        for events in (first + captures, first + second + returned):
            with self.subTest(last_review=events[-1]["run"]):
                unresolved = assess(policy, events + [accept], runtime_limit=1)
                self.assertFalse(unresolved.accepted)
                self.assertTrue(any("unresolved risk_reviewer assignment: unresolved" in error
                                    for error in unresolved.errors), unresolved.errors)
                approved = assess(policy, events + review("retried", "first", "risk_reviewer") + [accept],
                                  runtime_limit=1)
                self.assertEqual(approved.errors, [])
                self.assertEqual(approved.accepted, {"orders"})

    def test_new_verifier_launch_reopens_an_accepted_exception(self):
        events = self.exception_trace() + [
            trace_event("accepted", revision="first"), assignment("again", "verifier", "sol")[0],
        ]
        result = assess(self.policy, events, runtime_limit=1)
        self.assertFalse(result.accepted)
        self.assertFalse(result.verified_with_exception)

    def test_secondary_check_resolves_its_own_assignment_only(self):
        self.policy["orders"]["checks"].append("integration")
        accept = trace_event("accepted", revision="first")
        secondary = assignment("integration", "verifier", "sol") + [
            trace_event("check", revision="first", check="integration", ran=True, exit_code=0,
                        run="integration"),
        ]
        incomplete = self.completed() + assignment("missing", "verifier", "sol") + secondary
        self.assertFalse(assess(self.policy, incomplete + [accept], runtime_limit=1).accepted)
        unrelated = self.completed() + [
            {**secondary[-1], "run": None}, *secondary[:2], {**secondary[-1], "check": "unrelated"},
        ]
        self.assertFalse(assess(self.policy, unrelated + [accept], runtime_limit=1).accepted)
        combined = self.checked()[:7] + secondary + [
            self.green(event="verification", run="integration", independent=True),
            *self.renewed_reviews(), accept,
        ]
        result = assess(self.policy, combined, runtime_limit=1)
        self.assertEqual(result.errors, [])
        self.assertEqual(result.accepted, {"orders"})

    def test_pending_review_reopens_acceptance_until_fresh_approval(self):
        accept = trace_event("accepted", revision="first")
        for verdict in ("pending", None):
            with self.subTest(verdict=verdict):
                later = review("finding", "first")
                later[-1]["verdict"] = verdict
                events = self.completed() + [accept] + later
                self.assertFalse(assess(self.policy, events, runtime_limit=1).accepted)
                replay = events + [self.completed()[12], accept]
                self.assertFalse(assess(self.policy, replay, runtime_limit=1).accepted)
                fresh = assess(self.policy, events + review("resolved", "first") + [accept], runtime_limit=1)
                self.assertEqual(fresh.errors, [])
                self.assertEqual(fresh.accepted, {"orders"})

    def block(self, run="finding", revision="first", verdict="blocked"):
        events = review(run, revision)
        events[-1].update(verdict=verdict, finding="duplicate")
        return events

    def withdrawal(self, **overrides):
        return trace_event("withdrawal", **({
            "run": "finding", "revision": "first", "finding": "duplicate", "evidence": "replay-1",
        } | overrides))

    def test_later_approval_or_rerun_cannot_hide_an_unresolved_block(self):
        accept = trace_event("accepted", revision="first")
        retry = assignment("again", "verifier", "sol") + [
            self.green(event="verification", run="again", independent=True),
        ]
        for verdict in ("blocked", "changes requested", "changes_requested"):
            for rerun in ([], [self.green(), *retry]):
                with self.subTest(verdict=verdict, rerun=bool(rerun)):
                    events = self.completed() + [accept] + self.block(verdict=verdict)
                    self.assertFalse(assess(self.policy, events, runtime_limit=1).accepted)
                    result = assess(self.policy, events + rerun + self.renewed_reviews() + [accept],
                                    runtime_limit=1)
                    self.assertFalse(result.accepted)
                    self.assertTrue(any("block" in error for error in result.errors))

    def test_withdrawal_binds_the_finding_and_requires_a_fresh_independent_actor(self):
        accept = trace_event("accepted", revision="first")
        blocked = self.completed() + self.block()
        resolved = review("resolved", "first")
        valid = assess(self.policy, blocked + [self.withdrawal()] + resolved + [accept], runtime_limit=1)
        self.assertEqual(valid.errors, [])
        self.assertEqual(valid.accepted, {"orders"})
        for changes in ({"revision": "second"}, {"run": "review"}, {"finding": "other"},
                        {"finding": None}, {"evidence": " "}):
            with self.subTest(changes=changes):
                events = blocked + [self.withdrawal(**changes)] + resolved + [accept]
                self.assertFalse(assess(self.policy, events, runtime_limit=1).accepted)
        for events in (
            resolved + [self.withdrawal()],
            [resolved[0], self.withdrawal(), *resolved[1:]],
            [self.withdrawal(), *review("resolved", "first", actor="finding")],
            [self.withdrawal(), *review("resolved", "first", actor="worker-first")],
            [self.withdrawal(), *review("resolved", "first", actor="verifier-first")],
            [*self.block("another"), self.withdrawal(), *resolved],
            [self.withdrawal(), self.withdrawal(), *resolved],
            [{**blocked[-1], "finding": "different"}, self.withdrawal(finding="different"), *resolved],
        ):
            with self.subTest(events=events):
                self.assertFalse(assess(self.policy, blocked + events + [accept], runtime_limit=1).accepted)

    def test_block_from_an_extra_reviewer_also_holds_acceptance(self):
        policy = {"orders": {**self.policy["orders"], "reviews": []}}
        events = self.checked() + self.block()
        accept = trace_event("accepted", revision="first")
        self.assertFalse(assess(policy, events + [accept], runtime_limit=1).accepted)
        events += [self.withdrawal()]
        self.assertFalse(assess(policy, events + [accept], runtime_limit=1).accepted)
        fresh = assess(policy, events + review("fresh", "first") + [accept], runtime_limit=1)
        self.assertEqual(fresh.errors, [])
        self.assertEqual(fresh.accepted, {"orders"})

    def test_real_correction_passes_but_relabelled_or_returned_blocked_candidate_fails(self):
        earlier = self.completed() + self.block()
        approvals = review("new-code", "second") + review("new-risk", "second", "risk_reviewer")
        corrected = self.checked("second") + approvals
        accept = trace_event("accepted", revision="second")
        result = assess(self.policy, earlier + corrected + [accept], runtime_limit=1)
        self.assertEqual(result.errors, [])
        self.assertEqual(result.accepted, {"orders"})
        relabelled = [corrected[4], {**corrected[5], "run": "worker-first"}, *corrected[6:]]
        late_block = corrected + self.block("late", "second")
        for events in (relabelled, late_block, corrected[:-3]):
            with self.subTest(events=events):
                self.assertFalse(assess(self.policy, earlier + events + [accept], runtime_limit=1).accepted)
        returned = self.checked("first")
        for event in returned:
            if "run" in event:
                event["run"] += "-return"
        events = earlier + corrected + returned + self.renewed_reviews() + [
            trace_event("accepted", revision="first"),
        ]
        self.assertFalse(assess(self.policy, events, runtime_limit=1).accepted)

    def test_high_risk_and_story_require_reviews_even_if_omitted_from_configuration(self):
        for rule in ({"risk": "high", "reviews": ["reviewer"]}, {"jira_story": True, "reviews": []}):
            with self.subTest(rule=rule):
                policy = {"orders": {**self.policy["orders"], **rule}}
                events = self.checked()
                if rule["reviews"]:
                    events += review("review", "first")
                self.assertFalse(assess(policy, events + [trace_event("accepted", revision="first")],
                                        runtime_limit=1).accepted)

    def low_risk_policy(self, **overrides):
        return {"orders": {**self.policy["orders"], "risk": "low", "bounded": True,
                           "scope": "one helper", "jira_story": False, "reviews": ["reviewer"],
                           **overrides}}

    def waiver(self, **overrides):
        return trace_event("verifier_waiver", **({
            "revision": "first", "scope": "one helper", "risk": "low", "check": "retry regression",
            "authorization": {"source": "user", "verified": True, "reference": "message-1"},
        } | overrides))

    def test_explicit_waiver_is_self_verified_only_after_real_red_green_and_required_review(self):
        checked = self.checked()[:7]
        accept = trace_event("accepted", revision="first")
        for reviews in ([], ["reviewer"]):
            with self.subTest(reviews=reviews):
                policy = self.low_risk_policy(reviews=reviews)
                final = review("final", "first") if reviews else []
                events = checked + [self.waiver()] + final + [accept]
                result = assess(policy, events, runtime_limit=1)
                self.assertEqual(result.errors, [])
                self.assertEqual(result.accepted, {"orders"})
                self.assertEqual(result.self_verified, {"orders"})
                self.assertFalse(result.verified_with_exception)
                changed = assess(policy, events + [trace_event("candidate", revision="second")],
                                 runtime_limit=1)
                self.assertFalse(changed.accepted)
                self.assertFalse(changed.self_verified)
        for events in (
            checked + [self.waiver()],
            checked + final + [self.waiver()],
            checked + [self.waiver(), self.green()] + final,
            checked + final,
            checked[:1] + checked[2:] + [self.waiver()] + final,
            checked[:6] + [self.waiver(), self.green()] + final,
            self.exception_trace()[:7] + [self.waiver()] + final,
            self.checked(worker="substitute")[:7] + [self.waiver()] + final,
        ):
            with self.subTest(events=events):
                self.assertFalse(assess(self.low_risk_policy(), events + [accept], runtime_limit=1).accepted)

    def test_waiver_cannot_expand_user_authority_or_outlive_the_observed_scope(self):
        final = review("review", "first") + [trace_event("accepted", revision="first")]
        for changes in (
            {"authorization": {"source": "project_rule", "verified": True, "reference": "rule"}},
            {"authorization": {"source": "user", "verified": False, "reference": "message-1"}},
            {"authorization": {"source": "user", "verified": True, "reference": " "}},
            {"check": "another behavior"}, {"scope": "other"}, {"risk": "high"}, {"revision": "stale"},
        ):
            with self.subTest(waiver=changes):
                events = self.checked()[:7] + [self.waiver(**changes)] + final
                self.assertFalse(assess(self.low_risk_policy(), events, runtime_limit=1).accepted)

        for changes in ({"risk": "high"}, {"risk": None}, {"bounded": False}, {"jira_story": True},
                        {"jira_story": None}, {"scope": "whole service"}):
            with self.subTest(policy=changes):
                events = self.checked()[:7] + [self.waiver()] + final
                self.assertFalse(assess(self.low_risk_policy(**changes), events, runtime_limit=1).accepted)
                events[4].update(changes)
                self.assertFalse(assess(self.low_risk_policy(), events, runtime_limit=1).accepted)

    def test_waiver_after_only_verifier_was_cancelled_needs_fresh_review(self):
        policy = self.low_risk_policy()
        checked = self.checked()[:7]
        start, finish = assignment("stopped", "verifier", "sol")
        cancelled = {**finish, "outcome": "cancelled"}
        accept = trace_event("accepted", revision="first")
        approved = review("fresh-review", "first")
        permitted = checked + [start, cancelled, self.waiver()] + approved + [accept]
        result = assess(policy, permitted, runtime_limit=1)
        self.assertEqual(result.errors, [])
        self.assertEqual(result.accepted, {"orders"})
        self.assertEqual(result.self_verified, {"orders"})
        self.assertFalse(result.verified_with_exception)

        review_start, review_finish = assignment("stopped-review", "risk_reviewer", "astra")
        second_start, second_finish = assignment("second-verifier", "verifier", "sol")
        conflicting_result = self.green(event="verification", run="stopped", independent=True)
        for name, events, reviews in (
            ("failed", [start, {**finish, "outcome": "failed"}, self.waiver()], approved),
            ("interrupted", [start, {**finish, "outcome": "interrupted"}, self.waiver()], approved),
            ("completed without a result", [start, finish, self.waiver()], approved),
            ("still running", [start, self.waiver()], approved),
            ("cancellation after waiver", [start, self.waiver(), cancelled], approved),
            ("conflicting result", [start, cancelled, conflicting_result, self.waiver()], approved),
            ("result after waiver", [start, cancelled, self.waiver(), conflicting_result], approved),
            ("cancelled review", [start, cancelled, review_start, {**review_finish, "outcome": "cancelled"},
                                  self.waiver()], approved),
            ("multiple cancellations", [start, cancelled, second_start, {**second_finish, "outcome": "cancelled"},
                                        self.waiver()], approved),
            ("missing fresh review", [start, cancelled, *approved, self.waiver()], []),
        ):
            with self.subTest(name=name):
                blocked = assess(policy, checked + events + reviews + [accept], runtime_limit=2)
                self.assertFalse(blocked.accepted)
                self.assertFalse(blocked.self_verified)

        excepted = self.exception_trace()[:7] + permitted[7:]
        self.assertFalse(assess(policy, excepted, runtime_limit=1).accepted)

    def test_verification_failure_survives_recheck_and_restored_candidate_scope(self):
        policy = self.low_risk_policy()
        failed = self.checked()[:7] + assignment("failed-check", "verifier", "sol") + [
            self.green(event="verification", run="failed-check", independent=True,
                       exit_code=1, assertion_outcome="failed"),
        ]
        recaptured = [
            trace_event("candidate", revision="first", scope="expanded scope"),
            trace_event("candidate", revision="first"),
            trace_event("implementation", run="worker-first", revision="first"),
            self.green(),
        ]
        accept = trace_event("accepted", revision="first")
        for reset in ([self.green()], recaptured):
            with self.subTest(reset=reset):
                final = review("approved", "first") + [accept]
                waived = assess(policy, failed + reset + [self.waiver()] + final, runtime_limit=1)
                self.assertFalse(waived.accepted)
                self.assertFalse(waived.self_verified)
                self.assertTrue(any("failed verification on this candidate" in error for error in waived.errors),
                                waived.errors)

                retry = assignment("retried", "verifier", "sol") + [
                    self.green(event="verification", run="retried", independent=True),
                ]
                recovered = assess(policy, failed + reset + retry + final, runtime_limit=1)
                self.assertEqual(recovered.errors, [])
                self.assertEqual(recovered.accepted, {"orders"})

        corrected = assess(policy, failed + self.checked("second")[:7] + [
            self.waiver(revision="second"),
            *review("second-review", "second"),
            trace_event("accepted", revision="second"),
        ], runtime_limit=1)
        self.assertEqual(corrected.errors, [])
        self.assertEqual(corrected.self_verified, {"orders"})

        returned = self.checked("first")[:7]
        for event in returned:
            if "run" in event:
                event["run"] += "-return"
        switched = self.checked("second") + review("second-review", "second")
        waived = assess(policy, failed + switched + returned + [
            self.waiver(), *review("returned-review", "first"), accept,
        ], runtime_limit=1)
        self.assertFalse(waived.accepted)
        self.assertFalse(waived.self_verified)
        self.assertTrue(any("failed verification on this candidate" in error for error in waived.errors),
                        waived.errors)

    def stub(self, **overrides):
        return trace_event("stub", **({
            "original": "original", "revision": "declaration", "check": "retry regression",
            "missing_entry_point": "submit", "test_setup_tried": True, "minimal": True,
            "business_logic": False, "side_effects": False, "changes_existing_behavior": False,
        } | overrides))

    def test_stub_requires_an_inert_declaration_and_real_failure_then_replacement(self):
        events = self.completed()
        events[1]["revision"] = "declaration"
        events[5]["stub_replaced"] = True
        events.insert(1, self.stub())
        events.append(trace_event("accepted", revision="first"))
        valid = assess(self.policy, events, runtime_limit=1)
        self.assertEqual(valid.errors, [])
        self.assertEqual(valid.accepted, {"orders"})
        for index, changes in (
            (1, {"original": "other"}), (1, {"revision": "original"}), (1, {"check": "other"}),
            (1, {"missing_entry_point": ""}), (1, {"test_setup_tried": False}), (1, {"minimal": False}),
            (1, {"business_logic": True}), (1, {"side_effects": True}),
            (1, {"changes_existing_behavior": True}), (2, {"revision": "original"}),
            (2, {"assertion_outcome": "compile_error"}), (6, {"stub_replaced": False}),
        ):
            with self.subTest(index=index, changes=changes):
                invalid = deepcopy(events)
                invalid[index].update(changes)
                self.assertFalse(assess(self.policy, invalid, runtime_limit=1).accepted)

    def test_nonimplementation_review_and_routine_implementation_need_only_configured_gates(self):
        accept = trace_event("accepted", revision="first")
        docs = [trace_event("candidate", revision="first"), *review("docs", "first"), accept]
        reviewed = assess({"orders": {"reviews": ["reviewer"]}}, docs, runtime_limit=1)
        self.assertEqual(reviewed.errors, [])
        self.assertEqual(reviewed.accepted, {"orders"})
        self.policy["orders"]["reviews"] = []
        routine = assess(self.policy, self.checked() + [accept], runtime_limit=1)
        self.assertEqual(routine.errors, [])
        self.assertEqual(routine.accepted, {"orders"})

    def test_delegated_check_without_implementation_still_requires_candidate_capture(self):
        policy = {"orders": {"checks": ["links"]}}
        delegate = assignment("links", "verifier", "sol")
        candidate = trace_event("candidate", revision="docs")
        evidence = [
            trace_event("check", revision="docs", check="links", ran=True, exit_code=0, run="links"),
            trace_event("accepted", revision="docs"),
        ]
        stale = assess(policy, delegate + [candidate] + evidence, runtime_limit=1)
        self.assertFalse(stale.accepted)
        fresh = assess(policy, [candidate] + delegate + [candidate] + evidence, runtime_limit=1)
        self.assertEqual(fresh.errors, [])
        self.assertEqual(fresh.accepted, {"orders"})

    def test_legacy_implementation_trace_remains_pending_without_test_first_evidence(self):
        omitted = {"red", "implementation_started", "verification"}
        legacy = [event for event in self.completed() if event["event"] not in omitted
                  and event.get("run") != "verifier-first"]
        legacy += [trace_event("accepted", revision="first")]
        self.assertFalse(assess(self.policy, legacy, runtime_limit=1).accepted)

        del self.policy["orders"]["test_first"]
        self.assertFalse(assess(self.policy, legacy, runtime_limit=1).accepted)

    def test_bad_red_observations_cannot_demonstrate_the_intended_failure(self):
        for overrides in (
            {"ran": False}, {"exit_code": 0}, {"exit_code": True},
            {"assertion_outcome": "environment_error"}, {"failed_assertion": "unrelated"},
            {"revision": "wrong-baseline"}, {"assertion": "a weaker assertion"},
            {"command": "python -m unittest unrelated"}, {"test": "other_test"},
        ):
            with self.subTest(overrides=overrides):
                events = self.completed()
                events[1] = self.red(**overrides)
                result = assess(self.policy, events + [trace_event("accepted", revision="first")],
                                runtime_limit=1)
                self.assertFalse(result.accepted)

    def test_red_must_precede_observed_start_of_production_edits(self):
        events = self.completed()
        events[1], events[2] = events[2], events[1]
        result = assess(self.policy, events + [trace_event("accepted", revision="first")], runtime_limit=1)
        self.assertFalse(result.accepted)

    def test_review_findings_retry_cannot_backfill_red_after_an_earlier_worker_started(self):
        start, finish = assignment("earliest-worker", "coder_pro", "astra")
        events = [
            start, trace_event("implementation_started", run="earliest-worker"), finish,
            *self.completed(), trace_event("accepted", revision="first"),
        ]
        self.assertFalse(assess(self.policy, events, runtime_limit=1).accepted)

    def corrected_check(self, **overrides):
        rerun = self.checked("second")
        for event in rerun:
            if event["event"] in ("red", "check", "verification"):
                event["test"] = "test_retry_with_lost_acknowledgement"
        rerun[1].update(replay="isolated", replay_evidence="checkout-2", test_present=True)
        rerun[1].update(overrides)
        return rerun + [
            *review("second-review", "second"), *review("second-risk", "second", "risk_reviewer"),
            trace_event("accepted", revision="second"),
        ]

    def test_corrected_test_needs_observed_failure_on_original_before_new_edits(self):
        earlier = self.completed()
        for replay in ("isolated", "restored"):
            with self.subTest(replay=replay):
                events = earlier + self.corrected_check(replay=replay)
                result = assess(self.policy, events, runtime_limit=1)
                self.assertEqual(result.errors, [])
                self.assertEqual(result.accepted, {"orders"})
        for changes in (
            {"replay": "existing-fix"}, {"replay": None}, {"replay_evidence": " "},
            {"test_present": False}, {"revision": "first"}, {"assertion_outcome": "skipped"},
            {"ran": False}, {"exit_code": 0}, {"failed_assertion": "other"},
        ):
            with self.subTest(change=changes):
                events = earlier + self.corrected_check(**changes)
                self.assertFalse(assess(self.policy, events, runtime_limit=1).accepted)
        late = self.corrected_check()
        late[1], late[2] = late[2], late[1]
        self.assertFalse(assess(self.policy, earlier + late, runtime_limit=1).accepted)
        missing_initial_red = earlier[:1] + earlier[2:]
        self.assertFalse(assess(self.policy, missing_initial_red + self.corrected_check(),
                                runtime_limit=1).accepted)

    def test_corrected_baseline_cannot_requalify_an_existing_implementation(self):
        earlier = self.completed() + [trace_event("accepted", revision="first")]
        corrected = self.corrected_check()
        observed = earlier + [corrected[1]]
        self.assertFalse(assess(self.policy, observed, runtime_limit=1).accepted)
        relabelled = [
            {**event, "revision": "first"} if "revision" in event else event
            for event in corrected[4:]
        ]
        relabelled[1]["run"] = "worker-first"
        self.assertFalse(assess(self.policy, observed + relabelled, runtime_limit=1).accepted)

    def test_second_edit_by_live_worker_needs_fresh_capture_and_distinguishes_a_duplicate(self):
        first = self.completed()
        first[2].update(event_id="edit-1", revision="first")
        first[3], first[4] = first[4], first[3]
        accept = trace_event("accepted", revision="first")
        duplicate = first[2].copy()
        changed = {**duplicate, "event_id": "edit-2", "revision": "second"}
        for edit in (changed, {**changed, "event_id": "edit-1"}, {**changed, "revision": "first"},
                     trace_event("implementation_started", run="worker-first")):
            with self.subTest(edit=edit):
                stale = first[:4] + [edit] + first[4:] + [accept]
                self.assertFalse(assess(self.policy, stale, runtime_limit=1).accepted)
        for repeated in (first[:4] + [duplicate] + first[4:] + [accept],
                         first + [accept, duplicate, first[3]]):
            result = assess(self.policy, repeated, runtime_limit=1)
            self.assertEqual(result.errors, [])
            self.assertEqual(result.accepted, {"orders"})
        current = self.checked("second")
        current[5]["run"] = "worker-first"
        fresh = first[:4] + [changed, first[4]] + current[4:] + [
            *review("second-review", "second"), *review("second-risk", "second", "risk_reviewer"),
            trace_event("accepted", revision="second"),
        ]
        result = assess(self.policy, fresh, runtime_limit=1)
        self.assertEqual(result.errors, [])
        self.assertEqual(result.accepted, {"orders"})

    def test_material_edit_reopens_prior_checks_while_an_earlier_coder_is_still_live(self):
        start, finish = assignment("early", "coder_pro", "astra")
        edit = trace_event("implementation_started", run="early", event_id="edit-1", revision="partial")
        again = {**edit, "event_id": "edit-2", "revision": "later"}
        accept = trace_event("accepted", revision="first")
        checked = self.completed()
        checked.pop(1)
        earlier = [self.red(), start, edit, *checked]
        control = assess(self.policy, earlier + [edit, finish, accept], runtime_limit=2)
        self.assertEqual(control.errors, [])
        self.assertEqual(control.accepted, {"orders"})
        self.assertFalse(assess(self.policy, earlier + [again, finish, accept], runtime_limit=2).accepted)

    def test_upstream_edit_back_to_same_content_still_reopens_only_affected_dependents(self):
        self.policy.update({
            "shipping": {"requires": ["orders"], "checks": ["shipping"]},
            "returns": {"requires": ["shipping"]},
            "unrelated": {},
        })
        accept = trace_event("accepted", revision="first")
        subscribe = [
            trace_event("candidate", "shipping", revision="s", bases={"orders": "first"}),
            trace_event("check", "shipping", revision="s", check="shipping", ran=True, exit_code=0),
            trace_event("accepted", "shipping", revision="s"),
            trace_event("candidate", "returns", revision="r", bases={"shipping": "s"}),
            trace_event("accepted", "returns", revision="r"),
        ]
        earlier = self.completed() + [accept] + subscribe + [
            trace_event("candidate", "unrelated", revision="u"),
            trace_event("accepted", "unrelated", revision="u"),
        ]
        revised = self.checked()
        for event in revised:
            if "run" in event:
                event["run"] += "-retry"
        revised += self.renewed_reviews() + [accept]
        events = earlier + revised
        held = assess(self.policy, events, runtime_limit=1)
        self.assertEqual(held.accepted, {"orders", "unrelated"})
        self.assertTrue(any("stale" in error for error in held.errors))
        no_check = assess(self.policy, events + [subscribe[0], subscribe[2]], runtime_limit=1)
        self.assertEqual(no_check.accepted, {"orders", "unrelated"})
        current = assess(self.policy, events + subscribe, runtime_limit=1)
        self.assertEqual(current.errors, [])
        self.assertEqual(current.accepted, set(self.policy))

    def test_review_findings_verifier_cannot_be_an_author_of_an_earlier_candidate(self):
        earlier = self.checked()
        earlier[0]["actor"] = "verifier-second"
        events = earlier + self.checked("second") + [
            *review("second-review", "second"), *review("second-risk", "second", "risk_reviewer"),
            trace_event("accepted", revision="second"),
        ]
        self.assertFalse(assess(self.policy, events, runtime_limit=1).accepted)

    def test_verifier_excludes_reviewers_across_revisions_even_without_final_approval(self):
        for actor, eligible in (("worker-first", False), ("review", False), ("risk", False),
                                ("preliminary", False), ("new-person", True)):
            with self.subTest(actor=actor):
                earlier = self.completed() + assignment("preliminary", "reviewer", "astra")
                earlier[12]["verdict"] = "blocked"
                second = self.checked("second")
                second[7]["actor"] = actor
                events = earlier + second + [
                    *review("new-code", "second"), *review("new-risk", "second", "risk_reviewer"),
                    trace_event("accepted", revision="second"),
                ]
                result = assess(self.policy, events, runtime_limit=1)
                if eligible:
                    self.assertEqual(result.errors, [])
                    self.assertEqual(result.accepted, {"orders"})
                else:
                    self.assertFalse(result.accepted)
                    self.assertTrue(any("independent verification" in error for error in result.errors))

    def test_review_findings_delegated_green_cannot_be_relabelled_from_before_the_candidate(self):
        events = self.completed()
        events[6]["run"] = "green-run"
        delegate = assignment("green-run", "verifier", "sol")
        accept = trace_event("accepted", revision="first")
        self.assertFalse(assess(self.policy, delegate + events + [accept], runtime_limit=1).accepted)

        fresh = assess(self.policy, events[:6] + delegate + events[6:] + [accept], runtime_limit=1)
        self.assertEqual(fresh.errors, [])
        self.assertEqual(fresh.accepted, {"orders"})

    def test_delegated_green_can_come_from_the_worker_that_finished_on_the_candidate(self):
        events = self.completed()
        events[6]["run"] = "worker-first"
        accept = trace_event("accepted", revision="first")
        self.assertFalse(assess(self.policy, events + [accept], runtime_limit=1).accepted)

        events[3], events[4] = events[4], events[3]
        on_candidate = assess(self.policy, events + [accept], runtime_limit=1)
        self.assertEqual(on_candidate.errors, [])
        self.assertEqual(on_candidate.accepted, {"orders"})

    def test_secondary_suite_must_run_on_the_current_candidate(self):
        self.policy["orders"]["checks"].append("integration")
        events = self.completed()
        delegate = assignment("integration-run", "verifier", "sol")
        check = trace_event("check", revision="first", check="integration", ran=True, exit_code=0)
        accept = trace_event("accepted", revision="first")
        for name, prefix, run, eligible in (
            ("before worker", delegate + events, "integration-run", False),
            ("overlapping capture", delegate[:1] + events + delegate[1:], "integration-run", False),
            ("finished worker", events, "worker-first", False),
            ("current worker", events[:3] + [events[4], events[3]] + events[5:], "worker-first", True),
            ("fresh assignment", events + delegate, "integration-run", True),
            ("direct", events, None, True),
        ):
            with self.subTest(source=name):
                observed = {**check, "run": run} if run is not None else check
                result = assess(self.policy, prefix + [observed, accept], runtime_limit=2)
                if eligible:
                    self.assertEqual(result.errors, [])
                    self.assertEqual(result.accepted, {"orders"})
                else:
                    self.assertFalse(result.accepted)
                    self.assertTrue(any("required check" in error for error in result.errors))

    def test_review_findings_reviews_require_distinct_actors_independent_of_all_authors(self):
        for actors in (("worker-first", "risk"), ("shared-reviewer", "shared-reviewer")):
            with self.subTest(actors=actors):
                events = self.checked() + [
                    *review("review", "first", actor=actors[0]),
                    *review("risk", "first", "risk_reviewer", actor=actors[1]),
                    trace_event("accepted", revision="first"),
                ]
                self.assertFalse(assess(self.policy, events, runtime_limit=1).accepted)

        earlier = self.checked()
        earlier[0]["actor"] = "second-review"
        later = earlier + self.checked("second") + [
            *review("second-review", "second"), *review("second-risk", "second", "risk_reviewer"),
            trace_event("accepted", revision="second"),
        ]
        self.assertFalse(assess(self.policy, later, runtime_limit=1).accepted)

    def test_review_findings_blank_candidate_fingerprint_cannot_be_accepted(self):
        events = self.checked(" ") + [
            *review("review", " "), *review("risk", " ", "risk_reviewer"),
            trace_event("accepted", revision=" "),
        ]
        self.assertFalse(assess(self.policy, events, runtime_limit=1).accepted)

    def test_review_findings_changed_upstream_bases_require_fresh_review_assignments(self):
        events = self.checked() + [
            *assignment("old-review", "reviewer", "astra"),
            *assignment("old-risk", "risk_reviewer", "astra"),
            trace_event("candidate", revision="first", bases={"upstream": "new"}),
            trace_event("implementation", run="worker-first", revision="first"),
            self.green(),
            *assignment("fresh-verifier", "verifier", "sol"),
            self.green(event="verification", run="fresh-verifier", independent=True),
        ]
        accept = trace_event("accepted", revision="first")
        old_reviews = [
            trace_event("review", run=run, revision="first", independent=True, verdict="approve")
            for run in ("old-review", "old-risk")
        ]
        self.assertFalse(assess(self.policy, events + old_reviews + [accept], runtime_limit=1).accepted)

        fresh_reviews = review("review", "first") + review("risk", "first", "risk_reviewer")
        fresh = assess(self.policy, events + fresh_reviews + [accept], runtime_limit=1)
        self.assertEqual(fresh.errors, [])
        self.assertEqual(fresh.accepted, {"orders"})

    def test_review_findings_new_production_start_revokes_acceptance(self):
        accept = trace_event("accepted", revision="first")
        start, finish = assignment("later-worker", "coder_pro", "astra")
        events = self.completed() + [
            accept, start, trace_event("implementation_started", run="later-worker"), finish,
        ]
        self.assertFalse(assess(self.policy, events, runtime_limit=1).accepted)
        self.assertFalse(assess(self.policy, events + [accept], runtime_limit=1).accepted)

    def test_review_findings_failed_verifier_requires_a_new_run_before_reacceptance(self):
        events = self.completed()
        previous_pass = events[9]
        failed_verification = assignment("unhappy", "verifier", "sol") + [
            self.green(event="verification", run="unhappy", independent=True, exit_code=1,
                       assertion_outcome="failed"),
        ]
        accept = trace_event("accepted", revision="first")
        replay = events + failed_verification + [previous_pass, accept]
        self.assertFalse(assess(self.policy, replay, runtime_limit=1).accepted)

        retry = assignment("fresh", "verifier", "sol") + [
            self.green(event="verification", run="fresh", independent=True),
        ]
        recovered = replay[:-1] + retry
        self.assertFalse(assess(self.policy, recovered + [accept], runtime_limit=1).accepted)
        fresh = assess(self.policy, recovered + self.renewed_reviews() + [accept], runtime_limit=1)
        self.assertEqual(fresh.errors, [])
        self.assertEqual(fresh.accepted, {"orders"})

    def test_late_red_and_start_cannot_be_attached_to_an_existing_candidate(self):
        events = self.completed()
        candidate = next(event for event in events if event["event"] == "candidate")
        events.remove(candidate)
        events.insert(0, candidate)
        result = assess(self.policy, events + [trace_event("accepted", revision="first")], runtime_limit=1)
        self.assertFalse(result.accepted)

    def test_environment_failure_can_be_retried_on_the_baseline_before_implementation(self):
        events = self.completed()
        events.insert(1, self.red(assertion_outcome="environment_error", failed_assertion=None))
        result = assess(self.policy, events + [trace_event("accepted", revision="first")], runtime_limit=1)
        self.assertEqual(result.errors, [])
        self.assertEqual(result.accepted, {"orders"})

    def test_green_requires_execution_of_the_same_check_and_assertion(self):
        for overrides in (
            {"assertion_outcome": "skipped"}, {"assertion_outcome": None}, {"assertion": "weaker"},
            {"command": "python -m unittest other"}, {"test": "other"},
        ):
            with self.subTest(overrides=overrides):
                events = self.completed()
                events[6] = self.green(**overrides)
                result = assess(self.policy, events + [trace_event("accepted", revision="first")],
                                runtime_limit=1)
                self.assertFalse(result.accepted)

    def test_verifier_requires_a_separate_actor_and_an_observed_pass(self):
        for actor in ("worker-first", "review", "risk", ""):
            with self.subTest(actor=actor):
                events = self.completed()
                events[7:10] = self.verification(actor=actor)
                result = assess(self.policy, events + [trace_event("accepted", revision="first")],
                                runtime_limit=1)
                self.assertFalse(result.accepted)

        for overrides in (
            {"run": "worker-first"}, {"run": "review"}, {"independent": False}, {"ran": False},
            {"assertion_outcome": "skipped"}, {"exit_code": 1}, {"test": "other"},
        ):
            with self.subTest(overrides=overrides):
                events = self.completed()
                events[9].update(overrides)
                result = assess(self.policy, events + [trace_event("accepted", revision="first")],
                                runtime_limit=1)
                self.assertFalse(result.accepted)

    def test_verifier_that_started_before_green_cannot_be_used_after_green(self):
        events = self.completed()
        events[6], events[7] = events[7], events[6]
        result = assess(self.policy, events + [trace_event("accepted", revision="first")], runtime_limit=1)
        self.assertFalse(result.accepted)

    def test_verifier_model_failure_requires_a_qualified_retry(self):
        events = self.completed()
        events[7:10] = self.verification(observed="luna")
        accept = trace_event("accepted", revision="first")
        self.assertFalse(assess(self.policy, events + [accept], runtime_limit=1).accepted)
        retry = assignment("verifier-retry", "verifier", "sol") + [
            self.green(event="verification", run="verifier-retry", independent=True),
        ]
        self.assertFalse(assess(self.policy, events + retry + [accept], runtime_limit=1).accepted)
        result = assess(self.policy, events + retry + self.renewed_reviews() + [accept], runtime_limit=1)
        self.assertEqual(result.errors, [])
        self.assertEqual(result.accepted, {"orders"})

    def test_changed_candidate_requires_a_fresh_verifier_even_if_the_check_passes_again(self):
        events = self.completed() + self.checked("second")[:7] + [
            *review("second-review", "second"), *review("second-risk", "second", "risk_reviewer"),
            trace_event("accepted", revision="second"),
        ]
        stale = assess(self.policy, events, runtime_limit=1)
        self.assertFalse(stale.accepted)
        events.insert(-1, self.green("second", event="verification", run="verifier-first",
                                     independent=True))
        relabelled = assess(self.policy, events, runtime_limit=1)
        self.assertFalse(relabelled.accepted)
        self.assertTrue(any("fresh independent verification" in error for error in relabelled.errors))

    def exception_trace(self, **overrides):
        alternative = {
            **self.regression, "command": "python simulate_orders.py", "test": "retry simulation",
        }
        exception = trace_event("red_exception", **({
            **alternative, "revision": "original", "phase": "red", "scope": "retry regression",
            "authorization": {"source": "project_rule", "reference": "AGENTS.md#test-policy",
                              "verified": True},
            "reason": "The original proprietary service is unavailable in the fixture.",
            "evidence": "dependency-probe.log#missing-service",
            "residual_risk": "The simulation does not exercise the original service.",
            "follow_up": "Repeat the request in the integrated environment before release.",
        } | overrides))
        events = self.completed()
        events[1] = exception
        events[6].update(alternative)
        events[9].update(alternative)
        return events

    def test_authorized_red_exception_requires_the_alternative_and_preserves_all_later_gates(self):
        accept = trace_event("accepted", revision="first")
        for source, reference in (("project_rule", "AGENTS.md#test-policy"), ("user", "message-21")):
            with self.subTest(source=source):
                events = self.exception_trace(
                    authorization={"source": source, "reference": reference, "verified": True})
                result = assess(self.policy, events + [accept], runtime_limit=1)
                self.assertEqual(result.errors, [])
                self.assertEqual(result.accepted, {"orders"})
                self.assertEqual(result.verified_with_exception, {"orders"})

        for index in (6, 9, 12, 15):
            with self.subTest(omitted=self.exception_trace()[index]["event"]):
                incomplete = self.exception_trace()
                del incomplete[index]
                result = assess(self.policy, incomplete + [accept], runtime_limit=1)
                self.assertFalse(result.accepted)
                self.assertFalse(result.verified_with_exception)

    def test_unjustified_exception_and_unrelated_alternative_leave_acceptance_pending(self):
        for overrides in (
            {"authorization": {}},
            {"authorization": {"source": "worker", "reference": "worker-note", "verified": True}},
            {"authorization": {"source": "user", "reference": "message-1", "verified": False}},
            {"scope": "all checks"}, {"phase": "verification"}, {"reason": ""},
            {"evidence": ""}, {"residual_risk": ""}, {"follow_up": ""},
            {"command": "python simulate_unrelated.py"},
        ):
            with self.subTest(overrides=overrides):
                events = self.exception_trace(**overrides) + [trace_event("accepted", revision="first")]
                result = assess(self.policy, events, runtime_limit=1)
                self.assertFalse(result.accepted)
                self.assertFalse(result.verified_with_exception)

    def test_stale_exception_outcome_is_removed_after_material_changes(self):
        accepted = self.exception_trace() + [trace_event("accepted", revision="first")]
        changed = accepted + [trace_event("candidate", revision="second")]
        stale = assess(self.policy, changed, runtime_limit=1)
        self.assertFalse(stale.accepted)
        self.assertFalse(stale.verified_with_exception)

    def test_authorized_baseline_exception_can_carry_forward_to_a_fresh_candidate(self):
        events = self.exception_trace()
        retry = self.checked("second")
        retry.pop(1)
        alternative = {name: events[1][name] for name in ("command", "test", "assertion")}
        for event in retry:
            if event["event"] in {"check", "verification"}:
                event.update(alternative)
        updated = assess(self.policy, events + retry + [
            *review("second-review", "second"), *review("second-risk", "second", "risk_reviewer"),
            trace_event("accepted", revision="second"),
        ], runtime_limit=1)
        self.assertEqual(updated.errors, [])
        self.assertEqual(updated.accepted, {"orders"})
        self.assertEqual(updated.verified_with_exception, {"orders"})

    def test_new_revision_requires_new_checks_and_both_reviews(self):
        events = self.completed() + self.checked("second") + review("second-review", "second")
        stale = assess(self.policy, events + [trace_event("accepted", revision="second")], runtime_limit=2)
        self.assertFalse(stale.accepted)
        self.assertTrue(any("missing" in error for error in stale.errors))
        current = assess(self.policy, events + review("second-risk", "second", "risk_reviewer")
                         + [trace_event("accepted", revision="second")], runtime_limit=2)
        self.assertFalse(current.errors)
        self.assertEqual(current.accepted, {"orders"})

    def test_finished_reviews_cannot_be_relabelled_after_a_fix(self):
        events = self.completed() + self.checked("second") + [
            trace_event("review", run=run, revision="second", independent=True, verdict="approve")
            for run in ("review", "risk")
        ] + [trace_event("accepted", revision="second")]
        result = assess(self.policy, events, runtime_limit=2)
        self.assertFalse(result.accepted)
        self.assertEqual(sum("reviewer started on a different candidate" in error
                             for error in result.errors), 2)

    def test_review_completion_after_a_fix_does_not_change_its_candidate(self):
        started, finished, verdict = review("overlapping-review", "second")
        events = self.checked() + [started] + self.checked("second") + [finished, verdict]
        events += review("second-risk", "second", "risk_reviewer")
        result = assess(self.policy, events + [trace_event("accepted", revision="second")],
                        runtime_limit=2)
        self.assertFalse(result.accepted)
        self.assertTrue(any("reviewer started on a different candidate" in error
                            for error in result.errors))

    def test_failed_or_unrun_check_cannot_pass_from_a_summary(self):
        for ran, exit_code in ((False, 0), (True, 17), (False, None), (True, False)):
            with self.subTest(ran=ran, exit_code=exit_code):
                events = self.completed() + [
                    trace_event("check", revision="first", check="retry regression", ran=ran,
                                exit_code=exit_code),
                    trace_event("accepted", revision="first"),
                ]
                result = assess(self.policy, events, runtime_limit=6)
                self.assertFalse(result.accepted)
                self.assertTrue(any("check did not" in error for error in result.errors))

    def test_failing_check_rechecks_existing_acceptance(self):
        events = self.completed() + [
            trace_event("accepted", revision="first"),
            trace_event("check", revision="first", check="retry regression", ran=True, exit_code=1),
        ]
        result = assess(self.policy, events, runtime_limit=6)
        self.assertFalse(result.accepted)

    def test_check_from_unqualified_substitute_is_rejected(self):
        events = self.completed() + assignment(
            "substituted-verifier", "verifier", "luna", observed="sol"
        ) + [
            trace_event("check", revision="first", check="retry regression", ran=True, exit_code=0,
                        run="substituted-verifier"),
            trace_event("accepted", revision="first"),
        ]
        result = assess(self.policy, events, runtime_limit=6)
        self.assertFalse(result.accepted)
        self.assertTrue(any("without a qualified" in error for error in result.errors))

    def test_observed_substitute_requires_scoped_user_approval(self):
        events = self.checked(worker="sol") + review("review", "first") + review(
            "risk", "first", "risk_reviewer")
        attempted = assess(self.policy, events + [trace_event("accepted", revision="first")],
                           runtime_limit=6)
        self.assertFalse(attempted.accepted)
        approved = trace_event("approve_model", role="coder_pro", model="sol",
                               verified_user_approval=True)
        accepted = assess(self.policy, events + [approved, trace_event("accepted", revision="first")],
                          runtime_limit=6)
        self.assertEqual(accepted.errors, [])
        self.assertEqual(accepted.accepted, {"orders"})

        mismatched = deepcopy(events)
        observed = [x for x in mismatched if x["event"] == "started" and x["run"] == "risk"]
        observed[0]["observed_effort"] = "medium"
        result = assess(self.policy, mismatched + [approved, trace_event("accepted", revision="first")],
                        runtime_limit=6)
        self.assertFalse(result.accepted)
        self.assertTrue(any("unverified" in error for error in result.errors))

    def test_concurrency_never_exceeds_lower_runtime_limit(self):
        policy = {f"task-{i}": {} for i in range(7)}
        for runtime in (2, 6, 9):
            with self.subTest(runtime=runtime):
                bound = min(runtime, 6)
                starts = [assignment(f"r-{n}", "lookup", "luna", task=f"task-{n}")[0]
                          for n in range(bound + 1)]
                finishes = [trace_event("finished", f"task-{n}", run=f"r-{n}", outcome="completed")
                            for n in range(bound + 1)]
                overloaded = assess(policy, starts + finishes, runtime_limit=runtime)
                self.assertEqual(len(overloaded.errors), 1)
                self.assertIn("concurrency exceeded", overloaded.errors[0])
                queued = assess(policy, starts[:bound] + finishes[:bound] +
                                starts[bound:] + finishes[bound:], runtime_limit=runtime)
                self.assertEqual(queued.errors, [])

    def test_shared_resources_and_blocked_dependencies_do_not_block_independent_work(self):
        tasks = {"a": {}, "b": {"requires": ["a"]}, "c": {}, "blocked": {"blocked": True}}
        first = assignment("a1", "verifier", "luna", task="a", resource="database")
        racing = assignment("c1", "verifier", "luna", task="c", resource="database")
        early = assignment("b1", "coder", "sol", task="b")
        invalid = assess(tasks, first[:1] + racing + early + first[1:] +
                         assignment("nobody", "architect", "astra", task="blocked"), runtime_limit=6)
        self.assertEqual(len(invalid.errors), 3)
        self.assertIn("shared resource", invalid.errors[0])
        self.assertTrue(all("unmet dependency" in error for error in invalid.errors[1:]))

        accepted = [trace_event("candidate", "a", revision="a1"),
                    trace_event("accepted", "a", revision="a1")]
        dependent = [trace_event("candidate", "b", revision="b1", bases={"a": "a1"}),
                     trace_event("accepted", "b", revision="b1")]
        good = assess(tasks, first + accepted + early + racing + dependent, runtime_limit=6)
        self.assertEqual(good.errors, [])
        self.assertEqual(good.accepted, {"a", "b"})
        stale = assess(tasks, first + accepted + early + racing + dependent +
                       [trace_event("candidate", "a", revision="a2")], runtime_limit=6)
        self.assertNotIn("b", stale.accepted)
        self.assertTrue(any("stale" in error for error in stale.errors))

    def test_changed_upstream_expires_only_dependent_story_evidence(self):
        self.policy["shipping"] = {**self.policy["orders"], "requires": ["orders"]}
        self.policy["catalogue"] = self.policy["orders"]

        def story(task, events, **bases):
            for event in events:
                event["task"] = task
                if "run" in event:
                    event["run"] = f"{task}-{event['run']}"
                if event["event"] == "candidate":
                    event["bases"] = bases
            return events + [trace_event("accepted", task, revision="first")]

        independent = self.exception_trace()
        independent[7]["actor"] = "review"  # Reviewer on orders only.
        independent[10]["actor"] = "catalogue-review"
        initial = (
            story("orders", self.completed())
            + story("shipping", self.completed(), orders="first")
            + story("catalogue", independent)
        )
        accepted = assess(self.policy, initial, runtime_limit=1)
        self.assertEqual(accepted.errors, [])
        self.assertEqual(accepted.accepted, {"orders", "shipping", "catalogue"})

        changed = initial + self.checked("second") + [
            *review("updated", "second"), *review("updated-risk", "second", "risk_reviewer"),
            trace_event("accepted", revision="second"),
        ]
        stale = assess(self.policy, changed, runtime_limit=1)
        self.assertEqual(stale.accepted, {"orders", "catalogue"})
        self.assertEqual(stale.verified_with_exception, {"catalogue"})
        self.assertTrue(any("stale" in error and "shipping" in error for error in stale.errors))

        rebased = changed + [
            trace_event("candidate", "shipping", revision="first", bases={"orders": "second"}),
            trace_event("implementation", "shipping", revision="first", run="shipping-worker-first"),
        ]
        accept = trace_event("accepted", "shipping", revision="first")
        incomplete = assess(self.policy, rebased + [accept], runtime_limit=1)
        self.assertEqual(incomplete.accepted, {"orders", "catalogue"})
        self.assertTrue(any("required check" in error for error in incomplete.errors))
        self.assertTrue(any("required reviews" in error for error in incomplete.errors))
        renewed = [self.green(), *assignment("renewed", "verifier", "sol"),
                   self.green(event="verification", run="renewed", independent=True),
                   *self.renewed_reviews()]
        recovered = assess(self.policy, rebased + story("shipping", renewed), runtime_limit=1)
        self.assertEqual(recovered.errors, [])
        self.assertEqual(recovered.accepted, {"orders", "shipping", "catalogue"})
        self.assertEqual(recovered.verified_with_exception, {"catalogue"})

    def test_interrupted_worker_needs_fresh_completion_evidence(self):
        interrupted = assignment("worker-stopped", "coder_pro", "astra")
        interrupted[-1]["outcome"] = "interrupted"
        unusable = interrupted + [
            trace_event("candidate", revision="partial"),
            trace_event("implementation", run="worker-stopped", revision="partial"),
            trace_event("accepted", revision="partial"),
        ]
        failed = assess(self.policy, unusable, runtime_limit=2)
        self.assertFalse(failed.accepted)
        self.assertTrue(any("finished worker" in error for error in failed.errors))

        recovered = assess(self.policy, interrupted + self.completed()
                           + [trace_event("accepted", revision="first")], runtime_limit=2)
        self.assertEqual(recovered.errors, [])
        self.assertEqual(recovered.accepted, {"orders"})


class EffectChecks(unittest.TestCase):
    def test_tool_waits_and_ci_runner_minutes_are_distinct(self):
        self.assertEqual(occupied_time([(100, 150), (10, 100), (70, 110), (180, 185)]), 145)
        before = {"wall_seconds": 220, "runner_minutes": 10}
        after = {"wall_seconds": 150, "runner_minutes": 13}
        self.assertEqual(compare_ci(before, after, rate=8), {
            "wall_seconds_change": -70, "runner_minutes_change": 3, "billed_cost_change": 24,
        })
        self.assertIsNone(compare_ci(before, after, rate=None)["billed_cost_change"])

    def test_accepted_cost_counts_rework_without_double_counting_and_flags_missing_rates(self):
        attempts = [
            {"attempt": "failed", "task": "a", "unit": "credits", "inclusive_total": "2.5"},
            {"attempt": "repaired", "task": "a", "unit": "credits", "inclusive_total": "4",
             "calls": [{"cost": "2"}, {"cost": "1"}]},
            {"attempt": "b", "task": "b", "unit": "credits", "calls_complete": True,
             "calls": [{"cost": "1.5"}, {"cost": "2"}]},
            {"attempt": "c", "task": "c", "unit": "usd", "calls_complete": True,
             "calls": [{"cost": None}]},
            {"attempt": "d", "task": "d", "unit": "usd", "inclusive_total": "1"},
        ]
        priced = cost_per_accepted(attempts, accepted={"a", "b", "d"})
        self.assertEqual(priced["credits"]["known_total"], Decimal("10"))
        self.assertEqual(priced["credits"]["cost_per_accepted"], Decimal("5"))
        self.assertIsNone(priced["usd"]["cost_per_accepted"])
        self.assertEqual(priced["usd"]["unresolved_attempts"], ["c"])
        self.assertEqual(priced["usd"]["known_total"], Decimal("1"))
        with self.assertRaisesRegex(ValueError, "duplicate attempt"):
            cost_per_accepted([attempts[0], attempts[0]], accepted=set())

    def test_review_before_after_and_clean_control(self):
        seeded = {"lost-response duplicate"}
        before = assess_findings({"style"}, seeded=seeded, material=seeded)
        after = assess_findings(seeded, seeded=seeded, material=seeded)
        clean = assess_findings(set(), seeded=set(), material=set())
        noisy = assess_findings(seeded, seeded=set(), material=set())
        self.assertEqual(before["missed_material"], seeded)
        self.assertEqual(before["false_positives"], {"style"})
        self.assertFalse(after["missed_material"])
        self.assertEqual(after["caught"], seeded)
        self.assertFalse(clean["false_positives"])
        self.assertEqual(noisy["false_positives"], seeded)


if __name__ == "__main__":
    unittest.main()
