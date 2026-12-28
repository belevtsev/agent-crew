"""Bounded cost evidence for native trials and interrupted collections."""

from __future__ import annotations

from collections import Counter
from decimal import Decimal, ROUND_HALF_EVEN
import json
import os
from pathlib import Path
import re
import secrets


COST = {
    "codex": ("estimated_standard_codex_credits", "per_thread_rollout_totals_and_published_standard_rates"),
    "claude": ("estimated_api_usd", "claude_result_total_cost_usd"),
}
CODEX_STANDARD_RATES = {
    "gpt-6.3-astra": (Decimal(200), Decimal(10), Decimal(1000)),
    "gpt-6.2-sol": (Decimal(50), Decimal("2.5"), Decimal(250)),
    "gpt-6.1-terra": (Decimal(25), Decimal("1.25"), Decimal(125)),
    "gpt-6-luna": (Decimal("2.5"), Decimal("0.25"), Decimal("12.5")),
}
CODEX_TOKEN_FIELDS = ("input_tokens", "cached_input_tokens", "output_tokens")
MAX_CODEX_THREADS = 100
MAX_CODEX_THREAD_TOKENS = 1_000_000_000
PROFILES = ("balanced", "premium")
IMPLEMENTATIONS = ("standard", "high-risk")
# Only these categories affect the paired cost comparison. Keep its ordering
# independent of the producer and check for drift against the real schedule.
TRIAL_ORDER = (
    *((case, profile) for case in IMPLEMENTATIONS for profile in (
        "balanced", "premium", "premium", "balanced", "balanced", "premium",
    )),
    ("other", "balanced"), ("other", "balanced"), ("other", "premium"),
    *(("other", "balanced") for _ in range(10)),
)


def positive(value) -> Decimal:
    if type(value) not in (int, float, Decimal):
        raise ValueError("missing amount")
    amount = Decimal(str(value))
    if not amount.is_finite() or not 0 < amount < Decimal("1e15"):
        raise ValueError("invalid amount")
    return amount


def codex_credits(rows: list[dict]) -> Decimal:
    """Price the sum exactly at the standard rates, rounding once per run."""
    if not isinstance(rows, list) or not 1 <= len(rows) <= MAX_CODEX_THREADS:
        raise ValueError("invalid Codex thread count")
    total = Decimal(0)
    for row in rows:
        if not isinstance(row, dict) or row.keys() != {*CODEX_TOKEN_FIELDS, "model"}:
            raise ValueError("invalid Codex cost row")
        model = row["model"]
        if not isinstance(model, str) or model not in CODEX_STANDARD_RATES:
            raise ValueError("unpriced Codex model")
        tokens = [row[key] for key in CODEX_TOKEN_FIELDS]
        if any(type(value) is not int or not 0 <= value <= MAX_CODEX_THREAD_TOKENS for value in tokens):
            raise ValueError("invalid Codex token count")
        inputs, cached, outputs = tokens
        if inputs + outputs == 0 or cached > inputs:
            raise ValueError("inconsistent Codex token count")
        input_rate, cached_rate, output_rate = CODEX_STANDARD_RATES[model]
        total += (inputs - cached) * input_rate + cached * cached_rate + outputs * output_rate
    return (total / 1_000_000).quantize(Decimal("0.0000001"), rounding=ROUND_HALF_EVEN)


def reprice_codex(observed: dict) -> Decimal:
    """Require one token row for the root and each observed child model."""
    rows = observed.get("codex_thread_usage")
    amount = codex_credits(rows)
    agents = observed.get("agents")
    count = observed.get("codex_threads_with_usage")
    if not isinstance(agents, list) or type(count) is not int or count != len(rows) or count != len(agents) + 1:
        raise ValueError("incomplete Codex thread usage")
    if rows[0]["model"] != observed.get("root_observed_model"):
        raise ValueError("inconsistent Codex root model")
    child_models = []
    for agent in agents:
        models = agent.get("observed_models") if isinstance(agent, dict) else None
        if not isinstance(models, list) or len(models) != 1 or not isinstance(models[0], str):
            raise ValueError("unpriced Codex child")
        child_models.append(models[0])
    if Counter(child_models) != Counter(row["model"] for row in rows[1:]):
        raise ValueError("inconsistent Codex child models")
    return amount


def measure(client: str, run: dict) -> tuple[Decimal, Decimal]:
    """Validate the native cost source before including a run in qualification."""
    cost = run["cost"]
    if (cost["unit"], cost["source"]) != COST[client]:
        raise ValueError("wrong cost source")
    amount = positive(cost["amount"])
    observed = run["observed"]
    usage = observed["usage"]
    if not isinstance(usage, dict):
        raise ValueError("invalid usage")
    if client == "claude":
        if "codex_thread_usage" in observed or positive(usage["estimated_total_cost_usd"]) != amount:
            raise ValueError("inconsistent Claude total")
    else:
        tokens = [usage["input_tokens"], usage["output_tokens"], usage.get("cached_input_tokens", 0)]
        if (any(type(x) is not int or x < 0 for x in tokens)
                or tokens[0] + tokens[1] == 0 or tokens[2] > tokens[0]):
            raise ValueError("invalid Codex usage")
        if reprice_codex(observed) != amount:
            raise ValueError("inconsistent Codex total")
    return amount, positive(run["duration_seconds"])


class Attempt:
    """Keep a safe, separate spend receipt until both qualifying reports exist."""

    def __init__(self, folder: Path, client: str, identity: dict):
        self.path = folder / f"{client}-attempt.json"
        self.data = {**identity, "client": client, "unit": COST[client][0],
                     "attempt_id": secrets.token_hex(16), "trial_count": 0, "runs": []}

    def save(self):
        staged = self.path.with_suffix(".tmp")
        with staged.open("x", encoding="utf-8") as stream:
            json.dump(self.data, stream, allow_nan=False)
            stream.flush()
            os.fsync(stream.fileno())
        staged.replace(self.path)

    def start(self, case: str, profile: str):
        # A hard interruption after this point must leave an unpriced observation,
        # never a zero-cost success. Only fixed categories are safe to upload.
        self.data["trial_count"] += 1
        self.data["runs"].append({
            "index": self.data["trial_count"],
            "configuration": profile,
            "category": case if case in IMPLEMENTATIONS else "other",
            "amount": None, "duration_seconds": None,
        })
        self.save()

    def finish(self, run: dict):
        row = self.data["runs"][-1]
        measure(self.data["client"], run)
        row.update(amount=run["cost"]["amount"], duration_seconds=run["duration_seconds"])
        self.save()


def previous_spend(report: dict) -> dict:
    """Recompute prior spend from bounded, producer-matched receipts exactly once."""
    prior = report["prior_attempts"]
    if not isinstance(prior, list) or len(prior) > 100:
        raise ValueError("invalid attempt count")
    expected = {key: report[key] for key in ("client", "producer_commit", "evaluation_source_sha256")}
    expected["unit"] = COST[report["client"]][0]
    seen = set()
    totals = {key: Decimal(0) for key in (*PROFILES, "other", "duration_seconds")}
    count = 0
    for receipt in prior:
        if (not isinstance(receipt, dict) or receipt.keys() != expected.keys() | {"attempt_id", "trial_count", "runs"}
                or any(receipt[k] != value for k, value in expected.items())):
            raise ValueError("different producer")
        identifier = receipt["attempt_id"]
        if not re.fullmatch("[0-9a-f]{32}", identifier) or identifier in seen:
            raise ValueError("duplicate or invalid attempt")
        seen.add(identifier)
        rows = receipt["runs"]
        if (not isinstance(rows, list) or not 1 <= len(rows) <= len(TRIAL_ORDER)
                or type(receipt["trial_count"]) is not int or receipt["trial_count"] != len(rows)):
            raise ValueError("missing or excessive trial count")
        for index, row in enumerate(rows, 1):
            if (not isinstance(row, dict)
                    or row.keys() != {"index", "configuration", "category", "amount", "duration_seconds"}
                    or type(row["index"]) is not int or row["index"] != index
                    or (row["category"], row["configuration"]) != TRIAL_ORDER[index - 1]):
                raise ValueError("invalid trial")
            key = "other" if row["category"] == "other" else row["configuration"]
            totals[key] += positive(row["amount"])
            totals["duration_seconds"] += positive(row["duration_seconds"])
            count += 1
    return {**totals, "collections": len(seen), "trials": count}
