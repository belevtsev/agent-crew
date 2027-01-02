"""Check release assets and optionally validate local model comparisons.

The release workflow uses only preflight. It checks both builds without
running a model or requiring evaluation reports.

    python3 tools/release_gate.py preflight --commit SHA --candidate DIR --baseline DIR

For an optional local evaluation, pack the four sanitized reports:

    python3 tools/release_gate.py pack --reports DIR --commit SHA \
        --candidate DIR --baseline DIR > evidence.txt

Supply evidence.txt as data to the matching verify command:

    python3 tools/release_gate.py verify --commit SHA \
        --candidate DIR --baseline DIR < evidence.txt

The envelope carries the commit and four known report records. It has no
authority of its own. The receiver must trust the submitter and exact CI
checkout. Both paths validate reports, assets, and coverage. Verify prints a
compact evaluation result. Exit 2 means rejection.
"""

from __future__ import annotations

import argparse
import base64
import binascii
from decimal import Decimal
import importlib
import json
from math import isfinite
from pathlib import Path
import re
import stat
import sys
from tempfile import TemporaryDirectory
import zlib

if __package__:
    from . import check_evidence
    from .accounting import measure, previous_spend
    from .live_cases import valid_fixture_facts
else:
    import check_evidence
    from accounting import measure, previous_spend
    from live_cases import valid_fixture_facts


MAX_WIRE = 59_998
MAX_REPORT = 500_000
MAX_EXPANDED = 1_800_000
SUBJECTS = tuple(
    f"{client}{kind}.json" for client in check_evidence.CLIENTS for kind in ("", "-coverage")
)
REPORT_FIELDS = """
schema_version producer_commit evaluation_source_sha256 client suite runtime_limit live_requested status assets runs
client_version balanced_comparison_exercised selected_fixtures_passed
full_fixture_matrix_requested cost_per_accepted_by_case observed_supplemental_roles
main_matrix_roles all_eight_audit_checks_passed prior_attempts
"""
RUN_FIELDS = """
case repeat configuration install_scope auth_scope fixture_input_sha256 isolation
duration_seconds runtime_limit review_candidate_evidence exit_code timed_out
fixture_check_before_exit fixture_check_after_exit final_candidate_sha256
baseline_candidate_sha256 expected_roles checks cost accepted observed
expected_supplemental_outcomes test_first fixture_hidden_check_exit
"""
OBSERVED_FIELDS = """
codex_threads_with_usage root_observed_model root_observed_effort client_completed
model_error reroute_observed nested_agent_observed peak_bound_from_stream
native_agent_catalog native_skills agents usage usage_scope verification_command_exit verification_candidate_sha256
reported_fixture_findings reported_fixture_facts codex_activity parent_launch_bound codex_thread_usage
"""
USAGE_FIELDS = """
input_tokens output_tokens cached_input_tokens cache_creation_input_tokens
cache_read_input_tokens reasoning_output_tokens estimated_total_cost_usd
"""
SHA_FIELDS = {
    "installer_sha256", "bundle_sha256", "fixture_input_sha256", "final_candidate_sha256",
    "baseline_candidate_sha256", "candidate_sha256_at_launch", "verification_candidate_sha256",
    "reviewed_candidate_sha256", "green_candidate_sha256", "candidate_sha256",
    "red_candidate_sha256", "verifier_candidate_sha256", "evaluation_source_sha256",
}
CHECKS = (
    check_evidence.COMMON_CHECKS | check_evidence.IMPLEMENTATION_CHECKS
    | {"evidenced_report", "native_catalog", "native_skills", "supplemental_verification_command",
       "supplemental_git_read_only"}
)
CHECK_SUFFIXES = {".invocation", ".model", ".effort", ".reviewed_final_candidate"}


class GateError(Exception):
    """A refusal with a fixed code safe for CI logs."""


def require(condition, code: str) -> None:
    if not condition:
        raise GateError(code)


def keys(record, allowed: str) -> None:
    require(isinstance(record, dict) and record.keys() <= set(allowed.split()),
            "report_fields")


def array(value) -> list:
    require(isinstance(value, list), "report_array")
    return value


def parse_json(data: bytes):
    def unique(pairs):
        result = {}
        for key, value in pairs:
            require(key not in result, "duplicate_json_key")
            result[key] = value
        return result

    def nonfinite(_value):
        raise GateError("nonfinite_number")

    try:
        return json.loads(data.decode("utf-8"), object_pairs_hook=unique, parse_constant=nonfinite)
    except (UnicodeError, ValueError, RecursionError):
        raise GateError("malformed_json") from None


def canonical(value) -> bytes:
    try:
        return json.dumps(value, ensure_ascii=True, allow_nan=False, sort_keys=True,
                          separators=(",", ":")).encode("ascii")
    except (ValueError, TypeError, RecursionError):
        raise GateError("malformed_json") from None


def coverage_module():
    # Loading the checker introduces no provider or authentication dependency.
    if __package__:
        return importlib.import_module(".live_coverage", package=__package__)
    return importlib.import_module("live_coverage")


def report_strings(report: dict, client: str, policies: dict, supplemental: dict) -> None:
    """Validate the shape and allow only controlled text in an accepted report."""
    keys(report, REPORT_FIELDS)
    if report.get("suite") == "full":
        try:
            previous_spend(report)
        except (ValueError, TypeError, KeyError):
            raise GateError("report_prior_attempts") from None
    else:
        require("prior_attempts" not in report, "report_fields")
    roles = set().union(*(assignment for _, assignment in policies.values()))
    models = {main[0] for main, _ in policies.values()} | {
        row["model"] for _, assignments in policies.values() for row in assignments.values()
    }
    cases = set(check_evidence.CASE_ROLES) | supplemental.keys()
    efforts = {"low", "medium", "high", "xhigh", "max", "minimal", "ultra"}
    unit, source = check_evidence.COST[client]
    enums = {
        "client": {client}, "suite": {"full", "supplemental"},
        "status": {"native_fixtures_passed", "estimated", "unverified"},
        "verdict": {"approve", "pending", "changes_requested"},
        "case": cases, "configuration": {"balanced", "premium"},
        "install_scope": check_evidence.INSTALL_SCOPES,
        "auth_scope": {"env", "profile", "project"},
        "isolation": {"disposable_checkout"},
        "unit": {unit},
        "source": {source, "codex_child_turn_context_with_usage", "claude_child_assistant_message"},
        "model": models, "root_observed_model": models, "observed_models": models,
        "effort": efforts, "observed_effort": efforts, "root_observed_effort": efforts,
        "role": roles, "installed_roles": roles, "native_agent_catalog": roles,
        "installed_skills": check_evidence.SKILLS, "native_skills": check_evidence.SKILLS,
        "usage_scope": {"codex_turn_report", "claude_result_report"},
        "main_matrix_roles": roles, "observed_supplemental_roles": roles,
    }

    version = report.get("client_version")
    require(isinstance(version, str) and len(version) <= 50
            and check_evidence.VERSION.fullmatch(version) is not None, "report_version")
    keys(report.get("assets"), "balanced premium")
    for assets in report["assets"].values():
        keys(assets, "installer_sha256 bundle_sha256 installed_roles installed_skills addons")
        if "addons" in assets:
            addon_digests = assets["addons"]
            require(isinstance(addon_digests, dict), "report_fields")
            for addon_id, addon_sha in addon_digests.items():
                require(isinstance(addon_id, str) and re.fullmatch(r"[a-z][a-z0-9-]*", addon_id) is not None,
                        "report_fields")
                require(check_evidence.has_digest(addon_sha), "report_hash")
    for row in array(report.get("cost_per_accepted_by_case", [])):
        keys(row, "configuration case attempts accepted unit total per_accepted status")
    for run in array(report.get("runs")):
        keys(run, RUN_FIELDS)
        case = run.get("case")
        require(isinstance(case, str) and case in cases, "report_case")
        implementation = report.get("suite") == "full" and case in {"standard", "high-risk"}
        if "test_first" in run:
            require(implementation, "report_test_first_case")
            proof = run["test_first"]
            keys(proof, " ".join(check_evidence.TEST_FIRST_FIELDS))
            for attempt in array(proof.get("attempts", [])):
                keys(attempt, " ".join(check_evidence.ATTEMPT_FIELDS))
            for withdrawal in array(proof.get("withdrawals", [])):
                keys(withdrawal, "finding_id candidate_sha256 evidence_id")
            require(all(type(key) is int for key in array(proof.get("false_blockers", []))), "report_fields")
        observed = run.get("observed")
        keys(observed, OBSERVED_FIELDS)
        if "codex_thread_usage" in observed:
            require(client == "codex", "report_fields")
            for row in array(observed["codex_thread_usage"]):
                keys(row, "model input_tokens cached_input_tokens output_tokens")
        keys(observed.get("usage"), USAGE_FIELDS)
        for timing in array(observed.get("codex_activity", [])):
            keys(timing, "role start_ms end_ms")
        agent_fields = "role observed_models observed_effort source completion_observed verification_command_observed"
        if implementation:
            agent_fields += " actor_id launch_id launch_event completed_event candidate_sha256_at_launch"
            if client == "codex":
                agent_fields += " activity_index worker_to_green_ms"
        for agent in array(observed.get("agents")):
            keys(agent, agent_fields)
        keys(run.get("cost"), "unit amount source")
        review_fields = "role candidate_sha256_at_launch completion_observed launch_event verdict"
        if implementation:
            review_fields += " reviewed_candidate_sha256 actor_id launch_id completed_event verifier_id finding_id"
            if client == "codex":
                review_fields += " verifier_to_launch_ms"
        for review in array(run.get("review_candidate_evidence")):
            keys(review, review_fields)
        require(isinstance(run.get("expected_roles"), dict)
                and run["expected_roles"].keys() <= roles, "report_roles")
        for assignment in run["expected_roles"].values():
            keys(assignment, "model effort")
        checks = CHECKS | {role + suffix for role in roles for suffix in CHECK_SUFFIXES}
        outcomes = set(supplemental[case].evidence) if case in supplemental else set()
        if "reported_fixture_facts" in observed:
            require(report.get("suite") == "full" and
                    valid_fixture_facts(case, observed["reported_fixture_facts"]),
                    "report_facts")
        keys(run.get("checks"), " ".join(checks))
        require(all(isinstance(value, str) and value in {"pass", "fail", "unverified"}
                    for value in run["checks"].values()), "report_check")
        findings = observed.get("reported_fixture_findings")
        require(isinstance(findings, dict) and findings.keys() <= outcomes,
                "report_findings")
        require(all(type(value) is bool for value in findings.values()), "report_findings")
        for outcome in array(run.get("expected_supplemental_outcomes", [])):
            require(isinstance(outcome, str) and outcome in outcomes, "report_findings")

    def walk(value, field=""):
        if isinstance(value, dict):
            for name, item in value.items():
                # These dictionaries are matched against closed, typed domains above.
                if name not in {"checks", "reported_fixture_facts", "addons"} and not (value is report and name == "prior_attempts"):
                    walk(item, name)
        elif isinstance(value, list):
            for item in value:
                walk(item, field)
        elif isinstance(value, str):
            if field in SHA_FIELDS:
                require(check_evidence.has_digest(value), "report_hash")
            elif field == "producer_commit":
                require(check_evidence.COMMIT.fullmatch(value) is not None, "producer_commit")
            elif field == "client_version":
                require(value == version, "report_version")
            elif field == "expected_supplemental_outcomes":
                # The values were checked against the fixture above.
                pass
            else:
                require(value in enums.get(field, ()), "report_text")
        elif type(value) is float:
            require(isfinite(value), "nonfinite_number")
        else:
            require(value is None or type(value) in {int, bool}, "report_value")

    walk(report)


def read_reports(directory: Path) -> dict:
    reports = {}
    for name in SUBJECTS:
        path = directory / name
        info = path.lstat()
        require(stat.S_ISREG(info.st_mode) and info.st_size <= MAX_REPORT, "report_file")
        with path.open("rb") as stream:
            data = stream.read(MAX_REPORT + 1)
        require(len(data) <= MAX_REPORT, "report_size")
        reports[name] = parse_json(data)
    return reports


def decode(wire: bytes, commit: str) -> dict:
    wire = wire.removesuffix(b"\n")
    require(0 < len(wire) <= MAX_WIRE, "envelope_size")
    try:
        compressed = base64.b64decode(wire, validate=True)
        require(base64.b64encode(compressed) == wire, "envelope_encoding")
        inflator = zlib.decompressobj()
        expanded = inflator.decompress(compressed, MAX_EXPANDED + 1)
    except (binascii.Error, zlib.error):
        raise GateError("envelope_encoding") from None
    require(len(expanded) <= MAX_EXPANDED and not inflator.unconsumed_tail, "envelope_expansion")
    require(inflator.eof and not inflator.unused_data, "envelope_stream")
    envelope = parse_json(expanded)
    require(isinstance(envelope, dict) and envelope.keys() == {"schema_version", "commit", "reports"},
            "envelope_schema")
    require(type(envelope["schema_version"]) is int and envelope["schema_version"] == 1,
            "envelope_version")
    require(envelope["commit"] == commit, "envelope_commit")
    reports = envelope["reports"]
    require(isinstance(reports, dict) and reports.keys() == set(SUBJECTS), "envelope_reports")
    return reports


def encode(reports: dict, commit: str) -> bytes:
    expanded = canonical({"schema_version": 1, "commit": commit, "reports": reports})
    require(len(expanded) <= MAX_EXPANDED, "envelope_expansion")
    wire = base64.b64encode(zlib.compress(expanded, level=9))
    require(len(wire) <= MAX_WIRE, "envelope_size")
    return wire


def validate(reports: dict, arguments: argparse.Namespace) -> dict:
    provenance = check_evidence.release_producer(arguments.commit, arguments.candidate, arguments.baseline)
    coverage = coverage_module()
    policies = check_evidence.source_roles()
    with TemporaryDirectory(prefix="agent-crew-verified-evidence-") as temporary:
        directory = Path(temporary)
        for client in check_evidence.CLIENTS:
            for suffix in ("", "-coverage"):
                name = f"{client}{suffix}.json"
                report = reports[name]
                require(isinstance(report, dict) and all(
                    report.get(key) == value for key, value in provenance.items()
                ), "report_provenance")
                if not suffix:
                    require(check_evidence.native_int(report.get("schema_version"), 5), "report_requires_schema_5")
                report_strings(report, client, policies[client], coverage.SUPPLEMENTAL)
                data = canonical(report)
                require(len(data) <= MAX_REPORT, "report_size")
                if not suffix:
                    (directory / name).write_bytes(data)
        approved = check_evidence.evaluate(argparse.Namespace(
            reports=directory, candidate=arguments.candidate, baseline=arguments.baseline,
            commit=arguments.commit,
        ))
        require(approved["accepted"] is True, "native_evidence_rejected")
        for client in check_evidence.CLIENTS:
            supplemental = reports[f"{client}-coverage.json"]
            require(coverage.verify_coverage(
                supplemental, client, approved["candidate"],
                approved["clients"][client]["client_version"],
            ) is True, f"{client}_coverage_rejected")
            summary = approved["clients"][client]
            spend = [measure(client, run) for run in supplemental["runs"]]
            extra = sum(amount for amount, _ in spend)
            summary.update(
                supplemental_total=str(extra),
                supplemental_duration_seconds=str(sum(seconds for _, seconds in spend)),
                qualification_total=str(Decimal(summary["main_total"]) + Decimal(summary["prior_total"]) + extra),
            )
            for run in supplemental["runs"]:
                require(run.get("auth_scope") in check_evidence.AUTH_FOR_INSTALL[run["install_scope"]],
                        f"{client}_coverage_auth_scope")
                for child in run["observed"]["agents"]:
                    pin = policies[client]["balanced"][1].get(child.get("role"))
                    require(
                        pin is not None and child.get("observed_models") == [pin["model"]]
                        and child.get("observed_effort") == pin["effort"]
                        and child.get("completion_observed") is True,
                        f"{client}_coverage_child_evidence",
                    )
    approved["coverage"] = dict.fromkeys(check_evidence.CLIENTS, True)
    return approved


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="action", required=True)
    for action in ("preflight", "pack", "verify"):
        command = commands.add_parser(action)
        command.add_argument("--commit", required=action != "preflight")
        command.add_argument("--candidate", type=Path, required=True)
        command.add_argument("--baseline", type=Path, required=True)
        if action == "pack":
            command.add_argument("--reports", type=Path, required=True)
            command.add_argument("--prior-attempt", type=Path, action="append", default=[],
                                 help="failure receipt for this revision, once per prior collection")
    arguments = parser.parse_args(argv)
    try:
        if arguments.action == "preflight":
            identity = {} if arguments.commit is None else check_evidence.release_producer(
                arguments.commit, arguments.candidate, arguments.baseline,
            )
            assets = check_evidence.checked_assets(arguments.candidate, arguments.baseline,
                                                   check_evidence.source_roles(), arguments.commit)
            assets.update(identity)
            sys.stdout.write(canonical(assets).decode("ascii") + "\n")
            return 0
        require(check_evidence.COMMIT.fullmatch(arguments.commit) is not None, "commit_sha")
        if arguments.action == "pack":
            check_evidence.outside_checkout(arguments.reports)
            reports = read_reports(arguments.reports)
            for path in arguments.prior_attempt:
                check_evidence.outside_checkout(path)
                info = path.lstat()
                require(stat.S_ISREG(info.st_mode) and info.st_size <= MAX_REPORT, "report_file")
                receipt = parse_json(path.read_bytes())
                require(isinstance(receipt, dict) and receipt.get("client") in check_evidence.CLIENTS,
                        "report_prior_attempts")
                reports[receipt["client"] + ".json"]["prior_attempts"].append(receipt)
            validate(reports, arguments)
            output = encode(reports, arguments.commit)
        else:
            reports = decode(sys.stdin.buffer.read(MAX_WIRE + 2), arguments.commit)
            output = canonical(validate(reports, arguments))
        sys.stdout.write(output.decode("ascii") + "\n")
    except (GateError, check_evidence.InvalidEvidence) as exc:
        print(f"release_gate: {exc}", file=sys.stderr)
        return 2
    except (OSError, KeyError, TypeError, ValueError, RecursionError, ImportError, AttributeError):
        print("release_gate: evidence_unavailable_or_invalid", file=sys.stderr)
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main())
