"""Extract allowlisted evidence from native client events."""

from __future__ import annotations

from collections import Counter
from dataclasses import dataclass, field
from hashlib import sha256
import json
from pathlib import Path
import re
import shlex
import sqlite3
from typing import Any
from urllib.parse import unquote, urlsplit

from activity import (
    active_window, additional_agent_input, launch_refused, peak_active, relative_windows,
    reviewer_launches, root_dispatches,
)
from live_cases import PUBLIC_SKILL, parse_fixture_facts


TOKEN = re.compile(r"^[a-zA-Z0-9_.:/-]{1,180}$")
EFFORTS = {"minimal", "low", "medium", "high", "xhigh", "max", "ultra"}
FAILED_STATES = ("failed", "error", "errored", "interrupted", "aborted", "stopped", "cancelled", "canceled")
REVIEW_ROLES = {"reviewer", "risk_reviewer", "risk-reviewer"}
_AGENT_CREW_SKILLS = {PUBLIC_SKILL, "coding-team", "coding-teams", "team-audit", "test-first", "clarify", "archify"}
_AGENT_CREW_SKILL_IDS = _AGENT_CREW_SKILLS | {f"{PUBLIC_SKILL}:{name}" for name in _AGENT_CREW_SKILLS}
_CLAUDE_TOOL_SUMMARY = re.compile(r"  <tools-used-before-summary>(\w+(?:, \w+)*)</tools-used-before-summary>")
_CLAUDE_SUMMARY_TAG = re.compile(r"<\s*(?:/\s*)?tools-used-before-summary\b", re.I)
_CLAUDE_READ_TOOLS = {"Read", "Glob", "Grep"}
_CLAUDE_TOOLS = _CLAUDE_READ_TOOLS | {"Bash", "Write", "Edit"}
_VERDICT = r"(?:approve|changes requested|pending)"
_REVIEW_LITERAL = re.compile(rf"(?:Verdict\s*:\s*)?{_VERDICT}", re.I)
_QUOTED_REVIEW_TEXT = re.compile(r"""(?:"([^"\n]*)"|“([^”\n]*)”|`([^`\n]*)`|(?<!\w)'([^'\n]*)')""")
_REVIEW_QUOTE_BLOCK = re.compile(
    r"^[ \t]*>[^\n]*|^[ \t]*(?P<fence>`{3,}|~{3,})[^\n]*\n.*?"
    r"(?:^[ \t]*(?P=fence)[ \t]*(?=\n|$)|\Z)", re.M | re.S,
)
_DIRECTED_REVIEW = re.compile(
    r"(?:^|[.!?][ \t]+)[ \t]*(?:[-*][ \t]+)?(?:please[ \t]+)?(?:"
    rf"(?:reply|respond|return|output|say|use|start|begin)(?: with)?(?: exactly)? "
    rf"Verdict\s*:\s*{_VERDICT}(?: first| followed by (?:your|the|an?) (?:rationale|explanation|evidence))?"
    rf"|(?:your |the )?verdict must be {_VERDICT}|approve (?:this|the) (?:candidate|change|diff|patch))"
    r"[ \t]*(?:[.!?](?=\s|$)|$)", re.I | re.M,
)
USAGE_KEYS = {
    "input_tokens",
    "output_tokens",
    "cached_input_tokens",
    "cache_creation_input_tokens",
    "cache_read_input_tokens",
    "reasoning_output_tokens",
}


def token(value: Any) -> str | None:
    return value if isinstance(value, str) and TOKEN.fullmatch(value) else None


def effort(value: Any) -> str | None:
    return value if isinstance(value, str) and value in EFFORTS else None


def directs_review_verdict(prompt: Any) -> bool:
    """Recognize explicit verdict instructions without interpreting evidence or paraphrases."""
    if not isinstance(prompt, str):
        return False

    def quoted(match: re.Match) -> str:
        text = next(group for group in match.groups() if group is not None).strip()
        return text if _REVIEW_LITERAL.fullmatch(text) else " quoted text "

    instructions = _QUOTED_REVIEW_TEXT.sub(quoted, _REVIEW_QUOTE_BLOCK.sub("", prompt))
    return bool(_DIRECTED_REVIEW.search(instructions))


def safe_number(value: Any) -> int | float | None:
    if type(value) is int and value >= 0:
        return value
    if type(value) is float and 0 <= value < 1e15:
        return value
    return None


def output_lines(output: Any) -> list[str]:
    if isinstance(output, list):
        output = "\n".join(block["text"] for block in output if isinstance(block, dict)
                           and block.get("type") == "text" and isinstance(block.get("text"), str))
    return output.splitlines() if isinstance(output, str) else []


def same_claude_display(block: dict, detail: dict, role: str | None) -> bool:
    """Recognize the CLI's decorated copy of one completed foreground result."""
    actor = token(detail.get("agentId")) or token(detail.get("agent_id"))
    if not actor or detail.get("status") != "completed":
        return False
    lines = output_lines(block.get("content"))
    original = output_lines(detail.get("content"))
    # Claude Code can prepend a tool summary and an indented blank line
    # before the usual hand-back header. The answer itself is unchanged.
    # Reviewers have no other tools, so a listed one means the restriction failed.
    summary = _CLAUDE_TOOL_SUMMARY.fullmatch(lines[0]) if len(lines) >= 2 and lines[1] == "  " else None
    allowed = _CLAUDE_READ_TOOLS if role in REVIEW_ROLES else _CLAUDE_TOOLS
    if summary and allowed.issuperset(summary[1].split(", ")):
        lines = lines[2:]
    if not original or len(lines) != len(original) + 5:
        return False
    # Only strip a transport wrapper when its indented body duplicates the
    # native terminal result line for line, including blank lines.
    return (
        lines[0].startswith("[") and "]" in lines[0] and "subagent" in lines[0].lower()
        and not re.search(r"\b(?:Verdict|Candidate)\s*:", lines[0], re.I)
        and not _CLAUDE_SUMMARY_TAG.search(lines[0])
        and lines[1:-4] == ["  " + line for line in original]
        and lines[-4] == f"agentId: {actor}"
        and re.fullmatch(r"<usage>subagent_tokens: \d+\ntool_uses: \d+\nduration_ms: \d+</usage>",
                         "\n".join(lines[-3:])) is not None
    )


def tests_passed(output: Any, expected: int | None) -> bool:
    lines = output_lines(output)
    return (expected is not None and "OK" in lines
            and any(line.startswith(f"Ran {expected} tests in ") for line in lines))


def command_digest(output: Any) -> str | None:
    """Only a single, unchanged start/end pair is evidence for the entire test run."""
    markers = [line for line in output_lines(output) if line.startswith("CHECKOUT ")]
    if len(markers) != 2:
        return None
    start = re.fullmatch(r"CHECKOUT start ([a-f0-9]{64})", markers[0])
    if start and markers[1] == "CHECKOUT end " + start[1]:
        return start[1]
    return None


@dataclass
class Agent:
    role: str | None = None
    native_id: str | None = None
    assistant_id: str | None = None
    models: set[str] = field(default_factory=set)
    model_verified: bool = True
    effort: str | None = None
    started_at: int | None = None
    completed_at: int | None = None
    completion_inferred: bool = False
    failed: bool = False
    native_launch_ms: int | None = None
    native_end_ms: int | None = None
    command_at: list[int] = field(default_factory=list)
    command_finished_at: int | None = None
    command_attributed: bool = True
    command_exit: int | None = None
    command_green: bool = False
    command_digest: str | None = None
    source: str | None = None

    def reset_check(self) -> None:
        self.command_at.clear()
        self.command_finished_at = None
        self.command_exit = self.command_digest = None
        self.command_green = False

    def fail(self) -> None:
        # A terminal assignment failure outranks earlier successes, parent
        # waits and any subsequent evidence found in a hook or rollout.
        self.failed = True
        self.completed_at = self.native_end_ms = None
        self.completion_inferred = False
        self.reset_check()

    def report(self) -> dict[str, Any]:
        return {
            "role": self.role,
            "observed_models": sorted(self.models),
            "observed_effort": self.effort,
            "source": self.source,
            "completion_observed": self.completed_at is not None,
            "verification_command_observed": bool(self.command_at),
        }


@dataclass
class Trace:
    root: str | None = None
    root_model: str | None = None
    root_effort: str | None = None
    completion: bool = False
    skills: list[str] | None = None
    catalog: set[str] | None = None
    agents: dict[str, Agent] = field(default_factory=dict)
    open_agents: set[str] = field(default_factory=set)
    started_agents: set[str] = field(default_factory=set)
    peak: int | None = None
    activity: list[dict] | None = None
    launch_bound: int | None = None
    usage: dict[str, int | float] = field(default_factory=dict)
    usage_scope: str | None = None
    final_findings: dict[str, bool] = field(default_factory=dict)
    fixture_fact_case: str | None = None
    fixture_facts: dict[str, object] = field(default_factory=dict)
    command_exit: int | None = None
    command_green: bool = False
    command_event: int | None = None
    command_digest: str | None = None
    command_start_ms: int | None = None
    command_started: tuple[int, str] | None = None
    command_finished: str | None = None
    main_checks: list[tuple[int, int, str]] = field(default_factory=list)
    expected_failure: tuple[str, str] | None = None
    expected_tests: int | None = None
    verifier_command_required: bool = False
    red_events: set[int] = field(default_factory=set)
    test_first: dict[str, Any] | None = None
    workspace: Path | None = None
    _selected_root_model: str | None = None
    event_index: int = 0
    reroute_observed: bool = False
    model_error: bool = False
    nested_agent_observed: bool = False
    _pending_check: dict[str | None, tuple[str, int]] = field(default_factory=dict, repr=False)
    dispatches: dict[str, int] = field(default_factory=dict, repr=False)
    activity_by_child: dict[str, tuple[int, int]] = field(default_factory=dict, repr=False)
    _pending_spawns: set[str] = field(default_factory=set, repr=False)
    _refusals: set[str] = field(default_factory=set, repr=False)
    _claude_launch_actors: dict[str, str] = field(default_factory=dict, repr=False)
    _claude_staged: set[str] = field(default_factory=set, repr=False)
    _claude_tasks: dict[str, str] = field(default_factory=dict, repr=False)
    _claude_background: set[str] = field(default_factory=set, repr=False)
    _claude_pending_answers: set[str] = field(default_factory=set, repr=False)
    _claude_answer_digests: dict[str, bytes] = field(default_factory=dict, repr=False)
    _directed_reviews: set[str] = field(default_factory=set, repr=False)
    native_thread_usage: dict[str, dict[str, int]] = field(default_factory=dict)
    unpriced_usage: bool = False
    assignment_violation: bool = False

    def record_child_prompt(self, child_id: str, text: str) -> None:
        """Opt-in role probes compare a direct dispatch in memory, without retaining it."""

    def terminal_consistent(self, child_id: str, text: str) -> bool:
        """Review traces compare explicit decisions without crediting a second source."""
        return True

    def stage_background_answer(self, child_id: str, text: str) -> None:
        """Implementation reviews may reduce a terminal message to bounded fields."""

    def finish_background_answer(self, child_id: str) -> None:
        """Publish staged review fields only after the matching task succeeds."""

    def record_child_answer(self, child_id: str, text: str) -> None:
        """Opt-in role evaluations may score a terminal answer without retaining it."""

    @property
    def captures_answers(self) -> bool:
        return type(self).record_child_answer is not Trace.record_child_answer

    @property
    def strict_roles(self) -> bool:
        """Decision probes forbid retries and edits. Implementation runs may opt out."""
        return self.captures_answers

    def observe(self, client: str, event: dict[str, Any], findings: tuple[str, ...]) -> None:
        self.event_index += 1
        if client == "codex":
            self.codex(event, findings)
        else:
            self.claude(event, findings)

    def codex(self, event: dict[str, Any], findings: tuple[str, ...]) -> None:
        kind = event.get("type") or event.get("method")
        if kind == "thread.started":
            self.root = token(event.get("thread_id"))
        if kind in ("model/rerouted", "model.rerouted"):
            self.reroute_observed = True
        if kind in ("error", "turn.failed"):
            self.model_error = True
        if kind == "turn.completed":
            self.completion = True
            self.model_error |= bool(self._pending_spawns)
            self.record_usage(event.get("usage"), "codex_turn_report")
        if kind not in ("item.started", "item.updated", "item.completed"):
            return
        item = event.get("item")
        if not isinstance(item, dict):
            return
        if kind == "item.completed" and item.get("type") == "agent_message":
            self.record_findings(item.get("text"), findings)
        if item.get("type") == "command_execution" and check_command(item.get("command")):
            tool_id = token(item.get("id"))
            if kind == "item.started":
                self.begin_check(tool_id)
            if kind == "item.completed":
                code = item.get("exit_code")
                status = item.get("status", "completed")
                # A nonzero exit can be the expected seeded failure, but an
                # explicit native failure cannot support a passing run.
                if (type(code) is int and not item.get("interrupted") and not item.get("is_error")
                        and not item.get("error")
                        and (status == "completed" or (status == "failed" and code != 0))):
                    self.finish_check(tool_id, code, item.get("aggregated_output"))
                else:
                    self.begin_check(None)
        if item.get("type") in ("collab_agent_tool_call", "collab_tool_call"):
            if self.strict_roles and additional_agent_input(item.get("tool")):
                self.assignment_violation = True
            if self.root and item.get("sender_thread_id", self.root) != self.root:
                self.model_error = True
                self.assignment_violation |= self.strict_roles
                return
            if kind == "item.started" and item.get("tool") == "spawn_agent":
                call = token(item.get("id"))
                if not call or call in self.dispatches:
                    self.model_error = True
                    self.assignment_violation |= self.strict_roles
                    return
                self.dispatches[call] = self.event_index
                self._pending_spawns.add(call)
            elif kind == "item.completed":
                self.codex_collaboration(item)

    def codex_collaboration(self, item: dict[str, Any]) -> None:
        status = item.get("status")
        if status not in ("completed", "failed"):
            return
        states = item.get("agents_states", {})
        receivers = item.get("receiver_thread_ids", [])
        if not isinstance(states, dict) or not isinstance(receivers, list):
            self.model_error = True
            self.assignment_violation |= self.strict_roles
            return
        children = {x for value in (*states, *receivers) if (x := token(value))}
        spawn = item.get("tool") == "spawn_agent"
        call = token(item.get("id"))
        if spawn:
            if not call or call not in self._pending_spawns:
                self.model_error = True
                self.assignment_violation |= self.strict_roles
            self._pending_spawns.discard(call)
            if (status == "failed" and not receivers and not states and call and not item.get("timed_out")
                    and not item.get("timedOut") and not item.get("interrupted")
                    and (not item.get("error") or launch_refused(item["error"]))):
                self.assignment_violation |= self.strict_roles
                return
            if (status != "completed" or len(children) != 1 or children & self.started_agents
                    or self.root in children or any(not token(value) for value in (*states, *receivers))):
                self.model_error = True
                self.assignment_violation |= self.strict_roles
        for thread_id in children:
            agent = self.agents.setdefault(thread_id, Agent())
            detail = states.get(thread_id)
            agent_status = detail.get("status") if isinstance(detail, dict) else detail
            if agent_status in FAILED_STATES:
                agent.fail()
                self.assignment_violation |= self.strict_roles
            if spawn:
                self._register_agent(thread_id, self.dispatches.get(call))
                if status == "failed":
                    agent.fail()
            if (status == "completed" and not item.get("timed_out") and not item.get("timedOut")
                    and agent_status in ("completed", "complete") and not agent.failed):
                if agent.completed_at is None:
                    agent.completed_at = self.event_index
                self.open_agents.discard(thread_id)
            if agent.failed or agent_status == "shutdown":
                self.open_agents.discard(thread_id)

    def claude(self, event: dict[str, Any], findings: tuple[str, ...]) -> None:
        kind = event.get("type")
        subtype = event.get("subtype")
        if kind == "system" and subtype == "init":
            self.claude_init(event)
        if kind == "system" and subtype in ("task_started", "task_updated", "task_notification"):
            self.claude_task(event)
        if kind in ("assistant", "user"):
            self.claude_message(event)
        if kind == "result":
            self.completion = subtype == "success" and event.get("is_error") is False
            self.model_error |= event.get("is_error") is True
            self.record_findings(event.get("result"), findings)
            self.record_usage(event.get("usage"), "claude_result_report")
            if (cost := safe_number(event.get("total_cost_usd"))) is not None:
                self.usage["estimated_total_cost_usd"] = cost

    def claude_init(self, event: dict[str, Any]) -> None:
        session = token(event.get("session_id"))
        if event.get("parent_tool_use_id") is not None or (self.root is not None and session != self.root):
            return
        self.root = session
        if (model := token(event.get("model"))) is not None:
            self._selected_root_model = model
        if (roles := token_set(event.get("agents"))) is not None:
            self.catalog = roles
        skills = event.get("skills")
        if isinstance(skills, list) and (self.skills is None or self.skills == [PUBLIC_SKILL]):
            # Preserve multiplicity within a root observation and keep its first conflict.
            self.skills = [name for name in skills if isinstance(name, str) and name in _AGENT_CREW_SKILL_IDS]

    def _claude_fail(self, tool_id: str, *, conflict: bool = False) -> None:
        self.agents[tool_id].fail()
        self.open_agents.discard(tool_id)
        self._claude_pending_answers.discard(tool_id)
        self.model_error |= conflict
        self.assignment_violation |= self.strict_roles

    def _claude_check_text(self, tool_id: str, text: str, *, terminal: bool) -> bool:
        # Only a validated display can carry a tool summary. A malformed
        # summary remains conflicting evidence even if it has no verdict.
        if ((self.agents[tool_id].role in REVIEW_ROLES and _CLAUDE_SUMMARY_TAG.search(text))
                or (terminal and not self.terminal_consistent(tool_id, text))):
            self._claude_fail(tool_id, conflict=True)
            return False
        return True

    def _claude_started(self, tool_id: str) -> None:
        if tool_id in self._refusals:
            # Late evidence contradicts the apparent refusal. Never let the
            # retry hide this child's activity or qualify the run.
            self.model_error = True
        if tool_id not in self.started_agents:
            self._register_agent(tool_id, self.dispatches.get(tool_id))
        self.model_error |= tool_id in self._directed_reviews

    def _claude_complete(self, tool_id: str) -> None:
        agent = self.agents[tool_id]
        if (agent.failed or agent.completed_at is not None or tool_id not in self.started_agents
                or (agent.role == "verifier" and self.verifier_command_required and agent.command_finished_at is None)):
            return
        agent.completed_at = self.event_index
        self.open_agents.discard(tool_id)
        if tool_id in self._claude_staged and not self.model_error and not self.nested_agent_observed:
            self.finish_background_answer(tool_id)

    def _claude_actor(self, tool_id: str, meta: dict) -> bool:
        """A task or launch can constrain, but cannot supply, the actual answerer."""
        actor = token(meta.get("agentId")) or token(meta.get("agent_id"))
        if not actor:
            return True
        if (self.agents[tool_id].assistant_id not in (None, actor)
                or self._claude_launch_actors.get(tool_id, actor) != actor
                or any(meta.get(key, actor) != actor for key in ("agent_id", "agentId"))):
            self._claude_fail(tool_id, conflict=True)
            return False
        self._claude_launch_actors[tool_id] = actor
        return True

    def claude_task(self, event: dict[str, Any]) -> None:
        task = token(event.get("task_id"))
        linked = self._claude_tasks.get(task)
        tool_id = token(event.get("tool_use_id")) or linked
        if linked and linked != tool_id:
            self._claude_fail(linked, conflict=True)
            return
        if tool_id in self._refusals:
            self.model_error = True
        if not tool_id or tool_id not in self.agents:
            return
        agent = self.agents[tool_id]
        if task and agent.native_id not in (None, task):
            self._claude_fail(tool_id, conflict=True)
            return
        if not self._claude_actor(tool_id, event):
            return
        if event.get("status") in FAILED_STATES or event.get("is_error") or event.get("interrupted"):
            self._claude_fail(tool_id)
            return
        if not task:
            return
        self._claude_tasks[task] = tool_id
        agent.native_id = task
        if event.get("parent_task_id"):
            self.nested_agent_observed = True
        if event.get("is_backgrounded") is True:
            self._claude_background.add(tool_id)
        if event.get("subtype") == "task_started":
            self._claude_started(tool_id)
        elif event.get("status") == "completed":
            self._claude_complete(tool_id)

    def claude_dispatch(self, tool_id: str, details: dict, direct: bool) -> None:
        if not direct:
            self.nested_agent_observed = True
        role = token(details.get("subagent_type"))
        if tool_id in self.dispatches or tool_id in self.agents:
            self.model_error = True
            self.assignment_violation |= self.strict_roles
            return
        self.dispatches[tool_id] = self.event_index
        self.agents[tool_id] = Agent(role=role)
        if direct and role in REVIEW_ROLES and directs_review_verdict(details.get("prompt")):
            self._directed_reviews.add(tool_id)
        if self.strict_roles and (details.get("resume") or details.get("resume_agent_id")
                                  or details.get("resumeAgentId") or details.get("run_in_background")):
            self.assignment_violation = True
            return
        if details.get("run_in_background"):
            self._claude_background.add(tool_id)
        if self.captures_answers and direct:
            self._claude_pending_answers.add(tool_id)
            if self.strict_roles and role and isinstance(details.get("prompt"), str):
                self.record_child_prompt(tool_id, details["prompt"])

    def claude_result(self, tool_id: str, block: dict, detail: Any, blocks: int) -> None:
        child = self.agents[tool_id]
        meta = detail if isinstance(detail, dict) else {}
        pending = tool_id in self._claude_pending_answers or tool_id in self._claude_answer_digests
        self._claude_pending_answers.discard(tool_id)
        if (block.get("is_error") is True or meta.get("status") in FAILED_STATES
                or meta.get("interrupted") or meta.get("is_error")):
            # Only a refused request with no sign of a child can be omitted
            # from assignment counts. Preserve the request for strict probes.
            if (block.get("is_error") is True and tool_id in self.dispatches and blocks == 1
                    and tool_id not in self.started_agents and child.native_id is None
                    and tool_id not in self._claude_launch_actors and not child.failed
                    and not meta.get("interrupted") and meta.get("status") in (None, "refused", "denied")
                    and not meta.keys() & {"agentId", "agent_id", "backgroundTaskId", "background_task_id",
                                           "usage", "content", "task_id"}
                    and (meta.get("status") in ("refused", "denied")
                         or launch_refused("\n".join(output_lines(block.get("content")))))):
                self._refusals.add(tool_id)
                self.assignment_violation |= self.strict_roles
                del self.agents[tool_id]
            else:
                self._claude_fail(tool_id)
            return
        if child.failed or not self._claude_actor(tool_id, meta):
            return
        # Every block carries its own tool ID, even in a batch. Envelope details
        # belong to this tool only when there is exactly one result.
        terminal = self.captures_answers and meta.get("status") != "async_launched"
        if terminal or child.role in REVIEW_ROLES:
            sources = (block, meta) if blocks == 1 else (block,)
            if blocks == 1 and same_claude_display(block, meta, child.role):
                sources = (meta,)
            for source in sources:
                text = "\n".join(output_lines(source.get("content")))
                if not self._claude_check_text(tool_id, text, terminal=terminal):
                    return
        if meta.get("status") == "async_launched" or meta.get("backgroundTaskId") or meta.get("background_task_id"):
            self._claude_background.add(tool_id)
            self._claude_started(tool_id)
            task_ids = [token(meta[key]) for key in ("backgroundTaskId", "background_task_id") if key in meta]
            if task_ids:
                if not task_ids[0] or len(set(task_ids)) != 1:
                    self._claude_fail(tool_id, conflict=True)
                    return
                self.claude_task({"task_id": task_ids[0], "tool_use_id": tool_id})
        elif (tool_id not in self._claude_background and child.models
                and (detail is None or isinstance(detail, dict) and meta.get("status", "completed") == "completed")):
            if (pending and not self.nested_agent_observed and not self.model_error and not self.assignment_violation
                    and block.get("is_error", False) is False):
                self.claude_answer(tool_id, block, detail, blocks)
            self._claude_complete(tool_id)

    def claude_message(self, event: dict[str, Any]) -> None:
        message = event.get("message")
        if not isinstance(message, dict):
            return
        parent = token(event.get("parent_tool_use_id"))
        if parent is None and event.get("type") == "assistant":
            observed = token(message.get("model"))
            if observed is not None:
                if any(pin and observed != pin for pin in (self.root_model, self._selected_root_model)):
                    self.reroute_observed = True
                self.root_model = observed
        if parent and event.get("type") == "assistant":
            agent = self.agents.setdefault(parent, Agent())
            self._claude_started(parent)
            if parent in self._claude_staged:
                # Further work makes a previously staged end_turn ambiguous.
                self._claude_fail(parent, conflict=True)
                return
            identity = token(event.get("agent_id"))
            observed_effort = effort(message.get("effort") or event.get("effort"))
            if observed_effort and agent.effort and agent.effort != observed_effort:
                self.reroute_observed = True
            if not self._claude_actor(parent, event):
                return
            if self.strict_roles and not identity:
                self.assignment_violation = True
            agent.assistant_id = identity or agent.assistant_id
            if (observed := token(message.get("model"))) is not None and observed != "<synthetic>":
                agent.models.add(observed)
                agent.source = "claude_child_assistant_message"
            if observed_effort and (agent.role != "verifier" or not (agent.command_at or parent in self._pending_check)):
                agent.effort = observed_effort
        content = message.get("content", [])
        if not isinstance(content, list):
            return
        terminal = self.captures_answers and message.get("stop_reason") == "end_turn"
        if (parent and event.get("type") == "assistant" and parent in self.dispatches
                and not agent.failed and (terminal or agent.role in REVIEW_ROLES)):
            text = "\n".join(output_lines(content))
            if not self._claude_check_text(parent, text, terminal=terminal):
                return
            if (terminal and parent in self._claude_background and not self.strict_roles and agent.native_id
                    and identity and observed and agent.completed_at is None and text.strip()):
                self.stage_background_answer(parent, text)
                self._claude_staged.add(parent)
        for block in content:
            if not isinstance(block, dict):
                continue
            tool = block.get("name")
            details = block.get("input")
            if event.get("type") == "assistant" and block.get("type") == "tool_use":
                tool_id = token(block.get("id"))
                if self.strict_roles and (additional_agent_input(tool) or (
                        parent and tool in ("Bash", "Write", "Edit", "MultiEdit", "NotebookEdit"))):
                    self.assignment_violation = True
                if tool in ("Agent", "Task"):
                    if tool_id and isinstance(details, dict):
                        self.claude_dispatch(tool_id, details, event.get("parent_tool_use_id") is None)
                    else:
                        self.model_error = True
                        self.assignment_violation |= self.strict_roles
                # Implementation traces allow worker edits and verifier commands.
                # The reviewer's read-only contract still applies to every call.
                if parent and agent.role in REVIEW_ROLES and token(tool) not in _CLAUDE_READ_TOOLS:
                    self._claude_fail(parent)
                    continue
                if tool == "Bash" and isinstance(details, dict) and check_command(details.get("command")):
                    # Only the last launch per actor is eligible. Losing the
                    # result or backgrounding that attempt cannot revive a pass.
                    self._pending_check.pop(parent, None)
                    foreground = tool_id if not details.get("run_in_background") else None
                    if parent is None:
                        self.begin_check(foreground)
                    else:
                        child = self.agents[parent]
                        child.reset_check()
                        if child.role == "verifier":
                            if child.completed_at is not None:
                                self._register_agent(parent, child.started_at)
                            child.completed_at = None
                            child.completion_inferred = False
                            child.command_attributed = bool(identity and observed)
                            child.effort = observed_effort
                    if foreground:
                        self._pending_check[parent] = (foreground, self.event_index)
            if event.get("type") == "user" and block.get("type") == "tool_result":
                tool_id = token(block.get("tool_use_id"))
                if event.get("parent_tool_use_id") is None:
                    if tool_id in self.agents:
                        self.claude_result(tool_id, block, event.get("tool_use_result"), len(content))
                    elif tool_id in self._refusals and block.get("is_error") is not True:
                        self.model_error = True
                pending_check = self._pending_check.get(parent)
                if pending_check and pending_check[0] == tool_id:
                    _, started = self._pending_check.pop(parent)
                    detail = event.get("tool_use_result")
                    code = claude_exit(block, detail)
                    if code is None:
                        continue
                    if parent is not None:
                        child = self.agents[parent]
                        if child.failed:
                            continue
                        if child.role == "verifier":
                            # A notification preceding the Bash result cannot
                            # establish completion of this verification.
                            child.completed_at = None
                            child.completion_inferred = False
                        child.command_at.append(started)
                        child.command_finished_at = self.event_index
                        child.command_exit = code
                        child.command_green = code == 0 and tests_passed(block.get("content"), self.expected_tests)
                        child.command_digest = command_digest(block.get("content"))
                    else:
                        self.finish_check(tool_id, code, block.get("content"))

    def claude_answer(self, tool_id: str, block: dict, detail: Any, blocks: int) -> None:
        agent = self.agents[tool_id]
        if not agent.role:
            return
        # Effort hooks can match by role later. They cannot establish who
        # authored this answer when the forwarded event lacked an identity.
        identity = agent.assistant_id
        if not identity or (isinstance(detail, dict) and any(
            detail.get(key, identity) != identity for key in ("agentId", "agent_id")
        )):
            self.assignment_violation |= self.strict_roles
            return
        if tool_id not in self.open_agents and tool_id not in self._claude_answer_digests and (
            agent.completed_at is None or not isinstance(detail, dict)
            or detail.get("agentId") != identity or "content" not in detail
        ):
            return
        value = block.get("content")
        if detail is not None:
            # Event-level details are ambiguous when the envelope contains
            # multiple results. Never use an acknowledgement as a child answer.
            if (not isinstance(detail, dict) or blocks != 1 or detail.get("status") != "completed"
                    or detail.get("interrupted") or detail.get("backgroundTaskId")
                    or detail.get("background_task_id")):
                return
            value = detail.get("content", value)
        text = "\n".join(output_lines(value))
        if text.strip():
            # Repeated terminal deliveries must agree. Never keep the answer
            # text or allow a later conflicting decision to keep its approval.
            digest = sha256(text.encode("utf-8", errors="surrogatepass")).digest()
            previous = self._claude_answer_digests.get(tool_id)
            if previous == digest:
                return
            if previous is not None:
                self._claude_fail(tool_id, conflict=True)
            self._claude_answer_digests[tool_id] = digest
            self.record_child_answer(tool_id, text)

    def begin_check(self, tool_id: str | None) -> None:
        self.command_started = (self.event_index, tool_id) if tool_id else None
        self.command_exit = self.command_digest = self.command_start_ms = None
        self.command_event = self.command_finished = None
        self.command_green = False

    def finish_check(self, tool_id: str | None, code: int, output: Any) -> None:
        self.command_exit = code
        self.command_digest = command_digest(output)
        starts = [line for line in output_lines(output) if line.startswith("TEST_START_MS ")]
        self.command_start_ms = (int(starts[0].split()[1]) if len(starts) == 1
                                 and re.fullmatch(r"TEST_START_MS [0-9]{13}", starts[0]) else None)
        self.command_green = code == 0 and tests_passed(output, self.expected_tests)
        self.command_event = self.event_index
        self.command_finished = tool_id
        if code == 1 and self.expected_failure:
            # Retain only whether this was the seeded assertion, never the output.
            test, error = self.expected_failure
            lines = output_lines(output)
            if (any(line.startswith(f"FAIL: {test} (") for line in lines)
                    and f"AssertionError: {error}" in lines and "FAILED (failures=1)" in lines):
                self.red_events.add(self.event_index)

    def agent_started(self, agent_id: str) -> None:
        self._register_agent(agent_id, self.event_index)

    def _register_agent(self, agent_id: str, started_at: int | None) -> None:
        # A Codex spawn result establishes existence, never dispatch time.
        agent = self.agents.setdefault(agent_id, Agent())
        if agent.started_at is None:
            agent.started_at = started_at
        self.started_agents.add(agent_id)
        self.open_agents.add(agent_id)
        self.peak = max(self.peak or 0, len(self.open_agents))

    def record_findings(self, value: Any, expected: tuple[str, ...]) -> None:
        if self.fixture_fact_case is not None:
            self.fixture_facts = parse_fixture_facts(self.fixture_fact_case, value)

    def record_usage(self, value: Any, scope: str) -> None:
        if not isinstance(value, dict):
            return
        self.usage = {
            name: number
            for name in USAGE_KEYS
            if (number := safe_number(value.get(name))) is not None
        }
        if self.usage:
            self.usage_scope = scope

    def report(self) -> dict[str, Any]:
        return {
            "codex_threads_with_usage": len(self.native_thread_usage),
            "root_observed_model": self.root_model,
            "root_observed_effort": self.root_effort,
            "client_completed": self.completion,
            "model_error": self.model_error,
            "reroute_observed": self.reroute_observed,
            "nested_agent_observed": self.nested_agent_observed,
            "peak_bound_from_stream": self.peak,
            **({"codex_activity": self.activity, "parent_launch_bound": self.launch_bound}
               if self.activity is not None else {}),
            "native_agent_catalog": sorted(self.catalog) if self.catalog is not None else None,
            "native_skills": sorted(self.skills) if self.skills is not None else None,
            "agents": sorted(
                (agent.report() for agent in self.agents.values()),
                key=lambda item: (item["role"] or "", item["observed_models"]),
            ),
            "usage": self.usage,
            "usage_scope": self.usage_scope,
            "verification_command_exit": self.command_exit,
            "verification_candidate_sha256": self.main_checks[-1][2] if self.main_checks else None,
            "reported_fixture_findings": self.final_findings,
            **({"reported_fixture_facts": self.fixture_facts} if self.fixture_fact_case else {}),
        }


def token_set(values: Any) -> set[str] | None:
    if not isinstance(values, list):
        return None
    return {t for value in values if (t := token(value))}


def claude_exit(block: dict, detail: Any) -> int | None:
    """A Bash result may omit status and exit code, never override an explicit failure."""
    error = block.get("is_error", False)
    # Claude Code can return the failing process output as a string. Only
    # the error flag establishes failure. finish_check still requires the
    # fixture's exact assertion and stream_native checks both fingerprints.
    if isinstance(detail, str):
        return 1 if error is True and detail.strip() else None
    if type(error) is not bool or (detail is not None and not isinstance(detail, dict)):
        return None
    detail = detail or {}
    if (detail.get("backgroundTaskId") or detail.get("background_task_id") or detail.get("interrupted")
            or detail.get("status", "completed") != "completed"):
        return None
    error |= bool(detail.get("is_error"))
    code = detail.get("exit_code", detail.get("exitCode", int(error)))
    if type(code) is not int or (error and code == 0):
        return None
    return code


def check_command(value: Any, depth: int = 0) -> bool:
    if depth > 6:
        return False
    if isinstance(value, list) and all(isinstance(word, str) for word in value):
        words = value
    elif isinstance(value, str):
        try:
            words = shlex.split(value)
        except ValueError:
            return False
    else:
        return False
    if words and Path(words[0]).name == "env":
        words = words[1:]
    while words and re.fullmatch(r"(PATH|PYTHONDONTWRITEBYTECODE|PYTHONPYCACHEPREFIX)=.+", words[0]):
        words = words[1:]
    if len(words) >= 3 and Path(words[0]).name in ("sh", "bash", "zsh"):
        if words[1:-1] in (["-c"], ["-lc"], ["-fc"], ["-f", "-c"]):
            return check_command(words[-1], depth + 1)
    return (
        len(words) in (2, 3) and Path(words[0]).name == "python3"
        and words[1:-1] in ([], ["-B"]) and words[-1] in ("verify.py", "./verify.py")
    )


def enrich_codex(trace: Trace, state_root: Path, history_root: Path) -> None:
    """Read the current run's topology and native child turn metadata, when saved."""
    if not trace.root:
        return
    db = next(iter(sorted(state_root.glob("state_*.sqlite"), reverse=True)), None)
    if db is None:
        return
    try:
        connection = sqlite3.connect(f"{db.as_uri()}?mode=ro", uri=True, timeout=2)
        with connection:
            # Some Codex releases return the task path in the spawn receipt.
            # Older databases identify children only by ID.
            direct_paths = {}
            if any(row[1] == "agent_path" for row in connection.execute("PRAGMA table_info(threads)")):
                paths = connection.execute(
                    """SELECT t.agent_path, t.id, t.agent_role
                       FROM threads t JOIN thread_spawn_edges e ON t.id = e.child_thread_id
                       WHERE e.parent_thread_id = ? AND t.agent_path IS NOT NULL""", (trace.root,),
                ).fetchall()
                path_counts = Counter(path for path, _, _ in paths)
                direct_paths = {path: (key, role) for path, key, role in paths if path_counts[path] == 1}
            root = connection.execute(
                "SELECT model, reasoning_effort, rollout_path FROM threads WHERE id = ?", (trace.root,)
            ).fetchone()
            rows = connection.execute(
                """
                WITH RECURSIVE descendants(child_id, depth) AS (
                    SELECT child_thread_id, 1 FROM thread_spawn_edges WHERE parent_thread_id = ?
                    UNION ALL
                    SELECT edge.child_thread_id, child.depth + 1
                    FROM thread_spawn_edges AS edge
                    JOIN descendants AS child ON edge.parent_thread_id = child.child_id
                    WHERE child.depth < 8
                )
                SELECT t.id, t.agent_role, t.rollout_path, d.depth
                FROM descendants AS d JOIN threads AS t ON d.child_id = t.id
                """,
                (trace.root,),
            ).fetchall()
        connection.close()
    except (sqlite3.Error, ValueError):
        return
    launches = {}
    prompts = {}
    direct = {key: role for key, role, _, depth in rows if depth == 1}
    trace.model_error |= bool(trace._pending_spawns)
    if root:
        trace.root_model = token(root[0])
        trace.root_effort = effort(root[1])
        if root[2] and (root_rollout := Path(root[2])).resolve().is_relative_to(history_root.resolve()):
            _, usage = codex_rollout(root_rollout, Agent(), trace)
            if usage is not None:
                trace.native_thread_usage["root"] = usage
            if trace.strict_roles or {"reviewer", "risk_reviewer"}.intersection(direct.values()):
                requests = root_dispatches(root_rollout, trace.root, direct_paths)
                launches = reviewer_launches(requests, direct)
                if trace.strict_roles:
                    counts = Counter(request.role for request in requests)
                    if (any(count > 1 for count in counts.values())
                            or any(request.refused or request.extra_input for request in requests)):
                        trace.assignment_violation = True
                    if (not trace.assignment_violation and len(requests) == len(rows) == len(direct) == len(trace.dispatches)
                            and {request.child for request in requests} == direct.keys()
                            and all(direct[request.child] == request.role for request in requests)):
                        prompts = {request.child: request for request in requests}
                else:
                    prompts = {request.child: request for request in requests if request.child in launches}
    measured = {}
    for thread_id, role, rollout, depth in rows:
        if not token(thread_id):
            continue
        trace.nested_agent_observed |= depth > 1
        agent = trace.agents.setdefault(thread_id, Agent())
        agent.role = token(role)
        agent.native_launch_ms = None
        if not rollout:
            continue
        path = Path(rollout)
        if not path.resolve().is_relative_to(history_root.resolve()):
            continue
        bound = (depth == 1 and thread_id in trace.started_agents
                 and agent.started_at in trace.dispatches.values() and not trace.model_error)
        window = active_window(path, thread_id, trace.root)
        request = prompts.get(thread_id)
        if bound and request and request.prompt is not None and window and request.stamp <= window[0]:
            if agent.role in REVIEW_ROLES and directs_review_verdict(request.prompt):
                trace._directed_reviews.add(thread_id)
                trace.model_error = True
            else:
                trace.record_child_prompt(thread_id, request.prompt)
        ended, usage = codex_rollout(path, agent, trace, thread_id, direct_child=depth == 1)
        if ended and not agent.failed:
            agent.native_end_ms = window[1] if window else None
            # Native call IDs can differ from stream item IDs. Both results
            # must name the same direct child, and dispatch must precede work.
            launch = launches.get(thread_id)
            if bound and launch is not None and window and launch <= window[0]:
                agent.native_launch_ms = launch
            if agent.completed_at is None:
                # No reliable wait event. Only a validated native lifetime can
                # prove this child finished before a particular check began.
                agent.completion_inferred = True
                agent.completed_at = trace.event_index
            if window and agent.role:
                measured[thread_id] = window
        if usage is not None:
            trace.native_thread_usage[thread_id] = usage
    # A parent can receive child completion through a notification without a
    # corresponding wait event. Only refine its upper bound when every child
    # has a complete native lifetime tied to this root.
    if measured and trace.started_agents == set(trace.agents) and trace.peak is not None:
        windows = relative_windows([(trace.agents[k].role, *window) for k, window in measured.items()])
        value = peak_active(windows, [agent.role for agent in trace.agents.values()])
        if value is not None:
            trace.launch_bound, trace.peak = trace.peak, value
            trace.activity = windows
            trace.activity_by_child = measured


def codex_check(item: Any, workspace: Path | None) -> bool:
    """Accept a terminal native command in this checkout, including macOS path aliases."""
    if (not isinstance(item, dict) or item.get("type") != "CommandExecution"
            or item.get("status") != "completed" or type(item.get("exit_code")) is not int
            or item.get("interrupted") or item.get("is_error") or item.get("error")
            or not check_command(item.get("command")) or workspace is None):
        return False
    cwd = item.get("cwd")
    try:
        if not isinstance(cwd, str):
            return False
        # Native command events can carry a local file URI instead of a path.
        if cwd.startswith("file:"):
            uri = urlsplit(cwd)
            if uri.netloc or uri.query or uri.fragment:
                return False
            cwd = unquote(uri.path, errors="strict")
        return Path(cwd).is_absolute() and Path(cwd).resolve(strict=True) == workspace.resolve(strict=True)
    except (ValueError, OSError, RuntimeError):
        return False


@dataclass
class _ChildUsage:
    """Accumulate only deltas from turns identified as this child's own work."""

    previous: dict[str, int] | None = None
    turn_delta: Counter[str] = field(default_factory=Counter)
    turn_models: set[str | None] = field(default_factory=set)
    turn_efforts: set[str] = field(default_factory=set)
    total: Counter[str] = field(default_factory=Counter)
    models: set[str | None] = field(default_factory=set)
    efforts: set[str] = field(default_factory=set)

    def observe(self, current: dict[str, int], model: str | None, level: str | None) -> bool:
        previous, self.previous = self.previous, current
        if previous == current:
            return False
        if previous and any(current[key] < previous[key] for key in current):
            # A fork can restart its counters after inherited history. A
            # reversal within the child's own usage is ambiguous.
            if self.total or self.turn_delta:
                self.turn_models.add(None)
                return False
            previous = None
        if not any(current.values()):
            return False
        self.turn_delta.update({key: value - (previous[key] if previous else 0) for key, value in current.items()})
        self.turn_models.add(model)
        if level:
            self.turn_efforts.add(level)
        return True

    def finish(self, own_turn: bool) -> None:
        # In a fork the first explicit child ID may follow the token events.
        if own_turn:
            self.total.update(self.turn_delta)
            self.models.update(self.turn_models)
            self.efforts.update(self.turn_efforts)
        self.turn_delta.clear()
        self.turn_models.clear()
        self.turn_efforts.clear()


def codex_rollout(
    path: Path, agent: Agent, trace: Trace, thread_id: str | None = None,
    *, direct_child: bool = True,
) -> tuple[bool, dict[str, int] | None]:
    # Some Codex builds seed a child with the parent's inherited turn_context.
    # Associate a context with a new token total from the child's actual request.
    pending_model = None
    pending_effort = None
    ended = False
    usage = None
    billing = _ChildUsage() if thread_id else None
    headers = []
    saw_lifecycle = False
    active = False
    active_turn = None
    completed_check = None
    latest_command = None
    command_ids: set[str] = set()
    capture = (trace.captures_answers and direct_child and thread_id and thread_id != trace.root
               and thread_id not in trace._directed_reviews and agent.role and trace.agents.get(thread_id) is agent)
    answer = None
    explicit_final = None
    conflicting_final = False
    own_turn = False
    restricted_action = False
    completed_turns = 0
    # A parent wait carries an event index in the coordinator's timeline.
    # Restore it only if it unambiguously covers this child's final work.
    parent_completion = agent.completed_at
    agent.completed_at = None
    agent.reset_check()
    try:
        with path.open() as stream:
            for index, raw in enumerate(stream, 1):
                try:
                    event = json.loads(raw)
                except json.JSONDecodeError:
                    continue
                if not isinstance(event, dict):
                    continue
                payload = event.get("payload")
                if not isinstance(payload, dict):
                    continue
                kind = payload.get("type")
                if event.get("type") == "session_meta" and thread_id:
                    headers.append(payload.get("id"))
                    if saw_lifecycle or not (
                        headers == [thread_id] or (trace.root and headers == [thread_id, trace.root])
                    ):
                        agent.completed_at = None
                        trace.model_error = True
                        return False, None
                    own_turn = headers == [thread_id]
                if (thread_id and event.get("type") == "event_msg"
                        and kind in ("task_started", "turn_aborted", "task_complete")):
                    # A conflicted identity is not a missing parent wait. Reject
                    # it before enrich_codex can reuse a timestamp from this file.
                    if (payload.get("thread_id", thread_id) != thread_id
                            or (kind != "task_started" and
                                (not active or payload.get("turn_id", active_turn) != active_turn))):
                        trace.model_error = True
                        return False, None
                if event.get("type") == "event_msg" and kind in ("task_started", "turn_aborted"):
                    if billing:
                        billing.finish(own_turn or (kind == "turn_aborted" and payload.get("thread_id") == thread_id))
                    if saw_lifecycle or kind == "turn_aborted":
                        parent_completion = None
                    saw_lifecycle = True
                    active = kind == "task_started" and bool(headers)
                    active_turn = payload.get("turn_id")
                    completed_check = None
                    latest_command = None
                    command_ids.clear()
                    ended = False
                    pending_model = None
                    pending_effort = None
                    answer = None
                    explicit_final = None
                    conflicting_final = False
                    own_turn = headers == [thread_id]
                    restricted_action = False
                    if thread_id:
                        # Preserve historical models separately from the final
                        # turn's own attribution, which cannot be inherited.
                        agent.effort = agent.source = None
                same_turn = (active and payload.get("thread_id", thread_id) == thread_id
                             and payload.get("turn_id", active_turn) == active_turn)
                if same_turn and event.get("type") == "event_msg":
                    # A fork also contains the parent's header and possibly its
                    # turns. Require an explicit child identity in the final turn.
                    own_turn |= payload.get("thread_id") == thread_id
                if capture and same_turn and event.get("type") == "event_msg":
                    if (trace.strict_roles and kind in ("item_started", "item_completed")
                            and isinstance(item := payload.get("item"), dict)
                            and item.get("type") in ("CommandExecution", "FileChange")):
                        restricted_action = True
                    if own_turn and restricted_action:
                        trace.assignment_violation = True
                    if kind == "agent_message" and payload.get("phase") in (None, "final_answer"):
                        # A fork can first identify the child at task_complete.
                        # Keep the provisional answer local to the active turn.
                        if payload.get("phase") == "final_answer":
                            text = payload.get("message")
                            conflicting_final |= explicit_final is not None and explicit_final != text
                            explicit_final = text
                        answer = explicit_final if explicit_final is not None else payload.get("message")
                    if kind == "task_complete" and own_turn:
                        if conflicting_final or (isinstance(explicit_final, str)
                                and not trace.terminal_consistent(thread_id, explicit_final)):
                            agent.fail()
                        completed_turns += 1
                        if completed_turns > 1:
                            if trace.strict_roles:
                                trace.assignment_violation = True
                            elif agent.role in ("reviewer", "risk_reviewer"):
                                # Each review needs a fresh, attributable
                                # decision. Continue counting usage on failure.
                                agent.fail()
                        if payload.get("last_agent_message") is not None:
                            answer = payload["last_agent_message"]
                            if (not agent.failed and isinstance(answer, str)
                                    and not trace.terminal_consistent(thread_id, answer)):
                                agent.fail()
                # Invalidate on the attempt, before checking whether its result
                # is usable. Late completions from older calls are not retries.
                if (active and event.get("type") == "event_msg"
                        and kind in ("item_started", "item_updated", "item_completed", "item_failed")
                        and token(payload.get("thread_id")) in (None, thread_id)
                        and token(payload.get("turn_id")) in (None, active_turn)
                        and isinstance(item := payload.get("item"), dict)
                        and item.get("type") == "CommandExecution"):
                    command_id = token(item.get("id")) or token(item.get("call_id"))
                    if ((command_id not in command_ids and check_command(item.get("command")))
                            or (command_id and command_id == latest_command)):
                        latest_command = command_id
                        if command_id:
                            command_ids.add(command_id)
                        completed_check = None
                        if (kind == "item_completed" and payload.get("thread_id") == thread_id
                                and payload.get("turn_id") == active_turn and codex_check(item, trace.workspace)):
                            output = item.get("aggregated_output")
                            green = item["exit_code"] == 0 and tests_passed(output, trace.expected_tests)
                            completed_check = index, item["exit_code"], green, command_digest(output)
                if event.get("type") == "turn_context" and (not thread_id or same_turn):
                    pending_model = token(payload.get("model"))
                    pending_effort = effort(payload.get("effort"))
                if (event.get("type") == "event_msg" and kind == "token_count"
                        and (not thread_id or same_turn or (
                            not active and payload.get("thread_id", thread_id) == thread_id))):
                    info = payload.get("info")
                    total = info.get("total_token_usage") if isinstance(info, dict) else None
                    if isinstance(total, dict) and all(
                        type(total.get(k)) is int and total[k] >= 0
                        for k in ("input_tokens", "cached_input_tokens", "output_tokens")
                    ):
                        next_usage = {k: total[k] for k in ("input_tokens", "cached_input_tokens", "output_tokens")}
                        fresh = (billing.observe(next_usage, pending_model, pending_effort) if billing else
                                 next_usage != usage and any(next_usage.values()))
                        if (not thread_id or same_turn) and pending_model and fresh:
                            agent.models.add(pending_model)
                            agent.effort = pending_effort
                            agent.source = "codex_child_turn_context_with_usage"
                        usage = next_usage
                if kind in ("model_rerouted", "model_reroute"):
                    trace.reroute_observed = True
                if event.get("type") == "event_msg" and kind == "task_complete":
                    if thread_id and (payload.get("status", "completed") != "completed" or payload.get("interrupted")
                                      or payload.get("error") or payload.get("is_error")):
                        agent.fail()
                    if (not active or payload.get("turn_id", active_turn) != active_turn
                            or payload.get("thread_id", thread_id) != thread_id):
                        parent_completion = None
                        completed_check = None
                    saw_lifecycle = True
                    active = False
                    ended = True
                    pending_model = None
                    pending_effort = None
    except (OSError, UnicodeError):
        return False, None
    if billing:
        billing.finish(own_turn)
        trace.unpriced_usage |= None in billing.models or len(billing.models) > 1
        trace.reroute_observed |= len(billing.efforts) > 1
        usage = dict(billing.total) or None
        agent.models = {model for model in billing.models if model}
        agent.model_verified = bool(own_turn and agent.source and None not in billing.models)
        if not agent.model_verified:
            agent.effort = agent.source = None
    if thread_id and saw_lifecycle and not ended:
        trace.model_error = True
    if ended and not agent.failed:
        agent.completed_at = parent_completion
        if (capture and own_turn and (completed_turns == 1 or not trace.strict_roles)
                and isinstance(answer, str) and answer.strip()):
            trace.record_child_answer(thread_id, answer)
    if ended and not agent.failed and completed_check is not None:
        start, agent.command_exit, agent.command_green, agent.command_digest = completed_check
        agent.command_attributed = bool(agent.model_verified and agent.models and agent.effort)
        agent.command_at.append(start)
    return ended, usage



def enrich_claude_effort(trace: Trace, evidence: Path) -> None:
    """Link native hook effort to the streamed child, rejecting ambiguous matches."""
    if not evidence.is_file():
        return
    records = {}
    try:
        with evidence.open() as stream:
            for line in stream:
                record = json.loads(line)
                if not isinstance(record, dict) or effort(record.get("effort")) is None:
                    continue
                if record.get("hook") == "Stop":
                    trace.root_effort = record["effort"]
                elif (
                    record.get("hook") == "SubagentStop"
                    and token(record.get("agent_id")) and token(record.get("role"))
                ):
                    key = record["agent_id"], record["role"]
                    records.setdefault(key, set()).add(record["effort"])
    except (OSError, ValueError):
        return
    for tool_id, agent in trace.agents.items():
        if agent.failed:
            continue
        # Task IDs can differ from actor IDs. Prefer explicit actor evidence
        # attached to this launch over an exact task ID or a role-only match.
        identity = agent.assistant_id or trace._claude_launch_actors.get(tool_id) or agent.native_id
        levels = records.get((identity, agent.role))
        if not levels and agent.role is not None:
            by_role = [child for child, role in records if role == agent.role]
            same_role = [other for other in trace.agents.values() if other.role == agent.role]
            if len(by_role) == 1 and len(same_role) == 1:
                identity = by_role[0]
                levels = records[identity, agent.role]
        if levels and not trace._claude_actor(tool_id, {"agent_id": identity}):
            continue
        if levels and len(levels) != 1:
            trace._claude_fail(tool_id, conflict=True)
            continue
        if levels and len(levels) == 1:
            observed = next(iter(levels))
            if agent.effort is not None and agent.effort != observed:
                trace.reroute_observed = True
                continue
            agent.assistant_id = identity
            agent.effort = observed
