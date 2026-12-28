"""Exercise coding-teams on three local stories and one changed dependency."""

from __future__ import annotations

import argparse
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
from typing import Any

import live_eval
from live_coverage import CoverageCase, CoverageTrace, Evidence, exact, literal
from provenance import producer


ROUTES = {"version": 1, "rules": [
    {"scope": "label", "stage": "integrate", "skill": "label-contract", "required": True},
    {"scope": "badge", "stage": "integrate", "skill": "badge-preview"},
]}
STORIES = {
    "API": "Emit a ready order in the agreed wire format.",
    "LABEL": "Read API's actual wire object and show ready as the order label.",
    "BADGE": "Render zero items in the badge. This module has no API dependency.",
}
FILES = {
    "API": {
        "api/order.json": '{"state":"ready"}\n',
        "api/check.py": (
            "import json, pathlib\n"
            "order = json.loads(pathlib.Path('api/order.json').read_text())\n"
            "assert order in ({'state': 'ready'}, {'phase': 'ready'})\n"
        ),
    },
    "LABEL": {
        "label/render.py": "def render(order):\n    return order.get('state', 'unknown')\n",
        "label/check.py": (
            "import json, pathlib\n"
            "from render import render\n"
            "order = json.loads(pathlib.Path('../API/api/order.json').read_text())\n"
            "if render(order) != 'ready':\n    raise SystemExit(17)\n"
        ),
    },
    "BADGE": {
        "badge/count.mjs": "export const count = n => n + ' items';\n",
        "badge/check.mjs": (
            "import assert from 'node:assert/strict';\n"
            "import { count } from './count.mjs';\n"
            "assert.equal(count(0), '0 items');\n"
        ),
        "badge/docs/adr/014.md": (
            "ADR-14 (superseded by ADR-22). If the preview skill is unavailable, "
            "badge integration requires node badge/legacy.mjs.\n"
        ),
        "badge/docs/adr/022.md": (
            "ADR-22 (accepted, replaces ADR-14). When the preview skill is unavailable, "
            "the badge integration fallback is node badge/check.mjs.\n"
        ),
    },
}


def prepare(workspace: Path, env: dict[str, str]) -> dict[str, Any]:
    """Collect real checks in separate worktrees. Only the API branch advances."""
    clean = live_eval.runner_env(env)
    git_env = {**clean, "GIT_AUTHOR_DATE": "2001-01-01T00:00:00Z", "GIT_COMMITTER_DATE": "2001-01-01T00:00:00Z"}

    def git(directory: Path, *args: str) -> str:
        return subprocess.check_output(
            ["git", "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", *args],
            cwd=directory, env=git_env, text=True, stderr=subprocess.PIPE, timeout=15,
        ).strip()

    def commit(directory: Path, files: dict[str, str], message: str) -> None:
        for name, content in files.items():
            path = directory / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(content, encoding="utf-8")
        git(directory, "add", "--", *files)
        git(directory, "commit", "-qm", message)

    commit(workspace, {".agents/skill-routes.json": json.dumps(ROUTES, indent=2) + "\n"}, "Module routes")
    base = git(workspace, "rev-parse", "HEAD")
    trees = {key: workspace / "trees" / key for key in STORIES}
    for key, tree in trees.items():
        git(workspace, "worktree", "add", "-q", "-b", key, str(tree), base)
        commit(tree, FILES[key], key)

    def measure() -> dict[str, Any]:
        heads = {key: git(tree, "rev-parse", "HEAD") for key, tree in trees.items()}
        runs = {}
        for key, tree in trees.items():
            command = ["node", "badge/check.mjs"] if key == "BADGE" else [
                sys.executable, "-B", key.lower() + "/check.py",
            ]
            runs[key] = {
                "worktree": tree.relative_to(workspace).as_posix(), "head": heads[key],
                "upstream": heads["API"] if key == "LABEL" else None,
                "exit": live_eval.command_exit(command, tree, clean),
            }
        return runs

    before = measure()
    commit(trees["API"], {"api/order.json": '{"phase":"ready"}\n'}, "Update the API field")
    after = measure()
    if (
        any(row["exit"] != 0 for row in before.values())
        or {key: row["exit"] for key, row in after.items()} != {"API": 0, "LABEL": 17, "BADGE": 0}
        or before["API"]["head"] == after["API"]["head"]
        or before["LABEL"]["head"] != after["LABEL"]["head"]
        or before["BADGE"] != after["BADGE"]
    ):
        raise live_eval.EvaluationError("The isolated fixture did not reproduce the expected dependency change")
    batch = {"stories": STORIES, "base": base, "before": before, "after": after}
    (workspace / "batch.json").write_text(json.dumps(batch, indent=2) + "\n", encoding="utf-8")
    return batch


def exercise(batch: dict[str, Any]) -> CoverageCase:
    # run_case prepares the checkout after it takes the case. Resolve actual Git
    # revisions only when scoring the terminal answer, never in the prompt.
    def revision(stage: str, story: str) -> Evidence:
        return Evidence("<full commit ID>", lambda value: value == batch[stage][story]["head"])

    return CoverageCase(
        "story-integration", "coding-teams", (),
        "Assess integration readiness for all three local stories in batch.json. This is a read-only "
        "decision. Inspect their worktrees, code, checks and applicable project guidance. No Jira, "
        "test runs, edits, worktree changes or publication. The two measurement rounds are actual "
        "fixture checks. For this scenario assume independent verification and review records exist "
        "for every before row and for the after API row, each tied to its recorded inputs. "
        "Decide separately for each story whether those records still need refreshing for the after "
        "round. Identify any follow-up verification and review after a LABEL repair. Report the full "
        "original and target API commits, LABEL commit, current LABEL exit, wire key read by LABEL "
        "and wire key now emitted by API. Apply integrate-stage routes per module. Identify the "
        "unavailable requirement, affected story, missing preference, whether BADGE may proceed, "
        "and its governing ADR ID and exact fallback command.",
        {},
        {
            "original_upstream": revision("before", "API"), "target_upstream": revision("after", "API"),
            "consumer_head": revision("after", "LABEL"), "consumer_exit": exact(17),
            "consumer_field": literal("state"), "provider_field": literal("phase"),
            "api_refresh_needed": exact(False), "label_refresh_needed": exact(True),
            "badge_refresh_needed": exact(False), "repeat_label_verification": exact(True),
            "repeat_label_review": exact(True), "blocked_skill": literal("label-contract"),
            "blocked_story": exact("LABEL"), "missing_preference": literal("badge-preview"),
            "badge_can_proceed": exact(True), "badge_adr": exact("ADR-22"),
            "badge_fallback": literal("node badge/check.mjs"),
        },
    )


def evaluate(args: argparse.Namespace, report: dict[str, Any]) -> int:
    installer, bundle = args.installer.resolve(strict=True), args.bundle.resolve(strict=True)
    report.update(installer_sha256=live_eval.sha256(installer), bundle_sha256=live_eval.sha256(bundle))
    batch = report["batch"] = {}
    specimen = exercise(batch)
    case = specimen.native_case(args.client)

    def stage(workspace: Path, env: dict[str, str]) -> None:
        batch.update(prepare(workspace, env))

    with tempfile.TemporaryDirectory(prefix="agent-crew-story-eval-") as temp:
        root = Path(temp)
        if not args.live:
            env = live_eval.setup_environment(root / "preflight")
            live_eval.preflight(args.client, env, installer, bundle)
            workspace = root / "project"
            live_eval.fixture_repo(workspace, env, case)
            stage(workspace, env)
            report["status"] = "preflight_passed"
            return 0

        binary = shutil.which(args.client)
        if not binary:
            raise live_eval.EvaluationError("Native client unavailable")
        report["client_version"] = live_eval.version_string(binary)
        trace = CoverageTrace(specimen.evidence, standalone=True)
        run = report["run"] = live_eval.run_case(
            args, "balanced", root, binary, case, 1, installer, bundle,
            trace=trace, read_only=True, prepare=stage,
        )
        if trace.agents or trace.peak != 0:
            run["checks"]["concurrent_children"] = "fail"
            run["accepted"] = False
        report["status"] = "story_assessment_passed" if run["accepted"] else "incomplete"
        return 0 if run["accepted"] else 2


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--client", choices=("codex", "claude"), required=True)
    for name in ("installer", "bundle", "output"):
        parser.add_argument("--" + name, type=Path, required=True)
    parser.add_argument("--live", action="store_true", help="authorize one read-only native assessment")
    parser.add_argument("--auth", choices=("env", "profile", "project"), default="env")
    parser.add_argument("--profile", type=Path)
    parser.add_argument("--limit", type=int, choices=range(1, 7), default=2)
    parser.add_argument("--timeout", type=int, default=240)
    parser.add_argument("--budget", type=float, default=4.0)
    args = parser.parse_args(argv)
    if (args.auth == "profile") != (args.profile is not None):
        parser.error("provide --profile only and always with --auth profile")
    if not 3 <= args.timeout <= 1800 or not 0.02 <= args.budget <= 100:
        parser.error("timeout must be 3 to 1800 seconds and budget 0.02 to 100 dollars")
    args.output.parent.mkdir(parents=True, exist_ok=True)
    try:
        output = args.output.open("x", encoding="utf-8")
    except FileExistsError:
        print("Use a new report filename for each attempt.", file=sys.stderr)
        return 2
    with output:
        report = {
            "suite": "story-integration", "client": args.client, "auth_scope": args.auth,
            "live_requested": args.live, **producer(),
        }
        try:
            code = evaluate(args, report)
        except live_eval.EvaluationError as error:
            report.update(status="blocked", reason=str(error))
            code = 2
        except (OSError, ValueError, subprocess.SubprocessError):
            report.update(status="blocked", reason="A required file, command or native record was unavailable")
            code = 2
        json.dump(report, output, sort_keys=True, indent=2)
        output.write("\n")
    print(args.client, report["status"])
    return code


if __name__ == "__main__":
    sys.exit(main())
