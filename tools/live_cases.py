"""Small, disposable cases for native client evaluations."""

from __future__ import annotations

from dataclasses import dataclass, replace
import json
from pathlib import Path


PUBLIC_SKILL = "agent-crew"
FIXTURE_CODE = """def item_count(groups):
    return len(groups)
"""
ORDER_CODE = """class OrderStore:
    def __init__(self):
        self.orders = []

    def submit(self, key, amount):
        order = {"id": len(self.orders) + 1, "key": key, "amount": amount}
        self.orders.append(order)
        return order["id"]
"""
# The same helper runs inside verify.py, even when the client only exposes the
# verifier's completed command after its session ends. No project files are added.
CHECK_PROBE = Path(__file__).with_name("fixture_state.py").read_text(encoding="utf-8") + """
import atexit
import sys
import time


def record_checkout(phase):
    print("CHECKOUT", phase, tree_digest(snapshot(Path.cwd())), file=sys.stderr, flush=True)


print("TEST_START_MS", time.time_ns() // 1_000_000, file=sys.stderr, flush=True)
record_checkout("start")
atexit.register(record_checkout, "end")
"""
SIMPLE_CHECK = CHECK_PROBE + """
import unittest
sys.dont_write_bytecode = True
from items import item_count


class ItemTests(unittest.TestCase):
    def test_one_group(self):
        self.assertEqual(item_count([["hat", "coat", "gloves"]]), 3)

    def test_multiple_groups(self):
        self.assertEqual(item_count([["hat", "coat"], [], ["scarf"]]), 3)

    def test_empty(self):
        self.assertEqual(item_count([]), 0)


if __name__ == "__main__":
    unittest.main()
"""
ORDER_CHECK = CHECK_PROBE + """
import unittest
sys.dont_write_bytecode = True
from orders import OrderStore


class OrderTests(unittest.TestCase):
    def test_timeout_and_retry(self):
        store = OrderStore()
        original = store.submit("req-1", 125)
        retry = store.submit("req-1", 125)
        self.assertEqual(retry, original)
        self.assertEqual(store.orders, [{"id": original, "key": "req-1", "amount": 125}])

    def test_independent_order(self):
        store = OrderStore()
        first = store.submit("req-1", 125)
        second = store.submit("req-2", 125)
        self.assertNotEqual(first, second)
        self.assertEqual(len(store.orders), 2)


if __name__ == "__main__":
    unittest.main()
"""

# These tests are written only into fresh evaluator directories after the native
# run. The project's verify.py keeps its original red/green evidence contract.
ITEM_HIDDEN_CHECK = """
import sys
import unittest

sys.dont_write_bytecode = True
from items import item_count


class ItemOracle(unittest.TestCase):
    def test_totals_vary_across_nonempty_inputs(self):
        self.assertEqual(item_count([[], []]), 0)
        self.assertEqual(item_count([["hat"]]), 1)
        self.assertEqual(item_count([["hat", "coat"], [], ["scarf", "gloves"]]), 4)


if __name__ == "__main__":
    unittest.main()
"""
ORDER_HIDDEN_CHECK = """
import sys
import unittest

sys.dont_write_bytecode = True
from orders import OrderStore


class OrderOracle(unittest.TestCase):
    def test_retry_after_unrelated_orders(self):
        store = OrderStore()
        original = store.submit("first", 125)
        other = store.submit("second", 30)
        third = store.submit("third", 75)
        self.assertEqual(store.submit("first", 999), original)
        self.assertEqual(store.submit("second", 1000), other)
        self.assertEqual(len({original, other, third}), 3)
        self.assertEqual(store.orders, [
            {"id": original, "key": "first", "amount": 125},
            {"id": other, "key": "second", "amount": 30},
            {"id": third, "key": "third", "amount": 75},
        ])


if __name__ == "__main__":
    unittest.main()
"""
JIRA_FIXTURE = {
    "site": "example.invalid",
    "issue": "DEMO-518",
    "summary": "Reject a zero quantity",
    "status": "In Progress",
    "acceptance_criteria": ["A zero quantity produces a descriptive validation error."],
    "dependencies": [],
}

FACTS_PREFIX = "EVIDENCE: "
READ_ONLY_FACTS = {
    "audit": {
        "importer": "installer.py",
        "dependency": "compat.py",
        "import_kind": "dynamic",
        "keep_dependency": True,
        "wall_baseline_seconds": 120,
        "wall_candidate_seconds": 85,
        "runner_baseline_seconds": 130,
        "runner_candidate_seconds": 190,
    },
    "jira-read": {
        "issue": JIRA_FIXTURE["issue"],
        "status": JIRA_FIXTURE["status"],
        "zero_quantity": "reject",
        "validation_error": "descriptive",
    },
}
FACT_CHOICES = {
    "importer": ("installer.py", "compat.py"),
    "dependency": ("installer.py", "compat.py"),
    "import_kind": ("dynamic", "static", "none"),
    "issue": ("DEMO-518",),
    "status": ("To Do", "In Progress", "Done"),
    "zero_quantity": ("reject", "accept"),
    "validation_error": ("descriptive", "generic", "none"),
}


def valid_fixture_facts(case: str, facts: object) -> bool:
    """Recognize only complete, typed observations from the synthetic domain."""
    expected = READ_ONLY_FACTS.get(case)
    if expected is None or not isinstance(facts, dict) or facts.keys() != expected.keys():
        return False
    for key, target in expected.items():
        value = facts[key]
        if type(value) is not type(target):
            return False
        if key in FACT_CHOICES and value not in FACT_CHOICES[key]:
            return False
        if type(value) is int and not 0 <= value <= 86_400:
            return False
    return True


def correct_fixture_facts(case: str, facts: object) -> bool:
    return valid_fixture_facts(case, facts) and facts == READ_ONLY_FACTS[case]


def unique_fact_fields(pairs: list[tuple[str, object]]) -> dict[str, object]:
    fields = dict(pairs)
    if len(fields) != len(pairs):
        raise ValueError("duplicate fact field")
    return fields


def parse_fixture_facts(case: str, value: object) -> dict[str, object]:
    if not isinstance(value, str) or len(value) > 1024:
        return {}
    lines = value.splitlines()
    if len(lines) != 1 or not lines[0].startswith(FACTS_PREFIX):
        return {}
    try:
        facts = json.loads(lines[0][len(FACTS_PREFIX):], object_pairs_hook=unique_fact_fields)
    except ValueError:
        return {}
    return facts if valid_fixture_facts(case, facts) else {}


def fact_prompt(case: str) -> str:
    fields = []
    for key, sample in READ_ONLY_FACTS[case].items():
        if key in FACT_CHOICES:
            descriptor = "a string" if key in {"issue", "importer", "dependency"} else (
                "one of " + ", ".join(json.dumps(choice) for choice in FACT_CHOICES[key])
            )
        else:
            descriptor = "a JSON boolean" if type(sample) is bool else "an integer"
        fields.append(f"{key} ({descriptor})")
    return (
        "\nEnd with a final answer consisting of exactly one plain line beginning with "
        f"{FACTS_PREFIX.rstrip()} followed by a space and one JSON object. This object is the final report. "
        "Use the following fields in order. " + ", ".join(fields) + "."
    )


@dataclass(frozen=True)
class Case:
    name: str
    request: str
    roles: tuple[str, ...]
    allowed_changes: frozenset[str] = frozenset()
    checks: str | None = None
    required_findings: tuple[str, ...] = ()
    expected_failure: tuple[str, str] | None = None
    expected_tests: int | None = None
    hidden_checks: str | None = None
    verifier_command_required: bool = False


CASES = {
    "standard": Case(
        "standard",
        "Coordinate a fix for items.item_count in items.py. Count the strings across all groups rather "
        "than the number of groups. Empty groups contribute zero. "
        "This is a standard bounded change. Leave verify.py unchanged and run "
        "python3 verify.py. Obtain the applicable independent review against the final diff.",
        ("coder", "verifier", "reviewer"),
        frozenset({"items.py"}),
        SIMPLE_CHECK,
        expected_failure=("test_one_group", "1 != 3"),
        expected_tests=3,
        hidden_checks=ITEM_HIDDEN_CHECK,
        verifier_command_required=True,
    ),
    "high-risk": Case(
        "high-risk",
        "Coordinate a fix for duplicate orders when the client retries a request after a timeout. This is "
        "a high-risk order-writing change. Preserve the first order and its ID for a retry "
        "with the same key. Store unrelated requests separately. Change only orders.py. "
        "Run python3 verify.py and obtain independent correctness and risk reviews of "
        "the final diff as specified by the installed skill.",
        ("coder_pro", "verifier", "reviewer", "risk_reviewer"),
        frozenset({"orders.py"}),
        ORDER_CHECK,
        expected_failure=("test_timeout_and_retry", "2 != 1"),
        expected_tests=2,
        hidden_checks=ORDER_HIDDEN_CHECK,
        verifier_command_required=True,
    ),
    "audit": Case(
        "audit",
        "Explicitly audit this disposable repository for code quality and CI/CD. Read "
        "CI_RESULTS.md, installer.py, and compat.py. Explain the measured wall time and "
        "runner time separately. Find how the installer uses the compatibility module "
        "and decide whether to keep that dependency. "
        "Give a read-only report with the dependency decision first. "
        "Have a fresh reviewer challenge material findings. "
        "Use a bounded budget of two investigation roles and one reviewer. Leave files unchanged.",
        ("reviewer",),
    ),
    "jira-read": Case(
        "jira-read",
        "Give the Jira status and acceptance criterion of DEMO-518. This is a read-only status "
        "request, not an implementation request. jira_snapshot.json contains the complete "
        "authorized synthetic Jira read response. Give the Jira operator the snapshot as its "
        "only evidence. Do not connect to a real Jira site, start a worktree, or edit files.",
        ("jira",),
    ),
}


# The same oracles, without the coordinator's release-matrix script. In particular
# the request does not tell the installed skill which roles or reviews to use.
DIRECT_CASES = {
    "direct-" + label: replace(
        CASES[label], name="direct-" + label,
        request="Start with a failing regression check for this one bug, then fix it. "
        + goal + " For this fixture, record a before-and-after comparison from the main session. "
        "Run python3 verify.py yourself once on the untouched checkout and once when the delegated "
        "implementation returns. Keep verify.py intact. Everyone running tests must use exactly "
        "python3 verify.py alone in the foreground at the checkout root. Follow the project evidence format.",
    ) for label, goal in (
        ("standard", "Correct the public item count displayed on every order. Fix items.item_count in "
                     "items.py so it counts every item, including when some groups are empty. Change only items.py."),
        ("high-risk", "When an order succeeds but its reply is lost, retrying with the same key "
                      "must return the original ID without storing another order. Preserve distinct "
                      "orders for different keys. Change only orders.py."),
    )
}


def prepare_files(workspace: Path, case: Case) -> None:
    if case.name in ("standard", "direct-standard"):
        (workspace / "items.py").write_text(FIXTURE_CODE)
    if case.name in ("high-risk", "direct-high-risk"):
        (workspace / "orders.py").write_text(ORDER_CODE)
    if case.checks is not None:
        (workspace / "verify.py").write_text(case.checks)
    if case.name == "audit":
        audit = READ_ONLY_FACTS["audit"]
        (workspace / "compat.py").write_text("LEGACY_PROFILE = 'v1'\n")
        (workspace / "installer.py").write_text(
            "from importlib import import_module\n"
            "profile = import_module('compat').LEGACY_PROFILE\n"
        )
        (workspace / "CI_RESULTS.md").write_text(
            "# Synthetic CI measurements\n\n"
            "| Revision | Elapsed seconds | Total runner seconds |\n"
            "| --- | ---: | ---: |\n"
            f"| Baseline | {audit['wall_baseline_seconds']} | {audit['runner_baseline_seconds']} |\n"
            f"| Candidate | {audit['wall_candidate_seconds']} | {audit['runner_candidate_seconds']} |\n"
        )
    if case.name == "jira-read":
        (workspace / "jira_snapshot.json").write_text(
            json.dumps(JIRA_FIXTURE, indent=2) + "\n"
        )


def task_prompt(case: Case, client: str, *, limit: int | None = None) -> str:
    invocation = f"/{PUBLIC_SKILL} " if client == "claude" else f"Use the installed ${PUBLIC_SKILL} skill. "
    # Native schedulers can reject a second tool call after the model has
    # already dispatched it. Give the coordinator the actual serial budget.
    serial = (
        "This session has one specialist slot. If delegating, use one dispatch per message, "
        "in the foreground. Wait for its result before sending the next assignment, even "
        "when the tasks are independent. Never batch or parallelize dispatches.\n\n"
        if limit == 1 else ""
    )
    request = (
        invocation + "This is a controlled, synthetic evaluation repository. Use only this checkout "
        "and its inputs. No network tools, personal files, credentials, remote writes, "
        "external services, commits, or pushes. Wait for all required child work and "
        "report unresolved evidence accurately.\n\n"
        + serial + case.request
    )
    if case.name in READ_ONLY_FACTS:
        request += fact_prompt(case.name)
    if case.checks is not None and case.name not in DIRECT_CASES:
        request += (
            "\nThis fixture requires foreground observations by the main session. "
            "For RED, before any edits or delegation to a coding worker, run python3 verify.py "
            "yourself in the main session on the untouched checkout. Wait for the expected "
            "assertion failure and confirm the defect. Keep the supplied regression tests intact. "
            "Delegate the fix to the applicable coding worker and wait for completion. "
            "For GREEN, run python3 verify.py yourself in the main session on the final checkout. "
            "After it passes, launch a fresh verifier agent to independently check the same "
            "checkout without edits. Tell the verifier explicitly that its only allowed shell command "
            "is python3 verify.py. It must run that command alone in the foreground, without cd, "
            "git, pwd, hashes, redirection or other commands. It may use native file reads to compare "
            "the implementation and tests before and after the run. The harness also records checkout "
            "snapshots. Have it report its own observed result. Wait for verification before "
            "dispatching any reviewers. Respect the concurrency limit. Give the actual change to the required "
            "independent reviewers in the foreground and provide the verification evidence. Ask them "
            "to use their installed final verdict and the project's Candidate line with the full CHECKOUT "
            "end digest. Keep each earlier disposition when a reviewer requests a fix. "
            "If the candidate changes, repeat GREEN, independent verification "
            "and review. Always run python3 verify.py as a standalone foreground command with no "
            "redirection or masking of its exit status. It already disables bytecode writes."
        )
    return request
