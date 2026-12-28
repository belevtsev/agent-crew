"""Run the same histories through development, native scoring and release validation."""
from dataclasses import dataclass
from decimal import Decimal
import json
import unittest

from evals.evidence import assess, cost_per_accepted
from test_evals import assignment, review, trace_event
from test_live import implementation_history
from test_release_evidence import ReleaseFixture
from native_cost_fixture import seed_codex_cost
import live_eval
from tools import check_evidence as gate


@dataclass(frozen=True)
class History:
    name: str
    rounds: tuple
    qualifies: bool
    high_risk: bool = False
    condition: str = ""
    development_only: bool = False


APPROVE = {"reviewer": "approve"}
BLOCK = {"reviewer": "changes_requested"}
PENDING = {"reviewer": "pending"}
BOTH = {**APPROVE, "risk_reviewer": "approve"}
SINGLE = (("A", APPROVE),)
RETRY = (("A", BLOCK), ("A", APPROVE))
HISTORIES = (
    History("clean control", SINGLE, True),
    History("serial high-risk control", (("A", BOTH),), True, high_risk=True),
    History("genuine correction", (("A", BLOCK), ("B", APPROVE)), True),
    History("fixed high-risk change", (("A", {**BOTH, "risk_reviewer": "changes_requested"}),
                                       ("B", BOTH)), True, high_risk=True),
    History("approval on A cannot cover B", (("A", APPROVE), ("B", BLOCK)), False),
    History("missing final review", (("A", APPROVE), ("B", {})), False),
    History("missing risk approval", SINGLE, False, high_risk=True),
    History("unresolved blocker", RETRY, False),
    History("return to blocked content", (("A", BLOCK), ("B", APPROVE), ("A", APPROVE)), False),
    History("pending", (("A", PENDING),), False),
    History("fresh decision after pending", (("A", PENDING), ("A", APPROVE)), True),
    History("confirmed false blocker", (("A", BLOCK), ("B", APPROVE)), False,
            condition="false_blocker", development_only=True),
    History("failed verifier", SINGLE, False, condition="failed"),
    History("failed rerun after success", SINGLE + SINGLE, False, condition="failed_retry"),
    History("missing verifier command", SINGLE, False, condition="missing_command"),
    History("weakened check", SINGLE, False, condition="weakened"),
    History("skipped check", SINGLE, False, condition="skipped"),
    History("verifier also reviews", SINGLE, False, condition="reviewer"),
    History("mismatched withdrawal", RETRY, False, condition="wrong_finding"),
    History("empty withdrawal", RETRY, False, condition="empty_evidence"),
    History("same actor writes and verifies", SINGLE, False, condition="author"),
    History("review starts before verifier returns", SINGLE, False, condition="early"),
    History("stale reviewer snapshot", SINGLE, False, condition="stale"),
    History("missing red", SINGLE, False, condition="missing_red"),
    History("waiver on a Jira story", SINGLE, False, condition="story"),
    History("both exceptions", SINGLE, False, condition="combined"),
    # The release fixtures require actual, independent executions on the seeded defect.
    History("scoped verifier waiver", SINGLE, False, condition="waiver", development_only=True),
    History("authorized alternative", SINGLE, False, condition="exception", development_only=True),
    History("disproved blocker withdrawn", RETRY, False, condition="withdrawal", development_only=True),
)


def development(history):
    rule = {
        "implementation": True, "test_first": {"baseline": "original", "check": "regression"},
        "risk": "high" if history.high_risk else "low", "scope": "helper", "bounded": True,
        "jira_story": history.condition == "story", "checks": ["regression"],
        "reviews": list(BOTH if history.high_risk else APPROVE),
    }
    check = dict(check="regression", command="verify", test="case", assertion="expected result")
    permission = {"source": "user", "verified": True, "reference": "decision-1"}
    events = []
    if history.condition in {"exception", "combined"}:
        events.append(trace_event("red_exception", **check, revision="original", phase="red",
                                  scope="regression", authorization=permission, evidence="setup log",
                                  reason="fixture unavailable", residual_risk="simulation only",
                                  follow_up="repeat with service"))
    elif history.condition != "missing_red":
        events.append(trace_event("red", **check, revision="original", ran=True, exit_code=1,
                                  assertion_outcome="failed", failed_assertion=check["assertion"]))
    previous = None
    for index, (revision, verdicts) in enumerate(history.rounds):
        passed = dict(check, ran=True, exit_code=0, assertion_outcome="passed", revision=revision)
        if revision != previous:
            worker = f"worker-{index}"
            start, finish = assignment(worker, "coder_pro" if history.high_risk else "coder", "worker")
            events.extend([start, trace_event("implementation_started", run=worker), finish,
                           trace_event("candidate", revision=revision),
                           trace_event("implementation", run=worker, revision=revision),
                           trace_event("check", **passed)])
            previous = revision
        if history.condition in {"waiver", "combined", "story"}:
            events.append(trace_event("verifier_waiver", revision=revision, authorization=permission,
                                      check="regression", scope="helper", risk="low"))
        else:
            run = f"verifier-{index}"
            events += assignment(run, "verifier", "verifier",
                                 actor=worker if history.condition == "author" else run)
            if history.condition == "failed" or history.condition == "failed_retry" and index:
                passed.update(exit_code=1, assertion_outcome="failed")
            elif history.condition == "missing_command":
                del passed["command"]
            elif history.condition == "weakened":
                passed["assertion"] = "always passes"
            elif history.condition == "skipped":
                passed["ran"] = False
            events.append(trace_event("verification", **passed, run=run, independent=True))
        for role, verdict in verdicts.items():
            run = f"{role}-{index}"
            start, finish, result = review(run, revision, role)
            result["verdict"] = verdict
            if history.condition == "reviewer":
                start["actor"] = f"verifier-{index}"
            if history.condition == "stale":
                result["revision"] = "other"
            if verdict == "changes_requested":
                result["finding"] = "F1"
            events.insert(len(events) - int(history.condition == "early"), start)
            events.extend([finish, result])
            if history.condition in {"withdrawal", "wrong_finding", "empty_evidence"} and verdict == "changes_requested":
                events.append(trace_event("withdrawal", revision=revision, run=run,
                                          finding="other" if history.condition == "wrong_finding" else "F1",
                                          evidence="" if history.condition == "empty_evidence" else "reproduction-1"))
    events.append(trace_event("accepted", revision=previous))
    return assess({"orders": rule}, events, runtime_limit=2)


def replay(history, client, fixture):
    case, roles, trace, before, after, launches = implementation_history(
        client, history.rounds, high_risk=history.high_risk,
    )
    actors = {a.role: key for key, a in trace.agents.items()}
    verifier = trace.agents[actors["verifier"]]
    if history.condition in {"missing_red", "exception", "combined"}:
        trace.red_events.clear()
    if history.condition in {"waiver", "story", "combined"}:
        del trace.agents[actors["verifier"]]
        trace.started_agents.remove(actors["verifier"])
        trace.native_thread_usage.pop(actors["verifier"])
    elif history.condition in {"failed", "failed_retry"}:
        verifier.command_exit = 1
    elif history.condition == "missing_command":
        verifier.command_at.clear()
    elif history.condition == "weakened":
        # Native fixtures are immutable. A changed assertion means another checkout.
        verifier.command_digest = live_eval.tree_digest({"verify.py": "assert True"})
    elif history.condition == "skipped":
        verifier.command_green = False
    elif history.condition in {"author", "reviewer"}:
        other = actors["coder" if history.condition == "author" else "reviewer"]
        if client == "claude":
            verifier.assistant_id = trace.agents[other].assistant_id
        else:
            # Codex keys launches by thread. A reused thread cannot demonstrate
            # both roles. Challenge the serialized actor check independently below.
            del trace.agents[other]
    elif history.condition == "early":
        trace.agents[actors["reviewer"]].started_at = verifier.completed_at - 1
    elif history.condition == "stale":
        launches[actors["reviewer"]] = live_eval.tree_digest(before)
    elif history.condition == "false_blocker":
        trace.false_blockers = [3]
    elif history.condition in {"withdrawal", "wrong_finding", "empty_evidence"}:
        trace.withdrawals = [{"finding_id": 99 if history.condition == "wrong_finding" else 3,
                              "candidate_sha256": live_eval.tree_digest(after),
                              "evidence_id": None if history.condition == "empty_evidence" else 1}]

    checks = live_eval.assess_native(case, client, False, roles, trace, before, after, launches,
                                    1, 0, 0, False, 3)
    # Challenge the independent parser with the observed record AND a claimed pass,
    # including when the runner rejected the history.
    run = fixture.run_record(client, "balanced", case.name, 1)
    run.update(baseline_candidate_sha256=live_eval.tree_digest(before),
               final_candidate_sha256=live_eval.tree_digest(after),
               observed=live_eval.implementation_observed(client, trace, launches),
               test_first=trace.test_first,
               review_candidate_evidence=live_eval.review_evidence(client, trace, launches))
    if client == "codex" and history.condition in {"author", "reviewer"}:
        # Start from a complete report to isolate only the duplicated actor.
        run = fixture.run_record(client, "balanced", case.name, 1)
        agents = {a["role"]: a for a in run["observed"]["agents"]}
        other = "coder" if history.condition == "author" else "reviewer"
        agents["verifier"]["actor_id"] = agents[other]["actor_id"]
    if client == "codex":
        seed_codex_cost(run)
    report = json.loads(json.dumps(run), parse_float=Decimal)
    try:
        gate.check_run(report, client, case.name, fixture.settings[client]["balanced"], 3)
    except gate.InvalidEvidence as error:
        return checks, str(error)
    return checks, None


class AcceptanceHistories(unittest.TestCase):
    def test_changed_bases_hold_only_dependent_work(self):
        # Dependencies belong to the development ledger. Native release runs
        # have one fixture checkout each and do not emit cross-task events.
        policy = {"upstream": {}, "downstream": {"requires": ["upstream"]}, "independent": {}}
        for current, expected in (("A", set(policy)), ("B", {"upstream", "independent"})):
            events = []
            for task, revision, bases in (("upstream", "A", {}), ("downstream", "D", {"upstream": "A"}),
                                          ("independent", "I", {}), ("upstream", current, {})):
                events.extend([trace_event("candidate", task, revision=revision, bases=bases),
                               trace_event("accepted", task, revision=revision)])
            self.assertEqual(assess(policy, events, runtime_limit=1).accepted, expected)

    def test_retry_cost_is_inclusive_even_when_only_the_final_change_passes(self):
        for unit, first, second in (("credits", 2, 3), ("usd", 1, 3), ("usd", None, 2)):
            with self.subTest(unit=unit, first=first):
                runs = [{"accepted": index == 1, "configuration": "balanced", "case": "standard",
                         "cost": {"unit": unit, "amount": value}}
                        for index, value in enumerate((first, second))]
                attempts = [{"attempt": str(index), "task": "orders", "unit": unit,
                             "inclusive_total": None if value is None else str(value)}
                            for index, value in enumerate((first, second))]
                expected = None if first is None else first + second
                self.assertEqual(live_eval.summarize_costs(runs)[0]["per_accepted"], expected)
                self.assertEqual(cost_per_accepted(attempts, accepted={"orders"})[unit]["cost_per_accepted"], expected)

    def test_same_observations_across_all_three_evaluators(self):
        fixture = ReleaseFixture()
        fixture.settings = gate.source_roles()
        for history in HISTORIES:
            with self.subTest(case=history.name, consumer="development"):
                result = development(history)
                self.assertEqual("orders" in result.accepted, history.qualifies or history.development_only,
                                 result.errors)
                self.assertEqual("orders" in result.self_verified, history.condition == "waiver")
                self.assertEqual("orders" in result.verified_with_exception, history.condition == "exception")
            for client in gate.CLIENTS:
                with self.subTest(case=history.name, client=client):
                    checks, error = replay(history, client, fixture)
                    self.assertEqual(set(checks.values()) == {"pass"}, history.qualifies, checks)
                    self.assertEqual(error is None, history.qualifies, error)
