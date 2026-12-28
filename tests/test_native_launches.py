"""Paired synthetic native dispatch, refusal and background-review histories."""

from pathlib import Path
import json
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))
from live_cases import Case
from live_eval import ReviewTrace, assess_native
from live_trace import Agent, Trace, codex_rollout, enrich_claude_effort


def launch(tool="tool", **fields):
    return {"type": "assistant", "message": {"content": [{
        "type": "tool_use", "name": "Agent", "id": tool,
        "input": {"subagent_type": "reviewer", "prompt": "secret assignment", **fields},
    }]}}


def task(tool="tool", status=None, **fields):
    return {"type": "system", "subtype": "task_notification" if status else "task_started",
            "tool_use_id": tool, "task_id": "task-" + tool, "status": status, **fields}


def reply(tool="tool", **fields):
    return {"type": "assistant", "parent_tool_use_id": tool, "agent_id": "actor-" + tool,
            "message": {"model": "model", "stop_reason": "end_turn",
                        "content": [{"type": "text", "text": ANSWER}], **fields}}


def result(tool="tool", error=False, **detail):
    return {"type": "user", "tool_use_result": detail or None, "message": {"content": [{
        "type": "tool_result", "tool_use_id": tool, "is_error": error,
        "content": "Agent concurrency limit reached" if error else detail.get("content", ANSWER),
    }]}}


def observe(*events, trace=None):
    trace = trace or ReviewTrace()
    for event in events:
        trace.observe("claude", event, ())
    return trace


ANSWER = "Verdict: approve\nCandidate: " + "a" * 64 + "\nA private review sentence."
BACKGROUND = [launch(run_in_background=True), task(is_backgrounded=True),
              result(status="async_launched", agentId="actor-tool", backgroundTaskId="task-tool")]
DONE = task(status="completed")


class NativeLaunchTests(unittest.TestCase):
    def test_refusal_at_cap_does_not_count_as_work_or_delete_a_real_failure(self):
        active = [launch("one"), task("one"), launch("two"), task("two")]
        for started in (False, True):
            events = [*active, launch(), *([task()] if started else []), result(error=True),
                      task("one", "completed"), launch("retry"), reply("retry"), result("retry")]
            trace = observe(*events)
            self.assertEqual(trace.started_agents, {"one", "two", "retry"} | ({"tool"} if started else set()))
            self.assertEqual(trace.peak, 3 if started else 2)
            self.assertEqual("tool" in trace.agents, started)
            if started:
                self.assertTrue(trace.agents["tool"].failed)
            self.assertEqual(trace.agents["retry"].started_at, len(events) - 2)
            self.assertEqual(trace.review_verdicts, {"retry": "approve"})

    def test_incomplete_and_conflicting_launch_evidence_cannot_disappear(self):
        trace = observe(launch())
        self.assertIn("tool", trace.agents)
        self.assertFalse(trace.started_agents)
        self.assertIsNone(trace.peak)
        for events in ([reply(), result(error=True)], [task(), result(error=True)], [result(error=True), reply()],
                       [result(error=True, agentId="actor-tool")], [task(), task(task_id="different")],
                       [reply(), result(status="completed", agentId="wrong")]):
            with self.subTest(events=events):
                trace = observe(launch(), *events)
                self.assertTrue(trace.model_error or trace.agents["tool"].failed)
        strict = observe(launch(), result(error=True), launch("retry"), trace=StrictTrace())
        self.assertTrue(strict.assignment_violation)

    def test_ambiguous_error_and_unfinished_work_are_not_confirmed_refusals(self):
        lost = result(error=True)
        lost["message"]["content"][0]["content"] = "connection lost after sending request"
        for error in (lost, result(error=True, status="interrupted"), result(error=True, usage={}),
                      result(error=True, status="completed")):
            with self.subTest(error=error):
                trace = observe(launch(), error, launch("retry"), reply("retry"), result("retry"))
                self.assertIn("tool", trace.agents)
                self.assertTrue(trace.agents["tool"].failed)
        started = observe(launch(), task(), reply())
        self.assertIsNone(started.agents["tool"].completed_at)
        self.assertEqual(started.open_agents, {"tool"})

    def test_malformed_dispatch_or_unattributed_child_cannot_qualify(self):
        malformed = launch()
        malformed["message"]["content"][0]["input"] = "invalid"
        for entry in (malformed, launch() | {"parent_tool_use_id": ""}):
            with self.subTest(entry=entry):
                trace = observe(entry)
                self.assertTrue(trace.model_error or trace.nested_agent_observed)
        trace = observe(launch(), result(error=True), result(status="async_launched", agentId="other"))
        self.assertTrue(trace.model_error)

    def test_task_and_launch_actor_conflicts_fail_in_either_order(self):
        for events in ([task(agent_id="other"), reply()], [reply(), task(agent_id="other")],
                       [task(), reply(), task(status="completed", agent_id="other")],
                       [task(), reply(), result(status="completed", agentId="actor-tool", agent_id="other")]):
            with self.subTest(events=events):
                trace = observe(launch(), *events)
                self.assertTrue(trace.model_error)
                self.assertTrue(trace.agents["tool"].failed)

    def test_claude_stop_actor_conflicts_with_each_keyed_constraint(self):
        forwarded = reply()
        del forwarded["agent_id"]
        histories = [
            [launch(), task(agent_id="actor-tool"), forwarded, result()],
            [launch(), task(), forwarded, result(status="completed", agentId="actor-tool")],
            [launch(), task(), forwarded, task(status="completed", agent_id="actor-tool")],
            [launch(run_in_background=True), task(), forwarded,
             result(status="async_launched", agentId="actor-tool", backgroundTaskId="task-tool"), DONE],
        ]
        with tempfile.TemporaryDirectory() as folder:
            hooks = Path(folder) / "hooks.jsonl"
            for events in histories:
                for actor in ("actor-tool", "other"):
                    with self.subTest(events=events, actor=actor):
                        hooks.write_text(json.dumps({"hook": "SubagentStop", "agent_id": actor,
                                                     "role": "reviewer", "effort": "high"}))
                        trace = observe(*events, trace=Trace())
                        self.assertIsNotNone(trace.agents["tool"].completed_at)
                        enrich_claude_effort(trace, hooks)
                        child = trace.agents["tool"]
                        if actor == "actor-tool":
                            self.assertEqual(child.assistant_id, actor)
                            self.assertFalse(trace.model_error)
                        else:
                            self.assertIsNone(child.assistant_id)
                            self.assertIsNone(child.completed_at)
                            self.assertTrue(child.failed)
                            self.assertTrue(trace.model_error)

    def test_notification_replays_do_not_move_a_foreground_completion(self):
        detail = result(status="completed", agentId="actor-tool", content=ANSWER)
        for first, second in ((detail, DONE), (DONE, detail)):
            trace = observe(launch(), task(), reply(), first, second, DONE)
            self.assertEqual(trace.agents["tool"].completed_at, 4)
            self.assertEqual(trace.review_verdicts, {"tool": "approve"})

    def test_foreground_replay_must_repeat_the_same_terminal_answer(self):
        approved = result(status="completed", agentId="actor-tool", content=ANSWER)
        blocked = result(status="completed", agentId="actor-tool", content=ANSWER.replace("approve", "changes requested"))
        for first, second, verdict in ((approved, approved, "approve"), (blocked, blocked, "changes_requested"),
                                       (approved, blocked, "pending"), (blocked, approved, "pending")):
            with self.subTest(first=first, second=second):
                text = first["tool_use_result"]["content"]
                trace = observe(launch(), task(), reply(content=[{"type": "text", "text": text}]),
                                first, second, DONE)
                self.assertEqual(trace.review_verdicts, {"tool": verdict})
                self.assertEqual(trace.agents["tool"].completed_at, 4 if verdict != "pending" else None)
                self.assertEqual(trace.model_error, verdict == "pending")
                self.assertEqual("tool" in trace.reviewed_candidates, verdict != "pending")
                self.assertNotIn("A private review sentence.", repr(vars(trace)) + repr(trace.report()))

    def test_claude_decorated_result_requires_the_same_child_and_exact_terminal_text(self):
        for display, actor, valid in (
            (ANSWER, "actor-tool", True),
            (ANSWER.replace("approve", "changes requested"), "actor-tool", False),
            (ANSWER.replace("a" * 64, "b" * 64), "actor-tool", False),
            (ANSWER, "other", False),
            (ANSWER + "\nVerdict: changes requested", "actor-tool", False),
        ):
            with self.subTest(actor=actor, display=display):
                final = result(status="completed", agentId="actor-tool", content=ANSWER)
                rendered = "[Tool output] The following text comes from a subagent.\n"
                rendered += "\n".join("  " + line for line in display.splitlines())
                rendered += f"\nagentId: {actor}\n<usage>subagent_tokens: 1234\ntool_uses: 1\nduration_ms: 123</usage>"
                final["message"]["content"][0]["content"] = rendered
                trace = observe(launch(), task(), reply(), final)
                self.assertEqual(trace.review_verdicts.get("tool") == "approve", valid)
                self.assertEqual(trace.agents["tool"].completed_at is not None, valid)
                self.assertNotIn("A private review sentence.", repr(vars(trace)))

    def test_claude_reviewer_allowlist_applies_to_each_tool_before_foreground_or_background_approval(self):
        for role in ("reviewer", "risk-reviewer", "risk_reviewer"):
            for background in (False, True):
                for name in ("Read", "Glob", "Grep", "Bash", "Write", "Edit", "MultiEdit",
                             "NotebookEdit", "SendMessage", "private-tool", None, ["Read"]):
                    with self.subTest(role=role, background=background, name=name):
                        prefix = [launch(subagent_type=role, run_in_background=background),
                                  *(BACKGROUND[1:] if background else [task()])]
                        use = reply(stop_reason="tool_use", effort="high", content=[
                            {"type": "tool_use", "id": "read", "name": "Read", "input": {}},
                            {"type": "tool_use", "id": "call", "name": name, "input": {"command": "private args"}},
                        ])
                        trace = observe(*prefix, use, reply(), DONE if background else result())
                        allowed = name in ("Read", "Glob", "Grep")
                        self.assertEqual(trace.review_verdicts.get("tool") == "approve", allowed)
                        self.assertEqual("tool" in trace.reviewed_candidates, allowed)
                        child = trace.agents["tool"]
                        self.assertEqual(child.failed, not allowed)
                        self.assertEqual(child.completed_at is not None, allowed)
                        self.assertEqual((child.models, child.effort), ({"model"}, "high"))
                        self.assertNotIn("private", repr(vars(trace)) + repr(trace.report()))

    def test_claude_reviewer_tool_policy_is_scoped_to_its_launch(self):
        trace = observe(launch(), task())
        for role, tool in (("coder", "Edit"), ("coder-pro", "Write"), ("verifier", "Bash")):
            use = reply(role, stop_reason="tool_use", content=[
                {"type": "tool_use", "id": "call-" + role, "name": tool, "input": {"command": "pwd"}},
            ])
            observe(launch(role, subagent_type=role), task(role), use, reply(role), result(role), trace=trace)
            self.assertIsNotNone(trace.agents[role].completed_at)
        observe(reply(), result(), trace=trace)
        self.assertEqual(trace.review_verdicts, {"tool": "approve"})
        self.assertFalse(trace.model_error)

    def test_claude_review_cannot_ignore_a_tool_summary_without_a_verdict(self):
        for summary in ("  <tools-used-before-summary>Read, Bash</tools-used-before-summary>",
                        "  <tools-used-before-summary>Read,Grep</tools-used-before-summary>",
                        "  <tools-used-before-summary>Read</tools-used-before-summary>",
                        "<tools-used-before-summary>private-tool"):
            for background in (False, True):
                for late in (False, True):
                    with self.subTest(summary=summary, background=background, late=late):
                        prefix = BACKGROUND if background else [launch(), task()]
                        final = DONE if background else result()
                        delivery = result(status="completed", agentId="actor-tool", content=ANSWER)
                        delivery["message"]["content"][0]["content"] = summary + "\n  \n[Subagent] no report"
                        tail = [final, delivery] if late else [delivery, final]
                        trace = observe(*prefix, reply(), *tail)
                        self.assertNotEqual(trace.review_verdicts.get("tool"), "approve")
                        self.assertNotIn("tool", trace.reviewed_candidates)
                        self.assertTrue(trace.agents["tool"].failed)
                        self.assertIsNone(trace.agents["tool"].completed_at)
                        self.assertNotIn("private-tool", repr(vars(trace)) + repr(trace.report()))

    def test_claude_tool_summary_is_only_valid_in_a_complete_display(self):
        summary = "  <tools-used-before-summary>Edit</tools-used-before-summary>"
        ack = result(status="async_launched", agentId="actor-tool", backgroundTaskId="task-tool")
        ack["message"]["content"][0]["content"] = summary
        batch = result(content=summary)
        batch["message"]["content"].append({"type": "tool_result", "tool_use_id": "other", "content": "ok"})
        for events in (
            [*BACKGROUND[:-1], ack, reply(), DONE],
            [*BACKGROUND, reply(), batch, DONE],
            [launch(), task(), reply(content=[{"type": "text", "text": summary}]), result()],
            [launch(), task(), reply(), result(status="completed", agentId="actor-tool", content=ANSWER + "\n" + summary)],
        ):
            with self.subTest(events=events):
                trace = observe(*events)
                self.assertTrue(trace.agents["tool"].failed)
                self.assertNotEqual(trace.review_verdicts.get("tool"), "approve")

    def test_claude_tool_summary_requires_one_exact_decorated_result(self):
        summary = "  <tools-used-before-summary>Read</tools-used-before-summary>"
        header = "[Subagent hand-back] This is a report from a subagent."
        answer = ANSWER.replace("\nA private", "\n\nA private")
        body = "\n".join("  " + line for line in answer.splitlines())
        display = (f"{summary}\n  \n{header}\n{body}\nagentId: actor-tool\n"
                   "<usage>subagent_tokens: 1234\ntool_uses: 1\nduration_ms: 123</usage>")
        for rendered, valid in (
            (display, True),
            (display.replace("Read", "Grep"), True),
            (display.replace("Read", "Glob"), True),
            (display.replace("Read", "Read, Grep"), True),
            (display.replace("Read", "Glob, Grep"), True),
            (display.replace("Read", "Glob, Grep, Write"), False),
            (display.replace("Read", "Bash"), False),
            (display.replace("Read", "Edit"), False),
            (display.replace("Read", "Read,Grep"), False),
            (display.replace("Read", "Read,  Grep"), False),
            (display.replace("Read", "Read, Unrecognized"), False),
            (display.replace("Read", "Read, "), False),
            (display.replace("Read", "Read, Verdict: approve"), False),
            (display.replace("Read", "<Edit>"), False),
            (display.replace("Read", "Candidate"), False),
            (display.replace("Read", "Verdict: approve"), False),
            (display.replace("Read", " Edit"), False),
            (display.replace("\n  \n", "\n\n", 1), False),
            (display.replace(header, "An unrecognized header"), False),
            (display.replace(header, header + " Candidate: other"), False),
            (display.replace(header, header + " <tools-used-before-summary>Bash</tools-used-before-summary>"), False),
            (display.replace("approve", "changes requested"), False),
            (display.replace("a" * 64, "b" * 64), False),
            (display.replace("private", "modified"), False),
            (display.replace(body, body.replace("\n  \n", "\n\n")), False),
            (display.replace(body, body + "\n  "), False),
            (display.replace(body, body + "\n  Verdict: approve"), False),
            (display.replace("actor-tool", "other"), False),
            (display.replace("duration_ms: 123", "duration_ms: unknown"), False),
        ):
            for batch in (False, True):
                with self.subTest(rendered=rendered, batch=batch):
                    final = result(status="completed", agentId="actor-tool", content=answer)
                    blocks = final["message"]["content"]
                    blocks[0]["content"] = rendered
                    if batch:
                        blocks.append({"type": "tool_result", "tool_use_id": "other", "content": "ok"})
                    trace = observe(launch(), task(), reply(content=[{"type": "text", "text": answer}]), final)
                    accepted = valid and not batch
                    self.assertEqual(trace.review_verdicts.get("tool") == "approve", accepted)
                    self.assertEqual(trace.reviewed_candidates.get("tool"), "a" * 64 if accepted else None)
                    self.assertEqual(trace.agents["tool"].completed_at is not None, accepted)
                    self.assertNotIn("A private review sentence.", repr(vars(trace)))

    def test_claude_review_decision_must_agree_across_terminal_channels(self):
        for background in (True, False):
            prefix = BACKGROUND if background else [launch(), task()]
            for text, valid in ((ANSWER, True), (ANSWER.replace("approve", "changes requested"), False),
                                (ANSWER.replace("a" * 64, "b" * 64), False)):
                delivered = result(status="completed", agentId="actor-tool", content=text)
                for after_done in (True, False):
                    tail = [DONE, delivered] if after_done else [delivered, DONE]
                    with self.subTest(background=background, after_done=after_done, text=text):
                        trace = observe(*prefix, reply(), *tail)
                        self.assertEqual(trace.agents["tool"].failed, not valid)
                        self.assertEqual(trace.review_verdicts.get("tool") == "approve", valid)
        block = reply(content=[{"type": "text", "text": ANSWER.replace("approve", "changes requested")}])
        trace = observe(launch(), task(), block, result(status="completed", agentId="actor-tool", content=ANSWER))
        self.assertTrue(trace.agents["tool"].failed)
        self.assertNotEqual(trace.review_verdicts.get("tool"), "approve")

    def test_claude_keyed_verdicts_are_checked_even_in_a_batch_or_background_result(self):
        for text, valid in ((ANSWER, True), (ANSWER.replace("approve", "changes requested"), False),
                            (ANSWER.replace("a" * 64, "b" * 64), False)):
            with self.subTest(batch=True, valid=valid):
                batch = result()
                batch["message"]["content"].append({"type": "tool_result", "tool_use_id": "other",
                                                     "is_error": False, "content": "ok"})
                trace = observe(launch(), task(), reply(content=[{"type": "text", "text": text}]), batch, DONE)
                self.assertEqual(trace.review_verdicts.get("tool") == "approve", valid)
            for alias in ("backgroundTaskId", "background_task_id"):
                delivery = result(status="completed", agentId="actor-tool", content=text, **{alias: "task-tool"})
                for tail in ((DONE, delivery), (delivery, DONE)):
                    with self.subTest(alias=alias, valid=valid):
                        trace = observe(*BACKGROUND, reply(), *tail)
                        self.assertEqual(trace.review_verdicts.get("tool") == "approve", valid)
                        self.assertEqual(trace.agents["tool"].failed, not valid)

    def test_codex_conflicting_final_and_terminal_messages_cannot_approve(self):
        def event(kind, **fields):
            return {"type": "event_msg", "payload": {"type": kind, "turn_id": "work", **fields}}

        header = {"type": "session_meta", "payload": {"id": "child"}}
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder) / "child.jsonl"
            for message, valid in ((ANSWER, True), (ANSWER.replace("approve", "changes requested"), False),
                                   (ANSWER.replace("a" * 64, "b" * 64), False)):
                for inherited in ([], [{"type": "session_meta", "payload": {"id": "root"}}]):
                    events = [header, *inherited, event("task_started"), event("agent_message", message="draft"),
                              event("agent_message", phase="final_answer", message=message),
                              event("task_complete", thread_id="child", last_agent_message=ANSWER)]
                    with self.subTest(valid=valid, inherited=bool(inherited)):
                        path.write_text("\n".join(map(json.dumps, events)))
                        trace = ReviewTrace(root="root")
                        child = trace.agents["child"] = Agent(role="reviewer")
                        codex_rollout(path, child, trace, "child")
                        self.assertEqual(trace.review_verdicts.get("child") == "approve", valid)
                        self.assertEqual(child.failed, not valid)

    def test_background_requires_one_identified_terminal_message_and_matching_completion(self):
        for tail, approved in [
            ([reply(), DONE], True), ([reply(), DONE, DONE], True), ([reply()], False),
            ([DONE], False), ([DONE, reply()], False), ([reply(stop_reason="tool_use"), DONE], False),
            ([reply(), reply(), DONE], False), ([reply() | {"agent_id": "other"}, DONE], False),
            ([reply(), reply(stop_reason="tool_use"), DONE], False),
            ([reply(), task(status="completed", task_id="other")], False),
            ([reply(), task(status="failed"), DONE], False), ([task(status="completed", summary=ANSWER)], False),
            ([result(status="completed", agentId="actor-tool", content=ANSWER), DONE], False),
            ([reply() | {"parent_tool_use_id": None}, DONE], False),
        ]:
            with self.subTest(tail=tail):
                trace = observe(*BACKGROUND, *tail)
                self.assertEqual(trace.review_verdicts, {"tool": "approve"} if approved else {})
                self.assertNotIn(ANSWER, repr(vars(trace)) + repr(trace.report()))
                self.assertNotIn("secret assignment", repr(vars(trace)) + repr(trace.report()))

    def test_background_task_aliases_must_agree_with_the_original_task(self):
        for aliases, valid in [
            ({"backgroundTaskId": "task-tool", "background_task_id": "task-tool"}, True),
            ({"background_task_id": "task-tool"}, True),
            ({"backgroundTaskId": "task-tool", "background_task_id": "other"}, False),
            ({"backgroundTaskId": "other", "background_task_id": "task-tool"}, False),
            ({"backgroundTaskId": "other", "background_task_id": "other"}, False),
        ]:
            with self.subTest(aliases=aliases):
                ack = result(status="async_launched", agentId="actor-tool", **aliases)
                trace = observe(*BACKGROUND[:-1], ack, reply(), DONE)
                self.assertEqual(trace.review_verdicts, {"tool": "approve"} if valid else {})
                self.assertEqual(trace.agents["tool"].failed, not valid)

    def test_codex_reviewer_cannot_reverse_a_block_in_a_second_turn(self):
        def turn(index, answer):
            def native(kind, **fields):
                return {"type": "event_msg", "payload": {"type": kind, "turn_id": str(index), **fields}}
            return [
                native("task_started"),
                {"type": "turn_context", "payload": {"model": "test", "effort": "high"}},
                native("token_count", info={"total_token_usage": {
                    "input_tokens": index * 17, "output_tokens": index * 4, "cached_input_tokens": 0,
                }}),
                native("task_complete", last_agent_message=answer),
            ]

        header = {"type": "session_meta", "payload": {"id": "child"}}
        block = turn(1, ANSWER.replace("approve", "changes requested"))
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder) / "child.jsonl"
            path.write_text("\n".join(map(json.dumps, [header, *block, *turn(2, ANSWER)])))
            for role in ("reviewer", "risk_reviewer", "coder", "verifier"):
                with self.subTest(role=role):
                    trace = ReviewTrace(root="root")
                    child = trace.agents["child"] = Agent(role=role)
                    _, usage = codex_rollout(path, child, trace, "child")
                    self.assertEqual(usage["input_tokens"], 34)
                    self.assertEqual(usage["output_tokens"], 8)
                    self.assertEqual(child.failed, role in ("reviewer", "risk_reviewer"))
                    self.assertNotIn("child", trace.review_verdicts)
                    self.assertNotIn(ANSWER, repr(vars(trace)) + repr(trace.report()))

    def test_late_terminal_failure_outranks_completion_and_background_ack(self):
        for failure in (task(status="stopped"), task(status="failed", task_id=None), result(error=True)):
            trace = observe(*BACKGROUND, reply(), DONE, failure, DONE)
            self.assertTrue(trace.agents["tool"].failed)
            self.assertIsNone(trace.agents["tool"].completed_at)

    def test_claude_optional_alias_checks_all_observed_models(self):
        for prior, expected in (("model", "pass"), ("wrong", "fail")):
            trace = observe(launch(subagent_type="risk-reviewer"), reply(model=prior, effort="high"),
                            reply(effort="high"), result())
            criteria = assess_native(Case("probe", "coding-team", "", ()), "claude", False,
                                     {"risk-reviewer": ("model", "high")}, trace, {}, {}, {},
                                     None, None, 0, False, 1)
            self.assertEqual(criteria["risk-reviewer.model"], expected)

    def test_codex_incomplete_or_ambiguous_spawn_cannot_hide_behind_retry(self):
        def spawn(kind, key, **fields):
            return {"type": "item." + kind, "item": {
                "type": "collab_tool_call", "tool": "spawn_agent", "id": key, **fields,
            }}

        for fields, valid in [
            ({"status": "failed", "receiver_thread_ids": []}, True),
            ({"status": "failed", "receiver_thread_ids": ["failed-child"]}, False),
            ({"status": "failed", "timed_out": True}, False),
            ({"status": "failed", "sender_thread_id": "other"}, False),
            ({"status": "failed", "error": "unconfirmed timeout"}, False),
            ({"status": "completed", "receiver_thread_ids": []}, False),
            ({"status": "completed", "receiver_thread_ids": ["one", "two"]}, False),
            ({"status": "completed", "receiver_thread_ids": ["one"], "agents_states": "invalid"}, False),
            (None, False),
        ]:
            with self.subTest(fields=fields):
                trace = Trace(root="root")
                events = [spawn("started", "first")]
                if fields:
                    events.append(spawn("completed", "first", **fields))
                events.extend([spawn("started", "retry"), spawn("completed", "retry", status="completed",
                               receiver_thread_ids=["child"]), {"type": "turn.completed"}])
                for entry in events:
                    trace.observe("codex", entry, ())
                self.assertEqual(trace.model_error, not valid)
                if valid:
                    self.assertEqual(trace.started_agents, {"child"})
                    self.assertEqual(trace.peak, 1)
                    self.assertEqual(trace.agents["child"].started_at, 3)


class StrictTrace(Trace):
    strict_roles = True
