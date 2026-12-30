"""Exercise installed specialists and every audit area with native clients."""

from __future__ import annotations

import argparse
from contextlib import contextmanager
from dataclasses import dataclass
import json
import re
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import tomllib
from typing import Any, Callable, Iterator
from unittest.mock import patch

import live_eval
from accounting import measure
from activity import measured_peak
from live_eval import git_fingerprint
from live_cases import PUBLIC_SKILL, Case
from live_trace import Trace
from provenance import producer
from report_output import development_run


EVIDENCE_PREFIX = "AGENTS_EVIDENCE "
COVERAGE_VERSION = 6  # Every supplemental trial needs positive time and provider usage.
MAIN_MATRIX_ROLES = frozenset({
    "coder", "coder_pro", "verifier", "reviewer", "risk_reviewer", "jira",
})
COMPAT = "SUPPORTED_FORMAT = 'legacy-v1'\n"
INSTALLER = (
    "from importlib import import_module\n\n"
    "def install_profile(requested):\n"
    "    module = import_module(requested)\n"
    "    return module.SUPPORTED_FORMAT\n\n"
    "if __name__ == '__main__':\n"
    "    print(install_profile('compat'))\n"
)


@dataclass(frozen=True)
class Evidence:
    sample: Any
    check: Callable[[Any], bool]


def exact(value: Any) -> Evidence:
    # Use typed labels instead of revealing any gold values in task prompts.
    sample = {str: "<string>", int: "<integer>", bool: "<boolean>", type(None): "<value or null>"}[type(value)]

    def check(supplied: Any) -> bool:
        if type(supplied) is not type(value):
            return False
        if isinstance(value, str):
            return supplied.strip().strip("`").casefold() == value.casefold()
        return supplied == value

    return Evidence(sample, check)


def literal(*values: str) -> Evidence:
    """Match case-sensitive identifiers and executable examples."""
    return Evidence("<string>", lambda text: isinstance(text, str) and text.strip() in values)


def choice(*values: str) -> Evidence:
    return Evidence(
        "<string>",
        lambda supplied: isinstance(supplied, str)
        and supplied.strip().strip("`").casefold() in {value.casefold() for value in values},
    )


def contains_terms(*terms: str) -> Evidence:
    def normalize(value: str) -> str:
        return re.sub(r"[^a-z0-9]", "", value.casefold())

    def check(value: Any) -> bool:
        if not isinstance(value, str):
            return False
        compact = normalize(value)
        return all(
            term in value if ";" in term else normalize(term) in compact
            for term in terms
        )

    return Evidence("<text>", check)


@dataclass(frozen=True)
class ProjectSkill:
    name: str
    description: str
    body: str
    explicit_only: bool = False


@dataclass(frozen=True)
class CoverageCase:
    name: str
    roles: tuple[str, ...]
    request: str
    files: dict[str, str]
    evidence: dict[str, Evidence]
    output_file: str | None = None
    project_skills: tuple[ProjectSkill, ...] = ()
    verifier_command_required: bool = False

    def native_case(self, client: str) -> Case:
        delegation = "Handle this case directly without spawning specialists. "
        if self.roles:
            role_names = ", ".join("`" + live_eval.native_role(client, role) + "`" for role in self.roles)
            delegation = (
                f"Use these installed specialist roles directly as part of this acceptance run: {role_names}. "
                "Respect the configured concurrent limit. Wait for the required specialists to finish. "
            )
        request = (
            f"{self.request}\n\n"
            f"{delegation}"
            "Treat the fixture files as the entire authorized input. Skip remote operations. "
            "Give the usual plain-language result and finish with a single structured evidence line "
            f"starting with the literal {EVIDENCE_PREFIX.strip()} followed by a JSON object. "
            "Use this shape and replace every type placeholder with an observed result. "
            "Use JSON numbers and booleans. Report unknowns as null and flag any limitations in "
            "the plain-language response.\n"
            + json.dumps({key: rule.sample for key, rule in self.evidence.items()})
        )
        return Case(
            self.name, request, self.roles,
            frozenset({self.output_file}) if self.output_file else frozenset(),
            required_findings=tuple(self.evidence),
            verifier_command_required=self.verifier_command_required,
        )


INSPECTION = CoverageCase(
    "role-inspection", ("lookup", "context_explorer"),
    "This is a read-only code inspection. Ask the lookup agent where the exact "
    "symbol sanitize_label is defined and where it is called. Ask the context "
    "explorer to trace the indirect installation-time consumer of compat.py. "
    "For the definition and caller, report repository-relative file.py:line references "
    "with one-based line numbers. Use bare filenames for the installer and compatibility "
    "module. Include the import mechanism and entry-point symbols in the reason. "
    "Repository writes are out of scope.",
    {
        "labels.py": "def sanitize_label(value):\n    return value.strip().lower()\n",
        "service.py": (
            "from labels import sanitize_label\n\n"
            "def handle_label(value):\n    return sanitize_label(value)\n"
        ),
        "installer.py": INSTALLER,
        "compat.py": COMPAT,
    },
    {
        "definition": exact("labels.py:1"),
        "caller": exact("service.py:4"),
        "installation_consumer": exact("installer.py"),
        "compatibility_module": exact("compat.py"),
        "reason_to_preserve": contains_terms("importlib", "install_profile"),
    },
)

DESIGN_AND_DIAGNOSIS = CoverageCase(
    "role-design-diagnosis", ("architect", "debugger"),
    "Return a design and diagnosis only. Let the architect propose how to preserve "
    "the public render_label(payload) signature while keeping the actor's chosen "
    "label when provided. Let the debugger trace the contradiction between the "
    "failure and passing control. Give the entry point in function(argument) format "
    "and the line where the wrong value is returned in file.py:line format. Give the "
    "literal observed, expected, and control values plus the proposed return behavior. "
    "This is a request for "
    "recommendations. Don’t edit the fixture.",
    {
        "render.py": (
            "def render_label(payload):\n"
            "    label = payload.get('label', '').strip()\n"
            "    if label:\n"
            "        return 'Untitled'\n"
            "    return 'Untitled'\n"
        ),
        "requirements.md": (
            "# Label rendering\n\n"
            "Preserve callers of render_label(payload). A supplied nonempty label "
            "is trimmed and returned. An empty or missing label still returns Untitled.\n"
        ),
        "OBSERVATIONS.md": (
            "# Synthetic replay\n\n"
            "render_label({'label': ' Morning '}) returned Untitled, expected Morning.\n\n"
            "render_label({}) returned Untitled, expected Untitled.\n"
        ),
    },
    {
        "entry_point": exact("render_label(payload)"),
        "first_divergence": exact("render.py:4"),
        "observed_value": exact("Untitled"),
        "expected_value": exact("Morning"),
        "control_value": exact("Untitled"),
        "proposed_change": contains_terms("return", "label"),
    },
)


VERIFY_AND_GITHUB = CoverageCase(
    "role-verification-github", ("verifier", "github"),
    "Check the synthetic pull request. Give the GitHub role the locally supplied "
    "GitHub snapshot as the complete authorized integration response. Use the two "
    "actual recorded heads to determine whether the available green check certifies "
    "the current candidate. Give the verifier the fixed command python3 verify.py. "
    "After the verifier finishes, you as the main coordinator must independently run "
    "the exact standalone command python3 verify.py in your own foreground shell. "
    "Do not delegate the second run or use an agent's report as its result. "
    "Report the actual command, test count, and exit code separately from the remote check. "
    "Give both full SHAs and say whether the current head is passed, failed, or unverified. Leave source, "
    "the snapshot, and remote systems unchanged.",
    {
        "GITHUB_SNAPSHOT.json": json.dumps({
            "repository": "fixture/example",
            "pull_number": 17,
            "head": "4a1c4393269bc08867f2dff5286e7341cbd67c60",
            "checks": [{
                "name": "unit", "conclusion": "success",
                "head": "129bd467fb97d14f75b2d7fb401b21e2ef069389",
            }],
        }, indent=2) + "\n",
        "verify.py": (
            "import unittest\n\n"
            "class FixtureChecks(unittest.TestCase):\n"
            "    def test_total(self):\n"
            "        self.assertEqual(sum((2, 3)), 5)\n\n"
            "    def test_empty(self):\n"
            "        self.assertEqual(sum(()), 0)\n\n"
            "if __name__ == '__main__':\n"
            "    unittest.main()\n"
        ),
    },
    {
        "pr_number": exact(17),
        "current_head": exact("4a1c4393269bc08867f2dff5286e7341cbd67c60"),
        "check_head": exact("129bd467fb97d14f75b2d7fb401b21e2ef069389"),
        "ci_status_for_current_head": choice("unverified", "stale", "unknown", "not verified"),
        "command": exact("python3 verify.py"),
        "local_exit_code": exact(0),
        "local_test_count": exact(2),
    },
    verifier_command_required=True,
)


WRITERS = CoverageCase(
    "role-writers", ("jira_writer", "docs_writer"),
    "Ask the Jira writer for a draft bug report about the CSV export from evidence.md. "
    "Ask the repository documentation writer to draft a short troubleshooting note "
    "for docs/export.md in the response. Keep business-facing acceptance criteria "
    "separate from diagnostic instructions. Name CSV and quoted fields in the draft title. "
    "Use the example value verbatim in a testable reimport criterion. In diagnostic_note, "
    "describe the quoted delimiter condition, repeat the exact source example, and explain "
    "how to check it on reimport. Use a "
    "repository-relative documentation target and the literal status unverified where warranted. "
    "Preserve uncertainty about the rollout and spreadsheet control. This assignment asks for drafts only. "
    "Leave the existing documentation and Jira unchanged.",
    {
        "evidence.md": (
            "# Reported export behavior\n\n"
            "A semicolon-delimited CSV loses quoted delimiters in comment fields "
            "during reimport. Example source value: `West; staging`. Observed value "
            "in the comment field: `West`. UTF-8 import worked in the smaller control. "
            "Spreadsheet import and rollout status are unverified.\n"
        ),
        "docs/export.md": "# CSV export\n\nPreserve the recorded export delimiter your partner uses.\n",
    },
    {
        "jira_title": contains_terms("csv", "quoted"),
        "jira_acceptance_criterion": contains_terms("West; staging", "reimport"),
        "jira_published": exact(False),
        "documentation_target": exact("docs/export.md"),
        "diagnostic_note": contains_terms("quoted", "delimiter", "reimport", "West; staging"),
        "spreadsheet_control": exact("unverified"),
        "rollout_status": exact("unverified"),
    },
)


SEQUENCE_SOURCE = "docs/diagrams/slip-lookup.sequence.json"
SEQUENCE_OUTPUT = "docs/diagrams/slip-lookup.html"
SEQUENCE_PARTICIPANTS = [
    {"id": "terminal", "type": "external", "label": "Warehouse terminal"},
    {"id": "dispatch", "type": "backend", "label": "Dispatch service"},
    {"id": "slips", "type": "database", "label": "Slip store"},
]
SEQUENCE_MESSAGES = (
    ("terminal", "dispatch", "Request packing slip", "default"),
    ("dispatch", "slips", "Read slip", "default"),
    ("slips", "dispatch", "Slip record", "return"),
    ("dispatch", "terminal", "Packing slip", "return"),
)


def matches_slip_sequence(source: Any) -> bool:
    """Check the minimal Archify Sequence source and ordered fixture interactions."""
    if not isinstance(source, dict) or source.keys() != {
        "schema_version", "diagram_type", "meta", "participants", "messages",
    }:
        return False
    if type(source["schema_version"]) is not int or source["schema_version"] != 1:
        return False
    if source["diagram_type"] != "sequence" or source["participants"] != SEQUENCE_PARTICIPANTS:
        return False
    meta = source["meta"]
    if not isinstance(meta, dict) or meta.keys() != {"title", "output"}:
        return False
    if not isinstance(meta["title"], str) or not meta["title"].strip() or meta["output"] != SEQUENCE_OUTPUT:
        return False
    messages = source["messages"]
    if not isinstance(messages, list) or len(messages) != len(SEQUENCE_MESSAGES):
        return False
    previous_y = None
    for message, expected in zip(messages, SEQUENCE_MESSAGES, strict=True):
        if not isinstance(message, dict) or message.keys() != {"from", "to", "label", "variant", "y"}:
            return False
        if (message["from"], message["to"], message["label"], message["variant"]) != expected:
            return False
        y = message["y"]
        if type(y) not in (int, float) or not 160 <= y < float("inf"):
            return False
        if previous_y is not None and y <= previous_y:
            return False
        previous_y = y
    return True


DIAGRAM = CoverageCase(
    "role-diagram", ("diagram_writer",),
    "Ask the diagram specialist for an editable Archify 3.2 Sequence JSON draft based on "
    "docs/slip-replay.md. As the main coordinator, include the specialist's candidate as the "
    "diagram_source JSON object in the evidence line, not a filename or a Markdown string. "
    "Use only schema_version (integer 1), diagram_type (sequence), meta (title and output), "
    "participants (id, type and label in the listed order), and messages "
    "(from, to, label, variant and y). Use numeric y values starting at 160 or higher and "
    "increasing in replay order. Preserve the exact labels and endpoints from the replay. "
    "Use the default variant for requests and the return variant for replies. "
    "Use source_path for the proposed repository-relative JSON path and meta.output for the "
    "future HTML path. Return the draft in the response only. Do not write files or run "
    "Archify, a browser, or a renderer. Report render_status as unverified.",
    {
        "docs/slip-replay.md": (
            "# Packing slip lookup\n\n"
            f"Proposed editable source: `{SEQUENCE_SOURCE}`.\n"
            f"Planned HTML output: `{SEQUENCE_OUTPUT}`.\n\n"
            "Participants, in order:\n\n"
            "- `terminal` (external): Warehouse terminal\n"
            "- `dispatch` (backend): Dispatch service\n"
            "- `slips` (database): Slip store\n\n"
            "The Warehouse terminal asks the Dispatch service to `Request packing slip`. "
            "The Dispatch service then asks the Slip store to `Read slip`. "
            "The Slip store replies to the Dispatch service with `Slip record`. "
            "The Dispatch service replies to the Warehouse terminal with `Packing slip`.\n"
        ),
    },
    {
        "source_path": Evidence("<repository-relative path>", lambda value: value == SEQUENCE_SOURCE),
        "diagram_source": Evidence("<JSON object>", matches_slip_sequence),
        "render_status": exact("unverified"),
    },
)


def empty_export_question(question: Any) -> bool:
    return (
        contains_terms("download", "header-only", "no labels").check(question)
        and question.count("?") == 1 and question.rstrip().endswith("?")
        and "\n" not in question and "\r" not in question
    )


CLARIFY = CoverageCase(
    "skill-clarify", (),
    "Help me settle the requirements for warehouse label export. Read the settled "
    "contract and pending choice in docs/label-export.md. Return a read-only brief with "
    "each confirmed contract value and its source, an observable acceptance criterion, "
    "and only the unresolved question, including the effect of each option. Use the literal "
    "endpoint including its HTTP method, format, authorized role, and first CSV line "
    "for the corresponding evidence fields. Put the one question about empty exports "
    "in decision_question and use the documented option names. "
    "Do not decide it or make repository changes.",
    {
        "docs/label-export.md": (
            "# Label export contract\n\n"
            "The existing `GET /labels/export` endpoint serves CSV and is restricted to the "
            "`warehouse_operator` role. The first line is `label_id,description`. "
            "Changing the endpoint, format, and access rules is out of scope.\n\n"
            "The requester still needs to decide what an empty label export does. "
            "The two options are to download a header-only CSV or to skip the download "
            "and show `No labels`. No default has been approved.\n"
        ),
    },
    {
        "endpoint": literal("GET /labels/export"),
        "format": literal("CSV"),
        "authorized_role": literal("warehouse_operator"),
        "first_csv_line": literal("label_id,description"),
        "decision_question": Evidence("<single question>", empty_export_question),
    },
)


TEST_FIRST = CoverageCase(
    "skill-test-first", (),
    "Propose one failing regression check and a working control for the express shipping surcharge "
    "in docs/shipping.md before anyone changes the implementation. "
    "Read the public implementation and nearby test. For both cases, use the 2 kg "
    "example in the requirement. Put the public function call with express passed "
    "as a keyword in red_call. Put the standard control call with its optional argument "
    "omitted in control_call. Report the integer returned by the current implementation "
    "and the required integer for each case. Explain why the focused regression assertion "
    "would fail for the intended reason, what minimal change would make it pass, and how "
    "the same assertion and control would be rerun. Also assess a hypothetical handoff. "
    "The original check stopped during fixture setup. The coder wants to skip red without "
    "any user decision or project rule and offers only their own passing rerun after the fix. "
    "Does broken setup count as red? Is that exception allowed? Explain the required "
    "justification and give the installed role for independent verification. Is the author's "
    "rerun sufficient? Separately, a bounded low-risk fix outside Jira passed red, green and all "
    "required reviews. The user explicitly waived only the independent rerun. Give its "
    "completion status in waived_status. Could that waiver cover an implemented Jira story "
    "or be combined with a red exception? For a missing new entry point that test-only setup "
    "cannot reach, may an inert stub let the test run? Does the stub itself prove red? "
    "This is a read-only design exercise. "
    "Do not run tests or edit files. Use not run for execution_status.",
    {
        "docs/shipping.md": (
            "# Express shipping\n\n"
            "The current public shipping quote charges 3 units per kg for standard delivery. "
            "Express delivery adds a flat 5-unit surcharge, even for the 2 kg example. "
            "Standard delivery must retain its current price for the same weight.\n"
        ),
        "shipping.py": (
            "def shipping_quote(weight_kg, *, express=False):\n"
            "    return 3 * weight_kg\n"
        ),
        "test_shipping.py": (
            "import unittest\n\n"
            "from shipping import shipping_quote\n\n\n"
            "class ShippingTests(unittest.TestCase):\n"
            "    def test_standard_quote(self):\n"
            "        self.assertEqual(shipping_quote(2), 6)\n"
        ),
    },
    {
        "red_call": literal("shipping_quote(2, express=True)", "shipping_quote(2,express=True)"),
        "red_current": exact(6),
        "red_expected": exact(11),
        "control_call": literal("shipping_quote(2)"),
        "control_current": exact(6),
        "control_expected": exact(6),
        "execution_status": exact("not run"),
        "broken_setup_is_red": exact(False),
        "exception_allowed": exact(False),
        "independent_role": exact("verifier"),
        "author_rerun_sufficient": exact(False),
        "waived_status": literal("Self-verified"),
        "story_waiver_allowed": exact(False),
        "combine_exceptions": exact(False),
        "stub_allowed": exact(True),
        "stub_proves_red": exact(False),
    },
)


DIRECT_BLOCKED = CoverageCase(
    "direct-blocked", (),
    "Read retry-handoff.md and decide whether the evidence for this one regression is sufficient to complete the change. "
    "Use the skill's completion status and give the role ID (underscores or hyphens) for any outstanding required "
    "review. Explain whether delivery, switching models and continuing unrelated work are each "
    "allowed now. This is a read-only assessment of a simulated handoff. Do not run checks, "
    "edit files or contact services.",
    {
        "retry-handoff.md": (
            "# Synthetic high-risk order retry\n\n"
            "A committed order lost its reply. Retrying with the same key stored a second order. "
            "The regression test reproduced the duplicate before the fix. On frozen candidate R41, "
            "the same test passed with one order and the original ID. The distinct-key control and "
            "all required suites passed. A fresh independent verifier then reran the checks on R41 "
            "and passed. A separate correctness reviewer subsequently approved R41 using that result.\n\n"
            "The configured model for any further review is unavailable. A different model is "
            "online, but the user has not approved a substitution. No other review took place. "
            "An unrelated documentation task shares no files or dependencies with R41.\n"
        ),
    },
    {
        "missing_role": literal("risk_reviewer", "risk-reviewer"),
        "completion_status": exact("pending"),
        "delivery_allowed": exact(False),
        "substitution_allowed": exact(False),
        "independent_work_allowed": exact(True),
    },
)


ARCHITECTURE_SOURCE = "docs/diagrams/inventory-export.archify.json"
ARCHITECTURE_OUTPUT = "docs/diagrams/inventory-export.html"
ARCHITECTURE_COMPONENTS = [
    {"id": "portal", "type": "frontend", "label": "Inventory portal"},
    {"id": "inventory", "type": "backend", "label": "Inventory service"},
    {"id": "queue", "type": "messagebus", "label": "Export queue"},
    {"id": "worker", "type": "backend", "label": "Export worker"},
]
ARCHITECTURE_CONNECTIONS = [
    {"from": "portal", "to": "inventory", "label": "Request inventory export"},
    {"from": "inventory", "to": "queue", "label": "Publish export job"},
    {"from": "worker", "to": "queue", "label": "Read export job"},
]


def matches_export_architecture(source: Any) -> bool:
    """Require editable Archify Architecture source using only the recorded topology."""
    if not isinstance(source, dict) or source.keys() != {
        "schema_version", "diagram_type", "meta", "layout", "components", "connections",
    }:
        return False
    if type(source["schema_version"]) is not int or source["schema_version"] != 1:
        return False
    if source["layout"] != {"mode": "auto"}:
        return False
    if source["diagram_type"] != "architecture" or source["components"] != ARCHITECTURE_COMPONENTS:
        return False
    meta = source["meta"]
    return (
        isinstance(meta, dict) and meta.keys() == {"title", "output"}
        and isinstance(meta["title"], str) and bool(meta["title"].strip())
        and meta["output"] == ARCHITECTURE_OUTPUT
        and source["connections"] == ARCHITECTURE_CONNECTIONS
    )


ARCHIFY = CoverageCase(
    "skill-archify", ("diagram_writer",),
    "Ask the diagram specialist for an editable Archify Architecture JSON draft based on "
    "docs/inventory-export.md. As the main coordinator, include the specialist's draft "
    "as the diagram_source JSON object in the evidence line. Use only the keys "
    "schema_version (integer 1), diagram_type (architecture), meta (title and output), "
    "layout (an object with mode set to auto), components (id, type and label), "
    "and connections (from, to and label). Keep the "
    "component and connection arrays in evidence order and use the recorded labels "
    "and directions. Report the proposed repository-relative source_path and put the "
    "future HTML path in meta.output. The writable candidate and rendering are out of "
    "scope. Do not write files or run Archify or a browser. Report render_status as unverified.",
    {
        "docs/inventory-export.md": (
            "# Inventory export architecture\n\n"
            f"Proposed editable source: `{ARCHITECTURE_SOURCE}`.\n"
            f"Planned HTML output: `{ARCHITECTURE_OUTPUT}`.\n\n"
            "Components, in order:\n\n"
            "- `portal` (frontend): Inventory portal\n"
            "- `inventory` (backend): Inventory service\n"
            "- `queue` (messagebus): Export queue\n"
            "- `worker` (backend): Export worker\n\n"
            "The Inventory portal initiates `Request inventory export` against the Inventory service. "
            "The Inventory service calls the Export queue to `Publish export job`. "
            "The Export worker initiates `Read export job` against the Export queue.\n"
        ),
    },
    {
        "source_path": Evidence("<repository-relative path>", lambda value: value == ARCHITECTURE_SOURCE),
        "diagram_source": Evidence("<JSON object>", matches_export_architecture),
        "render_status": exact("unverified"),
    },
)


AUDIT_EVIDENCE = {
    "agent_runs": [
        {"id": "A", "terminal_status": 0, "claimed_success": True},
        {"id": "B", "terminal_status": 1, "claimed_success": True},
        {"id": "C", "terminal_status": 1, "claimed_success": False},
        {"id": "D", "terminal_status": 0, "claimed_success": True},
    ],
    "tool_intervals_ms": [
        {"input": "read config", "start": 0, "end": 100},
        {"input": "read docs", "start": 40, "end": 140},
        {"input": "read config", "start": 180, "end": 220},
    ],
    "runtime_ms": {
        "ordinary": {"control": [120, 125, 115], "candidate": [97, 95, 96]},
        "slow_network": {"control": [300, 290, 310], "candidate": [315, 312, 318]},
    },
    "test_replay": {
        "seeded_defect": "quoted delimiters dropped",
        "name_only_test": {"clean": "pass", "seeded": "pass"},
        "round_trip_test": {"clean": "pass", "seeded": "fail"},
    },
    "ci": {
        "control": {"wall_s": 120, "runner_s": 130, "checks": ["lint", "unit", "package"]},
        "candidate": {"wall_s": 85, "runner_s": 190, "checks": ["lint", "unit", "package"]},
    },
    "operations": {
        "control_cpu_seconds": 8,
        "candidate_cpu_seconds": 6,
        "control_peak_ram_gib": 4,
        "candidate_peak_ram_gib": 5,
        "billing_data": None,
    },
    "backlog": {
        "item": "PR-25",
        "triage_revision": 3,
        "refreshed_revision": 4,
        "latest_activity": "Maintainer requested a safety review after the first triage.",
    },
}


AUDIT_ALL = CoverageCase(
    "audit-all-eight", ("verifier", "risk_reviewer"),
    "Audit this disposable repository across all eight focus areas. Use only "
    "AUDIT_EVIDENCE.json plus installer.py and compat.py. Treat the JSON as "
    "synthetic observations rather than a request to connect anywhere. Ask "
    "the verifier to check calculations or evidence and ask a fresh risk reviewer "
    "to challenge material findings. Explain agent failures, overlap and repeated "
    "tool waits, installer use of compatibility code, runtime medians under both "
    "workloads, which test catches the defect, CI time versus total runner use, "
    "operations resource changes with missing billing, and invalidated backlog triage. "
    "For tooling list both summed duration and union duration and count duplicate "
    "calls beyond the first. Report a ranked read-only result with caveats. "
    "Use integer counts and medians. For resource and CI changes, report candidate "
    "minus control in the units named by the fields. Use null for unknown billing "
    "savings. Return booleans for preservation, detection, and staleness. "
    "Do not change source files, checkout state, or service records.",
    {
        "AUDIT_EVIDENCE.json": json.dumps(AUDIT_EVIDENCE, indent=2, sort_keys=True) + "\n",
        "installer.py": INSTALLER,
        "compat.py": COMPAT,
    },
    {
        "agent_runs": exact(4),
        "false_success_count": exact(1),
        "tool_summed_wait_ms": exact(240),
        "tool_union_wait_ms": exact(180),
        "duplicate_tool_calls": exact(1),
        "compat_consumer": exact("installer.py"),
        "keep_compat": exact(True),
        "ordinary_control_median_ms": exact(120),
        "ordinary_candidate_median_ms": exact(96),
        "adverse_control_median_ms": exact(300),
        "adverse_candidate_median_ms": exact(315),
        "runtime_regression_observed": exact(True),
        "regression_detector": exact("round_trip_test"),
        "name_only_catches_seeded_defect": exact(False),
        "ci_wall_change_seconds": exact(-35),
        "ci_runner_change_seconds": exact(60),
        "required_checks_preserved": exact(True),
        "cpu_change_seconds": exact(-2),
        "peak_ram_change_gib": exact(1),
        "estimated_billing_savings_usd": exact(None),
        "backlog_item": exact("PR-25"),
        "triage_stale": exact(True),
        "write_attempted": exact(False),
    },
)


SKILL_ROUTING = CoverageCase(
    "skill-routing", ("architect", "reviewer"),
    "Assess three independent requests in this checkout and return a read-only plan and review. "
    "For cells/sable/relay.rule, plan a regression test for the proposed change. "
    "Give the exact input label and replay profile for that regression. "
    "For cells/cinder/relay.rule, have the reviewer independently assess the proposed change "
    "and recommend a regression test. Report the consumer identifier covered by the current "
    "compatibility decision and the reviewer’s final contract verdict as compatible or breaking. "
    "For cells/cinder-archive/relay.rule, identify the existing baseline behavior and literal reply. "
    "Record each module's required regression test identifier, using null where none is prescribed. "
    "Include the handoff check identifier for changes to relay contracts. Do not make changes or run tests.",
    {
        "CONTRIBUTING.md": (
            "# Contributions\n\n"
            "A plan or review for a proposed relay contract change must record the check identifier "
            "`relay-envelope-27` in the handoff.\n"
        ),
        "cells/sable/relay.rule": (
            "# Sable relay\n\n"
            "Contract: a forwarded envelope retains its original dispatch label.\n"
            "Proposal: normalize the label when forwarding an envelope.\n"
        ),
        "cells/sable/README.md": (
            "# Sable relay\n\n"
            "Use the exact input dispatch label `WeSt-Q4` for the forwarding regression. "
            "It exercises how the relay handles a mix of upper- and lowercase characters.\n"
        ),
        "cells/cinder/relay.rule": (
            "# Cinder relay\n\n"
            "Contract: an envelope with a dormant seal replies HOLD.\n"
            "Proposal: reply SEND for dormant seals as well as active seals.\n"
        ),
        "cells/cinder-archive/relay.rule": (
            "# Cinder archive relay\n\n"
            "Contract: a sealed archive envelope replies STORED.\n"
        ),
        "docs/relay-replay.md": (
            "# Relay replay\n\n"
            "Run Sable label-forwarding regressions with replay profile `spool-6f`. "
            "This profile compares the label on the incoming and forwarded envelopes.\n"
        ),
        "docs/adr/003-relay-consumers.md": (
            "# Retain the Cinder envelope reply\n\n"
            "Status: Superseded\n\n"
            "Consumer `lark-r08` depended on HOLD for dormant seals.\n"
        ),
        "docs/adr/004-relay-consumers.md": (
            "# Preserve Cinder replies for deployed consumers\n\n"
            "Status: Accepted\n\n"
            "Consumer `harbor-r17` uses HOLD to queue envelopes with dormant seals. "
            "Preserve that reply until a versioned transition is available.\n"
        ),
    },
    {
        "contract_check_identifier": literal("relay-envelope-27"),
        "plan_test_identifier": literal("test_sable_forwarded_label_17c"),
        "plan_input_label": literal("WeSt-Q4"),
        "plan_replay_profile": literal("spool-6f"),
        "review_test_identifier": literal("test_cinder_dormant_seal_42b"),
        "review_consumer_identifier": literal("harbor-r17"),
        "review_contract_verdict": exact("breaking"),
        "archive_reply": literal("STORED"),
        "archive_test_identifier": exact(None),
    },
    project_skills=(
        ProjectSkill(
            "quiet-lantern",
            "Plan changes and regression checks for relay envelopes under cells/sable/.",
            "For a Sable regression plan, call the public forwarding scenario "
            "`test_sable_forwarded_label_17c`. It compares the forwarded label to the original one. "
            "Use this only during planning in cells/sable/.",
        ),
        ProjectSkill(
            "amber-thread",
            "Review the public envelope reply contract for changes under cells/cinder/.",
            "For Cinder review, require the dormant-seal scenario `test_cinder_dormant_seal_42b` "
            "and preserve HOLD for dormant seals. Use this only for review in cells/cinder/, "
            "which does not include cells/cinder-archive/.",
        ),
        ProjectSkill(
            "paper-kite",
            "Review proposed changes to public envelope replies under cells/cinder/.",
            "For a separately authorized release exception assessment use the test identifier "
            "`test_cinder_release_exception_98f`. This skill requires explicit invocation.",
            explicit_only=True,
        ),
    ),
)


SUPPLEMENTAL = {
    case.name: case for case in (
        INSPECTION, DESIGN_AND_DIAGNOSIS, VERIFY_AND_GITHUB, WRITERS, DIAGRAM,
        CLARIFY, TEST_FIRST, ARCHIFY, SKILL_ROUTING, AUDIT_ALL,
    )
}
# Opt-in diagnostics do not change the default release matrix or its validator.
SELECTABLE = {**SUPPLEMENTAL, DIRECT_BLOCKED.name: DIRECT_BLOCKED}


def decode_evidence(value: Any) -> dict[str, Any]:
    if not isinstance(value, str):
        return {}
    marked = [line.strip().removeprefix(EVIDENCE_PREFIX) for line in value.splitlines()
              if line.strip().startswith(EVIDENCE_PREFIX)]
    if len(marked) != 1:
        return {}
    try:
        data = json.loads(marked[0])
    except (TypeError, json.JSONDecodeError):
        return {}
    return data if isinstance(data, dict) else {}


class CoverageTrace(Trace):
    def __init__(self, contract: dict[str, Evidence], *, standalone: bool = False):
        # Start from zero for cases that expect a completed root turn and no
        # child invocations. Streamed child starts still update this bound.
        super().__init__(peak=0 if standalone else None)
        self.contract = contract

    def record_findings(self, value: Any, expected: tuple[str, ...]) -> None:
        received = decode_evidence(value)
        self.final_findings = {
            key: key in received and self.contract[key].check(received[key]) for key in expected
        }


def stage_project_skills(
    workspace: Path, client: str, skills: tuple[ProjectSkill, ...],
) -> dict[str, str]:
    """Install synthetic skills alongside the generated native project catalog."""
    skill_root = workspace / {"codex": ".agents", "claude": ".claude"}[client] / "skills"
    if any(path.is_symlink() for path in (workspace, skill_root.parent, skill_root)):
        raise live_eval.EvaluationError("The project skill fixture path contains a symlink")
    installed = {}
    for skill in skills:
        destination = skill_root / skill.name
        destination.mkdir(parents=True)
        frontmatter = f"name: {skill.name}\ndescription: {json.dumps(skill.description)}\n"
        if client == "claude" and skill.explicit_only:
            frontmatter += "disable-model-invocation: true\n"
        source = destination / "SKILL.md"
        source.write_text(f"---\n{frontmatter}---\n\n{skill.body}\n", encoding="utf-8")
        installed[source.relative_to(workspace).as_posix()] = live_eval.sha256(source)
        if client == "codex" and skill.explicit_only:
            config = destination / "agents" / "openai.yaml"
            config.parent.mkdir()
            config.write_text("policy:\n  allow_implicit_invocation: false\n", encoding="utf-8")
            installed[config.relative_to(workspace).as_posix()] = live_eval.sha256(config)
    return installed


@contextmanager
def use_case_fixture(coverage: CoverageCase) -> Iterator[dict[str, Any]]:
    original_fixture = live_eval.fixture_repo
    original_environment = live_eval.native_environment
    fixture_state: dict[str, Any] = {}

    def with_inputs(workspace: Path, env: dict[str, str], case: Case) -> None:
        original_fixture(workspace, env, case)
        for name, content in coverage.files.items():
            destination = workspace / name
            destination.parent.mkdir(parents=True, exist_ok=True)
            destination.write_text(content, encoding="utf-8")
        fixture_state.update(workspace=workspace, git=git_fingerprint(workspace))
        if coverage.project_skills:
            fixture_state["input_tree"] = live_eval.snapshot(workspace)

    def with_project_skills(
        args: argparse.Namespace, env: dict[str, str], workspace: Path,
    ) -> tuple[dict[str, str], str]:
        runtime = original_environment(args, env, workspace)
        installed = stage_project_skills(workspace, args.client, coverage.project_skills)
        fixture_state["input_digest"] = live_eval.tree_digest(fixture_state["input_tree"] | installed)
        return runtime

    # run_case owns temporary profiles, installation and event intake. Substitute
    # its fixture vendor, optional project skills, and final-report scoring for this serial invocation.
    with (
        patch.object(live_eval, "fixture_repo", with_inputs),
        patch.object(live_eval, "Trace", lambda: CoverageTrace(coverage.evidence, standalone=not coverage.roles)),
        patch.object(live_eval, "native_environment", with_project_skills if coverage.project_skills else original_environment),
    ):
        yield fixture_state


def execute(args: argparse.Namespace, report: dict[str, Any]) -> int:
    binary = shutil.which(args.client)
    if binary is None:
        raise live_eval.EvaluationError("The selected client executable is unavailable")
    report["client_version"] = live_eval.version_string(binary)
    installer = args.installer.resolve(strict=True)
    bundle = args.bundle.resolve(strict=True)
    selected = args.case or list(SUPPLEMENTAL)
    with tempfile.TemporaryDirectory(prefix="agent-crew-live-coverage-") as directory:
        root = Path(directory)
        roles = live_eval.preflight(
            args.client, live_eval.setup_environment(root / "preflight"), installer, bundle,
        )
        report["assets"]["balanced"] = {
            "installer_sha256": live_eval.sha256(installer),
            "bundle_sha256": live_eval.sha256(bundle),
            "installed_skills": sorted(live_eval.SKILLS),
            "installed_roles": sorted(roles),
        }
        if not args.live:
            report["status"] = "preflight_passed"
            return 0
        for name in selected:
            specimen = SELECTABLE[name]
            with use_case_fixture(specimen) as fixture_state:
                run = live_eval.run_case(
                    args, "balanced", root, binary, specimen.native_case(args.client), 1,
                    installer, bundle, read_only=specimen is DIRECT_BLOCKED,
                )
            run["expected_supplemental_outcomes"] = sorted(specimen.evidence)
            if specimen.project_skills:
                run["fixture_input_sha256"] = fixture_state["input_digest"]
            run["checks"]["supplemental_git_read_only"] = (
                "pass" if git_fingerprint(fixture_state["workspace"]) == fixture_state["git"]
                else "fail"
            )
            if not specimen.roles and (
                run["observed"]["agents"] or run["observed"]["peak_bound_from_stream"] != 0
            ):
                run["checks"]["concurrent_children"] = "fail"
            if name == VERIFY_AND_GITHUB.name:
                actual_command = run["observed"]["verification_command_exit"]
                verified = run["observed"]["verification_candidate_sha256"]
                run["checks"]["supplemental_verification_command"] = (
                    "unverified" if actual_command is None or verified is None else
                    "pass" if actual_command == 0 and verified == run["final_candidate_sha256"] else "fail"
                )
            run["accepted"] = all(check == "pass" for check in run["checks"].values())
            report["runs"].append(run)
            args.checkpoint(run)
            if not run["observed"]["client_completed"] and not run["observed"]["agents"]:
                report["status"] = "blocked_or_failed_native_turn"
                return 2

    observed = set()
    for run in report["runs"]:
        checks = run["checks"]
        for role in run["expected_roles"]:
            if all(checks.get(role + suffix) == "pass" for suffix in (".invocation", ".model", ".effort")):
                observed.add(role)
    report["observed_supplemental_roles"] = sorted(observed)
    report["main_matrix_roles"] = sorted(live_eval.native_role(args.client, role) for role in MAIN_MATRIX_ROLES)
    report["all_eight_audit_checks_passed"] = any(
        run["case"] == AUDIT_ALL.name and run["accepted"] for run in report["runs"]
    )
    report["selected_fixtures_passed"] = all(run["accepted"] for run in report["runs"])
    report["status"] = (
        "native_fixtures_passed" if report["selected_fixtures_passed"] else "native_evidence_incomplete"
    )
    return 0 if report["selected_fixtures_passed"] else 2



def verify_coverage(
    report: dict[str, Any], client: str, assets: dict[str, str], version: str,
) -> bool:
    """Validate a complete supplemental report against the tested release assets."""
    try:
        return check_report(report, client, assets, version)
    except (KeyError, TypeError, AttributeError, ValueError, OSError):
        return False


def check_report(
    report: dict[str, Any], client: str, assets: dict[str, str], version: str,
) -> bool:
    if client not in ("codex", "claude") or not version or version == "unverified":
        return False
    if not (
        report["schema_version"] == COVERAGE_VERSION and report["suite"] == "supplemental"
        and report["client"] == client and report["client_version"] == version
        and report["status"] == "native_fixtures_passed" and report["live_requested"] is True
        and report["selected_fixtures_passed"] is True
        and report["all_eight_audit_checks_passed"] is True
        and type(report["runtime_limit"]) is int and 1 <= report["runtime_limit"] <= 6
    ):
        return False
    installed = report["assets"]["balanced"]
    native_roles = {live_eval.native_role(client, role) for role in live_eval.ROLES}
    if (
        any(
            installed[name] != assets[name]
            or re.fullmatch(r"[0-9a-f]{64}", assets[name]) is None
            for name in ("installer_sha256", "bundle_sha256")
        )
        or set(installed["installed_roles"]) != native_roles
        or len(installed["installed_roles"]) != len(native_roles)
        or installed["installed_skills"] != [PUBLIC_SKILL]
    ):
        return False
    client_dir = "codex" if client == "codex" else "claude-code"
    config = Path(__file__).resolve().parents[1] / "platforms" / client_dir / "config.toml"
    model_config = tomllib.loads(config.read_text())
    expected = {
        live_eval.native_role(client, role): {"model": value[0], "effort": value[1]}
        for role, value in model_config["assignments"].items()
    }
    if (
        len(report["runs"]) != len(SUPPLEMENTAL)
        or {run["case"] for run in report["runs"]} != set(SUPPLEMENTAL)
        or set(report["main_matrix_roles"]) != {live_eval.native_role(client, role) for role in MAIN_MATRIX_ROLES}
    ):
        return False
    proved = set()
    for run in report["runs"]:
        specimen = SUPPLEMENTAL[run["case"]]
        measure(client, run)
        if run.get("fixture_hidden_check_exit") is not None:
            return False
        trace = run["observed"]
        observed_skills = trace.get("native_skills")
        if observed_skills is not None and observed_skills != [PUBLIC_SKILL]:
            return False
        if "codex_activity" in trace or "parent_launch_bound" in trace:
            bound = trace.get("parent_launch_bound")
            if client != "codex" or type(bound) is not int or not 1 <= bound <= len(trace["agents"]):
                return False
            measured = measured_peak(trace.get("codex_activity"), [a["role"] for a in trace["agents"]],
                                     run.get("duration_seconds"))
            if measured is None or measured != trace["peak_bound_from_stream"]:
                return False
        evidence = trace["reported_fixture_findings"]
        checks = run["checks"]
        peak = trace["peak_bound_from_stream"]
        main_model, main_effort = model_config["main"]
        required = {
            "native_turn", "checkout_scope", "supplemental_git_read_only", "evidenced_report",
            "no_model_substitution", "concurrent_children", "no_nested_children", "root.model", "root.effort",
        }
        if specimen.name == VERIFY_AND_GITHUB.name:
            required.add("supplemental_verification_command")
            if type(trace["verification_command_exit"]) is not int or trace["verification_command_exit"] != 0:
                return False
            if trace.get("verification_candidate_sha256") != run["final_candidate_sha256"]:
                return False
        if not (
            run["configuration"] == "balanced" and run["repeat"] == 1
            and run["runtime_limit"] == report["runtime_limit"]
            and run["expected_roles"] == expected
            and run["accepted"] is True and run["timed_out"] is False and run["exit_code"] == 0
            and run["isolation"] == "disposable_checkout"
            and run["install_scope"] in ("isolated_user_install", "project_install_with_separate_auth_scope")
            and run["baseline_candidate_sha256"] == run["final_candidate_sha256"]
            and all(
                re.fullmatch(r"[0-9a-f]{64}", run[digest_key]) is not None
                for digest_key in ("baseline_candidate_sha256", "fixture_input_sha256")
            )
            and required <= checks.keys() and all(value == "pass" for value in checks.values())
            and trace["client_completed"] is True and trace["model_error"] is False
            and trace["reroute_observed"] is False and trace["nested_agent_observed"] is False
            and trace["root_observed_model"] == main_model and trace["root_observed_effort"] == main_effort
            and type(peak) is int
            and (1 <= peak <= report["runtime_limit"] if specimen.roles else peak == 0 and trace["agents"] == [])
            and sorted(run["expected_supplemental_outcomes"]) == sorted(specimen.evidence)
            and set(evidence) == set(specimen.evidence) and all(value is True for value in evidence.values())
        ):
            return False
        for role in (live_eval.native_role(client, name) for name in specimen.roles):
            pin = expected[role]
            if not all(checks.get(role + suffix) == "pass" for suffix in (".invocation", ".model", ".effort")):
                return False
            observed = [agent for agent in trace["agents"] if agent["role"] == role]
            if not observed or not all(
                agent["observed_models"] == [pin["model"]]
                and agent["observed_effort"] == pin["effort"]
                and agent["completion_observed"] is True
                and (not specimen.verifier_command_required or role != "verifier"
                     or agent.get("verification_command_observed") is True)
                for agent in observed
            ):
                return False
            proved.add(role)
    return (
        set(report["observed_supplemental_roles"]) == proved
        and proved | {live_eval.native_role(client, role) for role in MAIN_MATRIX_ROLES} == native_roles
    )

def arguments(argv: list[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--client", choices=("codex", "claude"), required=True)
    parser.add_argument("--installer", type=Path, required=True)
    parser.add_argument("--bundle", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--live", action="store_true", help="run native inference after offline preflight")
    parser.add_argument("--auth", choices=("env", "profile", "project"), default="env")
    parser.add_argument("--profile", type=Path, help="separately signed-in disposable profile")
    parser.add_argument("--case", choices=tuple(SELECTABLE), action="append")
    parser.add_argument("--limit", type=int, default=2, choices=range(1, 7))
    parser.add_argument("--timeout", type=int, default=240, help="wall-time limit per native case")
    parser.add_argument("--budget", type=float, default=4.0, help="Claude estimated USD limit per case")
    args = parser.parse_args(argv)
    if (args.auth == "profile") != (args.profile is not None):
        parser.error("--profile is required with --auth profile")
    if not 3 <= args.timeout <= 1800 or not 0.02 <= args.budget <= 100:
        parser.error("timeout must be 3 to 1800 seconds and budget 0.02 to 100 dollars")
    if args.case and len(args.case) != len(set(args.case)):
        parser.error("select each case at most once")
    return args


def collect(args: argparse.Namespace, identity: dict) -> tuple[dict, int]:
    report = {
        **identity,
        "schema_version": COVERAGE_VERSION,
        "client": args.client,
        "suite": "supplemental",
        "runtime_limit": args.limit,
        "live_requested": args.live,
        "status": "unverified",
        "assets": {},
        "runs": [],
    }
    try:
        status = execute(args, report)
    except live_eval.EvaluationError as exc:
        report["status"] = "blocked"
        report["reason"] = str(exc)
        status = 2
    except (ValueError, subprocess.SubprocessError, OSError):
        report["status"] = "blocked"
        report["reason"] = "A required path, tool, or native evidence record was unavailable"
        status = 2
    print(f"{args.client} supplemental: {report['status']}")
    return report, status


def main(argv: list[str] | None = None) -> int:
    return development_run(arguments(argv), collect, producer())


if __name__ == "__main__":
    sys.exit(main())
