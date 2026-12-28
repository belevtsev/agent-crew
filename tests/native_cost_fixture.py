"""Synthetic Codex usage with independently known prices."""

from decimal import Decimal


OUTPUT_TOKENS_PER_CREDIT = {
    "gpt-6.3-astra": 1_000,
    "gpt-6.2-sol": 4_000,
    "gpt-6.1-terra": 8_000,
    "gpt-6-luna": 80_000,
}


def seed_codex_cost(run):
    """Give each synthetic child 0.005 credits and the root the balance."""
    def usage(model, credits):
        tokens = credits * OUTPUT_TOKENS_PER_CREDIT[model]
        assert tokens == int(tokens) and tokens > 0
        return {"model": model, "input_tokens": 0, "cached_input_tokens": 0, "output_tokens": int(tokens)}

    observed = run["observed"]
    children = observed["agents"]
    child_credits = Decimal("0.005")
    root_credits = Decimal(str(run["cost"]["amount"])) - child_credits * len(children)
    rows = [usage(observed["root_observed_model"], root_credits)]
    rows.extend(usage(agent["observed_models"][0], child_credits) for agent in children)
    observed["codex_thread_usage"] = rows
    observed["codex_threads_with_usage"] = len(rows)
    observed["usage"] = {key: value for key, value in rows[0].items() if key != "model"}
