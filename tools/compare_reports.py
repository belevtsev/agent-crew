"""Compare role-evaluation reports of two conditions, case by case. Never runs inference."""

from __future__ import annotations

import argparse
from fractions import Fraction
import json
from math import comb
from pathlib import Path
import random
import re
import sys
from typing import Any

CASE = re.compile(r"[a-z0-9-]{1,40}")
ROLE = re.compile(r"[a-z_]+")
LABEL = re.compile(r"[A-Za-z][A-Za-z_ -]{0,79}")
SHARED = ("auth_scope", "client_version", "evaluation_source_sha256")
WITHIN = ("bundle_sha256", "installer_sha256")


class Refusal(ValueError):
    """The reports cannot support a comparison. The message never quotes their content."""


def case_key(group: dict[str, Any]) -> str:
    if "case" in group:
        if isinstance(group["case"], str) and CASE.fullmatch(group["case"]):
            return group["case"]
    else:
        roles = group.get("roles")
        if isinstance(roles, list) and roles and all(isinstance(r, str) and ROLE.fullmatch(r) for r in roles):
            return "+".join(roles)
    raise Refusal("a session has no valid case ID or role names")


def outcomes(report: Any) -> dict[str, bool]:
    """Validate one report and reduce it to a result for each case."""
    if not isinstance(report, dict):
        raise Refusal("the file must hold a JSON object")
    if report.get("suite") != "role-prompts":
        raise Refusal("this is not a role evaluation report")
    if report.get("live_requested") is not True:
        raise Refusal("the report is not from a live run")
    if report.get("status") not in ("selected_roles_passed", "incomplete"):
        raise Refusal("the run did not finish")
    for field in ("client", "cases_sha256"):
        if not isinstance(report.get(field), str):
            raise Refusal(f"{field} is missing or is not text")
    groups = report.get("groups")
    if not isinstance(groups, list) or not groups:
        raise Refusal("the report has no sessions")
    found: dict[str, bool] = {}
    for group in groups:
        if not isinstance(group, dict) or not isinstance(group.get("passed"), bool):
            raise Refusal("a session has no boolean result")
        key = case_key(group)
        if key in found:
            raise Refusal(f"case {key} appears twice")
        found[key] = group["passed"]
    return found


def total_cost(reports: list[dict[str, Any]]) -> dict[str, Any] | None:
    """Add the session costs, or return None when any is missing, invalid or in another unit."""
    costs = [group.get("cost") for report in reports for group in report["groups"]]
    if not all(isinstance(cost, dict) for cost in costs):
        return None
    amounts = [cost.get("amount") for cost in costs]
    labels = [cost.get(field) for cost in costs for field in ("unit", "source")]
    if (not all(type(amount) in (int, float) for amount in amounts)
            or not all(isinstance(label, str) and LABEL.fullmatch(label) for label in labels)
            or len({(cost["unit"], cost["source"]) for cost in costs}) != 1):
        return None
    try:
        exact = [Fraction(amount) for amount in amounts]
        total = float(sum(exact))
    except (OverflowError, ValueError):  # Infinity, NaN or a total that no float can hold.
        return None
    return {"amount": total, "unit": labels[0], "source": labels[1]} if min(exact) >= 0 else None


def mcnemar(regressed: int, improved: int) -> Fraction:
    """Exact two-sided p over the discordant pairs."""
    pairs = regressed + improved
    tail = sum(comb(pairs, i) for i in range(min(regressed, improved) + 1))
    return min(Fraction(1), Fraction(2 * tail, 2 ** pairs))


def interval(differences: list[Fraction], scale: int, seed: int, boot: int) -> list[Fraction]:
    """Percentile 95% interval of the mean difference. Resample whole cases."""
    whole = [int(difference * scale) for difference in differences]  # Exact, and faster than fractions.
    generator = random.Random(seed)
    draws = sorted(sum(generator.choices(whole, k=len(whole))) for _ in range(boot))
    low = boot * 25 // 1000
    return [Fraction(draws[index], scale * len(whole)) for index in (low, boot - 1 - low)]


def compare(a: list[Any], b: list[Any], *, seed: int, boot: int) -> dict[str, Any]:
    """Compare two nonempty lists of reports. Each list holds the repeats of one condition."""
    sides = {"a": a, "b": b}
    results: dict[str, list[dict[str, bool]]] = {side: [] for side in sides}
    first = a[0]
    for side, reports in sides.items():
        for number, report in enumerate(reports, 1):
            try:
                found = outcomes(report)
                for field in ("client", "cases_sha256"):
                    if report[field] != first[field]:
                        raise Refusal(f"{field} differs from the first report")
                if results["a"] and found.keys() != results["a"][0].keys():
                    raise Refusal("the cases differ from the first report")
            except Refusal as error:
                raise Refusal(f"--{side} report {number}: {error}") from None
            results[side].append(found)
    keys = sorted(results["a"][0])
    cases = {key: {side: Fraction(sum(run[key] for run in runs), len(runs)) for side, runs in results.items()}
             for key in keys}
    # Every report has the same cases, so the mean over cases is also passed sessions over all sessions.
    rate = {side: sum(case[side] for case in cases.values()) / len(keys) for side in sides}
    delta = rate["b"] - rate["a"]
    regressed = [key for key in keys if cases[key]["b"] < cases[key]["a"]]
    improved = [key for key in keys if cases[key]["b"] > cases[key]["a"]]

    repeated = len(a) > 1 or len(b) > 1
    floor = None
    if repeated:
        passes = [[sum(run.values()) for run in runs] for runs in results.values()]
        floor = Fraction(max(max(counts) - min(counts) for counts in passes), len(keys))
    if delta == 0 or (floor is not None and abs(delta) <= floor):
        verdict = "no result"
    elif floor is None:
        verdict = "noise floor not measured, repeat the unchanged version"
    else:
        verdict = "difference"

    def differs(field: str, reports: list[dict[str, Any]]) -> bool:
        return any(report.get(field) != reports[0].get(field) for report in reports)
    return {
        "reports": {side: len(reports) for side, reports in sides.items()},
        "pass_rate": rate, "cases": cases, "delta": delta, "regressed": regressed, "improved": improved,
        "mcnemar_p": None if repeated else mcnemar(len(regressed), len(improved)),
        "interval": interval([case["b"] - case["a"] for case in cases.values()],
                             len(a) * len(b), seed, boot) if repeated else None,
        "noise_floor": floor, "verdict": verdict,
        "conditions_differ": [field for field in SHARED if differs(field, [*a, *b])] + [
            f"{field} within {side.upper()}" for side, reports in sides.items()
            for field in WITHIN if differs(field, reports)],
        "cost": {side: total_cost(reports) for side, reports in sides.items()},
    }


def summary(result: dict[str, Any]) -> str:
    lines = []
    for side in ("a", "b"):
        cost = result["cost"][side]
        price = f"{cost['amount']:g} {cost['unit']} ({cost['source']})" if cost else "unverified"
        lines.append(f"{side.upper()}: pass rate {float(result['pass_rate'][side]):.1%}, "
                     f"reports {result['reports'][side]}, cost {price}")
    lines.append(f"Delta (B - A): {float(result['delta']):+.1%}")
    if result["interval"]:
        low, high = map(float, result["interval"])
        lines.append(f"95% bootstrap interval: {low:+.1%} to {high:+.1%}")
        lines.append(f"Noise floor: {float(result['noise_floor']):.1%}")
    else:
        lines.append(f"McNemar exact p: {float(result['mcnemar_p']):.4g}")
    for name in ("regressed", "improved"):
        lines.append(f"{name.capitalize()}: " + (", ".join(
            f"{key} ({result['cases'][key]['a']} to {result['cases'][key]['b']})" for key in result[name]) or "none"))
    if result["conditions_differ"]:
        lines.append("Conditions differ: " + ", ".join(result["conditions_differ"]))
    lines.append("Verdict: " + result["verdict"])
    return "\n".join(lines)


def load(path: Path) -> Any:
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except (OSError, ValueError, RecursionError):
        raise Refusal(f"cannot read {path} as JSON") from None


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    for side in ("a", "b"):
        parser.add_argument("--" + side, type=Path, action="extend", nargs="+", required=True, metavar="REPORT",
                            help=f"reports of condition {side.upper()}, several are repeats")
    parser.add_argument("--seed", type=int, default=0, help="bootstrap seed (default: 0)")
    parser.add_argument("--boot", type=int, default=10000, help="bootstrap draws, 100 to 100000 (default: 10000)")
    parser.add_argument("--no-regression", action="store_true", help="exit 1 when any case passes less often in B")
    parser.add_argument("--json", action="store_true", help="print one JSON object")
    args = parser.parse_args(argv)
    if not 100 <= args.boot <= 100000:
        parser.error("--boot must be 100 to 100000")
    try:
        result = compare([load(path) for path in args.a], [load(path) for path in args.b],
                         seed=args.seed, boot=args.boot)
    except Refusal as error:
        print(f"Refused: {error}", file=sys.stderr)
        return 2
    print(json.dumps(result, default=float, sort_keys=True) if args.json else summary(result))
    return 1 if args.no_regression and result["regressed"] else 0


if __name__ == "__main__":
    sys.exit(main())
