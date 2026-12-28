"""Offline replays of Claude's verifier lifecycle and release receipts."""

from decimal import Decimal
import json
from pathlib import Path
import sys
from tempfile import TemporaryDirectory
import unittest

from test_live import implementation_history
from test_native_launches import launch, observe, reply, result, task
from test_release_evidence import ReleaseFixture, gate

from live_cases import CASES
from live_coverage import AUDIT_ALL, VERIFY_AND_GITHUB
from live_eval import (
    ROOT_DEFAULTS, ReviewTrace, assess_native, implementation_observed, review_evidence, stream_native,
    tree_digest,
)
from live_trace import Agent, Trace, enrich_claude_effort


def stop(actor, role="coder", level="high"):
    return {"hook": "SubagentStop", "agent_id": actor, "role": role, "effort": level}


def enrich(trace, hooks):
    with TemporaryDirectory() as directory:
        path = Path(directory) / "hooks.jsonl"
        path.write_text("\n".join(map(json.dumps, hooks)))
        enrich_claude_effort(trace, path)


class ClaudeVerifierTests(unittest.TestCase):
    def test_reviewer_tool_use_is_checked_before_a_plain_approval(self):
        for tool in ("Read", "Bash"):
            with self.subTest(tool=tool):
                case, roles, trace, before, after, snapshots = implementation_history(
                    "claude", [("fixed", {})],
                )
                digest = snapshots["tool"] = tree_digest(after)
                model, level = roles["reviewer"]
                answer = f"Verdict: approve\nCandidate: {digest}\nPrivate supporting evidence."
                content = [{"type": "text", "text": answer}]
                use = {"type": "tool_use", "name": tool, "id": "call",
                       "input": {"command": "private command"} if tool == "Bash" else {"file_path": "items.py"}}
                observe(launch(), task(), reply(model=model, stop_reason="tool_use", content=[use]),
                        reply(model=model, content=content),
                        result(status="completed", agentId="actor-tool", content=answer), trace=trace)
                enrich(trace, [stop("actor-tool", "reviewer", level)])
                checks = assess_native(case, "claude", False, roles, trace, before, after, snapshots,
                                       1, 0, 0, False, 2)
                self.assertEqual(checks["reviewer.reviewed_final_candidate"] == "pass", tool == "Read")
                row, = review_evidence("claude", trace, snapshots)
                if tool == "Read":
                    self.assertEqual(set(checks.values()), {"pass"}, checks)
                    self.assertEqual(row["verdict"], "approve")
                else:
                    self.assertFalse(row["completion_observed"])
                    self.assertEqual(row["verdict"], "pending")
                    self.assertIsNone(row["reviewed_candidate_sha256"])
                self.assertNotIn("private command", repr(vars(trace)) + repr(trace.report()))

    def test_tool_summary_preserves_independent_review_and_effort(self):
        for critical in (False, True):
            with self.subTest(critical=critical):
                case, roles, trace, before, after, snapshots = implementation_history(
                    "claude", [("fixed", {})], high_risk=critical,
                )
                digest = tree_digest(after)
                reviewers = ("reviewer", "risk-reviewer") if critical else ("reviewer",)
                hooks = []
                for role in reviewers:
                    actor = "actor-" + role
                    snapshots[role] = digest
                    model, level = roles[role]
                    answer = f"Verdict: approve\nCandidate: {digest}\n\nPrivate supporting evidence."
                    content = [{"type": "text", "text": answer}]
                    delivered = result(role, status="completed", agentId=actor, content=content)
                    tools = "Glob, Grep" if role == "risk-reviewer" else "Grep"
                    delivered["message"]["content"][0]["content"] = (
                        f"  <tools-used-before-summary>{tools}</tools-used-before-summary>\n  \n"
                        "[Subagent hand-back] Report of a subagent.\n"
                        + "\n".join("  " + line for line in answer.splitlines())
                        + f"\nagentId: {actor}\n<usage>subagent_tokens: 120\ntool_uses: 1\nduration_ms: 42</usage>"
                    )
                    observe(launch(role, subagent_type=role), task(role), reply(role, model=model, content=content),
                            delivered, trace=trace)
                    hooks.append(stop(actor, role, level))

                enrich(trace, hooks)
                checks = assess_native(case, "claude", False, roles, trace, before, after, snapshots,
                                       1, 0, 0, False, 2)
                self.assertEqual(set(checks.values()), {"pass"}, checks)
                evidence = review_evidence("claude", trace, snapshots)
                self.assertEqual([row["role"] for row in evidence], list(reviewers))
                for row in evidence:
                    self.assertEqual(row["reviewed_candidate_sha256"], digest)
                    self.assertEqual(row["verdict"], "approve")
                    self.assertTrue(row["completion_observed"])
                self.assertNotIn("Private supporting evidence", repr(vars(trace)) + repr(trace.report()))

    def test_coordinator_command_cannot_cover_an_unexecuted_verifier_check(self):
        for client in ("codex", "claude"):
            case = VERIFY_AND_GITHUB.native_case(client)
            model, level = ROOT_DEFAULTS[client]["balanced"]
            roles = {role: ("model", "high") for role in case.roles}
            for recorded, code, passed in ((False, None, False), (True, 1, False), (True, 0, True)):
                with self.subTest(client=client, recorded=recorded, code=code):
                    children = {role: Agent(role=role, models={"model"}, effort="high",
                                            started_at=1, completed_at=4) for role in roles}
                    if recorded:
                        children["verifier"].command_at = [2]
                        children["verifier"].command_exit = code
                    trace = Trace(root_model=model, root_effort=level, completion=True, command_exit=0,
                                  main_checks=[(6, 0, tree_digest({}))], peak=2,
                                  agents=children, started_agents=set(children),
                                  final_findings=dict.fromkeys(case.required_findings, True))
                    checks = assess_native(case, client, False, roles, trace, {}, {}, {},
                                           None, None, 0, False, 2)
                    self.assertEqual(checks["verifier.invocation"] == "pass", passed)

    def test_only_command_cases_require_the_verifiers_own_command_before_completion(self):
        cases = [(AUDIT_ALL.native_case("claude"), False), (VERIFY_AND_GITHUB.native_case("claude"), True),
                 (CASES["standard"], True), (CASES["high-risk"], True)]
        for case, needs_command in cases:
            for timing in ("none", "root-only", "early", "late"):
                with self.subTest(case=case.name, timing=timing), TemporaryDirectory() as directory:
                    path = Path(directory)
                    bash = reply(content=[{"type": "tool_use", "name": "Bash", "id": "check",
                                           "input": {"command": "python3 verify.py"}}],
                                 stop_reason="tool_use", effort="high")
                    outcome = result("check", exit_code=0) | {"parent_tool_use_id": "tool"}
                    done = task(status="completed")
                    tail = {"none": [done], "root-only": [bash | {"parent_tool_use_id": None},
                                                         result("check", exit_code=0), done],
                            "early": [bash, done, outcome], "late": [bash, outcome, done]}
                    events = [launch(subagent_type="verifier"), task(), reply(effort="high"), *tail[timing]]
                    script = path / "stream.py"
                    script.write_text("\n".join(f"print({json.dumps(event)!r})" for event in events))
                    _, trace, _, _ = stream_native([sys.executable, str(script)], path, {}, "claude", case, 3)
                    agent = trace.agents["tool"]
                    completed = timing == "late" or (timing in ("none", "root-only") and not needs_command)
                    self.assertEqual(agent.completed_at is not None, completed)
                    self.assertEqual(bool(agent.command_at), timing in ("early", "late"))
                    if timing == "late":
                        self.assertLess(agent.command_finished_at, agent.completed_at)

    def test_audit_accepts_the_completed_read_only_verifier_and_risk_reviewer(self):
        case = AUDIT_ALL.native_case("claude")
        model, level = ROOT_DEFAULTS["claude"]["balanced"]
        trace = Trace(root_model=model, root_effort=level, completion=True,
                      final_findings=dict.fromkeys(case.required_findings, True))
        roles = {"verifier": ("model", "high"), "risk-reviewer": ("model", "high")}
        for role in roles:
            observe(launch(role, subagent_type=role), task(role), reply(role, effort="high"),
                    result(role, agentId="actor-" + role, status="completed"), trace=trace)
        checks = assess_native(case, "claude", False, roles, trace, {}, {}, {}, None, None, 0, False, 2)
        self.assertEqual(set(checks.values()), {"pass"}, checks)
        self.assertFalse(trace.open_agents)

    def test_worker_stop_identity_must_agree_with_native_actor_constraints_in_release_receipt(self):
        fixture = ReleaseFixture()
        fixture.settings = gate.source_roles()
        for known, hook, revealed, passed in (
            ("worker", "worker", False, True), ("verifier", "verifier", False, False),
            ("verifier", None, False, False), ("verifier", "worker", False, False),
            ("worker", "worker", True, True), ("worker", "verifier", True, False),
        ):
            for reverse in (False, True):
                with self.subTest(known=known, hook=hook, revealed=revealed, reverse=reverse):
                    case, roles, trace, before, after, snapshots = implementation_history(
                        "claude", [("fixed", {"reviewer": "approve"})])
                    key = next(k for k, child in trace.agents.items() if child.role == "coder")
                    verifier = next(child for child in trace.agents.values() if child.role == "verifier")
                    verifier.assistant_id = "verifier"
                    forwarded = reply(key, model=roles["coder"][0])
                    if revealed:
                        forwarded["agent_id"] = known
                        forwarded["message"]["effort"] = roles["coder"][1]
                    else:
                        del forwarded["agent_id"]
                    started = task(key, agent_id=known)
                    terminal = result(key, agentId=known, status="completed")
                    events = [forwarded, terminal, started] if reverse else [started, forwarded, terminal]
                    worker = observe(launch(key, subagent_type="coder"), *events, trace=ReviewTrace(event_index=2))
                    self.assertFalse(worker.model_error)
                    self.assertFalse(worker.open_agents)
                    trace.agents[key] = worker.agents[key]
                    trace._claude_launch_actors = worker._claude_launch_actors
                    # Preserve the ordering of the original synthetic checks and reviews.
                    for other, agent in trace.agents.items():
                        if other != key:
                            agent.started_at += 2
                            agent.completed_at += 2
                            agent.command_at = [event + 2 for event in agent.command_at]
                            if agent.command_finished_at:
                                agent.command_finished_at += 2
                    trace.command_event += 2
                    trace.event_index += 2
                    trace.command_started = (7, "green")
                    trace.main_checks[-1] = (8, 0, tree_digest(after))
                    trace.green_starts = {8: (7, None)}
                    enrich(trace, [stop(hook, level=roles["coder"][1])] if hook else [])
                    checks = assess_native(case, "claude", False, roles, trace, before, after, snapshots,
                                           1, 0, 0, False, 3)
                    run = fixture.run_record("claude", "balanced", case.name, 1)
                    run.update(baseline_candidate_sha256=tree_digest(before), final_candidate_sha256=tree_digest(after),
                               observed=implementation_observed("claude", trace, snapshots), test_first=trace.test_first,
                               review_candidate_evidence=review_evidence("claude", trace, snapshots), checks=checks,
                               accepted=all(value == "pass" for value in checks.values()))
                    receipt = json.loads(json.dumps(run), parse_float=Decimal)
                    policy = fixture.settings["claude"]["balanced"]
                    if passed:
                        gate.check_run(receipt, "claude", case.name, policy, 3)
                    else:
                        with self.assertRaises(gate.InvalidEvidence):
                            gate.check_run(receipt, "claude", case.name, policy, 3)
                    self.assertEqual(checks["independent_verification"] == "pass", passed, checks)

    def test_repeated_roles_can_only_bind_by_exact_identity(self):
        trace = Trace()
        for tool in ("one", "two"):
            forwarded = reply(tool)
            del forwarded["agent_id"]
            events = [launch(tool), task(tool, **({"agent_id": "first"} if tool == "one" else {})),
                      forwarded, result(tool)]
            observe(*events, trace=trace)
        enrich(trace, [stop("first", "reviewer"), stop("second", "reviewer")])
        self.assertEqual(trace.agents["one"].assistant_id, "first")
        self.assertIsNone(trace.agents["two"].assistant_id)
