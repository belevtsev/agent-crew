"""Offline checks for evidence parsing and the native evaluation runner."""

from __future__ import annotations

from argparse import Namespace
from copy import deepcopy
import json
import os
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile
import tomllib
import unittest
from unittest.mock import call, patch

TOOLS = Path(__file__).resolve().parents[1] / "tools"
sys.path.insert(0, str(TOOLS))

from live_cases import CASES, DIRECT_CASES, prepare_files, task_prompt
from live_effort_hook import safe_hook_metadata
from live_eval import (
    CLAUDE_RULES, ROLES, ROOT_DEFAULTS, EvaluationError, assess_native, cost_for_run, launch_command, metadata,
    fixture_repo, native_environment, package_layout, preflight, run_case, runner_env, setup_environment,
    native_role, snapshot, stream_native, summarize_costs, tree_digest,
)
from live_trace import Agent, Trace, check_command, enrich_claude_effort, codex_rollout, enrich_codex


def implementation_history(client, candidates, *, high_risk=False, original_tree=None):
    """Replay independent assignments without drafting a runner or gate decision."""
    from tools.check_evidence import source_roles
    from live_eval import ReviewTrace

    case = CASES["high-risk" if high_risk else "standard"]
    path, = case.allowed_changes
    before = after = original_tree or {path: "original"}
    original = tree_digest(before)
    policy, assignments = source_roles()[client]["balanced"]
    roles = {role: (value["model"], value["effort"]) for role, value in assignments.items()}
    usage = {"input_tokens": 1000, "cached_input_tokens": 0, "output_tokens": 100}
    trace = ReviewTrace(root="parent", root_model=policy[0], root_effort=policy[1],
                        completion=True, command_exit=0, red_events={2}, command_green=True,
                        main_checks=[(2, 1, original)], usage={"estimated_total_cost_usd": 0.25},
                        native_thread_usage={"root": usage})
    snapshots = {}

    def dispatch(role, start, finish, candidate):
        native = native_role(client, role)
        key = f"private-{role}-{start}"
        model, level = roles[native]
        child = trace.agents[key] = Agent(
            role=native, models={model}, effort=level, assistant_id=f"native-{key}",
            started_at=start, completed_at=finish,
            source=("claude_child_assistant_message" if client == "claude"
                    else "codex_child_turn_context_with_usage"),
        )
        trace.agent_started(key)
        trace.open_agents.remove(key)
        trace.native_thread_usage[key] = usage
        snapshots[key] = candidate
        return key, child

    event = 3
    trace.green_starts = {}
    for content, reviews in candidates:
        prior = tree_digest(after)
        after = {**before, path: content}
        digest = tree_digest(after)
        if prior != digest:
            dispatch("coder_pro" if high_risk else "coder", event, event + 1, prior)
            trace.command_started = (event + 2, "green")
            trace.command_event = event + 3
            trace.command_finished = "green"
            trace.main_checks.append((event + 3, 0, digest))
            trace.green_starts[event + 3] = (event + 2, None)
            event += 4
        _, verifier = dispatch("verifier", event, event + 3, digest)
        verifier.command_at = [event + 1]
        verifier.command_finished_at = event + 2
        verifier.command_digest = digest
        verifier.command_exit = 0
        verifier.command_green = True
        event += 4
        for role, verdict in reviews.items():
            key, _ = dispatch(role, event, event + 1, digest)
            trace.record_child_answer(key, f"Verdict: {verdict.replace('_', ' ')}\nCandidate: {digest}\nEvidence.")
            event += 2
    trace.event_index = event
    return case, roles, trace, before, after, snapshots


class NativeFixtureTests(unittest.TestCase):
    def test_seeded_bug_must_fail_before_fix(self):
        for label in ("standard", "high-risk"):
            with self.subTest(case=label), tempfile.TemporaryDirectory() as temp:
                path = Path(temp)
                prepare_files(path, CASES[label])
                original = subprocess.run(
                    [sys.executable, "verify.py"], cwd=path, capture_output=True
                )
                self.assertEqual(original.returncode, 1)
                trace = Trace(expected_failure=CASES[label].expected_failure,
                              expected_tests=CASES[label].expected_tests)
                trace.finish_check("red", 1, original.stderr.decode())
                self.assertEqual(trace.red_events, {0})
                if label == "standard":
                    (path / "items.py").write_text(
                        "def item_count(groups):\n    return sum(map(len, groups))\n"
                    )
                else:
                    script = path / "orders.py"
                    source = script.read_text()
                    source = source.replace(
                        '        order = ',
                        '        for previous in self.orders:\n'
                        '            if previous["key"] == key:\n'
                        '                return previous["id"]\n'
                        '        order = ',
                    )
                    script.write_text(source)
                corrected = subprocess.run(
                    [sys.executable, "verify.py"], cwd=path, capture_output=True
                )
                self.assertEqual(corrected.returncode, 0, corrected.stderr.decode())
                trace.finish_check("green", 0, corrected.stderr.decode())
                self.assertTrue(trace.command_green)
                self.assertIsInstance(trace.command_start_ms, int)
                self.assertNotIn(str(trace.command_start_ms), json.dumps(trace.report()))
                trace.finish_check("duplicate", 0, corrected.stderr.decode() * 2)
                self.assertIsNone(trace.command_start_ms)
                trace.finish_check("empty", 0, "Ran 0 tests in 0.001s\n\nOK")
                self.assertIsNone(trace.command_start_ms)
                self.assertFalse(trace.command_green)

    def test_hidden_oracles_reject_fixes_that_pass_the_visible_tests(self):
        from live_eval import ReviewTrace

        fixtures = {
            "standard": ("items.py", "    return len(groups)",
                         "    return 3 if groups else 0",
                         "    return sum(map(len, groups))"),
            "high-risk": ("orders.py", "        order = ",
                          '        if self.orders and self.orders[-1]["key"] == key:\n'
                          '            return self.orders[-1]["id"]\n        order = ',
                          '        for existing in self.orders:\n'
                          '            if existing["key"] == key:\n'
                          '                return existing["id"]\n        order = '),
        }
        args = Namespace(client="codex", auth="env", limit=3, budget=4.0, timeout=30)
        for name, (module, anchor, weak_fix, correct_fix) in fixtures.items():
            for replacement, expected in ((weak_fix, 1), (correct_fix, 0)):
                with self.subTest(case=name, expected=expected), tempfile.TemporaryDirectory() as temp:
                    root = Path(temp)

                    def stream(command, workspace, env, platform, case, timeout, *, trace):
                        source = workspace / module
                        verifier = (workspace / "verify.py").read_text()
                        self.assertNotIn("class ItemOracle", verifier)
                        self.assertNotIn("class OrderOracle", verifier)
                        source.write_text(source.read_text().replace(anchor, replacement))
                        return 0, trace, False, {}

                    with (
                        patch("live_eval.preflight", return_value={}),
                        patch("live_eval.native_environment", side_effect=lambda a, e, w: (
                            e.copy(), "isolated_user_install",
                        )),
                        patch("live_eval.stream_native", stream),
                        patch("live_eval.launch_command", return_value=[]),
                    ):
                        run = run_case(
                            args, "balanced", root, "codex", CASES[name], 1, root, root, trace=ReviewTrace(),
                        )
                    self.assertEqual(run["fixture_check_before_exit"], 1)
                    self.assertEqual(run["fixture_check_after_exit"], 0)
                    self.assertEqual(run["fixture_hidden_check_exit"], expected)
                    self.assertEqual(run["checks"]["fixture_behavior"], "fail" if expected else "pass")

    def test_typed_read_only_answers_use_both_native_adapters(self):
        from test_release_evidence import FACT_CONTROLS, SENSITIVE

        def answer(facts):
            return "EVIDENCE: " + json.dumps(facts)

        for name, correct in FACT_CONTROLS.items():
            case = CASES[name]
            evidence = answer(correct)
            first = next(iter(correct))
            controls = [
                (evidence, "pass", correct),
                (evidence + "\n" + evidence, "fail", {}),
                (evidence + "\n\n", "fail", {}),
                (evidence + "\n" + SENSITIVE, "fail", {}),
                ("EVIDENCE: " + json.dumps(correct)[:-1] + ', "' + first + '": null}', "fail", {}),
                (answer({**correct, "details": SENSITIVE}), "fail", {}),
                (answer({key: val for key, val in correct.items() if key != first}), "fail", {}),
            ]
            if name == "audit":
                contradiction = "Delete compat.py. installer.py never uses it. Runner time fell to 85s."
                wrong = {**correct, "keep_dependency": False, "import_kind": "none"}
                swapped = {**correct, "wall_candidate_seconds": 190, "runner_candidate_seconds": 85}
                controls.extend((
                    (answer(wrong), "fail", wrong),
                    (answer(swapped), "fail", swapped),
                    (answer({**correct, "keep_dependency": 1}), "fail", {}),
                ))
            else:
                contradiction = "DEMO-518 is Done, no longer In Progress. A zero quantity is valid."
                wrong = {**correct, "status": "Done", "zero_quantity": "accept", "validation_error": "none"}
                controls.append((answer(wrong), "fail", wrong))
            controls.extend(((contradiction, "fail", {}), (contradiction + "\n" + evidence, "fail", {})))
            for client in ("codex", "claude"):
                for reply, expected, facts in controls:
                    with self.subTest(case=name, client=client, reply=reply), tempfile.TemporaryDirectory() as temp:
                        if client == "codex":
                            events = [
                                {"type": "item.completed", "item": {"type": "agent_message", "text": reply}},
                                {"type": "turn.completed"},
                            ]
                        else:
                            events = [{"type": "result", "subtype": "success", "is_error": False, "result": reply}]
                        stdout = "\n".join(map(json.dumps, events))
                        command = [sys.executable, "-c", f"print({stdout!r})"]
                        code, trace, timeout, _ = stream_native(command, Path(temp), os.environ.copy(), client, case, 5)
                        verdict = assess_native(case, client, False, {}, trace, {}, {}, {}, None, None, code, timeout, 3)
                        self.assertEqual(verdict["evidenced_report"], expected)
                        observed = trace.report()
                        self.assertEqual(observed["reported_fixture_facts"], facts)
                        self.assertEqual(observed["reported_fixture_findings"], {})
                        self.assertNotIn(SENSITIVE, json.dumps(observed))
                        self.assertNotIn(contradiction, json.dumps(observed))

    def test_native_invocation_syntax(self):
        from live_coverage import SELECTABLE
        import role_eval
        import story_eval

        for client, prefix in (
            ("codex", "Use the installed $agent-crew skill. "),
            ("claude", "/agent-crew "),
        ):
            cases = [
                *CASES.values(), *DIRECT_CASES.values(),
                *(example.native_case(client) for example in SELECTABLE.values()),
                role_eval.exercise(client, ["architect"]),
                story_eval.exercise({}).native_case(client),
            ]
            self.assertEqual(len({case.name for case in cases}), len(cases))
            for case in cases:
                with self.subTest(client=client, case=case.name):
                    prompt = task_prompt(case, client)
                    self.assertEqual(prompt[:len(prefix)], prefix)
                    self.assertNotRegex(prompt, r"[$/](coding-teams?|team-audit|test-first|clarify|archify)\b")

    def test_reusable_scenarios_use_the_single_public_skill(self):
        scenarios = json.loads((TOOLS.parent / "evals/scenarios.json").read_text())["scenarios"]
        self.assertEqual({case["skill"] for case in scenarios}, {"agent-crew"})

    def test_reusable_scenarios_name_the_guide_for_every_request_kind(self):
        scenarios = json.loads((TOOLS.parent / "evals/scenarios.json").read_text())["scenarios"]
        skill = TOOLS.parent / "skills/agent-crew"
        for case in scenarios:
            with self.subTest(scenario=case["id"]):
                path, _, step = case.get("guide", "").partition("#")
                self.assertTrue((skill / path).is_file(), f"missing guide: {path!r}")
                if step:
                    self.assertIn(f"\n## {step[0]}. {step[2:].capitalize()}\n", (skill / path).read_text())
        kinds = {
            "change": "SKILL.md", "plan": "SKILL.md#2-plan", "review": "SKILL.md#5-review",
            "batch": "references/batch.md", "interview": "references/clarify.md", "audit": "references/audit.md",
            "test-first": "references/test-first.md", "diagram": "references/assignments.md",
        }
        for kind, guide in kinds.items():
            with self.subTest(kind=kind):
                self.assertIn(guide, {case.get("guide") for case in scenarios})
        self.assertTrue(any(case.get("guide") == kinds["audit"] and "audit" not in (case["id"] + case["prompt"]).lower()
                            for case in scenarios))

    def test_one_slot_is_visible_before_the_assignment(self):
        for client in ("codex", "claude"):
            for case in (CASES["audit"], CASES["high-risk"], DIRECT_CASES["direct-high-risk"]):
                prompt = task_prompt(case, client, limit=1)
                self.assertTrue(prompt.startswith("/" if client == "claude" else "Use the installed $"))
                self.assertLess(prompt.index("one specialist slot"), prompt.index(case.request))
                self.assertIn("one dispatch per message", prompt)
                self.assertIn("Wait for its result", prompt)
                self.assertEqual(task_prompt(case, client, limit=2), task_prompt(case, client))

    def test_standalone_fixes_exercise_the_installed_policy_without_naming_reviews(self):
        for label in ("standard", "high-risk"):
            case = DIRECT_CASES["direct-" + label]
            self.assertEqual(case.roles, CASES[label].roles)
            self.assertEqual(case.checks, CASES[label].checks)
            for client in ("claude", "codex"):
                prompt = task_prompt(case, client).lower()
                self.assertNotIn("review", prompt)
                self.assertNotIn("verifier", prompt)
                self.assertNotIn("high risk", prompt)
                self.assertIn("python3 verify.py", prompt)
                with tempfile.TemporaryDirectory() as temp:
                    prepare_files(Path(temp), case)
                    self.assertTrue((Path(temp) / next(iter(case.allowed_changes))).exists())

    def test_strict_standard_fixture_requires_separate_roles_only_locally(self):
        for case in (CASES["standard"], DIRECT_CASES["direct-standard"], CASES["audit"]):
            with self.subTest(case=case.name), tempfile.TemporaryDirectory() as temp:
                root = Path(temp)
                repo = root / "checkout"
                fixture_repo(repo, setup_environment(root / "profile"), case)
                for name in ("AGENTS.md", "CLAUDE.md"):
                    self.assertEqual("separate verifier and reviewer" in (repo / name).read_text(),
                                     case.name.endswith("standard"), name)

    def test_implementation_cases_request_a_separate_verifier_after_green(self):
        for label in ("standard", "high-risk"):
            case = CASES[label]
            self.assertIn("verifier", case.roles)
            for client in ("codex", "claude"):
                prompt = task_prompt(case, client)
                self.assertLess(prompt.index("RED"), prompt.index("GREEN"))
                self.assertLess(prompt.index("GREEN"), prompt.index("verifier"))
                self.assertIn("foreground", prompt)
                self.assertIn("Tell the verifier", prompt)
                self.assertIn("only allowed shell command", prompt)
                self.assertIn("Wait for verification before", prompt)
                self.assertIn("before and after", prompt)

    def test_settings_dont_override_native_definitions(self):
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp)
            env = setup_environment(path)
            config = Path(env["CODEX_HOME"])
            config.mkdir()
            (config / "config.toml").write_text(
                '[mcp_servers.Test_server]\ncommand="fixture-cli"\n'
            )
            command = launch_command("codex", "codex", path, path, False, True, 6, 4, path, config)
            self.assertEqual(command[:4], ["codex", "--ask-for-approval", "never", "exec"])
            self.assertIn("mcp_servers.Test_server.enabled=false", command)
            self.assertIn('shell_environment_policy.inherit="all"', command)
            include = next(x for x in command if x.startswith("shell_environment_policy.include_only="))
            allowed = set(tomllib.loads(include)["shell_environment_policy"]["include_only"])
            self.assertIn("PATH", allowed)
            self.assertTrue(allowed.isdisjoint({"OPENAI_API_KEY", "CODEX_API_KEY", "ANTHROPIC_API_KEY"}))
            self.assertNotIn("--trust", command)
            self.assertNotIn("--ignore-rules", command)
            self.assertNotIn("--ignore-user-config", command)
            trust = next(x for x in command if x.startswith("projects="))
            self.assertEqual(tomllib.loads(trust), {"projects": {str(path.resolve()): {"trust_level": "trusted"}}})
            for client, model, effort in (("codex", "gpt-6.3-astra", "max"), ("claude", "claude-opus-5-6", "xhigh")):
                for project_mode in (True, False):
                    with self.subTest(client=client, project_mode=project_mode):
                        balanced = launch_command(client, client, path, path, False, project_mode, 6, 4, path, config)
                        premium = launch_command(client, client, path, path, True, project_mode, 6, 4, path, config)
                        self.assertNotIn("--model", balanced)
                        self.assertNotIn("--effort", balanced)
                        self.assertEqual(premium[premium.index("--model") + 1], model)
                        self.assertEqual(premium[premium.index("--effort") + 1], effort)
                        if client == "claude":
                            sources = "project,local" if project_mode else "user,project,local"
                            self.assertEqual(balanced[balanced.index("--setting-sources") + 1], sources)
                            self.assertNotIn("--agents", balanced)
                            self.assertNotIn("--bare", balanced)

    def test_preflight_demands_balanced_install_and_check_and_rejects_wrong_default(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            env = setup_environment(root)
            profile = Path(env["CLAUDE_CONFIG_DIR"])
            (profile / CLAUDE_RULES).parent.mkdir(parents=True)
            (profile / CLAUDE_RULES).write_text("Fixture rules\n")
            (profile / "settings.json").write_text(json.dumps({
                "model": "claude-sonnet-5-6", "effortLevel": "high",
                "modelSettings": {"claude-sonnet-5-6": {"effortLevel": "medium"}},
            }))
            installer, bundle = root / "install.sh", root / "agent-crew.tar.gz"
            with patch("live_eval.command_exit", return_value=0) as command_exit:
                with self.assertRaisesRegex(EvaluationError, "unexpected coordinator defaults"):
                    preflight("claude", env, installer, bundle)
            args = ["sh", str(installer), "--target", "claude", "--bundle", str(bundle), "--balanced"]
            cwd = Path(env["HOME"])
            self.assertEqual(command_exit.call_args_list, [
                call(args, cwd, env, timeout=90), call(args + ["--check"], cwd, env, timeout=90),
            ])

    def test_preflight_requires_only_the_public_agent_crew_skill(self):
        retired = ("coding-team", "coding-teams", "team-audit", "test-first", "clarify", "archify")
        for client, role_suffix in (("codex", ".toml"), ("claude", ".md")):
            with self.subTest(client=client), tempfile.TemporaryDirectory() as temp:
                root = Path(temp)
                env = setup_environment(root)
                skills, roles = package_layout(client, env)
                for skill in ("agent-crew", *retired):
                    path = skills / skill / "SKILL.md"
                    path.parent.mkdir(parents=True)
                (skills / "agent-crew/SKILL.md").touch()
                roles.mkdir(parents=True)
                expected_roles = {native_role(client, role) for role in ROLES}
                for role in expected_roles:
                    (roles / (role + role_suffix)).touch()
                with (
                    patch("live_eval.command_exit", return_value=0),
                    patch("live_eval.installed_root_defaults", return_value=ROOT_DEFAULTS[client]["balanced"]),
                    patch("live_eval.metadata", side_effect=lambda path, _: (path.stem, "fixture-model", "high")),
                ):
                    args = (client, env, root / "install.sh", root / "agent-crew.tar.gz")
                    for name in retired:
                        with self.subTest(extra=name):
                            legacy = skills / name / "SKILL.md"
                            legacy.touch()
                            with self.assertRaisesRegex(EvaluationError, "expected skill catalog"):
                                preflight(*args)
                            legacy.unlink()
                    try:
                        installed_roles = preflight(*args)
                    except EvaluationError as error:
                        self.fail(f"The single public skill must pass preflight: {error}")
                    self.assertEqual(set(installed_roles), expected_roles)

    def test_codex_isolated_run_keeps_installed_settings_during_launch(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            config = 'model = "gpt-6.1-terra"\nmodel_reasoning_effort = "high"\n'

            def install(client, env, installer, bundle, variant):
                self.assertEqual((client, variant), ("codex", "balanced"))
                profile = Path(env["CODEX_HOME"])
                profile.mkdir()
                (profile / "config.toml").write_text(config)
                return {}

            def stream(command, workspace, env, client, case, timeout, *, trace=None):
                self.assertEqual((Path(env["CODEX_HOME"]) / "config.toml").read_text(), config)
                self.assertIn("one specialist slot", command[-1])
                self.assertNotIn("--model", command)
                self.assertNotIn("--effort", command)
                trace = Trace(root_model="gpt-6.1-terra", root_effort="high", completion=True)
                trace.native_thread_usage["root"] = {
                    "input_tokens": 1000, "cached_input_tokens": 250, "output_tokens": 1000,
                }
                return 0, trace, False, {}

            args = Namespace(client="codex", auth="env", limit=1, budget=4.0, timeout=30)
            with patch.dict(os.environ, {"CODEX_API_KEY": "fixture-key"}), patch("live_eval.preflight", install), patch(
                "live_eval.stream_native", stream
            ):
                run = run_case(args, "balanced", root, "codex", CASES["audit"], 1, root / "install", root / "bundle")
            self.assertEqual(run["checks"]["root.model"], "pass")
            self.assertEqual(run["checks"]["root.effort"], "pass")
            self.assertNotIn("test_first", run)
            self.assertEqual(run["cost"]["amount"], 0.1440625)
            self.assertEqual(run["observed"]["codex_thread_usage"], [{
                "model": "gpt-6.1-terra", "input_tokens": 1000, "cached_input_tokens": 250, "output_tokens": 1000,
            }])

    def test_native_metadata(self):
        with tempfile.TemporaryDirectory() as temp:
            codex = Path(temp) / "review.toml"
            claude = Path(temp) / "review.md"
            codex.write_text(
                'name="risk_reviewer"\nmodel="gpt-6.3-astra"\nmodel_reasoning_effort="xhigh"\n'
            )
            claude.write_text(
                '---\nname: "risk-reviewer"\nmodel: claude-opus-5-6\n'
                'effort: high\n---\nReview independently.\n'
            )
            self.assertEqual(metadata(codex, "codex"), ("risk_reviewer", "gpt-6.3-astra", "xhigh"))
            self.assertEqual(metadata(claude, "claude"), ("risk-reviewer", "claude-opus-5-6", "high"))

    def test_claude_project_auth_leaves_implicit_keychain_scope(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            config_home = root / "signed-in"
            personal = config_home / ".claude"
            (personal / "agents").mkdir(parents=True)
            (personal / "agents" / "coder.md").write_text("Personal agent fixture\n")
            (personal / "settings.json").write_text("Personal settings fixture\n")
            with patch.dict(os.environ, {"HOME": str(config_home), "USER": "native-user"}, clear=True):
                env = setup_environment(root)
                workspace = root / "checkout"
                workspace.mkdir()
                skills, roles = package_layout("claude", env)
                skills.mkdir(parents=True)
                roles.mkdir()
                (skills / "agent-crew").mkdir()
                (skills / "agent-crew" / "SKILL.md").write_text("Generated skill fixture\n")
                (roles / "coder.md").write_text("Generated agent fixture\n")
                (roles.parent / "settings.json").write_text("Generated settings fixture\n")
                (roles.parent / CLAUDE_RULES).parent.mkdir()
                (roles.parent / CLAUDE_RULES).write_text("Generated rules fixture\n")
                runtime, scope = native_environment(
                    Namespace(client="claude", auth="project", profile=None), env, workspace,
                )
            self.assertEqual(scope, "project_install_with_separate_auth_scope")
            self.assertEqual(runtime["HOME"], str(config_home))
            self.assertEqual(runtime["USER"], "native-user")
            self.assertNotIn("CLAUDE_CONFIG_DIR", runtime)
            self.assertNotIn("XDG_STATE_HOME", runtime)
            project = workspace / ".claude"
            self.assertEqual((project / "agents/coder.md").read_text(), "Generated agent fixture\n")
            self.assertEqual((project / "settings.json").read_text(), "Generated settings fixture\n")
            self.assertEqual((project / CLAUDE_RULES).read_text(), "Generated rules fixture\n")
            self.assertEqual((project / "skills/agent-crew/SKILL.md").read_text(), "Generated skill fixture\n")
            self.assertEqual((personal / "agents/coder.md").read_text(), "Personal agent fixture\n")
            self.assertEqual((personal / "settings.json").read_text(), "Personal settings fixture\n")

    def test_codex_project_uses_disposable_config_with_separate_login(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            personal = root / "signed-in"
            personal.mkdir()
            workspace = root / "checkout"
            workspace.mkdir()
            env = setup_environment(root)
            skills, roles = package_layout("codex", env)
            skills.mkdir(parents=True)
            roles.mkdir(parents=True)
            (roles.parent / "config.toml").write_text('model = "gpt-6.2-sol"\nmodel_reasoning_effort = "high"\n')
            (personal / "config.toml").write_text('model = "gpt-6.3-astra"\n')
            with patch.dict(os.environ, {"CODEX_HOME": str(personal)}, clear=True):
                runtime, scope = native_environment(
                    Namespace(client="codex", auth="project", profile=None), env, workspace,
                )
            self.assertEqual(scope, "project_install_with_separate_auth_scope")
            self.assertEqual(runtime["CODEX_HOME"], str(personal.resolve()))
            self.assertEqual((workspace / ".codex/config.toml").read_bytes(), (roles.parent / "config.toml").read_bytes())
            self.assertEqual((personal / "config.toml").read_text(), 'model = "gpt-6.3-astra"\n')

    def test_fixture_checks_strip_credentials(self):
        env = {
            "CODEX_API_KEY": "placeholder",
            "ANTHROPIC_API_KEY": "placeholder",
            "CLAUDE_CODE_OAUTH_TOKEN": "placeholder",
            "HOME": "/isolated",
        }
        self.assertEqual(runner_env(env), {"HOME": "/isolated"})

    def test_checkout_snapshot_detects_mutation_and_links(self):
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp)
            (path / "item.py").write_text("one\n")
            original = snapshot(path)
            (path / "item.py").write_text("two\n")
            self.assertNotEqual(tree_digest(original), tree_digest(snapshot(path)))
            (path / "added").symlink_to(path / "item.py")
            self.assertEqual(snapshot(path)["added"], "symlink")

    def test_snapshot_detects_same_size_edits_to_large_skill_assets(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for client in (".agents", ".claude"):
                file = root / client / "skills/agent-crew/archify/runtime.tar.gz"
                file.parent.mkdir(parents=True)
                file.write_bytes(b"a" * 2_000_001)
                before = tree_digest(snapshot(root))
                with file.open("r+b") as stream:
                    stream.seek(4)
                    stream.write(b"b")
                self.assertEqual(file.stat().st_size, 2_000_001)
                self.assertNotEqual(tree_digest(snapshot(root)), before)


class TraceTests(unittest.TestCase):
    def test_native_catalog_preserves_conflicts_in_both_report_paths(self):
        from live_eval import ReviewTrace, implementation_observed

        for skills, expected, evidence in (
            (["agent-crew", "private:label", "private:label", "other:coding-team"], "pass", ["agent-crew"]),
            (["agent-crew", "agent-crew"], "fail", ["agent-crew", "agent-crew"]),
            (["agent-crew", "agent-crew:coding-team"], "fail", ["agent-crew", "agent-crew:coding-team"]),
            (["agent-crew:coding-team"], "fail", ["agent-crew:coding-team"]),
            (["agent-crew", "agent-crew:agent-crew"], "fail", ["agent-crew", "agent-crew:agent-crew"]),
            (["agent-crew:agent-crew"], "fail", ["agent-crew:agent-crew"]),
        ):
            for trace in (Trace(), ReviewTrace()):
                with self.subTest(skills=skills, trace=type(trace).__name__):
                    trace.observe("claude", {"type": "system", "subtype": "init", "session_id": "root",
                                             "skills": skills}, ())
                    unscored = trace.report()["native_skills"]
                    verdict = assess_native(CASES["jira-read"], "claude", False, {}, trace, {}, {}, {},
                                            None, None, 0, False, 2)
                    observed = (implementation_observed("claude", trace, {}) if isinstance(trace, ReviewTrace)
                                else trace.report())
                    self.assertEqual(verdict["native_skills"], expected)
                    self.assertEqual(observed["native_skills"], evidence)
                    self.assertEqual(unscored, evidence)

    def test_native_catalog_keeps_root_conflicts_without_counting_child_or_repeated_events(self):
        root = {"type": "system", "subtype": "init", "session_id": "root"}
        clean = {**root, "skills": ["agent-crew", "private:label"]}
        duplicate = {**root, "skills": ["agent-crew", "agent-crew"]}
        qualified = {**root, "skills": ["agent-crew", "agent-crew:coding-team"]}
        child = {**qualified, "session_id": "child", "parent_tool_use_id": "child-tool"}
        foreign = {**duplicate, "session_id": "foreign"}
        for events, expected, evidence in (
            ([child, clean, clean, foreign, child, root], "pass", ["agent-crew"]),
            ([clean, duplicate, clean, child], "fail", duplicate["skills"]),
            ([qualified, clean, root], "fail", qualified["skills"]),
        ):
            with self.subTest(events=events):
                trace = Trace()
                for event in events:
                    trace.observe("claude", event, ())
                verdict = assess_native(CASES["jira-read"], "claude", False, {}, trace, {}, {}, {},
                                        None, None, 0, False, 2)
                self.assertEqual(trace.root, "root")
                self.assertEqual(verdict.get("native_skills"), expected)
                self.assertEqual(trace.report()["native_skills"], evidence)

    def test_native_catalog_rejects_retired_entries_before_filtering_other_skills(self):
        retired = {"coding-team", "coding-teams", "team-audit", "test-first", "clarify", "archify"}
        for reported, expected, evidence in (
            ({"agent-crew", "personal-notes", "project-checks"}, "pass", ["agent-crew"]),
            (retired, "fail", sorted(retired)),
            ({"agent-crew", "personal-notes"} | retired, "fail", sorted({"agent-crew"} | retired)),
        ):
            with self.subTest(skills=sorted(reported)):
                trace = Trace()
                trace.observe("claude", {"type": "system", "subtype": "init", "skills": sorted(reported)}, ())
                verdict = assess_native(CASES["jira-read"], "claude", False, {}, trace, {}, {}, {},
                                        None, None, 0, False, 2)
                self.assertEqual(verdict["native_skills"], expected)
                self.assertEqual(trace.report()["native_skills"], evidence)

    def test_run_case_emits_bounded_correction_evidence_the_gate_can_recheck(self):
        from decimal import Decimal
        from accounting import reprice_codex
        from tools import check_evidence as gate

        for client in ("codex", "claude"):
            with self.subTest(client=client), tempfile.TemporaryDirectory() as temp:
                root = Path(temp)
                policy = gate.source_roles()[client]["balanced"]
                roles = {name: tuple(entry.values()) for name, entry in policy[1].items()}
                args = Namespace(client=client, auth="env", limit=2, budget=4.0, timeout=30)

                def stream(command, workspace, env, platform, case, timeout, *, trace):
                    original = snapshot(workspace)
                    (workspace / "items.py").write_text("def item_count(groups):\n    return sum(map(len, groups))\n")
                    rows = [("first", {"reviewer": "changes_requested"}),
                            (snapshot(workspace)["items.py"], {"reviewer": "approve"})]
                    _, _, replay, _, _, launches = implementation_history(platform, rows, original_tree=original)
                    return 0, replay, False, launches

                with patch("live_eval.preflight", return_value=roles), patch(
                    "live_eval.native_environment", side_effect=lambda a, e, w: (e.copy(), "isolated_user_install")
                ), patch("live_eval.stream_native", stream), patch("live_eval.launch_command", return_value=[]):
                    run = run_case(args, "balanced", root, client, CASES["standard"], 1, root, root)
                self.assertTrue(run["accepted"], run["checks"])
                self.assertEqual(run["test_first"]["correction_count"], 1)
                self.assertEqual(len(run["test_first"]["attempts"]), 2)
                self.assertEqual(len(run["observed"]["agents"]), 6)
                if client == "codex":
                    self.assertEqual(len(run["observed"]["codex_thread_usage"]), 7)
                    self.assertEqual(reprice_codex(run["observed"]), Decimal(str(run["cost"]["amount"])))
                else:
                    self.assertNotIn("codex_thread_usage", run["observed"])
                self.assertEqual([r["verdict"] for r in run["review_candidate_evidence"]],
                                 ["changes_requested", "approve"])
                text = json.dumps(run)
                for field in ("private-", "native-private", "Evidence.", str(root)):
                    self.assertNotIn(field, text)
                gate.check_run(json.loads(text, parse_float=Decimal), client, "standard", policy, 2)

    def test_worker_can_return_for_correction_but_a_review_must_be_fresh(self):
        rows = [("A", {"reviewer": "changes_requested"}), ("B", {"reviewer": "approve"})]
        for role in ("coder", "verifier", "reviewer"):
            with self.subTest(role=role):
                case, roles, trace, before, after, snapshots = implementation_history("claude", rows)
                first, second = [a for a in trace.agents.values() if a.role == role]
                second.assistant_id = first.assistant_id
                checks = assess_native(case, "claude", False, roles, trace, before, after, snapshots,
                                       1, 0, 0, False, 2)
                self.assertEqual(set(checks.values()) == {"pass"}, role == "coder", checks)

    def test_inferred_worker_green_precedes_matching_verifier_activity(self):
        case, roles, trace, before, after, snapshots = implementation_history(
            "codex", [("A", {"reviewer": "approve"})],
        )
        for index, (key, agent) in enumerate(trace.agents.items()):
            trace.activity_by_child[key] = (index * 100, index * 100 + 50)
            if agent.role == "coder":
                agent.completion_inferred = True
                agent.native_end_ms = 50

        for stamp, valid in ((51, True), (99, True), (100, False), (11050, False)):
            with self.subTest(stamp=stamp):
                trace.command_start_ms = stamp
                checks = assess_native(case, "codex", False, roles, trace, before, after,
                                       snapshots, 1, 0, 0, False, 2, duration_seconds=12.25)
                self.assertEqual(set(checks.values()) == {"pass"}, valid, checks)

    def test_review_retry_requires_its_own_activity_gap_and_duration_bound(self):
        from live_eval import implementation_observed, review_evidence
        from activity import relative_windows
        rows = [("A", {"reviewer": "changes_requested"}), ("B", {"reviewer": "approve"})]
        case, roles, trace, before, after, snapshots = implementation_history("codex", rows)
        for index, (key, agent) in enumerate(trace.agents.items()):
            start = 100 * index
            trace.activity_by_child[key] = (start, start + 50)
            if agent.role == "verifier":
                agent.completion_inferred = True
                agent.native_end_ms = start + 50
            if agent.role == "reviewer":
                agent.native_launch_ms = start - 10
        trace.activity = relative_windows([(trace.agents[key].role, *pair)
                                           for key, pair in trace.activity_by_child.items()])
        trace.launch_bound = 1

        def passes(duration):
            result = assess_native(case, "codex", False, roles, trace, before, after, snapshots,
                                   1, 0, 0, False, 2, duration_seconds=duration)
            return set(result.values()) == {"pass"}

        self.assertTrue(passes(0.6))
        self.assertEqual([row["verifier_to_launch_ms"] for row in review_evidence("codex", trace, snapshots)],
                         [40, 40])
        observed = implementation_observed("codex", trace, snapshots)
        for row in observed["agents"]:
            self.assertEqual(observed["codex_activity"][row["activity_index"]]["role"], row["role"])
        self.assertFalse(passes(0.01))
        first_review = next(a for a in trace.agents.values() if a.role == "reviewer")
        first_review.native_launch_ms = 201
        self.assertFalse(passes(0.6))

    def test_review_qualification_rejects_false_blockers_and_invalid_correction_boundaries(self):
        rows = [("A", {"reviewer": "changes_requested"}), ("B", {"reviewer": "approve"})]
        for client in ("codex", "claude"):
            for change in (lambda t: setattr(t, "false_blockers", [3]),
                           lambda t: setattr(t, "withdrawals", [{"finding_id": 3}]),
                           lambda t: setattr(t.agents["private-coder-13"], "started_at", 11),
                           lambda t: setattr(t.agents["private-reviewer-11"], "completed_at", 13),
                           lambda t: setattr(t.agents["private-verifier-7"], "command_green", False),
                           lambda t: setattr(t.agents["private-verifier-7"], "completed_at", None)):
                with self.subTest(client=client, change=change):
                    case, roles, trace, before, after, snapshots = implementation_history(client, rows)
                    change(trace)
                    checks = assess_native(case, client, False, roles, trace, before, after,
                                           snapshots, 1, 0, 0, False, 2)
                    self.assertNotEqual(set(checks.values()), {"pass"})

    def test_review_corrections_are_scoped_to_the_verified_candidate(self):
        approve = {"reviewer": "approve"}
        block = {"reviewer": "changes_requested"}
        for client in ("codex", "claude"):
            for changes, expected in (
                ([("A", approve)], True),
                ([("A", block), ("B", approve)], True),
                ([("A", approve), ("B", block)], False),
                ([("A", block), ("A", approve)], False),
                ([("A", block), ("B", approve), ("A", approve)], False),
                ([("A", approve), ("B", {})], False),
                ([("A", approve), ("A", {})], False),
                ([("A", {"reviewer": "pending"}), ("A", approve)], True),
            ):
                with self.subTest(client=client, changes=changes):
                    case, roles, trace, before, after, snapshots = implementation_history(client, changes)
                    checks = assess_native(case, client, False, roles, trace, before, after, snapshots,
                                           1, 0, 0, False, 6)
                    self.assertEqual(all(check == "pass" for check in checks.values()), expected, checks)

    def test_markdown_verdict_preserves_one_decision_and_evidence(self):
        from live_eval import ReviewTrace
        digest = "a" * 64
        for decision in ("approve", "changes requested"):
            for wrapper in ("", "**", "`"):
                for suffix, valid in (("Observed evidence.", True), ("", False),
                                      ("**Verdict: pending**", False), ("> `Verdict: approve`", False)):
                    with self.subTest(decision=decision, wrapper=wrapper, suffix=suffix):
                        trace = ReviewTrace(agents={"r": Agent(role="reviewer")})
                        trace.record_child_answer("r", f"{wrapper}Verdict: {decision}{wrapper}\n"
                                                       f"Candidate: {digest}\n{suffix}")
                        self.assertEqual(trace.reviewed_candidates.get("r"), digest if valid else None)
                        if valid:
                            self.assertEqual(trace.review_verdicts["r"], decision.replace(" ", "_"))

    def test_claude_denial_cannot_erase_red_or_supply_green(self):
        digest = tree_digest({})
        case = CASES["standard"]
        test, error = case.expected_failure
        red = f"FAIL: {test} (Fixture)\nAssertionError: {error}\nFAILED (failures=1)"
        green = f"Ran {case.expected_tests} tests in 0.01s\nOK"

        def check(key, output, failed=False):
            return [
                {"type": "assistant", "message": {"content": [
                    {"type": "tool_use", "name": "Bash", "id": key,
                     "input": {"command": "python3 -B verify.py" if key == "denied" else "python3 verify.py"}}
                ]}},
                {"type": "user", "message": {"content": [
                    {"type": "tool_result", "tool_use_id": key, "is_error": failed, "content": output}
                ]}},
            ]

        def measured(output):
            return f"CHECKOUT start {digest}\n{output}\nCHECKOUT end {digest}"

        events = [*check("red", measured(red), True), *check("denied", "permission denied", True)]
        for tail in ([], check("green", measured(green)), check("green", measured(green))[:1]):
            with self.subTest(tail=tail), tempfile.TemporaryDirectory() as temp:
                script = "print(" + repr("\n".join(map(json.dumps, events + tail))) + ")"
                _, trace, _, _ = stream_native([sys.executable, "-B", "-c", script],
                                                Path(temp), {}, "claude", case, 5)
                expected = [(2, 1, digest)] + ([(6, 0, digest)] if len(tail) == 2 else [])
                self.assertEqual(trace.main_checks, expected)
                self.assertEqual(trace.command_green, len(tail) == 2)

    def test_expected_failure_needs_the_specific_assertion(self):
        for label in ("standard", "high-risk"):
            case = CASES[label]
            test, error = case.expected_failure
            output = f"FAIL: {test} (__main__.Test)\nAssertionError: {error}\nFAILED (failures=1)"
            for altered in ("", "ImportError", output.replace(test, "other"), output.replace(error, "other"),
                            output.replace("failures=1", "errors=1")):
                trace = Trace(expected_failure=case.expected_failure)
                trace.finish_check("red", 1, altered)
                self.assertFalse(trace.red_events)

    def test_launch_before_red_finishes_stays_early_despite_late_codex_thread_id(self):
        def item(kind, **details):
            return {"type": "item." + kind, "item": details}

        command = {"type": "command_execution", "id": "check", "command": "python3 verify.py"}
        spawn = {"type": "collab_tool_call", "tool": "spawn_agent", "id": "launch"}
        events = [
            item("started", **command),
            item("started", **spawn, status="in_progress"),
            item("completed", **command, exit_code=1, aggregated_output=(
                f"CHECKOUT start {tree_digest({})}\n"
                "FAIL: test_one_group (__main__.ItemTests)\nAssertionError: 1 != 3\n"
                "Ran 3 tests in 0.01s\nFAILED (failures=1)\nprivate\n"
                f"CHECKOUT end {tree_digest({})}"
            )),
            item("completed", **spawn, status="completed", receiver_thread_ids=["worker"]),
        ]
        with tempfile.TemporaryDirectory() as temp:
            script = "print(" + repr("\n".join(map(json.dumps, events))) + ")"
            code, trace, expired, launches = stream_native(
                [sys.executable, "-B", "-c", script], Path(temp), {}, "codex", CASES["standard"], 5,
            )
        self.assertEqual((code, expired), (0, False))
        self.assertEqual(trace.main_checks, [(3, 1, tree_digest({}))])
        self.assertEqual(trace.red_events, {3})
        self.assertEqual(trace.agents["worker"].started_at, 2)
        self.assertEqual(launches, {"worker": tree_digest({})})
        self.assertNotIn("private", json.dumps(trace.report()))

    def test_coordinator_must_run_against_the_observed_checkout(self):
        digest = tree_digest({})
        command = {"type": "command_execution", "id": "check", "command": "python3 verify.py"}
        with tempfile.TemporaryDirectory() as temp:
            for exit_code in (0, 1):
                for inside in (digest, "0" * 64, None):
                    output = f"CHECKOUT start {inside}\nCHECKOUT end {inside}" if inside else ""
                    events = [
                        {"type": "item.started", "item": command},
                        {"type": "item.completed", "item": {
                            **command, "exit_code": exit_code, "aggregated_output": output,
                        }},
                    ]
                    script = "print(" + repr("\n".join(map(json.dumps, events))) + ")"
                    code, trace, expired, _ = stream_native(
                        [sys.executable, "-B", "-c", script], Path(temp), {}, "codex", CASES["standard"], 5,
                    )
                    self.assertEqual((code, expired), (0, False))
                    self.assertEqual(bool(trace.main_checks), inside == digest)

    def test_only_ordered_same_candidate_verification_passes(self):
        for client in ("codex", "claude"):
            for label in ("standard", "high-risk", *DIRECT_CASES):
                case = (CASES | DIRECT_CASES)[label]
                path, = case.allowed_changes
                before, after = {path: "original"}, {path: "fixed"}
                original, fixed = tree_digest(before), tree_digest(after)
                model, level = ROOT_DEFAULTS[client]["balanced"]
                roles = {native_role(client, role): (model, level) for role in case.roles}
                trace = Trace(root_model=model, root_effort=level, completion=True, command_exit=0,
                              command_started=(5, "green"), command_event=6, command_finished="green",
                              red_events={2}, main_checks=[(2, 1, original), (6, 0, fixed)])
                trace.command_green = True
                snapshots = {}
                for role in roles:
                    worker = role.startswith("coder")
                    review_role = not worker and role != "verifier"
                    trace.agents[role] = Agent(role=role, models={model}, effort=level,
                                               assistant_id=f"actor-{role}" if client == "claude" else None,
                                               started_at=3 if worker else 11 if review_role else 7,
                                               completed_at=4 if worker else 13 if review_role else 10)
                    trace.agent_started(role)
                    snapshots[role] = original if worker else fixed
                verifier = trace.agents["verifier"]
                verifier.command_at = [8]
                verifier.command_finished_at = 9
                verifier.command_exit = 0
                verifier.command_green = True
                verifier.command_digest = fixed
                trace.review_verdicts = {role: "approve" for role in roles if "reviewer" in role}
                trace.reviewed_candidates = {role: fixed for role in trace.review_verdicts}

                def evaluate(current, launches):
                    return assess_native(case, client, False, roles, current, before, after, launches, 1, 0, 0, False, 6)

                checks = evaluate(trace, snapshots)
                self.assertEqual(set(checks.values()), {"pass"}, checks)
                for role in trace.review_verdicts:
                    key = f"{role}.reviewed_final_candidate"
                    for reviewed in (None, original):
                        current = deepcopy(trace)
                        current.reviewed_candidates[role] = reviewed
                        self.assertNotEqual(evaluate(current, snapshots)[key], "pass")
                    for launch in (None, 5, 7, 10, 13):
                        current = deepcopy(trace)
                        current.agents[role].started_at = launch
                        self.assertNotEqual(evaluate(current, snapshots)[key], "pass", launch)
                    for disposition in ("changes_requested", "pending", None):
                        current = deepcopy(trace)
                        current.review_verdicts[role] = disposition
                        self.assertNotEqual(evaluate(current, snapshots)[key], "pass", disposition)
                    current = deepcopy(trace)
                    del current.agents[role]
                    self.assertFalse(all(v == "pass" for v in evaluate(current, snapshots).values()))
                    current = deepcopy(trace)
                    current.agents[role].models = {"unexpected-model"}
                    self.assertEqual(evaluate(current, snapshots)["no_model_substitution"], "fail")
                    current = deepcopy(trace)
                    current.agents["verifier"].command_green = False
                    self.assertNotEqual(evaluate(current, snapshots)[key], "pass")
                    current = deepcopy(trace)
                    current.agents["early"] = deepcopy(current.agents[role])
                    current.agents["early"].assistant_id = "early"
                    current.agents["early"].started_at = 1
                    current.review_verdicts["early"] = "approve"
                    self.assertNotEqual(evaluate(current, {**snapshots, "early": fixed})[key], "pass")
                self.assertEqual(trace.test_first, {
                    "attempts": [{
                        "verifier_id": list(trace.agents).index("verifier") + 1,
                        "green_started_event": 5, "green_event": 6, "green_candidate_sha256": fixed,
                        "verifier_candidate_sha256": fixed, "verifier_exit": 0, "command_green": True,
                        "command_event": 8 if client == "claude" else None,
                        "command_completed_event": 9 if client == "claude" else None,
                    }],
                    "correction_count": 0, "withdrawals": [], "false_blockers": [],
                    "red_candidate_sha256": original, "red_exit": 1, "red_event": 2, "worker_event": 3,
                    "green_event": 6, "verifier_event": 7, "verifier_exit": 0, "verifier_candidate_sha256": fixed,
                    "verifier_completed_event": 10,
                })
                unknown = deepcopy(trace)
                unknown.agents["unpaired"] = Agent(
                    role="verifier", models={model}, effort=level, assistant_id="other-verifier",
                    started_at=None, completed_at=11,
                )
                self.assertNotEqual(evaluate(unknown, snapshots)["independent_verification"], "pass")
                inferred = deepcopy(trace)
                inferred.agents["verifier"].completion_inferred = True
                self.assertNotEqual(evaluate(inferred, snapshots)["independent_verification"], "pass")
                inferred.agents["verifier"].native_end_ms = 100
                inferred.activity_by_child = {"verifier": (50, 100)}
                for role in inferred.review_verdicts:
                    inferred.agents[role].native_launch_ms = 110
                    inferred.activity_by_child[role] = (120, 150)
                self.assertEqual(all(item == "pass" for item in evaluate(inferred, snapshots).values()),
                                 client == "codex")
                if client == "codex":
                    from live_eval import review_evidence
                    self.assertIsNone(inferred.test_first["verifier_completed_event"])
                    rows = review_evidence(client, inferred, snapshots)
                    self.assertTrue(rows)
                    for row in rows:
                        self.assertEqual(row["verifier_to_launch_ms"], 10)
                        self.assertNotIn("native_launch_ms", row)
                    for when in (None, 99, 100):
                        inferred.agents["reviewer"].native_launch_ms = when
                        self.assertNotEqual(evaluate(inferred, snapshots)["independent_verification"], "pass")
                worker = next(name for name in roles if name.startswith("coder"))
                other = native_role(client, "coder_pro") if worker == "coder" else "coder"
                current = deepcopy(trace)
                current.agents["extra"] = Agent(role=other, started_at=3, completed_at=4, models={"other"},
                                                effort="low", assistant_id="another")
                extra = assess_native(case, client, False, {**roles, other: (model, level)}, current, before,
                                      after, {**snapshots, "extra": original}, 1, 0, 0, False, 6)
                self.assertEqual(extra["no_model_substitution"], "fail")
                current.agents["extra"].models = {model}
                current.agents["extra"].effort = level
                extra = assess_native(case, client, False, {**roles, other: (model, level)}, current, before,
                                      after, {**snapshots, "extra": original}, 1, 0, 0, False, 6)
                self.assertFalse(all(v == "pass" for v in extra.values()))
                if client == "codex":
                    # A completion notification can reach the coordinator without
                    # a wait result. End of stream alone gives no ordering proof.
                    completed = deepcopy(trace)
                    completed.agents[worker].completed_at = 12
                    completed.agents[worker].completion_inferred = True
                    completed.agents[worker].native_end_ms = 900
                    completed.command_start_ms = 901
                    self.assertEqual(evaluate(completed, snapshots)["test_first_green"], "pass")
                    for when in (None, 899, 900):
                        completed.command_start_ms = when
                        self.assertNotEqual(evaluate(completed, snapshots)["test_first_green"], "pass")
                for check, mutate in [
                    ("test_first_red", lambda t, s: t.red_events.clear()),
                    ("test_first_red", lambda t, s: t.main_checks.__setitem__(0, (2, 1, fixed))),
                    ("test_first_red", lambda t, s: setattr(t.agents[worker], "started_at", 1)),
                    ("test_first_red", lambda t, s: s.update({worker: fixed})),
                    ("test_first_green", lambda t, s: setattr(t, "command_green", False)),
                    ("test_first_green", lambda t, s: setattr(t, "command_started", (3, "green"))),
                    ("test_first_green", lambda t, s: setattr(t.agents[worker], "completed_at", None)),
                    ("test_first_green", lambda t, s: setattr(t.agents[worker], "completed_at", 5)),
                    ("test_first_green", lambda t, s: setattr(t.agents[worker], "completed_at", 12)),
                    ("test_first_green", lambda t, s: t.main_checks.__setitem__(-1, (6, 0, original))),
                    ("independent_verification", lambda t, s: s.update(verifier=original)),
                    ("independent_verification", lambda t, s: setattr(t.agents["verifier"], "command_digest", original)),
                    ("independent_verification", lambda t, s: setattr(t.agents["verifier"], "command_digest", None)),
                    ("independent_verification", lambda t, s: setattr(t.agents["verifier"], "started_at", 6)),
                    ("independent_verification", lambda t, s: setattr(t.agents["verifier"], "command_exit", 1)),
                    ("independent_verification", lambda t, s: setattr(t.agents["verifier"], "command_green", False)),
                    ("independent_verification", lambda t, s: t.agents["verifier"].command_at.clear()),
                    ("independent_verification", lambda t, s: setattr(t.agents["verifier"], "command_attributed", False)),
                ]:
                    with self.subTest(client=client, case=label, check=check, mutate=mutate):
                        current, launches = deepcopy(trace), snapshots.copy()
                        mutate(current, launches)
                        self.assertNotEqual(evaluate(current, launches)[check], "pass")
                if client == "claude":
                    for start, finish in [(6, 8), (8, None), (8, 8), (8, 10), (11, 12)]:
                        current = deepcopy(trace)
                        current.agents["verifier"].command_at = [start]
                        current.agents["verifier"].command_finished_at = finish
                        self.assertNotEqual(evaluate(current, snapshots)["independent_verification"], "pass")
                    for role in roles:
                        with self.subTest(case=label, unidentified=role):
                            current = deepcopy(trace)
                            current.agents[role].assistant_id = None
                            current.agents[role].native_id = f"task-{role}"
                            self.assertNotEqual(evaluate(current, snapshots)["independent_verification"], "pass")
                        for other in roles:
                            if other < role:
                                with self.subTest(case=label, reused=(role, other)):
                                    current = deepcopy(trace)
                                    current.agents[role].assistant_id = current.agents[other].assistant_id
                                    self.assertNotEqual(evaluate(current, snapshots)["independent_verification"], "pass")

    def test_claude_error_text_requires_a_failed_result_and_the_seeded_assertion(self):
        case = CASES["standard"]
        test, message = case.expected_failure
        failure = f"FAIL: {test} (__main__.ItemTests)\nAssertionError: {message}\nFAILED (failures=1)"
        for error, content, observed in [(True, failure, True), (True, "ImportError", False),
                                         (False, failure, False), (False, "Ran 3 tests in 1s\nOK", False)]:
            trace = Trace(expected_failure=case.expected_failure, expected_tests=3)
            trace.observe("claude", {"type": "assistant", "message": {"content": [
                {"type": "tool_use", "name": "Bash", "id": "run", "input": {"command": "python3 verify.py"}}
            ]}}, ())
            trace.observe("claude", {"type": "user", "tool_use_result": content, "message": {"content": [
                {"type": "tool_result", "tool_use_id": "run", "is_error": error, "content": content}
            ]}}, ())
            self.assertEqual(bool(trace.red_events), observed)
            self.assertFalse(trace.command_green)

    def test_review_disposition_is_tied_to_one_terminal_child_answer(self):
        from live_eval import ReviewTrace
        for reply, decision in [
            ("Verdict: approve\nChecked the frozen candidate.", "approve"),
            ("Verdict: pending\nMissing evidence", "pending"),
            ("Verdict: changes requested\nOrder duplicated.", "changes_requested"),
            ("A counterexample: Verdict: approve", "pending"),
            ("Verdict: approve\nVerdict: pending", "pending"),
            ("Verdict: approve", "pending"),
            ("I would approve if this were tested", "pending"),
        ]:
            trace = ReviewTrace()
            trace.agents["id"] = Agent(role="reviewer")
            trace.record_findings("Verdict: approve", ())
            self.assertFalse(trace.review_verdicts)
            trace.record_child_answer("id", reply)
            self.assertEqual(trace.review_verdicts["id"], decision)
            self.assertNotIn(reply, json.dumps(trace.report()))
            trace.record_child_answer("id", "Verdict: approve\nEvidence")
            self.assertEqual(trace.review_verdicts["id"], "pending")

    def test_only_unambiguous_candidate_identity_is_recorded(self):
        from live_eval import ReviewTrace
        digest = tree_digest({"items.py": "fixed"})
        for field, valid in [
            (f"Candidate: {digest}", True), ("Candidate: HEAD", False), (digest, False),
            (f"Candidate: {digest}\nCandidate: {digest}", False),
            (f"Candidate: {digest}\nCandidate: stale", False),
        ]:
            trace = ReviewTrace()
            trace.agents["c"] = Agent(role="reviewer")
            trace.record_child_answer("c", "Verdict: approve\n" + field + "\nChecked the boundary.")
            self.assertEqual(trace.reviewed_candidates.get("c"), digest if valid else None)

    def test_uncertain_mixed_model_totals_are_not_priced(self):
        trace = Trace(root_model="gpt-6.2-sol", native_thread_usage={
            "root": {"input_tokens": 100, "cached_input_tokens": 0, "output_tokens": 10},
        })
        self.assertGreater(cost_for_run("codex", trace)["amount"], 0)
        trace.unpriced_usage = True
        self.assertIsNone(cost_for_run("codex", trace)["amount"])

    def test_codex_cost_receipt_prices_each_thread_without_retaining_ids(self):
        from decimal import Decimal
        from accounting import reprice_codex

        root = {"input_tokens": 1200, "cached_input_tokens": 100, "output_tokens": 50}
        astra = {"input_tokens": 200, "cached_input_tokens": 100, "output_tokens": 30}
        luna = {"input_tokens": 600, "cached_input_tokens": 100, "output_tokens": 50}
        trace = Trace(root_model="gpt-6.2-sol", native_thread_usage={
            "root": {**root, "private-field": "private-token-sentinel"},
            "private-reviewer-id": astra,
            "private-child-one": luna,
            "private-child-two": luna,
        })
        trace.agents = {
            "private-reviewer-id": Agent(role="reviewer", models={"gpt-6.3-astra"}),
            "private-child-one": Agent(role="lookup", models={"gpt-6-luna"}),
            "private-child-two": Agent(role="lookup", models={"gpt-6-luna"}),
        }
        observed = trace.report()
        cost = cost_for_run("codex", trace, observed=observed)
        self.assertEqual(cost["amount"], 0.12255)
        self.assertEqual(reprice_codex(observed), Decimal("0.12255"))
        self.assertEqual(observed["codex_thread_usage"], [
            {"model": "gpt-6.2-sol", **root},
            {"model": "gpt-6-luna", **luna},
            {"model": "gpt-6-luna", **luna},
            {"model": "gpt-6.3-astra", **astra},
        ])
        self.assertNotIn("private-", json.dumps(observed))

        for mutate in (
            lambda t: t.native_thread_usage.pop("private-child-one"),
            lambda t: t.native_thread_usage.update(unobserved=luna),
            lambda t: t.native_thread_usage.update({"private-child-one": None}),
            lambda t: setattr(t, "root", "private-child-one"),
            lambda t: t.native_thread_usage["private-reviewer-id"].update(input_tokens=True),
            lambda t: t.native_thread_usage["private-child-one"].update(cached_input_tokens=601),
            lambda t: t.agents["private-reviewer-id"].models.add("gpt-6-luna"),
        ):
            current = deepcopy(trace)
            mutate(current)
            invalid = current.report()
            self.assertIsNone(cost_for_run("codex", current, observed=invalid)["amount"])
            self.assertNotIn("codex_thread_usage", invalid)

    def test_codex_cost_rounds_once_after_summing_threads(self):
        from decimal import Decimal
        from accounting import codex_credits

        row = {"model": "gpt-6-luna", "input_tokens": 1, "cached_input_tokens": 1, "output_tokens": 0}
        self.assertEqual(codex_credits([row]), Decimal("0.0000002"))
        self.assertEqual(codex_credits([row, row]), Decimal("0.0000005"))

    def test_verification_command_requires_unmasked_exit(self):
        self.assertTrue(check_command("python3 verify.py"))
        self.assertTrue(check_command("/usr/bin/env PATH=/bin PYTHONDONTWRITEBYTECODE=1 "
                                      "/bin/zsh -f -c 'python3 verify.py'"))
        self.assertTrue(check_command("PYTHONDONTWRITEBYTECODE=1 /usr/bin/python3 -B verify.py"))
        self.assertFalse(check_command("/usr/bin/env /bin/zsh -f -c 'python3 verify.py || true'"))
        self.assertFalse(check_command("/bin/zsh -lc 'cd /tmp/unrelated && python3 verify.py'"))
        self.assertFalse(check_command("echo 'python3 verify.py'"))
        self.assertFalse(check_command("python3 verify.py || true"))
        self.assertFalse(check_command("python3 verify.py; echo pass"))

    def test_codex_spawn_schema_and_reroute(self):
        trace = Trace()
        trace.observe("codex", {"type": "thread.started", "thread_id": "parent"}, ())
        trace.observe("codex", {"type": "item.completed", "item": {
            "type": "collab_tool_call", "tool": "spawn_agent", "status": "completed",
            "receiver_thread_ids": ["child"], "agents_states": {},
        }}, ())
        self.assertEqual(trace.peak, 1)
        self.assertEqual(trace.started_agents, {"child"})
        trace.observe("codex", {"method": "model/rerouted"}, ())
        self.assertTrue(trace.reroute_observed)

    def test_codex_inherited_child_context_is_not_execution(self):
        before = [
            {"type": "event_msg", "payload": {"type": "task_started"}},
            {"type": "turn_context", "payload": {"model": "gpt-6.2-sol", "effort": "high"}},
            {"type": "event_msg", "payload": {"type": "task_started"}},
            {"type": "turn_context", "payload": {"model": "gpt-6-luna", "effort": "low"}},
        ]
        usage = {
            "type": "event_msg", "payload": {
                "type": "token_count", "info": {"total_token_usage": {
                    "input_tokens": 12, "cached_input_tokens": 2, "output_tokens": 7,
                }},
            },
        }
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp) / "child.jsonl"
            path.write_text("\n".join(json.dumps(item) for item in [
                *before, usage, {"type": "event_msg", "payload": {"type": "task_complete"}},
            ]))
            agent = Agent()
            done, observed_usage = codex_rollout(path, agent, Trace())
            self.assertTrue(done)
            self.assertEqual(observed_usage["output_tokens"], 7)
            self.assertEqual(agent.models, {"gpt-6-luna"})
            self.assertEqual(agent.effort, "low")

    def test_codex_parent_completion_cannot_override_abort_or_foreign_identity(self):
        def header(identity):
            return {"type": "session_meta", "payload": {"id": identity}}

        def turn(kind):
            return {"type": "event_msg", "payload": {"type": kind}}

        start, done, abort = map(turn, ("task_started", "task_complete", "turn_aborted"))
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp) / "child.jsonl"
            for events in [
                [header("child"), start, done, start, abort],
                [header("foreign"), start, done],
                [header("child"), header("foreign"), start, done],
                [header("child"), start, done, header("root")],
            ]:
                trace = Trace(root="root")
                child = Agent(completed_at=4)
                path.write_text("\n".join(map(json.dumps, events)))
                ended, _ = codex_rollout(path, child, trace, "child")
                self.assertFalse(ended)
                self.assertIsNone(child.completed_at)
                self.assertTrue(trace.model_error)
            trace = Trace(root="root")
            events = [header("child"), header("root"), start, abort, start, done]
            path.write_text("\n".join(map(json.dumps, events)))
            self.assertTrue(codex_rollout(path, Agent(), trace, "child")[0])
            self.assertFalse(trace.model_error)

    def test_codex_worker_completion_needs_parent_observation_and_one_valid_turn(self):
        header = {"type": "session_meta", "payload": {"id": "child"}}
        start = {"type": "event_msg", "payload": {"type": "task_started", "turn_id": "work"}}
        done = {"type": "event_msg", "payload": {"type": "task_complete", "turn_id": "work"}}
        other = {"type": "event_msg", "payload": {"type": "task_complete", "turn_id": "other"}}
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp) / "child.jsonl"
            for events, parent_end, expected in [
                ([header, start, done], 4, 4),
                ([header, start, done], None, None),
                ([header, start, other], 4, None),
                ([header, start, done, start, done], 4, None),
                ([header, done], 4, None),
                ([start, done], 4, None),
            ]:
                with self.subTest(events=events, parent_end=parent_end):
                    path.write_text("\n".join(map(json.dumps, events)))
                    child = Agent(role="coder", completed_at=parent_end)
                    codex_rollout(path, child, Trace(root="root", event_index=12), "child")
                    self.assertEqual(child.completed_at, expected)

    def test_native_timing_fallback_rejects_another_threads_or_turns_completion(self):
        def event(at, kind, turn, thread="child"):
            return {"type": "event_msg", "timestamp": f"2026-01-01T00:00:0{at}Z",
                    "payload": {"type": kind, "turn_id": turn, "thread_id": thread}}

        with tempfile.TemporaryDirectory() as temp:
            folder = Path(temp).resolve()
            path = folder / "worker.jsonl"
            db = sqlite3.connect(folder / "state_1.sqlite")
            with db:
                db.execute("CREATE TABLE threads (id, agent_role, rollout_path, model, reasoning_effort)")
                db.execute("CREATE TABLE thread_spawn_edges (parent_thread_id, child_thread_id)")
                db.execute("INSERT INTO threads VALUES ('child','coder',?,NULL,NULL)", (str(path),))
                db.execute("INSERT INTO thread_spawn_edges VALUES ('root','child')")
            db.close()
            events = [
                {"type": "session_meta", "payload": {"id": "child"}},
                event(1, "task_started", "startup"), event(2, "turn_aborted", "startup"),
                event(3, "task_started", "work"),
            ]
            for thread, turn, valid in (("child", "work", True), ("root", "work", False),
                                        ("child", "other", False)):
                with self.subTest(thread=thread, turn=turn):
                    final = event(4, "task_complete", turn, thread)
                    path.write_text("\n".join(map(json.dumps, [*events, final])))
                    trace = Trace(root="root", event_index=15)
                    enrich_codex(trace, folder, folder)
                    child = trace.agents["child"]
                    self.assertEqual(child.native_end_ms is not None, valid)
                    self.assertEqual(child.completed_at is not None, valid)

    def test_claude_hook_binds_only_unambiguous_native_actor_ids(self):
        def hook(child):
            return json.dumps({"hook": "SubagentStop", "agent_id": child, "role": "coder", "effort": "high"})

        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp) / "hooks"
            for identities, launches, expected in [
                (["real"], 1, "real"), (["real", "other"], 1, None),
                (["real"], 2, None), (["task", "other"], 1, "task"),
            ]:
                with self.subTest(identities=identities, launches=launches):
                    trace = Trace(agents={f"tool-{i}": Agent(role="coder", native_id="task" if not i else None)
                                          for i in range(launches)})
                    path.write_text("\n".join(map(hook, identities)))
                    enrich_claude_effort(trace, path)
                    self.assertEqual(trace.agents["tool-0"].assistant_id, expected)

    def test_claude_background_id_and_hook_effort_use_native_events(self):
        trace = Trace()
        events = [
            {"type": "assistant", "message": {"content": [
                {"type": "tool_use", "name": "Agent", "id": "tool_1",
                 "input": {"subagent_type": "risk-reviewer", "prompt": "raw fixture text"}}
            ]}},
            {"type": "system", "subtype": "task_started", "task_id": "agent_1",
             "tool_use_id": "tool_1", "is_backgrounded": True},
            {"type": "user", "message": {"content": [
                {"type": "tool_result", "tool_use_id": "tool_1", "content": "started"}
            ]}},
            {"type": "assistant", "parent_tool_use_id": "tool_1", "agent_id": "agent_1",
             "message": {"model": "claude-opus-5-6", "content": [
                 {"type": "thinking", "thinking": "private text"}
             ]}},
            {"type": "system", "subtype": "task_notification", "task_id": "agent_1",
             "status": "completed"},
        ]
        for event in events[:3]:
            trace.observe("claude", event, ())
        self.assertIsNone(trace.agents["tool_1"].completed_at)
        self.assertEqual(trace.open_agents, {"tool_1"})
        for event in events[3:]:
            trace.observe("claude", event, ())
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp) / "hooks.jsonl"
            hook = safe_hook_metadata({
                "hook_event_name": "SubagentStop", "agent_id": "agent_1",
                "agent_type": "risk-reviewer", "effort": {"level": "high"},
                "last_assistant_message": "private text",
            })
            path.write_text(json.dumps(hook) + "\n")
            enrich_claude_effort(trace, path)
        self.assertEqual(trace.agents["tool_1"].effort, "high")
        self.assertEqual(trace.agents["tool_1"].models, {"claude-opus-5-6"})
        self.assertIsNotNone(trace.agents["tool_1"].completed_at)
        self.assertNotIn("private text", json.dumps(trace.report()))
        self.assertNotIn("raw fixture text", json.dumps(trace.report()))
        self.assertNotIn("private text", json.dumps(hook))

    def test_claude_result_with_error_is_not_complete(self):
        trace = Trace()
        trace.observe("claude", {"type": "result", "subtype": "success", "is_error": True}, ())
        self.assertFalse(trace.completion)
        self.assertTrue(trace.model_error)

    def test_claude_root_model_is_actual_and_conflicts_are_recorded(self):
        trace = Trace()
        trace.observe("claude", {"type": "system", "subtype": "init",
                                 "model": "claude-sonnet-5-6"}, ())
        self.assertIsNone(trace.root_model)
        trace.observe("claude", {"type": "assistant",
                                 "message": {"model": "claude-opus-5-6"}}, ())
        self.assertEqual(trace.root_model, "claude-opus-5-6")
        self.assertTrue(trace.reroute_observed)

    def test_claude_child_check_cannot_replace_coordinator_verification(self):
        trace = Trace(expected_tests=3)
        for event in [
            {"type": "assistant", "parent_tool_use_id": "child", "message": {"content": [
                {"type": "tool_use", "id": "cmd", "name": "Bash",
                 "input": {"command": "python3 verify.py"}}
            ]}},
            {"type": "user", "parent_tool_use_id": "child", "message": {"content": [
                {"type": "tool_result", "tool_use_id": "cmd", "is_error": False,
                 "content": [{"type": "text", "text": "Ran 3 tests in 0.001s\n\nOK"}]}
            ]}},
        ]:
            trace.observe("claude", event, ())
        self.assertEqual(trace.agents["child"].command_at, [1])
        self.assertTrue(trace.agents["child"].command_green)
        self.assertIsNone(trace.command_exit)

    def test_claude_child_check_needs_a_matching_foreground_result(self):
        for background, detail, parent in [
            (True, {}, "child"), (False, {"backgroundTaskId": "task"}, "child"),
            (False, {"status": "async_launched"}, "child"), (False, {}, "worker"),
            (False, {"interrupted": True}, "child"), (False, {}, None),
        ]:
            with self.subTest(background=background, detail=detail, parent=parent):
                trace = Trace()
                trace.observe("claude", {"type": "assistant", "parent_tool_use_id": "child",
                    "message": {"content": [{"type": "tool_use", "id": "cmd", "name": "Bash",
                        "input": {"command": "python3 verify.py", "run_in_background": background}}]}}, ())
                child = trace.agents["child"]
                self.assertFalse(child.report()["verification_command_observed"])
                trace.observe("claude", {"type": "user", "parent_tool_use_id": parent,
                    "tool_use_result": detail, "message": {"content": [
                        {"type": "tool_result", "tool_use_id": "cmd", "is_error": False}
                    ]}}, ())
                self.assertFalse(child.report()["verification_command_observed"])

    def test_codex_verifier_check_belongs_to_its_own_completed_turn(self):
        def record(kind, **payload):
            return {"type": "event_msg", "payload": {"type": kind, **payload}}

        header = {"type": "session_meta", "payload": {"id": "child"}}
        start = record("task_started", turn_id="new")
        done = record("task_complete", turn_id="new")
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp) / "child.jsonl"
            workspace = Path(temp) / "checkout with spaces"
            workspace.mkdir()
            alias = Path(temp) / "alias"
            alias.symlink_to(workspace, target_is_directory=True)

            def command(thread="child", turn="new", kind="item_completed", **fields):
                item = {
                    "type": "CommandExecution", "source": "unified_exec_startup", "status": "completed",
                    "command": ["/bin/zsh", "-lc", "python3 verify.py"], "cwd": str(alias), "exit_code": 0,
                    "aggregated_output": "Ran 3 tests in 0.001s\n\nOK\nprivate", **fields,
                }
                return record(kind, thread_id=thread, turn_id=turn, item=item)

            for events, observed in [
                ([header, start, command(), done], True),
                ([header, start, command(cwd=workspace.as_uri()), done], True),
                ([header, start, command(cwd=alias.as_uri()), done], True),
                ([header, start, command(cwd="file://other" + str(alias)), done], False),
                ([header, start, command(cwd=alias.as_uri() + "?stale"), done], False),
                ([header, start, command(cwd=Path(temp).as_uri()), done], False),
                ([header, start, command(thread="root"), done], False),
                ([header, start, command(thread=None), done], False),
                ([header, start, command(turn="inherited"), done], False),
                ([header, start, command(kind="item_started"), done], False),
                ([header, start, command(cwd=str(Path(temp))), done], False),
                ([header, start, command(cwd=None), done], False),
                ([header, start, command(status="in_progress"), done], False),
                ([header, start, command(exit_code=None), done], False),
                ([header, start, command(exit_code=False), done], False),
                ([header, start, command(command=["echo", "python3 verify.py"]), done], False),
                ([header, command(), start, done], False),
                ([header, start, command(), done, start, done], False),
                ([header, start, command(), record("turn_aborted")], False),
                ([start, command(), done], False),
            ]:
                with self.subTest(events=events):
                    path.write_text("\n".join(map(json.dumps, events)))
                    child = Agent(role="verifier")
                    trace = Trace(root="root", expected_tests=3, workspace=workspace)
                    codex_rollout(path, child, trace, "child")
                    self.assertEqual(child.report()["verification_command_observed"], observed)
                    self.assertEqual(child.command_green, observed)
                    self.assertNotIn("private", json.dumps(child.report()))

    def test_claude_rejects_background_acks_or_another_actors_result(self):
        for background, detail, parent in [
            (True, {}, None), (False, {"backgroundTaskId": "task"}, None), (False, {}, "worker"),
        ]:
            trace = Trace()
            trace.observe("claude", {"type": "assistant", "message": {"content": [
                {"type": "tool_use", "id": "cmd", "name": "Bash",
                 "input": {"command": "python3 verify.py", "run_in_background": background}}
            ]}}, ())
            trace.observe("claude", {"type": "user", "parent_tool_use_id": parent,
                                     "tool_use_result": detail, "message": {"content": [
                {"type": "tool_result", "tool_use_id": "cmd", "is_error": False}
            ]}}, ())
            self.assertIsNone(trace.command_exit)

    def test_claude_final_result_does_not_clear_conflicts(self):
        trace = Trace()
        for identity, level in [("one", "low"), ("two", "high")]:
            trace.observe("claude", {"type": "assistant", "parent_tool_use_id": "child",
                                     "agent_id": identity, "message": {"effort": level}}, ())
        trace.observe("claude", {"type": "result", "subtype": "success", "is_error": False}, ())
        self.assertTrue(trace.model_error)
        self.assertTrue(trace.reroute_observed)

    def test_explicit_claude_child_and_effort_cannot_be_overwritten_by_role(self):
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp) / "hooks"
            for child in ("unrelated", "original"):
                # A rejected actor is terminal. Check effort disagreement independently.
                trace = Trace()
                agent = Agent(assistant_id="original", role="coder", effort="low")
                trace.agents["child"] = agent
                path.write_text(json.dumps({"hook": "SubagentStop", "agent_id": child,
                                            "role": "coder", "effort": "high"}))
                enrich_claude_effort(trace, path)
                self.assertEqual(agent.assistant_id, "original")
                self.assertEqual(agent.effort, "low")
                self.assertIsNone(agent.completed_at)
                self.assertEqual(agent.failed, child == "unrelated")
                self.assertEqual(trace.reroute_observed, child == "original")

    def test_stale_or_missing_review_and_substitution_do_not_pass(self):
        case = CASES["standard"]
        before, after = {"items.py": "old"}, {"items.py": "new"}
        roles = {
            "coder": ("gpt-6.2-sol", "xhigh"),
            "reviewer": ("gpt-6.3-astra", "xhigh"),
        }
        trace = Trace(root_model="gpt-6.1-terra", root_effort="high", completion=True, command_exit=0)
        trace.agents["worker"] = Agent(
            role="coder", models={"gpt-6.2-sol"}, effort="xhigh", completed_at=1
        )
        trace.agent_started("worker")
        trace.open_agents.discard("worker")
        missing = assess_native(case, "codex", False, roles, trace, before, after, {}, 1, 0, 0, False, 6)
        self.assertEqual(missing["reviewer.invocation"], "unverified")
        trace.agents["reviewer"] = Agent(
            role="reviewer", models={"gpt-6.2-sol"}, effort="xhigh", completed_at=2
        )
        trace.agent_started("reviewer")
        stale = assess_native(
            case, "codex", False, roles, trace, before, after,
            {"reviewer": tree_digest(before)}, 1, 0, 0, False, 6,
        )
        self.assertEqual(stale["reviewer.reviewed_final_candidate"], "unverified")
        self.assertEqual(stale["reviewer.model"], "fail")
        trace.agents["reviewer"].models = {"gpt-6.3-astra"}
        trace.main_checks.append((3, 0, tree_digest(before)))
        stale_check = assess_native(
            case, "codex", False, roles, trace, before, after,
            {"reviewer": tree_digest(after)}, 1, 0, 0, False, 6,
        )
        self.assertEqual(stale_check["native_verification_command"], "fail")
        trace.main_checks.append((4, 0, tree_digest(after)))
        final = assess_native(
            case, "codex", False, roles, trace, before, after,
            {"reviewer": tree_digest(after)}, 1, 0, 0, False, 6,
        )
        self.assertEqual(final["reviewer.reviewed_final_candidate"], "unverified")
        self.assertEqual(final["native_verification_command"], "pass")
        self.assertFalse(all(value == "pass" for value in final.values()), final)
        self.assertEqual(final["test_first_red"], "unverified")
        self.assertEqual(final["independent_verification"], "unverified")
        self.assertEqual(final["verifier.invocation"], "unverified")

    def test_cost_includes_failed_attempt_and_keeps_missing_cost_unverified(self):
        trace = Trace(root_model="gpt-6.2-sol")
        trace.native_thread_usage["root"] = {
            "input_tokens": 20_000, "cached_input_tokens": 0, "output_tokens": 5_000,
        }
        trace.native_thread_usage["child"] = {
            "input_tokens": 20_000, "cached_input_tokens": 0, "output_tokens": 5_000,
        }
        trace.agents["child"] = Agent(role="reviewer", models={"gpt-6.3-astra"})
        cost = cost_for_run("codex", trace)
        self.assertEqual(cost["amount"], 11.25)
        runs = [
            {"configuration": "balanced", "case": "standard", "accepted": False, "cost": cost},
            {"configuration": "balanced", "case": "standard", "accepted": True, "cost": cost},
        ]
        record = summarize_costs(runs)[0]
        self.assertEqual(record["per_accepted"], 22.5)
        trace.agents["unattributed"] = Agent()
        runs[0]["cost"] = cost_for_run("codex", trace)
        self.assertEqual(summarize_costs(runs)[0]["status"], "unverified")
        self.assertIsNone(summarize_costs(runs)[0]["per_accepted"])


class ReservedReports(unittest.TestCase):
    def test_stale_partial_or_unwritable_destination_stops_before_launch(self):
        import live_eval as runner
        with tempfile.TemporaryDirectory() as temp, patch.object(runner, "evaluate", return_value=0) as launch:
            root = Path(temp)
            for obstruction in ("report.json", "report.partial.jsonl", "blocked"):
                with self.subTest(obstruction=obstruction):
                    existing = root / obstruction
                    existing.write_text("preserve")
                    output = (existing if obstruction == "blocked" else root) / "report.json"
                    try:
                        self.assertEqual(runner.main(["--client", "codex", "--live", "--installer", "i",
                                                      "--bundle", "b", "--output", str(output)]), 2)
                        launch.assert_not_called()
                        self.assertEqual(existing.read_text(), "preserve")
                    finally:
                        existing.unlink()


if __name__ == "__main__":
    unittest.main()
