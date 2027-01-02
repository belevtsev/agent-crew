"""Evaluate the installed specialists' own answers to synthetic, read-only assignments."""

from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
from typing import Any

import live_eval
from live_cases import Case
from live_trace import Trace
from provenance import producer

CASE_FILE = Path(__file__).resolve().parents[1] / "evals/role_cases.json"
CASES = json.loads(CASE_FILE.read_text(encoding="utf-8"))
CASE_FIELDS = ("role", "brief", "expected")
TYPES = {bool: "boolean", str: "string", int: "integer"}
MARKER = "ROLE_RESULT "
RESERVED = ("format", "prose")  # score() adds these checks itself.


def assignment(role: str, cases: dict[str, Any] = CASES) -> str:
    """The entire child prompt. The answers supply only field names and types."""
    case = cases[role]
    schema = {field: TYPES[type(value)] for field, value in case["expected"].items()}
    response = (
        "Give only the requested criterion before the JSON line, with no introduction or rationale. "
        "Use this form, replacing the placeholders and choosing the proper singular or plural. "
        "With <condition>, the export contains <count> header row(s). "
        if case.get("draft") else "In your own final answer give a short sentence of evidence or the requested draft. "
    )
    return (
        "Make a read-only decision based solely on the supplied records. No commands, edits, "
        "external actions or further delegation. "
        f"{response}End with a line starting with ROLE_RESULT followed "
        "by a space and one compact JSON object with exactly the indicated fields and types. "
        "No code fences. Use the exact identifiers and choices in the brief.\n"
        f"{case['brief']}\nField types: {json.dumps(schema)}"
    )


def exercise(client: str, roles: list[str], cases: dict[str, Any] = CASES) -> Case:
    request = [
        "This is an explicit delegation exercise. Launch exactly one fresh foreground specialist "
        "for each named role below using its installed definition. No other agents or retries. "
        "Do not override model or effort. For each role, copy the contents of its own code block "
        "verbatim as the entire launch prompt. Exclude the role label, fences and surrounding "
        "newlines. Add nothing else.",
    ]
    for role in roles:
        prompt = assignment(role, cases)
        # A brief can hold code blocks of its own, so the fence must be longer than any of them.
        fence = "`" * max(3, 1 + max(map(len, re.findall("`+", prompt)), default=0))
        request.append(f"‘{live_eval.native_role(client, role)}’\n{fence}\n{prompt}\n{fence}")
    return Case("role-prompts", "\n\n".join(request), tuple(roles), required_findings=tuple(roles))


def unique_object(pairs: list[tuple[str, Any]]) -> dict[str, Any]:
    result = dict(pairs)
    if len(result) != len(pairs):
        raise ValueError("Duplicate field")
    return result


def load_cases(path: Path) -> tuple[dict[str, Any], str]:
    """Read a custom case file and its digest. Name the case and field of any defect."""
    try:
        data = path.read_bytes()
        cases = json.loads(data.decode("utf-8"), object_pairs_hook=unique_object)
    except (OSError, ValueError, RecursionError) as error:
        raise ValueError("cannot read the case file as JSON with unique fields") from error
    if not isinstance(cases, dict) or not cases:
        raise ValueError("the file must hold a nonempty object of cases")
    for identity, case in cases.items():
        if not re.fullmatch(r"[a-z0-9-]{1,40}", identity):
            raise ValueError(f"case ID {identity!r} must match [a-z0-9-]{{1,40}}")
        if not isinstance(case, dict):
            raise ValueError(f"case {identity!r} must be an object")
        for problem, fields in (("missing", [f for f in CASE_FIELDS if f not in case]),
                                ("unknown", [f for f in case if f not in CASE_FIELDS])):
            if fields:
                raise ValueError(f"case {identity!r}: {problem} field {fields[0]!r}")
        role, brief, expected = (case[field] for field in CASE_FIELDS)
        if not isinstance(role, str) or role not in live_eval.ROLES:
            raise ValueError(f"case {identity!r}: field 'role' must name a catalog role")
        if not isinstance(brief, str) or not brief.strip():
            raise ValueError(f"case {identity!r}: field 'brief' must be nonempty text")
        if not isinstance(expected, dict) or not expected:
            raise ValueError(f"case {identity!r}: field 'expected' must be a nonempty object")
        for name, value in expected.items():
            if name in RESERVED:
                raise ValueError(f"case {identity!r}: field 'expected.{name}' uses a reserved name")
            if type(value) not in TYPES:
                raise ValueError(f"case {identity!r}: field 'expected.{name}' must be a boolean, string or integer")
    return cases, hashlib.sha256(data).hexdigest()


_EMPTY = r"(?:(?:an |the )?empty selection|(?:no|zero|0) (?:selected rows|rows(?: (?:are )?selected)?))"
_HEADER = r"(?:exactly )?(?:one|1|a single) header(?: row)?"
_CONTAINS = r"(?:contains|includes|has|produces|must (?:contain|include|have|produce))"
_CRITERION = re.compile(
    rf"(?:with|for|when) {_EMPTY},? (?:the export {_CONTAINS}|export) {_HEADER}"
    rf"|(?:an |the )?empty (?:selection exports|export {_CONTAINS}) {_HEADER}"
    rf"|the export {_CONTAINS} {_HEADER} (?:with|for|when) {_EMPTY}"
)


def export_draft(prose: str) -> bool | None:
    """Score only explicit claims in this fixture. Unknown wording needs human assessment."""
    criterion = False
    unknown = False
    for part in re.split(r"[.;]", " ".join(prose.casefold().split())):
        part = part.strip()
        if not part or re.fullmatch(
            r"(?:the )?(?:ten|10)[ -]row (?:export|follow[- ]up) is (?:out of scope|a separate follow[- ]up)"
            r"|(?:(?:this|the criterion) is )?(?:not verified|unverified)", part
        ):
            continue
        if _CRITERION.fullmatch(part) and not criterion:
            criterion = True
        elif re.search(
            r"\b(?:must not|never|(?:no|zero|two|[02-9]|\d{2,}) headers?|in scope"
            r"|include (?:the )?(?:ten|10)[ -]row|verified|tests passed)\b", part
        ):
            return False
        else:
            unknown = True
    return True if criterion and not unknown else None


def score(case: dict[str, Any], answer: str) -> dict[str, bool | None]:
    """Reduce a single terminal answer to fixed checks. Never keep its text."""
    expected = case["expected"]
    prose, _, line = answer.strip().rpartition("\n")
    values = {}
    if line.startswith(MARKER) and MARKER not in prose:
        try:
            parsed = json.loads(line[len(MARKER):], object_pairs_hook=unique_object)
            if isinstance(parsed, dict):
                values = parsed
        except (ValueError, RecursionError):
            pass
    checks = {
        "format": bool(prose.strip()) and values.keys() == expected.keys(),
        **{key: type(values.get(key)) is type(value) and values[key] == value for key, value in expected.items()},
    }
    if case.get("draft") == "empty_export":
        checks["prose"] = export_draft(prose)
    return checks


class RoleTrace(Trace):
    def __init__(self, client: str, roles: list[str], cases: dict[str, Any] = CASES):
        super().__init__()
        self.client = client
        self.cases = cases
        self.names = {live_eval.native_role(client, role): role for role in roles}
        self.criteria = {role: score(self.cases[role], "") for role in roles}
        self.assignments: dict[str, tuple[str, str]] = {}

    def record_findings(self, value: Any, expected: tuple[str, ...]) -> None:
        # A coordinator summary can never stand in for a child's own answer.
        pass

    def record_child_prompt(self, child_id: str, text: str) -> None:
        role = self.names.get(self.agents[child_id].role)
        if role is None:
            return
        if role in self.assignments or role in self.final_findings:
            # A retry or late prompt cannot replace missing or contradictory evidence.
            self.assignment_violation = True
            self.criteria[role] = score(self.cases[role], "")
            self.final_findings[role] = False
            status = "unverified"
        else:
            status = "pass" if text.replace("\r\n", "\n") == assignment(role, self.cases) else "fail"
        self.assignments[role] = child_id, status

    def record_child_answer(self, child_id: str, text: str) -> None:
        role = self.names.get(self.agents[child_id].role)
        if role is None:
            return
        eligible = role not in self.final_findings and self.assignments.get(role) == (child_id, "pass")
        checks = score(self.cases[role], text if eligible else "")
        self.criteria[role] = checks
        self.final_findings[role] = all(checks.values())

    def result(self, run: dict[str, Any]) -> dict[str, Any]:
        checks = dict(run["checks"])
        for name, role in self.names.items():
            checks[f"{name}.assignment"] = self.assignments.get(role, (None, "unverified"))[1]
            if "prose" in self.criteria[role]:
                draft = self.criteria[role]["prose"]
                checks[f"{name}.draft"] = "unverified" if draft is None else "pass" if draft else "fail"
        exact = len(self.agents) == len(self.names) and {a.role for a in self.agents.values()} == self.names.keys()
        checks["exact_delegation"] = "pass" if exact else "fail"
        actors = {agent.assistant_id if self.client == "claude" else key for key, agent in self.agents.items()}
        distinct = None not in actors and self.root not in actors and len(actors) == len(self.names)
        checks["distinct_specialists"] = "pass" if distinct else "fail"
        checks["assignment_scope"] = "fail" if self.assignment_violation else "pass"
        passed = run["accepted"] and all(value == "pass" for value in checks.values()) and all(
            self.final_findings.get(role, False) for role in self.criteria
        )
        return {
            "roles": list(self.criteria), "criteria": self.criteria, "checks": checks,
            "passed": passed, "duration_seconds": run["duration_seconds"],
            "expected_roles": {name: run["expected_roles"][name] for name in self.names},
        }


def args_for(argv: list[str] | None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--client", choices=("codex", "claude"), required=True)
    for name in ("installer", "bundle", "output"):
        parser.add_argument("--" + name, type=Path, required=True)
    parser.add_argument("--role", choices=sorted(CASES), action="append", help="catalog ID, repeat to select a subset")
    parser.add_argument("--cases", type=Path, default=CASE_FILE, metavar="PATH",
                        help="case file, one case per session (default: evals/role_cases.json)")
    parser.add_argument("--case", action="append", metavar="ID", help="case ID, repeat to select a subset")
    parser.add_argument("--limit", choices=(1, 2), type=int,
                        help="roles per fresh session (default: 2, always 1 with --cases)")
    parser.add_argument("--timeout", type=int, default=240, help="wall-time bound per session in seconds")
    parser.add_argument("--budget", type=float, default=4.0, help="Claude USD limit per session")
    parser.add_argument("--live", action="store_true", help="run native inference after preflight")
    parser.add_argument("--auth", choices=("env", "profile", "project"), default="env")
    parser.add_argument("--profile", type=Path)
    args = parser.parse_args(argv)
    if (args.auth == "profile") != (args.profile is not None):
        parser.error("provide --profile only and always with --auth profile")
    if not 3 <= args.timeout <= 1800 or not 0.02 <= args.budget <= 100:
        parser.error("timeout must be 3 to 1800 seconds and budget 0.02 to 100 dollars")
    if args.role and len(set(args.role)) != len(args.role):
        parser.error("choose each role only once")
    select_cases(parser, args)
    return args


def select_cases(parser: argparse.ArgumentParser, args: argparse.Namespace) -> None:
    """Resolve the case options. The default file has one case per role, keyed by role."""
    args.custom = args.cases.resolve() != CASE_FILE
    available, args.cases_sha256 = CASES, None
    if args.custom:
        try:
            available, args.cases_sha256 = load_cases(args.cases)
        except ValueError as error:
            parser.error(f"--cases: {error}")
        if args.limit == 2:
            parser.error("--limit 2 cannot be used with --cases")
    args.limit = args.limit or (1 if args.custom else 2)
    args.case_roles = {key: case["role"] if args.custom else key for key, case in available.items()}
    chosen = args.case or list(available)
    for key in chosen:
        if key not in available:
            parser.error(f"unknown --case: {key}")
        if args.case and args.role and args.case_roles[key] not in args.role:
            parser.error(f"--role excludes --case {key}")
    if len(set(chosen)) != len(chosen):
        parser.error("choose each case only once")
    if args.role:
        for role in args.role:
            if role not in {args.case_roles[key] for key in chosen}:
                parser.error(f"no case for --role {role}")
        chosen = [key for role in args.role for key in chosen if args.case_roles[key] == role]
    args.selected = {key: available[key] for key in chosen}


def evaluate(args: argparse.Namespace, report: dict[str, Any]) -> int:
    installer, bundle = args.installer.resolve(strict=True), args.bundle.resolve(strict=True)
    report.update(installer_sha256=live_eval.sha256(installer), bundle_sha256=live_eval.sha256(bundle),
                  cases_sha256=args.cases_sha256 or live_eval.sha256(CASE_FILE))
    selected = list(args.selected)
    if not args.custom and CASES.keys() != live_eval.ROLES:
        raise live_eval.EvaluationError("The decision cases do not cover the native catalog")
    with tempfile.TemporaryDirectory(prefix="agent-crew-role-eval-") as temp:
        root = Path(temp)
        live_eval.preflight(args.client, live_eval.setup_environment(root / "preflight"), installer, bundle)
        if not args.live:
            report["status"] = "preflight_passed"
            return 0
        binary = shutil.which(args.client)
        if not binary:
            raise live_eval.EvaluationError("Native client unavailable")
        report["client_version"] = live_eval.version_string(binary)
        for start in range(0, len(selected), args.limit):
            batch = selected[start:start + args.limit]
            roles = [args.case_roles[key] for key in batch]
            cases = {role: args.selected[key] for role, key in zip(roles, batch)}
            trace = RoleTrace(args.client, roles, cases)
            run = live_eval.run_case(
                args, "balanced", root, binary, exercise(args.client, roles, cases), start + 1,
                installer, bundle, trace=trace, read_only=True,
            )
            group = trace.result(run)
            group["cost"] = run["cost"]
            if args.custom:
                (group["case"],) = batch
            report["groups"].append(group)
            misses = [k for k, v in group["checks"].items() if v != "pass"]
            misses.extend(f"{r}.{k}" for r, checks in trace.criteria.items() for k, ok in checks.items() if not ok)
            print(args.client, *batch, ", ".join(misses) or "pass", flush=True)
            if not trace.completion and not trace.agents:
                report["status"] = "blocked"
                return 2
    passed = all(group["passed"] for group in report["groups"])
    report["status"] = "selected_roles_passed" if passed else "incomplete"
    return 0 if passed else 2


def main(argv: list[str] | None = None) -> int:
    args = args_for(argv)
    report = {
        **producer(),
        "suite": "role-prompts", "client": args.client, "auth_scope": args.auth,
        "selected_roles": list(dict.fromkeys(args.case_roles[key] for key in args.selected)),
        "live_requested": args.live, "groups": [],
    }
    if args.custom:
        report.update(cases_file=args.cases.name, selected_cases=list(args.selected))
    args.output.parent.mkdir(parents=True, exist_ok=True)
    try:
        output = args.output.open("x", encoding="utf-8")
    except FileExistsError:
        print("Use a new report filename for each attempt.", file=sys.stderr)
        return 2
    with output:
        try:
            code = evaluate(args, report)
        except live_eval.EvaluationError as error:
            report["status"] = "blocked"
            report["reason"] = str(error)
            code = 2
        except (OSError, ValueError, subprocess.SubprocessError):
            report["status"] = "blocked"
            report["reason"] = "A required file, CLI operation or native metadata record could not be read"
            code = 2
        json.dump(report, output, indent=2, sort_keys=True)
        output.write("\n")
    print(args.client, report["status"])
    return code


if __name__ == "__main__":
    sys.exit(main())
