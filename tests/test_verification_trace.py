"""Offline native evidence for implementation and independent verification."""

import json
from pathlib import Path
import sqlite3
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))

from live_trace import Agent, Trace, codex_rollout, enrich_claude_effort, enrich_codex
from live_cases import Case
from live_eval import ReviewTrace, assess_native, cost_for_run


DIGEST = "a" * 64
GREEN = f"CHECKOUT start {DIGEST}\nRan 3 tests in 0.01s\n\nOK\nCHECKOUT end {DIGEST}"
VERIFY = "python3 verify.py"


class ImplementationTrace(Trace):
    strict_roles = False

    def record_child_answer(self, child_id, text):
        self.final_findings[child_id] = text == "accepted"


def event(kind, **fields):
    return {"type": "event_msg", "payload": {"type": kind, **fields}}


def evidence(turn, count, **fields):
    return [
        {"type": "turn_context", "payload": {"model": "test", "effort": "high", "turn_id": turn, **fields}},
        event("token_count", turn_id=turn, info={"total_token_usage": {
            "input_tokens": count, "cached_input_tokens": 0, "output_tokens": 1,
        }}),
    ]


HEADER = {"type": "session_meta", "payload": {"id": "child"}}
START = event("task_started", turn_id="work")
DONE = event("task_complete", turn_id="work", last_agent_message="accepted")


class CodexVerificationTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name).resolve()
        self.path = self.root / "child.jsonl"

    def command(self, kind="item_completed", **fields):
        return event(kind, thread_id="child", turn_id="work", item={
            "type": "CommandExecution", "command": ["zsh", "-lc", VERIFY], "cwd": str(self.root),
            "status": "completed", "exit_code": 0, "aggregated_output": GREEN, **fields,
        })

    def rollout(self, events, trace_type=Trace):
        self.path.write_text("\n".join(map(json.dumps, [HEADER, *events])))
        trace = trace_type(root="root", workspace=self.root, expected_tests=3)
        child = trace.agents["child"] = Agent(role="verifier")
        _, usage = codex_rollout(self.path, child, trace, "child")
        return trace, child, usage

    def test_only_latest_matching_attempt_can_supply_verification(self):
        ok = self.command()
        failed = self.command(status="failed", exit_code=1)
        start = self.command("item_started", status="in_progress", exit_code=None)
        for tail, green in [
            ([failed], False), ([self.command(status="error")], False), ([self.command(status="interrupted")], False),
            ([self.command(interrupted=True)], False), ([self.command(exit_code=None)], False),
            ([self.command(error="aborted")], False), ([self.command("item_failed")], False),
            ([self.command(status="in_progress")], False), ([self.command(exit_code=1)], False),
            ([start], False), ([start, failed], False), ([start, failed, start, ok], True),
            ([self.command(command=["pwd"], status="failed")], True),
            ([self.command(cwd="/")], False),
        ]:
            with self.subTest(tail=tail):
                _, child, _ = self.rollout([START, ok, *tail, DONE])
                self.assertEqual(child.command_green, green)
                self.assertEqual(child.command_exit == 0, green)

    def test_late_result_cannot_supersede_a_newer_attempt(self):
        first = self.command("item_started", id="a", status="in_progress")
        second = self.command("item_started", id="b", status="in_progress")
        for tail, green in [
            ([self.command(id="a")], False),
            ([self.command(id="b", status="failed"), self.command(id="a")], False),
            ([self.command(id="b"), self.command(id="a", status="failed")], True),
        ]:
            with self.subTest(tail=tail):
                _, child, _ = self.rollout([START, first, second, *tail, DONE])
                self.assertEqual(child.command_green, green)

    def test_ambiguous_retry_invalidates_a_pass_but_cannot_supply_one(self):
        for kind, status in (("item_started", "in_progress"), ("item_completed", "failed"),
                             ("item_completed", "completed")):
            for actor in (None, "", "root"):
                with self.subTest(kind=kind, status=status, actor=actor):
                    retry = self.command(kind, status=status)
                    if actor is None:
                        del retry["payload"]["thread_id"]
                    else:
                        retry["payload"]["thread_id"] = actor
                    _, child, _ = self.rollout([START, self.command(), retry, DONE])
                    self.assertEqual(child.command_green, actor == "root")
                    self.assertEqual(bool(child.command_at), actor == "root")
        other = self.command(status="failed")
        other["payload"]["turn_id"] = "foreign"
        _, child, _ = self.rollout([START, self.command(), other, DONE])
        self.assertTrue(child.command_green)

    def test_cumulative_usage_cannot_be_priced_entirely_at_the_final_model(self):
        sol = "gpt-6.2-sol"
        for earlier, unpriced in (("gpt-6.3-astra", True), (None, True), (sol, False)):
            for end in ("turn_aborted", "task_complete"):
                with self.subTest(earlier=earlier, end=end):
                    trace, child, usage = self.rollout([
                        event("task_started", turn_id="prior"), *evidence("prior", 1_000_000, model=earlier),
                        event(end, turn_id="prior"), START, *evidence("work", 1_000_001, model=sol),
                        self.command(), DONE,
                    ])
                    self.assertEqual(usage["input_tokens"], 1_000_001)
                    self.assertEqual(child.models, {model for model in (earlier, sol) if model})
                    self.assertEqual(child.command_attributed, earlier is not None)
                    self.assertEqual(trace.unpriced_usage, unpriced)
                    trace.root_model = sol
                    trace.native_thread_usage = {"root": dict.fromkeys(usage, 0), "child": usage}
                    self.assertIsNone(cost_for_run("codex", trace)["amount"])
                    # A real parent has its own usage. One input and one output
                    # cost 0.0003 in addition to the child's 50.0003 credits.
                    trace.native_thread_usage["root"].update(input_tokens=1, output_tokens=1)
                    self.assertEqual(cost_for_run("codex", trace)["amount"], None if unpriced else 50.0006)

    def test_optional_specialist_model_is_checked_independently_of_pricing(self):
        for previous, expected in (("wrong", "fail"), ("test", "pass"), (None, "unverified")):
            trace, child, _ = self.rollout([
                event("task_started", turn_id="prior"), *evidence("prior", 1, model=previous),
                event("task_complete", turn_id="prior"), START, *evidence("work", 2), DONE,
            ])
            child.role = "risk_reviewer"
            child.completed_at = 5
            trace.completion = True
            trace.unpriced_usage = False
            criteria = assess_native(Case("probe", "coding-team", "", ()), "codex", False,
                                     {"risk_reviewer": ("test", "high")}, trace, {}, {}, {},
                                     None, None, 0, False, 1)
            self.assertEqual(criteria["risk_reviewer.model"], expected)

    def test_effort_changes_cannot_be_erased_by_a_later_turn(self):
        for inherited in (True, False):
            trace, child, _ = self.rollout([
                *([{"type": "session_meta", "payload": {"id": "root"}}] if inherited else []),
                event("task_started", turn_id="prior"), *evidence("prior", 1, effort="low"),
                event("task_complete", turn_id="prior"), START, *evidence("work", 2), self.command(), DONE,
            ])
            self.assertEqual(child.effort, "high")
            self.assertEqual(trace.reroute_observed, not inherited)

    def test_inherited_context_does_not_charge_the_child_or_poison_its_model(self):
        prior = [
            {"type": "session_meta", "payload": {"id": "root"}},
            event("task_started", turn_id="parent"), *evidence("parent", 1_000_000, model="gpt-6.3-astra"),
            event("task_complete", turn_id="parent"),
        ]
        trace, child, usage = self.rollout(prior)
        self.assertIsNone(usage)
        self.assertFalse(trace.unpriced_usage)
        self.assertFalse(child.models)
        for count in (1, 1_000_001):
            trace, child, usage = self.rollout([
                *prior, START, *evidence("work", count, model="gpt-6.2-sol"), self.command(), DONE,
            ])
            self.assertEqual(usage["input_tokens"], 1)
            self.assertFalse(trace.unpriced_usage)
            self.assertEqual(child.models, {"gpt-6.2-sol"})

    def test_verifier_model_requires_context_and_new_usage_from_the_command_turn(self):
        prior = [event("task_started", turn_id="prior"), *evidence("prior", 10)]
        own = evidence("work", 20)
        for ending in ("turn_aborted", "task_complete"):
            for final, valid, total in [
                ([], False, 10), ([own[0]], False, 10), ([own[1]], False, 20),
                (evidence("prior", 20), False, 10), (evidence("work", 10), False, 10),
                (evidence("work", 20, thread_id="root"), False, 20),
                ([own[0], evidence("prior", 20)[1]], False, 10), (own, True, 20),
            ]:
                with self.subTest(ending=ending, final=final):
                    _, child, usage = self.rollout([
                        *prior, event(ending, turn_id="prior"), START, *final, self.command(), DONE,
                    ])
                    self.assertEqual(child.models, {"test"})
                    self.assertEqual(child.model_verified, valid)
                    self.assertEqual(child.effort, "high" if valid else None)
                    self.assertEqual(child.command_attributed, valid)
                    self.assertEqual(usage["input_tokens"], total)

    def test_usage_outside_child_turn_counts_towards_cost_only(self):
        trace, child, usage = self.rollout([
            evidence("prior", 20)[1], START, *evidence("work", 20), self.command(), DONE,
            evidence("work", 30)[1],
        ])
        self.assertEqual(child.models, set())
        self.assertIsNone(child.effort)
        self.assertEqual(usage["input_tokens"], 30)
        self.assertTrue(trace.unpriced_usage)

    def test_explicit_failure_on_last_child_turn_is_not_success(self):
        for fields in ({"status": "failed"}, {"interrupted": True}, {"is_error": True},
                       {"status": "running"}, {"error": "failed"}):
            end = event("task_complete", turn_id="work", last_agent_message="accepted", **fields)
            trace, child, _ = self.rollout([START, self.command(), end], ImplementationTrace)
            self.assertFalse(child.command_green)
            self.assertFalse(trace.final_findings)
            self.assertIsNone(child.completed_at)

    def test_failed_coordinator_run_cannot_reuse_green_output(self):
        command = {"type": "command_execution", "id": "a", "command": VERIFY, "exit_code": 0,
                   "aggregated_output": GREEN}
        for details in ({"status": "failed"}, {"status": "in_progress"}, {"interrupted": True}):
            trace = Trace(expected_tests=3)
            for fields in ({}, details):
                trace.observe("codex", {"type": "item.started", "item": command}, ())
                trace.observe("codex", {"type": "item.completed", "item": command | fields}, ())
                self.assertEqual(trace.command_green, not fields)

    def test_implementation_capture_allows_commands_and_retries(self):
        trace, child, _ = self.rollout([
            START, self.command(status="failed"), DONE,
            START, *evidence("work", 20), self.command(), DONE,
        ], ImplementationTrace)
        self.assertTrue(child.command_green)
        self.assertEqual(trace.final_findings, {"child": True})
        self.assertFalse(trace.assignment_violation)

    def test_review_trace_records_only_a_terminal_reviewer_decision(self):
        answer = "Verdict: approve\nVerified the saved candidate."
        trace = ReviewTrace(root="root", workspace=self.root)
        child = trace.agents["child"] = Agent(role="reviewer")
        self.path.write_text("\n".join(map(json.dumps, [
            HEADER, START, *evidence("work", 20), self.command(command=["pwd"]),
            event("task_complete", turn_id="work", last_agent_message=answer),
        ])))
        codex_rollout(self.path, child, trace, "child")
        self.assertFalse(trace.assignment_violation)
        self.assertEqual(trace.review_verdicts, {"child": "approve"})
        self.assertNotIn(answer, repr(vars(trace)))

    def test_missing_spawn_start_keeps_counts_but_no_launch_event(self):
        for launch in (None, "other", "launch"):
            trace = Trace()
            item = {"type": "collab_tool_call", "tool": "spawn_agent", "id": "launch"}
            if launch:
                trace.observe("codex", {"type": "item.started", "item": dict(item, id=launch)}, ())
            trace.observe("codex", {"type": "item.completed", "item": dict(
                item, status="completed", receiver_thread_ids=["child"])}, ())
            self.assertEqual(trace.agents["child"].started_at, 1 if launch == "launch" else None)
            self.assertEqual(trace.started_agents, {"child"})
            self.assertEqual(trace.peak, 1)

    def test_parent_failure_blocks_enrichment_and_wait_timeout_is_not_completion(self):
        with sqlite3.connect(self.root / "state_1.sqlite") as connection:
            connection.execute("CREATE TABLE threads (id, agent_role, rollout_path, model, reasoning_effort)")
            connection.execute("CREATE TABLE thread_spawn_edges (parent_thread_id, child_thread_id)")
            connection.execute("INSERT INTO threads VALUES ('child','verifier',?,NULL,NULL)", (str(self.path),))
            connection.execute("INSERT INTO thread_spawn_edges VALUES ('root','child')")
        connection.close()
        self.path.write_text("\n".join(map(json.dumps, [
            HEADER, START | {"timestamp": "2026-01-01T00:00:01Z"}, *evidence("work", 20), self.command(),
            DONE | {"timestamp": "2026-01-01T00:00:02Z"},
        ])))
        for status, timeout, failed in [("failed", False, True), ("errored", False, True),
                                        ("completed", True, False), ("completed", False, False)]:
            with self.subTest(status=status, timeout=timeout):
                trace = Trace(root="root", workspace=self.root, expected_tests=3)
                trace.observe("codex", {"type": "item.completed", "item": {
                    "type": "collab_tool_call", "tool": "wait_agent" if timeout else "close_agent",
                    "status": "completed", "timed_out": timeout, "agents_states": {"child": {"status": status}},
                }}, ())
                child = trace.agents["child"]
                self.assertEqual(child.completed_at, None if timeout or failed else 1)
                trace.event_index = 10
                enrich_codex(trace, self.root, self.root)
                self.assertEqual(child.completed_at, None if failed else 10 if timeout else 1)
                self.assertEqual(child.command_green, not failed)
                self.assertEqual(child.completion_inferred, timeout)
                if not failed:
                    self.assertIsNotNone(child.native_end_ms)


class CodexReviewerLaunchTests(unittest.TestCase):
    header = {"type": "session_meta", "payload": {"id": "root"}}
    start = START | {"timestamp": "2026-01-01T00:00:01Z"}
    end = DONE | {"timestamp": "2026-01-01T00:00:05Z"}

    def spawn(self, role="reviewer", **fields):
        return {"type": "response_item", "timestamp": "2026-01-01T00:00:02.896Z", "payload": {
            "type": "function_call", "name": "spawn_agent", "namespace": "collaboration",
            "status": "completed", "call_id": "call-" + role,
            "arguments": json.dumps({"agent_type": role, "message": "private input"}), **fields,
        }}

    def output(self, call="call-reviewer", child="child-0", **fields):
        return {"type": "response_item", "timestamp": "2026-01-01T00:00:02.900Z", "payload": {
            "type": "function_call_output", "call_id": call,
            "output": json.dumps({"agent_id": child}), **fields,
        }}

    def enrich(self, events, roles=("reviewer",), *, launch=True, nested=False):
        trace = Trace(root="root")
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp).resolve()
            path = root / "parent.jsonl"
            path.write_text("\n".join(map(json.dumps, events)))
            db = sqlite3.connect(root / "state_1.sqlite")
            with db:
                db.execute("CREATE TABLE threads (id, agent_role, rollout_path, model, reasoning_effort)")
                db.execute("CREATE TABLE thread_spawn_edges (parent_thread_id, child_thread_id)")
                db.execute("INSERT INTO threads VALUES ('root',NULL,?,NULL,NULL)", (str(path),))
                if nested:
                    db.execute("INSERT INTO thread_spawn_edges VALUES ('root','middle')")
                for index, role in enumerate(roles):
                    key = f"child-{index}"
                    child = root / (key + ".jsonl")
                    child.write_text("\n".join(map(json.dumps, [
                        {"type": "session_meta", "payload": {"id": key}},
                        START | {"timestamp": "2026-01-01T00:00:02.920Z"},
                        DONE | {"timestamp": "2026-01-01T00:00:04Z"},
                    ])))
                    db.execute("INSERT INTO threads VALUES (?,?,?,NULL,NULL)", (key, role, str(child)))
                    db.execute("INSERT INTO thread_spawn_edges VALUES (?,?)", ("middle" if nested else "root", key))
                    item = {"type": "collab_tool_call", "tool": "spawn_agent", "id": f"item_{index}"}
                    if launch:
                        trace.observe("codex", {"type": "item.started", "item": item}, ())
                    trace.observe("codex", {"type": "item.completed", "item": dict(
                        item, status="completed", receiver_thread_ids=[key])}, ())
            db.close()
            enrich_codex(trace, root, root)
        return trace

    def test_unique_direct_reviewer_launch_has_a_private_native_time(self):
        roles = ("reviewer", "risk_reviewer", "verifier")
        outputs = [self.output("call-" + role, f"child-{i}") for i, role in enumerate(roles)]
        trace = self.enrich([self.header, self.start, *map(self.spawn, roles), *outputs, self.end], roles)
        self.assertEqual([child.native_launch_ms for child in trace.agents.values()],
                         [1767225602896, 1767225602896, None])
        self.assertNotIn("176722560", json.dumps(trace.report()))
        self.assertNotIn("private input", repr(vars(trace)))

    def test_refused_dispatch_can_only_be_retried_with_a_unique_child_result(self):
        first = self.spawn(call_id="refused") | {"timestamp": "2026-01-01T00:00:02Z"}
        refused = self.output("refused", output=json.dumps({"error": "agent thread limit reached"})) | {
            "timestamp": "2026-01-01T00:00:02.100Z"}
        retry = self.spawn()
        bound = self.output()
        for calls, valid in [
            ([first, refused, retry, bound], True), ([retry, bound], True),
            ([first, refused | {"payload": dict(refused["payload"], output="agent thread limit reached (max 2)")},
              retry, bound], True),
            ([first, refused | {"payload": dict(refused["payload"], output='{"error":"timeout"}')},
              retry, bound], False),
            ([first, retry, bound], False), ([first, refused, retry], False),
            ([retry, self.output(child="other")], False), ([retry, bound, bound], False),
            ([self.output(child="other") | {"timestamp": "2026-01-01T00:00:02Z"}, retry, bound], False),
            ([first, refused, retry, self.output("refused")], False),
            ([first, refused, retry, self.output(thread_id="other")], False),
            ([first, refused, retry, self.output(turn_id="other")], False),
            ([first, refused, retry, self.output(output='{"error":"failure","agent_id":"child-0"}')], False),
            ([first, retry, self.output("refused", child="other"), bound], False),
        ]:
            with self.subTest(calls=calls):
                trace = self.enrich([self.header, self.start, *calls, self.end])
                self.assertEqual(trace.agents["child-0"].native_launch_ms, 1767225602896 if valid else None)
                self.assertEqual(trace.activity_by_child, {"child-0": (1767225602920, 1767225604000)})

    def test_ambiguous_or_unidentified_parent_dispatch_cannot_supply_a_time(self):
        call = self.spawn()
        normal = [self.header, self.start, call, self.output(), self.end]
        for events in [
            normal[1:], [HEADER, *normal[1:]], [*normal, self.header],
            [self.header, call, self.start, self.end], [*normal, call], normal[:-1],
            [*normal[:-1], event("turn_aborted", turn_id="work")],
            [*normal, self.start, self.end], [*normal[:-1], call, self.end],
            [*normal[:-1], self.spawn(call_id="again"), self.end],
            [*normal[:-1], self.spawn("risk_reviewer", call_id="call-reviewer"), self.end],
            *([self.header, self.start, bad, self.output(), self.end] for bad in [
                self.spawn("coder"), self.spawn(thread_id="other"), self.spawn(turn_id="other"),
                self.spawn(namespace="other"), self.spawn(name="wait_agent"), self.spawn(status="failed"),
                self.spawn(arguments="{"), self.spawn(arguments="[]"), self.spawn(call_id=None),
                call | {"type": "event_msg"}, call | {"timestamp": "2026-01-01T00:00:02"},
                call | {"timestamp": "2026-01-01T00:00:02.921Z"},
                call | {"timestamp": "2026-01-01T00:00:00Z"},
            ]),
        ]:
            with self.subTest(events=events):
                self.assertIsNone(self.enrich(events).agents["child-0"].native_launch_ms)
        for options in ({"roles": ("reviewer", "reviewer")}, {"launch": False}, {"nested": True}):
            with self.subTest(options=options):
                trace = self.enrich(normal, **options)
                self.assertTrue(all(child.native_launch_ms is None for child in trace.agents.values()))


def bash(tool_id="a", command=VERIFY, background=False):
    return {"type": "assistant", "parent_tool_use_id": "child", "agent_id": "actor",
            "message": {"model": "test", "content": [
                {"type": "tool_use", "name": "Bash", "id": tool_id,
                 "input": {"command": command, "run_in_background": background}}
            ]}}


def result(tool_id="a", error=False, **detail):
    return {"type": "user", "parent_tool_use_id": "child", "tool_use_result": detail,
            "message": {"content": [
                {"type": "tool_result", "tool_use_id": tool_id, "is_error": error, "content": GREEN}
            ]}}


class ClaudeVerificationTests(unittest.TestCase):
    def observe(self, *events):
        trace = ImplementationTrace(expected_tests=3, agents={"child": Agent(role="verifier")})
        for item in events:
            trace.observe("claude", item, ())
        self.assertFalse(trace.assignment_violation)
        return trace, trace.agents["child"]

    def test_matching_attempt_supersedes_earlier_result_even_when_it_never_completes(self):
        for tail, green in [
            ([bash("b")], False), ([bash("b"), result("b", error=True)], False),
            ([bash("b"), result("b", status="failed")], False), ([bash("b"), result("b", interrupted=True)], False),
            ([bash("b"), result("b", status="running")], False), ([bash("b"), result("b", exit_code=1)], False),
            ([bash("b", background=True), result("b")], False),
            ([bash("b"), result("b") | {"parent_tool_use_id": "other"}], False),
            ([bash("b"), result("b", error=True), bash("c"), result("c")], True),
            ([bash("b", "pwd"), result("b", error=True)], True),
        ]:
            with self.subTest(tail=tail):
                _, child = self.observe(bash(), result(), *tail)
                self.assertEqual(child.command_green, green)
                self.assertEqual(child.command_exit == 0, green)

    def test_older_pending_result_cannot_replace_latest_attempt(self):
        for tail, green in [([result()], False), ([result("b", error=True), result()], False),
                            ([result("b"), result(error=True)], True)]:
            _, child = self.observe(bash(), bash("b"), *tail)
            self.assertEqual(child.command_green, green)

    def test_command_requires_its_own_actor_and_model_with_bound_effort(self):
        previous = bash("prev", "pwd")
        previous["message"]["effort"] = "high"
        for missing in ("agent_id", "model", None):
            command = bash()
            if missing == "agent_id":
                command.pop(missing)
            if missing == "model":
                command["message"].pop(missing)
            trace, child = self.observe(previous, command, result(), previous)
            self.assertEqual(child.command_attributed, missing is None)
            self.assertIsNone(child.effort)
            with tempfile.TemporaryDirectory() as temp:
                path = Path(temp) / "hooks"
                for actor in ("other", "actor"):
                    # The first actor conflict invalidates the entire launch.
                    # Exercise the matching actor on a fresh, independent trace.
                    trace, child = self.observe(previous, command, result(), previous)
                    path.write_text(json.dumps({"hook": "SubagentStop", "agent_id": actor,
                                                "role": "verifier", "effort": "high"}))
                    enrich_claude_effort(trace, path)
                    self.assertEqual(child.effort, "high" if actor == "actor" else None)
                    self.assertEqual(child.failed, actor == "other")

    def test_nonterminal_agent_result_is_not_completion(self):
        _, child = self.observe(bash(), result(), result("child", status="running") | {"parent_tool_use_id": None})
        self.assertIsNone(child.completed_at)

    def test_completion_must_follow_the_latest_verification_result(self):
        complete = {"type": "system", "subtype": "task_notification", "task_id": "task",
                    "tool_use_id": "child", "status": "completed"}
        for events, finished in [
            ([bash(), result(), complete], 3),
            ([bash(), result(), complete, complete], 3),
            ([complete, bash(), result()], None),
            ([bash(), complete, result()], None),
            ([bash(), result(), complete, bash("b"), result("b")], None),
            ([bash(), result(), complete, bash("b"), result("b"), complete], 6),
        ]:
            with self.subTest(events=events), tempfile.TemporaryDirectory() as temp:
                trace, child = self.observe(*events)
                path = Path(temp) / "hooks"
                path.write_text(json.dumps({"hook": "SubagentStop", "agent_id": "actor",
                                            "role": "verifier", "effort": "high"}))
                enrich_claude_effort(trace, path)
                self.assertEqual(child.completed_at, finished)
                self.assertEqual(child.command_finished_at, max(i for i, e in enumerate(events, 1) if e["type"] == "user"))
                self.assertLess(child.command_at[-1], child.command_finished_at)
        _, child = self.observe(bash(), result(), complete, bash("b"))
        self.assertIsNone(child.completed_at)
        self.assertIsNone(child.command_finished_at)

    def test_review_trace_scores_only_the_foreground_agent_result(self):
        answer = "Verdict: changes requested\nA failed retry erased the order."
        for actor in ("actor", "wrong"):
            trace = ReviewTrace()
            events = [
                {"type": "assistant", "message": {"content": [
                    {"type": "tool_use", "name": "Agent", "id": "child",
                     "input": {"subagent_type": "risk-reviewer"}},
                ]}},
                {"type": "assistant", "parent_tool_use_id": "child", "agent_id": "actor",
                 "message": {"model": "test", "content": [
                     {"type": "tool_use", "name": "Read", "id": "inspect", "input": {"file_path": "orders.py"}},
                 ]}},
                result("child", status="completed", agentId=actor, content=answer) | {"parent_tool_use_id": None},
            ]
            for item in events:
                trace.observe("claude", item, ())
            self.assertFalse(trace.assignment_violation)
            self.assertEqual(trace.review_verdicts, {"child": "changes_requested"} if actor == "actor" else {})
            self.assertNotIn(answer, repr(vars(trace)))

    def test_explicit_child_failure_cannot_be_repaired_by_a_stop_hook(self):
        for outcome in [
            {"type": "system", "subtype": "task_notification", "task_id": "t", "tool_use_id": "child",
             "status": "failed"},
            result("child", error=True) | {"parent_tool_use_id": None},
            result("child", status="failed") | {"parent_tool_use_id": None},
        ]:
            with self.subTest(outcome=outcome), tempfile.TemporaryDirectory() as temp:
                trace, child = self.observe(bash(), result(), outcome)
                path = Path(temp) / "hooks"
                path.write_text(json.dumps({"hook": "SubagentStop", "agent_id": "actor",
                                            "role": "verifier", "effort": "high"}))
                enrich_claude_effort(trace, path)
                self.assertIsNone(child.completed_at)
                self.assertFalse(child.command_green)


if __name__ == "__main__":
    unittest.main()
