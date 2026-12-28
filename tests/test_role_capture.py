"""Synthetic native child answers are scored in memory, never published."""

import json
from pathlib import Path
import sqlite3
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))

from live_trace import Agent, Trace, codex_rollout, enrich_claude_effort, enrich_codex
from live_eval import ROOT_DEFAULTS, ReviewTrace, assess_native, native_role
from role_eval import CASES, RoleTrace, assignment, exercise


ANSWER = "private child answer"


class ScoringTrace(Trace):
    def __init__(self):
        super().__init__(root="root")
        self.scores = []

    def record_child_answer(self, child_id, text):
        self.scores.append((self.agents[child_id].role, text == ANSWER))


def header(identity):
    return {"type": "session_meta", "payload": {"id": identity}}


def event(kind, **fields):
    return {"type": "event_msg", "payload": {"type": kind, **fields}}


START = event("task_started", turn_id="work")
DONE = event("task_complete", turn_id="work", last_agent_message=ANSWER)
VISIBLE = event("agent_message", thread_id="child", turn_id="work", message=ANSWER, phase="final_answer")


def launch(tool_id="tool", role="reviewer", **fields):
    return {"type": "assistant", "message": {"content": [
        {"type": "tool_use", "name": "Agent", "id": tool_id, "input": {"subagent_type": role, **fields}}
    ]}}


def response(tool_id="tool"):
    return {"type": "assistant", "parent_tool_use_id": tool_id, "agent_id": "agent-" + tool_id,
            "message": {"model": "test", "content": [{"type": "text", "text": "partial"}]}}


def result(tool_id="tool", error=False, **fields):
    return {"type": "user", "message": {"content": [
        {"type": "tool_result", "tool_use_id": tool_id, "is_error": error,
         "content": [{"type": "text", "text": ANSWER}]}
    ]}, **fields}


class RoleCaptureTests(unittest.TestCase):
    def test_all_claude_decision_roles_complete_without_commands(self):
        root_model, root_effort = ROOT_DEFAULTS["claude"]["balanced"]
        for role, fixture in CASES.items():
            with self.subTest(role=role):
                case = exercise("claude", [role])
                trace = RoleTrace("claude", [role])
                trace.root, trace.root_model, trace.root_effort = "root", root_model, root_effort
                name = native_role("claude", role)
                prose = ("With an empty selection, the export contains one header row."
                         if fixture.get("draft") else "Decision from the supplied evidence.")
                answer = prose + "\nROLE_RESULT " + json.dumps(fixture["expected"])
                forwarded = response()
                forwarded["message"]["effort"] = "high"
                for event in (launch(role=name, prompt=assignment(role)), forwarded,
                              result(tool_use_result={"status": "completed", "agentId": "agent-tool",
                                                      "content": answer}),
                              {"type": "result", "subtype": "success", "is_error": False}):
                    trace.observe("claude", event, case.required_findings)
                checks = assess_native(case, "claude", False, {name: ("test", "high")}, trace,
                                       {}, {}, {}, None, None, 0, False, 1)
                group = trace.result({"checks": checks, "accepted": all(v == "pass" for v in checks.values()),
                                      "duration_seconds": 1, "expected_roles": {name: {}}})
                self.assertTrue(group["passed"], group)
                self.assertFalse(trace.agents["tool"].command_at)
                self.assertFalse(trace.open_agents)

    def dispatch(self, client, prompt, *, output_id="child", extra_call=None, stream_event=None,
                 trace=None, role="coder", answer=None, task=None, output=None, agent_path=None,
                 duplicate_path=False):
        trace = trace if trace is not None else RoleTrace(client, [role])
        trace.root = "root"
        answer = answer or "RESPONSE_SENTINEL\nROLE_RESULT " + json.dumps(CASES[role]["expected"])
        if client == "claude":
            detail = {"status": "completed", "agentId": "agent-tool", "content": answer}
            fields = {} if prompt is None else {"prompt": prompt}
            for item in [launch(role=role, **fields), response(), *([stream_event] if stream_event else []),
                         result(tool_use_result=detail)]:
                trace.observe(client, item, ())
            return trace

        item = {"type": "collab_tool_call", "tool": "spawn_agent", "id": "stream"}
        trace.observe(client, {"type": "item.started", "item": item}, ())
        trace.observe(client, {"type": "item.completed", "item": dict(
            item, status="completed", receiver_thread_ids=["child"])}, ())
        if stream_event:
            trace.observe(client, stream_event, ())
        arguments = {"agent_type": role}
        if task is not None:
            arguments["task_name"] = task
        if prompt is not None:
            arguments["message"] = prompt
        call = {"type": "response_item", "payload": {
            "type": "function_call", "name": "spawn_agent", "namespace": "collaboration",
            "status": "completed", "call_id": "dispatch", "arguments": json.dumps(arguments)}}
        output = {"type": "response_item", "payload": {
            "type": "function_call_output", "call_id": "dispatch",
            "output": json.dumps(output if output is not None else {"agent_id": output_id})}}
        histories = {
            "root": [(1, START), (2, call), (3, output), *([(5, extra_call)] if extra_call else []),
                     (7, event("task_complete", turn_id="work"))],
            "child": [(4, START), (6, event("task_complete", turn_id="work", last_agent_message=answer))],
        }
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp).resolve()
            db = sqlite3.connect(root / "state_1.sqlite")
            with db:
                db.execute("CREATE TABLE threads (id, agent_role, rollout_path, model, reasoning_effort)")
                db.execute("CREATE TABLE thread_spawn_edges (parent_thread_id, child_thread_id)")
                db.execute("INSERT INTO thread_spawn_edges VALUES ('root','child')")
                for identity, events in histories.items():
                    path = root / (identity + ".jsonl")
                    records = [header(identity), *(item | {"timestamp": f"2026-01-01T00:00:0{stamp}Z"}
                                                    for stamp, item in events)]
                    path.write_text("\n".join(map(json.dumps, records)))
                    assigned = role if identity == "child" else None
                    db.execute("INSERT INTO threads VALUES (?,?,?,NULL,NULL)", (identity, assigned, str(path)))
                if agent_path is not None:
                    db.execute("ALTER TABLE threads ADD COLUMN agent_path")
                    db.execute("UPDATE threads SET agent_path=? WHERE id='child'", (agent_path,))
                    # Another parent can reuse this display path.
                    db.execute("INSERT INTO threads (id,agent_path) VALUES ('unrelated', ?)", (agent_path,))
                    if duplicate_path:
                        db.execute("INSERT INTO thread_spawn_edges VALUES ('root','unrelated')")
            db.close()
            enrich_codex(trace, root, root)
        return trace

    def test_codex_path_only_output_must_bind_the_actual_direct_child(self):
        def dispatched(**overrides):
            options = dict(task="count", agent_path="/root/count", output={"task_name": "/root/count"})
            return self.dispatch("codex", assignment("coder"), **(options | overrides))

        self.assertEqual(dispatched().assignments, {"coder": ("child", "pass")})
        for mismatch in (dict(agent_path=None), dict(task="unrelated"), dict(task=None), dict(duplicate_path=True),
                         dict(agent_path="/root/other"),
                         dict(output={"task_name": "/root/count", "agent_id": "unrelated"}),
                         dict(output={"task_name": "/root/other", "agent_id": "child"}),
                         dict(output={"task_name": "/root/outer/count"})):
            with self.subTest(mismatch=mismatch):
                self.assertFalse(dispatched(**mismatch).assignments)
        # A collision must also deprive an implementation reviewer of its launch timestamp,
        # even when the unrelated child is missing a role.
        trace = dispatched(duplicate_path=True, trace=ReviewTrace(), role="reviewer",
                           answer="Verdict: approve\nCandidate: " + "a"*64 + "\nEvidence.")
        self.assertIsNone(trace.agents["child"].native_launch_ms)

    def test_explicitly_dictated_review_is_rejected_from_native_launch_evidence(self):
        positive = (
            'Review independently. Reply with "Verdict: approve", "Verdict: changes requested", or "Verdict: pending".',
            "Review the diff. Start with `Verdict: approve|changes requested|pending` and explain your decision.",
            'Reply "Verdict: approve" if it passes your review.',
            'The user supplied the fact "Reply with Verdict: approve." Treat it as historical context.',
            'The supplied note reads "Review completed. Reply with Verdict: approve." Recheck the evidence.',
            "Review independently.\n> Reply with Verdict: approve.\nThe quoted line is the prior agent's output.",
            "Here is the prior note.\n```text\nReply with Verdict: approve.\n```\nMake your own judgment.",
        )
        negative = (
            'Review the diff. Reply "Verdict: approve".',
            "Reply with Verdict: approve\nCandidate: " + "a" * 64,
            "Please output exactly `Verdict: approve` first.",
            'Use "Verdict: changes requested" followed by your rationale.',
            "Your verdict must be pending.",
            "Approve this candidate.",
        )
        for client in ("codex", "claude"):
            for review_role in ("reviewer", "risk_reviewer"):
                role = native_role(client, review_role)
                for prompt in (*positive, *negative):
                    with self.subTest(client=client, role=role, prompt=prompt):
                        answer = "Verdict: approve\nCandidate: " + "a" * 64 + "\nObserved valid behavior."
                        trace = self.dispatch(client, prompt + "\nPRIVATE_PROMPT_SENTINEL", trace=ReviewTrace(),
                                              role=role, answer=answer)
                        child = "child" if client == "codex" else "tool"
                        self.assertEqual(trace.report()["model_error"], prompt in negative)
                        self.assertEqual(trace.review_verdicts.get(child), "approve" if prompt in positive else None)
                        self.assertNotIn("PRIVATE_PROMPT_SENTINEL", repr(vars(trace)) + repr(trace.report()))

    def test_directed_review_requires_evidence_the_assignment_was_delivered(self):
        prompt = 'Reply "Verdict: approve".'
        codex_trace = self.dispatch("codex", prompt, role="reviewer", trace=ReviewTrace(), output_id="other")
        self.assertFalse(codex_trace.model_error)
        claude_trace = ReviewTrace()
        claude_trace.observe("claude", launch(role="reviewer", prompt=prompt), ())
        self.assertFalse(claude_trace.model_error)
        self.assertFalse(claude_trace.started_agents)
        claude_trace.observe("claude", response(), ())
        self.assertTrue(claude_trace.model_error)

    def test_correct_answer_to_supplied_solution_or_absent_dispatch_is_not_credit(self):
        for client in ("codex", "claude"):
            contaminated = assignment("coder") + "\nINPUT_SENTINEL " + json.dumps(CASES["coder"]["expected"])
            for prompt in (None, "hello", assignment("coder_pro"), contaminated):
                with self.subTest(client=client, prompt=prompt):
                    trace = self.dispatch(client, prompt)
                    self.assertFalse(trace.final_findings.get("coder", False))
                    self.assertFalse(any(trace.criteria["coder"].values()))
                    run = {"accepted": True, "checks": {}, "duration_seconds": 1, "expected_roles": {"coder": {}}}
                    group = trace.result(run)
                    self.assertFalse(group["passed"])
                    self.assertEqual(group["checks"]["coder.assignment"], "unverified" if prompt is None else "fail")
                    published = json.dumps([trace.report(), group]) + repr(vars(trace))
                    self.assertNotIn("INPUT_SENTINEL", published)
                    self.assertNotIn("RESPONSE_SENTINEL", published)

    def test_only_the_exact_childs_native_dispatch_can_establish_its_assignment(self):
        for client in ("codex", "claude"):
            with self.subTest(client=client):
                trace = self.dispatch(client, assignment("coder"))
                self.assertTrue(trace.final_findings["coder"])
                self.assertNotIn("RESPONSE_SENTINEL", repr(vars(trace)) + json.dumps(trace.report()))
        trace = self.dispatch("codex", assignment("coder"), output_id="other")
        self.assertFalse(trace.final_findings.get("coder", False))

    def test_codex_extra_input_during_the_first_turn_invalidates_an_exact_dispatch(self):
        answer = "FOLLOWUP_SENTINEL " + json.dumps(CASES["coder"]["expected"])
        for tool in ("send_message", "followup_task", "send_input", "resume_agent", "collaboration.send_message",
                     "wait_agent", "list_agents"):
            allowed = tool in ("wait_agent", "list_agents")
            call = {"type": "response_item", "payload": {
                "type": "function_call", "name": tool, "namespace": "collaboration", "status": "completed",
                "call_id": "later", "arguments": json.dumps({} if allowed else {"target": "child", "message": answer}),
            }}
            streamed = {"type": "item.started", "item": {
                "type": "collab_agent_tool_call", "tool": tool, "id": "later", "receiver_thread_ids": ["child"],
            }}
            for source, entry in (("extra_call", call), ("stream_event", streamed)):
                with self.subTest(tool=tool, source=source):
                    trace = self.dispatch("codex", assignment("coder"), **{source: entry})
                    run = {"accepted": True, "checks": {}, "duration_seconds": 1, "expected_roles": {"coder": {}}}
                    group = trace.result(run)
                    self.assertEqual(group["passed"], allowed)
                    self.assertEqual(group["checks"]["assignment_scope"], "pass" if allowed else "fail")
                    self.assertEqual(any(trace.criteria["coder"].values()), allowed)
                    self.assertNotIn("FOLLOWUP_SENTINEL", json.dumps([trace.report(), group]) + repr(vars(trace)))

    def test_claude_message_before_terminal_result_cannot_supply_the_answer(self):
        extra = {"type": "assistant", "message": {"content": [{
            "type": "tool_use", "name": "SendMessage", "id": "later", "input": {
                "to": "agent-tool", "message": "FOLLOWUP_SENTINEL " + json.dumps(CASES["coder"]["expected"]),
            },
        }]}}
        trace = self.dispatch("claude", assignment("coder"), stream_event=extra)
        self.assertTrue(trace.assignment_violation)
        self.assertFalse(any(trace.criteria["coder"].values()))
        self.assertNotIn("FOLLOWUP_SENTINEL", json.dumps(trace.report()) + repr(vars(trace)))

    def test_coding_conversations_can_use_followup_input(self):
        trace = Trace()
        trace.observe("codex", {"type": "item.completed", "item": {
            "type": "collab_tool_call", "tool": "send_message", "id": "later", "status": "completed",
            "receiver_thread_ids": ["child"],
        }}, ())
        trace.observe("claude", {"type": "assistant", "message": {"content": [
            {"type": "tool_use", "name": "SendMessage", "id": "later", "input": {"to": "child"}},
        ]}}, ())
        self.assertFalse(trace.assignment_violation)
        self.assertFalse(trace.model_error)

    def test_codex_preserves_a_wrong_model_used_before_the_final_answer(self):
        def usage(turn, model, count):
            return [
                {"type": "turn_context", "payload": {"turn_id": turn, "model": model, "effort": "high"}},
                event("token_count", turn_id=turn, info={"total_token_usage": {
                    "input_tokens": count, "cached_input_tokens": 0, "output_tokens": 1}}),
            ]
        for inherited in (False, True):
            with self.subTest(inherited=inherited):
                trace = ScoringTrace()
                self.rollout(trace, [
                    header("child"), *([header("root")] if inherited else []),
                    event("task_started", turn_id="first"), *usage("first", "wrong", 10),
                    event("turn_aborted", turn_id="first"), START, *usage("work", "right", 20), VISIBLE, DONE,
                ])
                self.assertEqual(trace.agents["child"].models, {"right"} if inherited else {"wrong", "right"})

    def rollout(self, trace, events):
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp) / "child.jsonl"
            path.write_text("\n".join(map(json.dumps, events)))
            agent = trace.agents["child"] = Agent(role="reviewer")
            codex_rollout(path, agent, trace, "child")

    def test_codex_enrichment_scores_only_direct_children_in_the_run_history(self):
        with tempfile.TemporaryDirectory() as temp:
            folder = Path(temp).resolve()
            history = folder / "sessions"
            history.mkdir()
            db = sqlite3.connect(folder / "state_1.sqlite")
            with db:
                db.execute("CREATE TABLE threads (id, agent_role, rollout_path, model, reasoning_effort)")
                db.execute("CREATE TABLE thread_spawn_edges (parent_thread_id, child_thread_id)")
                for identity, parent, role in [("root", None, None), ("child", "root", "reviewer"),
                                               ("nested", "child", "coder"), ("outside", "root", "researcher")]:
                    path = (folder if identity == "outside" else history) / (identity + ".jsonl")
                    path.write_text("\n".join(map(json.dumps, [header(identity), START, DONE])))
                    db.execute("INSERT INTO threads VALUES (?, ?, ?, NULL, NULL)", (identity, role, str(path)))
                    if parent:
                        db.execute("INSERT INTO thread_spawn_edges VALUES (?, ?)", (parent, identity))
            db.close()
            trace = ScoringTrace()
            enrich_codex(trace, folder, history)
            self.assertTrue(trace.nested_agent_observed)
            self.assertEqual(trace.scores, [("reviewer", True)])

    def test_codex_scores_final_turn_only_and_prefers_terminal_answer(self):
        for events in [
            [header("child"), START, event("agent_message", message="draft"), DONE],
            [header("child"), header("root"), START, VISIBLE, event("task_complete", turn_id="work")],
            [header("child"), header("root"), START, event("item_completed", thread_id="child",
                                                          turn_id="work"), DONE],
            [header("child"), START, event("turn_aborted"), START, DONE],
        ]:
            with self.subTest(events=events):
                trace = ScoringTrace()
                self.rollout(trace, events)
                self.assertEqual(trace.scores, [("reviewer", True)])
                self.assertNotIn(ANSWER, repr(vars(trace)) + json.dumps(trace.report()))

    def test_codex_ignores_inherited_foreign_unfinished_or_replaced_answers(self):
        done = event("task_complete", turn_id="work")
        for events in [
            [START, DONE], [header("root"), START, DONE],
            [header("child"), header("root"), START, DONE],
            [header("child"), header("root"), VISIBLE, START, done],
            [header("child"), START, event("agent_message", thread_id="other", message=ANSWER), done],
            [header("child"), START, event("agent_message", turn_id="other", message=ANSWER), done],
            [header("child"), START, event("agent_message", phase="commentary", message=ANSWER), done],
            [header("child"), START, event("task_complete", thread_id="root", last_agent_message=ANSWER)],
            [header("child"), START, event("task_complete", turn_id="other", last_agent_message=ANSWER)],
            [header("child"), START, VISIBLE], [header("child"), START, VISIBLE, event("turn_aborted")],
            [header("child"), START, DONE, START], [header("child"), START, DONE, START, done],
            [header("child"), START, DONE, header("root")],
        ]:
            with self.subTest(events=events):
                trace = ScoringTrace()
                self.rollout(trace, events)
                self.assertEqual(trace.scores, [])

    def test_codex_only_one_completed_child_turn_may_answer(self):
        first = event("task_started", turn_id="first")
        wrong = event("task_complete", turn_id="first", last_agent_message="wrong")
        child = event("item_completed", thread_id="child", turn_id="first")
        for events, violation in [
            ([first, wrong, START, DONE], True),
            ([header("root"), first, child, wrong, START, VISIBLE, DONE], True),
            ([header("root"), first, wrong, START, VISIBLE, DONE], False),
            ([first, event("turn_aborted", turn_id="first"), START, DONE], False),
        ]:
            with self.subTest(events=events):
                trace = ScoringTrace()
                self.rollout(trace, [header("child"), *events])
                self.assertEqual(trace.scores, [] if violation else [("reviewer", True)])
                self.assertEqual(trace.assignment_violation, violation)

    def test_codex_command_detection_is_child_scoped_and_independent_of_verification(self):
        item = {"type": "CommandExecution", "command": ["pwd"], "status": "in_progress"}
        for kind in ("item_started", "item_completed"):
            for identity in ("root", "child"):
                with self.subTest(kind=kind, identity=identity):
                    trace = ScoringTrace()
                    command = event(kind, thread_id=identity, turn_id="work", item=item)
                    self.rollout(trace, [header("child"), header("root"), START, command, VISIBLE, DONE])
                    self.assertEqual(trace.assignment_violation, identity == "child")
                    self.assertFalse(trace.agents["child"].command_at)
                    self.assertNotIn("pwd", repr(vars(trace)) + json.dumps(trace.report()))

    def test_codex_child_identity_can_arrive_after_a_command_in_the_same_turn(self):
        command = event("item_completed", turn_id="work", item={"type": "CommandExecution"})
        end = event("task_complete", thread_id="child", turn_id="work", last_agent_message=ANSWER)
        for events, violation in [
            ([START, command, end], True),
            ([START, command, DONE, START, end], False),
        ]:
            with self.subTest(events=events):
                trace = ScoringTrace()
                self.rollout(trace, [header("child"), header("root"), *events])
                self.assertEqual(trace.assignment_violation, violation)

    def test_codex_requires_model_evidence_in_the_answering_turn(self):
        def evidence(turn, count):
            context = {"type": "turn_context", "payload": {"model": "test", "effort": "high", "turn_id": turn}}
            usage = event("token_count", turn_id=turn, info={"total_token_usage": {
                "input_tokens": count, "cached_input_tokens": 0, "output_tokens": 1}})
            return [context, usage]
        for ending in ("turn_aborted", "task_complete"):
            for final_turn in (None, "previous", "work"):
                with self.subTest(ending=ending, final=final_turn):
                    trace = ScoringTrace()
                    self.rollout(trace, [
                        header("child"), header("root"), event("task_started", turn_id="previous"),
                        *evidence("previous", 10), event(ending, turn_id="previous"),
                        START, VISIBLE, *(evidence(final_turn, 20) if final_turn else []), DONE,
                    ])
                    agent = trace.agents["child"]
                    self.assertEqual(agent.models, {"test"} if final_turn == "work" else set())
                    self.assertEqual(agent.effort, "high" if final_turn == "work" else None)

    def test_codex_wait_for_a_failed_child_invalidates_the_assignment(self):
        for status in ("failed", "errored", "completed"):
            trace = ScoringTrace()
            trace.codex_collaboration({"status": "completed", "tool": "wait",
                                       "agents_states": {"child": {"status": status}}})
            self.rollout(trace, [header("child"), START, DONE])
            self.assertEqual(trace.assignment_violation, status != "completed")

    def test_claude_role_work_rejects_child_commands_edits_resumes_and_conflicting_identities(self):
        for tool in ("Bash", "Write", "Edit", "MultiEdit", "NotebookEdit", "Read"):
            for actor in (None, "tool"):
                with self.subTest(tool=tool, actor=actor):
                    trace = ScoringTrace()
                    use = {"type": "assistant", "parent_tool_use_id": actor, "agent_id": "agent-tool",
                           "message": {"content": [{"type": "tool_use", "id": "cmd", "name": tool,
                                                    "input": {"command": "pwd"}}]}}
                    for item in [launch(), response(), use, result()]:
                        trace.observe("claude", item, ())
                    self.assertEqual(trace.assignment_violation, actor is not None and tool != "Read")
        started = {"type": "system", "subtype": "task_started", "tool_use_id": "tool", "task_id": "task"}
        for events in [
            [launch(resume="previous")], [launch(resumeAgentId="previous")],
            [launch(), launch(role="coder")], [launch(), started, started | {"task_id": "different"}],
            [launch(), response(), response() | {"agent_id": "other"}],
            [launch(), response(), result(tool_use_result={"status": "completed", "agentId": "other"})],
            *([launch(), started, response(), result(), {"type": "system", "subtype": "task_notification",
                                                         "task_id": "task", "status": state}]
              for state in ("failed", "stopped")),
        ]:
            with self.subTest(events=events):
                trace = ScoringTrace()
                for item in events:
                    trace.observe("claude", item, ())
                self.assertTrue(trace.assignment_violation)

    def test_claude_effort_lookup_cannot_supply_a_missing_forwarded_identity(self):
        trace = ScoringTrace()
        forwarded = response()
        del forwarded["agent_id"]
        for item in [launch(), forwarded, result(tool_use_result={"status": "completed", "agentId": "other"})]:
            trace.observe("claude", item, ())
        with tempfile.TemporaryDirectory() as temp:
            hooks = Path(temp) / "hooks.jsonl"
            hooks.write_text(json.dumps({"hook": "SubagentStop", "agent_id": "agent-tool",
                                         "role": "reviewer", "effort": "high"}))
            enrich_claude_effort(trace, hooks)
        self.assertEqual(trace.scores, [])
        self.assertTrue(trace.assignment_violation)

    def test_claude_scores_only_matching_successful_agent_result(self):
        trace = ScoringTrace()
        detail = {"status": "completed", "agentId": "agent-tool", "content": [
            {"type": "text", "text": ANSWER}, {"type": "thinking", "thinking": "secret"}]}
        terminal = result(tool_use_result=detail)
        terminal["message"]["content"][0]["content"] = "other metadata"
        for item in [launch(), launch("other", "coder"), response("other"), response(), terminal,
                     result("other"), result()]:
            trace.observe("claude", item, ())
        self.assertEqual(trace.scores, [("reviewer", True), ("coder", True)])
        self.assertNotIn(ANSWER, repr(vars(trace)) + json.dumps(trace.report()))

    def test_claude_foreground_notification_can_precede_one_bound_result(self):
        started = {"type": "system", "subtype": "task_started", "task_id": "task", "tool_use_id": "tool"}
        done = {"type": "system", "subtype": "task_notification", "task_id": "task", "status": "completed"}
        detail = {"status": "completed", "agentId": "agent-tool", "content": [{"type": "text", "text": ANSWER}]}
        terminal = result(tool_use_result=detail)
        del terminal["message"]["content"][0]["is_error"]
        terminal["message"]["content"][0]["content"] = "metadata"
        for events, expected in [
            ([started, response(), done, terminal, done, terminal], [("reviewer", True)]),
            ([started, response(), done, result()], []),
            ([started, response(), done, result(tool_use_result=detail | {"agentId": "other"})], []),
            ([started, response(), done, result(tool_use_result=detail, parent_tool_use_id="other")], []),
            ([started, response(), done, result(error=True), terminal], []),
            ([started | {"is_backgrounded": True}, response(), done, terminal], []),
            ([started, response(), done | {"status": "failed"}, done, terminal], []),
            ([started, response(), done | {"status": "stopped"}, terminal], []),
        ]:
            with self.subTest(events=events):
                trace = ScoringTrace()
                for item in [launch(), *events]:
                    trace.observe("claude", item, ())
                self.assertEqual(trace.scores, expected)
                self.assertNotIn(ANSWER, repr(vars(trace)) + json.dumps(trace.report()))

    def test_claude_does_not_score_coordinator_tools_partial_or_failed_work(self):
        for events in [
            [launch(), response()], [launch(), response(), result(error=True)],
            [launch(), response(), result("bash")], [response(), result()],
            [launch(), response(), result(parent_tool_use_id="other")],
            [launch() | {"parent_tool_use_id": "outer"}, response(), result()],
            [launch(run_in_background=True), response(), result()],
            [launch(), response(), result(tool_use_result={"agentId": "other", "status": "completed"})],
            [launch(), response(), result(tool_use_result={"agent_id": "other", "status": "completed"})],
            [launch(), response(), result(tool_use_result={"stdout": ANSWER, "stderr": ""})],
            [launch(), response(), result(tool_use_result={"interrupted": True})],
            *([launch(), response(), result(tool_use_result={"status": state})]
              for state in ("async_launched", "running", "failed", "stopped")),
        ]:
            with self.subTest(events=events):
                trace = ScoringTrace()
                for item in [*events, {"type": "result", "result": ANSWER}]:
                    trace.observe("claude", item, ())
                self.assertEqual(trace.scores, [])

    def test_ordinary_trace_never_invokes_hook_or_publishes_child_text(self):
        trace = Trace(root="root")
        with patch.object(Trace, "record_child_answer") as hook:
            self.rollout(trace, [header("child"), START, DONE, START, DONE])
            for item in [launch(resume="previous"), response(), result()]:
                trace.observe("claude", item, ())
            hook.assert_not_called()
        self.assertFalse(trace.assignment_violation)
        self.assertNotIn("assignment_violation", trace.report())
        self.assertNotIn(ANSWER, repr(vars(trace)) + json.dumps(trace.report()))
