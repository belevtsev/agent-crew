"""Exercise the packaged route contract and scoped preferences on both clients."""

import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import unittest

from tools import build, routing_examples


STAGES = (
    "intake", "discover", "plan", "design", "reproduce", "implement", "verify", "debug",
    "integrate", "review", "risk-review", "document", "diagram", "audit", "report", "deliver",
)


def rule(scope, skill, stage="review", required=False):
    return {"scope": scope, "skill": skill, "stage": stage, "required": required}


class RoutingTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.payload = build.payload()

    def setUp(self):
        tmp = tempfile.TemporaryDirectory(prefix="skill routing ")
        self.addCleanup(tmp.cleanup)
        self.work = Path(tmp.name).resolve()
        self.root = self.work / "project checkout"
        self.root.mkdir()
        self.env = {"HOME": str(self.work), "PATH": os.environ["PATH"], "GIT_CONFIG_NOSYSTEM": "1"}
        self.git("init", "-q")
        self.file = self.root / ".agents/skill-routes.json"
        self.file.parent.mkdir()
        self.scripts = {}
        for client in build.PLATFORMS:
            script = self.work / client / "route-skills.mjs"
            script.parent.mkdir()
            script.write_bytes(self.payload[f"{client}/skills/agent-crew/scripts/route-skills.mjs"])
            self.scripts[client] = script

    def git(self, *args):
        subprocess.run(["git", *args], cwd=self.root, env=self.env, check=True, capture_output=True)

    def write(self, *rules):
        self.file.write_text(json.dumps({"version": 1, "rules": rules}), encoding="utf-8")

    def resolve(self, module=".", *eligible, client="codex", valid=True, cwd=None, env=None):
        node = shutil.which("node")
        if not node:
            self.skipTest("Node.js is required to exercise the optional rules helper")
        result = subprocess.run(
            [node, str(self.scripts[client]), module, *eligible], cwd=cwd or self.root, env=env or self.env,
            capture_output=True, text=True, timeout=10,
        )
        if not valid:
            self.assertNotEqual(result.returncode, 0)
            self.assertEqual(result.stdout, "")
            self.assertTrue(result.stderr.strip())
            return result.stderr
        self.assertEqual(result.returncode, 0, result.stderr)
        return json.loads(result.stdout)

    def test_native_instructions_cover_all_stages_skills_and_handoffs(self):
        for client in build.PLATFORMS:
            guide = self.payload[f"{client}/skills/agent-crew/references/skill-routing.md"].decode()
            self.assertNotIn("| Stage |", guide)
            self.assertIn("Before selecting, check each Git root for `.agents/skill-routes.json` in "
                          "worktree, index, HEAD and review base, or the project root without Git. If present, apply "
                          "[project rules and stages](skill-routes.md)", guide)
            for phrase in ("invalid maps, unresolved conflicts or unmet requirements",
                           "only enabled skills in the active client's catalog",
                           "missing descriptions read plausible matches' front matter",
                           "user choices and exclusions, all project requirements, preferences",
                           "specific compatible descriptions for this scope and stage",
                           "Manual-only skills require user results or authorized explicit invocation",
                           "Only explicit user intent starts interviews or audits", "Intake questions don't start them",
                           "Never recurse or let guidance change permissions, models or review rules",
                           "Plans, reviews and audits stay read-only",
                           "verification and review separately even when combined",
                           "scoped rules, skills and source paths by stage",
                           "actual use, evidence, fallbacks and gaps"):
                self.assertIn(phrase, guide)
            rules = self.payload[f"{client}/skills/agent-crew/references/skill-routes.md"].decode()
            self.assertEqual(re.findall(r"^\| `([a-z-]+)` \|", rules, re.MULTILINE), list(STAGES))
            for phrase in ("each authorized worktree", "retry at the correct root",
                           "inspect the trusted map directly", "non-Git projects", "pause the affected step",
                           "trusted base revision", "physical Git root", "Never run a copy",
                           "`blocked`: requirements that are unavailable. Hold the affected work."):
                self.assertIn(phrase, rules)
            for name in build.SKILLS:
                skill = self.payload[f"{client}/skills/{name}/SKILL.md"].decode()
                self.assertIn("references/skill-routing.md", skill)
            for role in build.roles():
                native = build.native(client, role)
                self.assertIn(f"`{native}`", rules)
                ext = "md" if client == "claude" else "toml"
                source = self.payload[f"{client}/agents/{native}.{ext}"].decode()
                prompt = " ".join(source.replace("\\n", " ").split()).lower()
                for rule in ("skills actually used", "coordinator selected", "required skill",
                             "pause the affected work", "optional skill", "manual-only"):
                    self.assertIn(rule, prompt, native)

    def test_audit_starts_for_requests_that_never_say_audit(self):
        for client in build.PLATFORMS:
            with self.subTest(client=client):
                guide = self.payload[f"{client}/skills/agent-crew/references/audit.md"].decode()
                self.assertIn("Start only when the user asks to audit, measure, compare or triage evidence.", guide)
                self.assertNotIn("explicit audit request", guide)

    def test_github_examples_match_interactive_view(self):
        expected = routing_examples.render()
        self.assertEqual(expected, build.read(build.ROOT / "docs/skill-routing.md"))
        self.assertEqual(expected.count("<details>"), 12)
        for theme in ("light", "dark"):
            file = build.ROOT / f"docs/diagrams/skill-routing-{theme}.png"
            self.assertIn(file.relative_to(build.ROOT).as_posix(), build.read(build.ROOT / "README.md"))
            self.assertTrue(file.read_bytes().startswith(b"\x89PNG\r\n\x1a\n"))

    def test_only_bounded_read_only_intake_can_precede_criteria(self):
        for client in build.PLATFORMS:
            with self.subTest(client=client):
                base = f"{client}/skills/agent-crew"
                intake = self.payload[f"{base}/SKILL.md"].decode().split("## 2.")[0]
                explorer = build.native(client, "context_explorer")
                self.assertIn(f"Only bounded read-only intake (`lookup`, `{explorer}`, `jira`, `github`) "
                              "may precede stating observable criteria", intake)
                handoff = self.payload[f"{base}/references/assignments.md"].decode()
                self.assertIn("For read-only intake only", handoff)
                self.assertIn("Mark unknowns.", handoff)
                self.assertIn("target, question, permitted reads and evidence to return", handoff)
                guide = self.payload[f"{base}/references/skill-routes.md"].decode()
                stage = next(line for line in guide.splitlines() if line.startswith("| `intake`"))
                self.assertIn("`jira`", stage)
                self.assertIn("`github`", stage)

    def test_refresh_only_affected_paths_before_work_handoff_and_freeze(self):
        for client in build.PLATFORMS:
            base = f"{client}/skills"
            for name in build.SKILLS:
                with self.subTest(client=client, skill=name):
                    entry = self.payload[f"{base}/{name}/SKILL.md"].decode()
                    self.assertIn("each affected directory", entry)
                    self.assertNotIn("once per module", entry)
            with self.subTest(client=client):
                refs = f"{base}/agent-crew/references"
                routing = self.payload[f"{refs}/skill-routing.md"].decode()
                self.assertIn("Before work or handoff", routing)
                self.assertIn("each affected directory and stage per checkout", routing)
                self.assertIn("new paths within modules", routing)
                self.assertIn("both sides of moves (base for vanished sources)", routing)
                self.assertIn("Before freezing, check actual paths and satisfy missed requirements", routing)
                self.assertIn("Reuse unaffected scopes", routing)
                self.assertIn("checkout, revision, guidance (even uncommitted), stage or skill changes", routing)
                rules = self.payload[f"{refs}/skill-routes.md"].decode()
                self.assertIn("each affected directory", rules)
                handoff = self.payload[f"{refs}/assignments.md"].decode()
                self.assertIn("report new paths before working on them", handoff)

    def test_move_within_module_needs_guides_and_rules_for_both_directories(self):
        src, dst = "orders/draft", "orders/final"
        self.write(rule(src, "draft-review", required=True), rule(dst, "final-review", required=True))
        for path in (src, dst):
            (self.root / path).mkdir(parents=True)
            (self.root / path / "README.md").write_text("Local guidance")
        for client, resolver in self.scripts.items():
            helper = resolver.with_name("find-guidelines.mjs")
            helper.write_bytes(self.payload[f"{client}/skills/agent-crew/scripts/{helper.name}"])
            for path, expected in (("orders", []), (src, ["draft-review"]), (dst, ["final-review"])):
                with self.subTest(client=client, path=path):
                    stages = self.resolve(path, client=client)["stages"]
                    self.assertEqual(stages.get("review", {}).get("blocked", []), expected)
                    guides = subprocess.run(["node", str(helper), path], cwd=self.root, env=self.env,
                                            text=True, capture_output=True, check=True, timeout=10)
                    self.assertEqual(json.loads(guides.stdout), [f"{path}/README.md"] if expected else [])

    def test_delivery_examples_document_then_verify_then_review(self):
        html = build.read(build.ROOT / "docs/skill-routing.html")
        marker = '<script type="application/json" id="routing-examples">'
        workflows = json.loads(html.split(marker, 1)[1].split("</script>", 1)[0])["workflows"]
        for workflow in ("change", "stories"):
            with self.subTest(workflow=workflow):
                steps = {title.split()[0]: (index, rule.lower())
                         for index, (title, _, _, rule) in enumerate(workflows[workflow])}
                order = [steps[stage][0] for stage in ("Document", "Freeze", "Verify", "Review", "Report")]
                self.assertEqual(order, sorted(order))
                self.assertIn("green", steps["Freeze"][1])
                self.assertIn("after verification", steps["Review"][1])
                self.assertIn("disposition", steps["Review"][1])

    def test_all_stages_accept_unfamiliar_names_in_both_clients(self):
        self.write(*(rule("cells/blue", f"hint-{s}", s) for s in STAGES),
                   *(rule("cells", f"must-{s}", s, required=True) for s in STAGES))
        eligible = [f"hint-{s}" for s in STAGES]
        for client in self.scripts:
            stages = self.resolve("cells/blue", *eligible, client=client)["stages"]
            self.assertEqual(set(stages), set(STAGES))
            for stage in STAGES:
                with self.subTest(client=client, stage=stage):
                    self.assertEqual(stages[stage]["preferred"], ["hint-" + stage])
                    self.assertEqual(stages[stage]["blocked"], ["must-" + stage])

    def test_narrow_preferences_and_accumulated_requirements(self):
        self.write(rule(".", "base"), rule(".", "policy", required=True),
                   rule("lib", "outer"), rule("lib/blue", "specific"),
                   rule("lib/blue", "other"), rule("lib/blue", "base", required=True),
                   rule("lib/blue", "policy"), rule("lib/blue", "specific"))
        result = self.resolve("lib/blue/nested", "base", "other", "outer", "specific", "policy")
        self.assertEqual(result["stages"]["review"]["preferred"], ["specific", "other", "outer"])
        self.assertCountEqual(result["stages"]["review"]["required"], ["base", "policy"])
        self.assertEqual(len(result["scopedNames"]), 5)

    def test_only_eligible_skills_apply_and_missing_requirements_are_local(self):
        self.write(rule("worker", "qa", "verify"), rule("worker", "extra", required=True),
                   rule("worker", "manual-only", "design"), rule("ui", "layout", "verify"))
        worker = self.resolve("worker", "qa", "layout")["stages"]
        self.assertEqual(worker["verify"]["preferred"], ["qa"])
        self.assertEqual(worker["design"]["missing"], ["manual-only"])
        self.assertEqual(worker["review"]["blocked"], ["extra"])
        self.assertEqual(worker["verify"]["blocked"], [])
        self.assertEqual(self.resolve("worker-two", "qa")["stages"], {})
        self.assertEqual(self.resolve("ui", "layout")["stages"]["verify"]["preferred"], ["layout"])
        self.write(rule("worker", "new-skill", "verify"))
        self.assertEqual(self.resolve("worker", "qa")["stages"]["verify"]["missing"], ["new-skill"])

    def test_no_rules_and_no_profile_side_effects(self):
        for client in self.scripts:
            self.assertEqual(self.resolve(client=client)["stages"], {})
        self.git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid",
                 "commit", "--allow-empty", "-qm", "Project without routes")
        for client in self.scripts:
            self.assertEqual(self.resolve(client=client)["stages"], {})
        self.file.parent.rmdir()
        before = list(self.root.rglob("*"))
        for client in self.scripts:
            self.assertEqual(self.resolve("sample module", "anything", client=client),
                             {"module": "sample module", "scopedNames": [], "stages": {}})
        self.assertEqual(before, list(self.root.rglob("*")))

    def test_missing_route_map_fails_when_it_is_only_in_the_index(self):
        self.write(rule(".", "review-policy", required=True))
        self.git("add", ".agents/skill-routes.json")
        self.file.unlink()
        for client in self.scripts:
            with self.subTest(client=client):
                self.assertIn(".agents/skill-routes.json", self.resolve(client=client, valid=False))

    def test_missing_route_map_fails_with_unstaged_and_staged_deletion(self):
        self.write(rule(".", "review-policy", required=True))
        self.git("add", ".agents/skill-routes.json")
        self.git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid",
                 "commit", "-qm", "Project routes")
        self.file.unlink()
        for client in self.scripts:
            with self.subTest(client=client, removal="unstaged"):
                self.assertIn(".agents/skill-routes.json", self.resolve(client=client, valid=False))
        self.file.parent.rmdir()
        self.git("add", "-u")
        for client in self.scripts:
            with self.subTest(client=client, removal="staged"):
                self.assertIn(".agents/skill-routes.json", self.resolve(client=client, valid=False))

    def test_sparse_checkout_cannot_hide_route_map(self):
        self.write(rule(".", "review-policy", required=True))
        (self.root / "service").mkdir()
        (self.root / "service/README.md").write_text("Included in sparse checkout\n")
        self.git("add", ".")
        self.git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid",
                 "commit", "-qm", "Project routes")
        self.git("sparse-checkout", "set", "--cone", "--sparse-index", "service")
        self.assertFalse(self.file.exists())
        for client in self.scripts:
            with self.subTest(client=client):
                self.assertIn(".agents/skill-routes.json", self.resolve("service", client=client, valid=False))

    def test_case_variant_route_map_is_tracked_only_where_it_names_the_same_file(self):
        self.file.parent.rmdir()
        alias = self.root / ".Agents/Skill-Routes.json"
        alias.parent.mkdir()
        alias.write_text(json.dumps({"version": 1, "rules": [rule(".", "mandatory-review", required=True)]}))
        module = self.root / "Services/Orders"
        module.mkdir(parents=True)
        (module / "README.md").write_text("Included in sparse checkout\n")
        self.git("add", ".")
        self.git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid",
                 "commit", "-qm", "Project routes with alternate casing")
        case_insensitive = self.file.exists()
        self.git("config", "core.ignoreCase", "false" if case_insensitive else "true")
        for client in self.scripts:
            with self.subTest(client=client, location="worktree"):
                stages = self.resolve("Services/Orders", client=client)["stages"]
                expected = ["mandatory-review"] if case_insensitive else []
                self.assertEqual(stages.get("review", {}).get("blocked", []), expected)

        self.git("sparse-checkout", "set", "--cone", "--sparse-index", "Services")
        self.assertFalse(alias.exists())
        for client in self.scripts:
            with self.subTest(client=client, location="sparse index"):
                result = self.resolve("Services/Orders", client=client, valid=not case_insensitive)
                if case_insensitive:
                    self.assertIn("Git tracks it in the index", result)
                else:
                    self.assertEqual(result["stages"], {})

        self.git("rm", "--cached", "--sparse", ".Agents/Skill-Routes.json")
        for client in self.scripts:
            with self.subTest(client=client, location="HEAD only"):
                result = self.resolve("Services/Orders", client=client, valid=not case_insensitive)
                if case_insensitive:
                    self.assertIn("Git tracks it in HEAD", result)
                else:
                    self.assertEqual(result["stages"], {})

    def test_existing_module_and_scope_use_filesystem_spelling_on_case_insensitive_volume(self):
        module = self.root / "Services/Orders"
        module.mkdir(parents=True)
        if not (self.root / "services/orders").exists():
            self.skipTest("This fixture filesystem is case-sensitive")
        self.write(rule("Services/Orders", "exact", required=True),
                   rule("services/orders", "case-variant", required=True),
                   rule("services/orders/Planned", "planned", required=True))
        for client in self.scripts:
            with self.subTest(client=client):
                result = self.resolve("services/orders/Planned", client=client)
                self.assertEqual(result["module"], "Services/Orders/Planned")
                self.assertEqual(result["stages"]["review"]["blocked"], ["planned", "exact", "case-variant"])
                result = self.resolve("Services/Orders/planned", client=client)
                self.assertEqual(result["stages"]["review"]["blocked"], ["exact", "case-variant"])

    def test_existing_case_sensitive_siblings_have_separate_rules(self):
        (self.root / "Service").mkdir()
        if (self.root / "service").exists():
            self.skipTest("This fixture filesystem does not allow case-sensitive siblings")
        (self.root / "service").mkdir()
        self.write(rule("Service", "upper", required=True), rule("service", "lower", required=True))
        for client in self.scripts:
            for module, skill in (("Service", "upper"), ("service", "lower")):
                with self.subTest(client=client, module=module):
                    result = self.resolve(module, client=client)
                    self.assertEqual(result["module"], module)
                    self.assertEqual(result["stages"]["review"]["blocked"], [skill])

    def test_linked_module_and_scope_paths_are_rejected(self):
        (self.root / "service/worker").mkdir(parents=True)
        (self.root / "alias").symlink_to("service", target_is_directory=True)
        (self.root / "dangling").symlink_to("missing", target_is_directory=True)
        for client in self.scripts:
            with self.subTest(client=client):
                self.write(rule("service", "review-policy", required=True))
                for module in ("alias", "alias/worker", "alias/planned", "dangling"):
                    self.assertIn("symlink", self.resolve(module, client=client, valid=False))
                for scope in ("alias", "alias/worker", "alias/planned", "dangling"):
                    self.write(rule(scope, "review-policy", required=True))
                    self.assertIn("symlink", self.resolve("service", client=client, valid=False))

    def test_wrong_directory_never_hides_an_applicable_requirement(self):
        self.write(rule("service", "review-policy", required=True), rule(".", "tests", "verify"))
        child = self.root / "service/order processing"
        child.mkdir(parents=True)
        misleading = child / ".agents/skill-routes.json"
        for client in self.scripts:
            with self.subTest(client=client):
                for cwd in (child, self.work):
                    self.assertIn("Git root", self.resolve(client=client, valid=False, cwd=cwd))
                misleading.parent.mkdir(exist_ok=True)
                misleading.write_text('{"version":1,"rules":[]}')
                self.assertIn("Git root", self.resolve(client=client, valid=False, cwd=child))
                misleading.unlink()
                for key in ("GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE"):
                    env = {**self.env, key: str(child)}
                    self.assertIn("Git root", self.resolve(client=client, valid=False, env=env))
                module = child.relative_to(self.root).as_posix()
                ready = self.resolve(module, "review-policy", client=client)["stages"]
                self.assertEqual(ready["review"]["required"], ["review-policy"])
                self.assertEqual(ready["verify"]["missing"], ["tests"])
                unavailable = self.resolve(module, client=client)["stages"]
                self.assertEqual(unavailable["review"]["blocked"], ["review-policy"])
                self.assertEqual(unavailable["verify"]["blocked"], [])
                self.assertNotIn("review", self.resolve("service-two", client=client)["stages"])

    def test_incomplete_git_output_requires_an_actionable_root_diagnostic(self):
        stub = self.work / "git"
        env = {**self.env, "PATH": f'{self.work}:{self.env["PATH"]}'}
        for command in ("pwd -P; echo warning >&2", "echo ./absent", "printf '\\377\\n'"):
            stub.write_text("#!/bin/sh\n" + command + "\n")
            stub.chmod(0o755)
            for client in self.scripts:
                with self.subTest(command=command, client=client):
                    self.assertIn("Git root", self.resolve(client=client, env=env, valid=False))

    def test_each_worktree_uses_its_own_rules(self):
        self.write(rule(".", "primary", required=True))
        self.git("add", ".agents")
        self.git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid",
                 "commit", "-qm", "Project routes")
        linked = self.work / "linked checkout"
        self.git("worktree", "add", "-q", "--detach", str(linked))
        (linked / ".agents/skill-routes.json").write_text(json.dumps({
            "version": 1, "rules": [rule(".", "linked", required=True)]}))
        for client in self.scripts:
            for cwd, expected in ((self.root, "primary"), (linked, "linked")):
                with self.subTest(client=client, cwd=cwd):
                    stages = self.resolve(client=client, cwd=cwd)["stages"]
                    self.assertEqual(stages["review"]["blocked"], [expected])

    def test_rejects_plugin_qualified_bundled_skills_without_blocking_other_plugins(self):
        self.write(rule(".", "other:coding-team"), rule(".", "agent-crew:extra"))
        selected = self.resolve(".", "other:coding-team", "agent-crew:extra")
        self.assertEqual(selected["stages"]["review"]["preferred"], ["other:coding-team", "agent-crew:extra"])
        for name in build.SKILLS:
            with self.subTest(name=name):
                self.write(rule(".", "agent-crew:" + name))
                self.resolve(".", "agent-crew:" + name, valid=False)

    def test_external_archify_can_be_selected_for_diagrams(self):
        self.write(rule(".", "archify", "diagram", required=True),
                   rule(".", "other:archify", "diagram"))
        for client in self.scripts:
            with self.subTest(client=client):
                stage = self.resolve(".", "archify", "other:archify", client=client)["stages"]["diagram"]
                self.assertEqual(stage["required"], ["archify"])
                self.assertEqual(stage["preferred"], ["other:archify"])
                self.assertEqual(stage["blocked"], [])

    def test_only_current_entry_is_reserved_by_the_route_helper(self):
        released_names = ("coding-team", "coding-teams", "clarify", "team-audit", "test-first")
        for client in self.scripts:
            for current in ("agent-crew", "agent-crew:agent-crew"):
                with self.subTest(client=client, current=current):
                    self.write(rule(".", current, required=True))
                    self.assertIn("skill", self.resolve(".", current, client=client, valid=False))
            with self.subTest(client=client):
                unrelated = (*released_names, "other:agent-crew")
                self.write(*(rule(".", name) for name in unrelated))
                selected = self.resolve(".", *unrelated, client=client)
                self.assertEqual(selected["stages"]["review"]["preferred"], list(unrelated))

    def test_reject_invalid_inputs_before_emitting_a_partial_plan(self):
        for scope in ("/external", "..", "a/../b", "", "dir/*", "foo//bar", "dir\\file", "./dir"):
            self.resolve(scope, valid=False)
            self.write(rule(scope, "optional"))
            self.resolve(valid=False)
        for bad in (rule(".", "example", "unknown"), rule(".", "user", required="false"),
                    rule(".", "tool;echo"), {**rule(".", "team"), "exec": "action"},
                    *(rule(".", name) for name in build.SKILLS)):
            self.write(rule(".", "valid"), bad)
            self.resolve(".", "valid", valid=False)
        for bad in ("{", '{"version":2,"rules":[]}', " " * 65537):
            self.file.write_text(bad)
            self.resolve(valid=False)

    def test_refuses_linked_rule_files_and_directories(self):
        self.write(rule(".", "hidden"))
        target = self.file.rename(self.root / "outside.json")
        self.file.symlink_to(target)
        self.resolve(valid=False)
        self.file.unlink()
        self.file.parent.rmdir()
        self.file.parent.symlink_to(self.root)
        self.resolve(valid=False)

    def test_rejects_duplicate_keys_and_malformed_utf8(self):
        for data in (
            b'{"version":1,"rules":[{}],"rules":[]}',
            b'{"version":1,"rules":[{"stage":"design","skill":"x","scope":".",'
            br'"required":true,"requir\u0065d":false}]}',
            b'{"version":1,"rules":[{"scope":"bad\xff","stage":"review","skill":"x"}]}',
        ):
            self.file.write_bytes(data)
            self.resolve(valid=False)
        self.write(rule("a", "tool:check"), rule("a", "tool:check", required=True))
        self.assertEqual(self.resolve("a")["stages"]["review"]["blocked"], ["tool:check"])
