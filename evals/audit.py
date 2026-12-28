"""Fixture oracles for checking audit observations against sanitized inputs."""

from __future__ import annotations

from collections.abc import Iterable, Mapping


def occupied_time(intervals: Iterable[tuple[int, int]]) -> int:
    """Return the union of tool wait intervals in milliseconds."""
    total = 0
    latest_end: int | None = None
    for start, end in sorted(intervals):
        if start < 0 or end < start:
            raise ValueError("invalid interval")
        boundary = start if latest_end is None else max(start, latest_end)
        total += max(0, end - boundary)
        latest_end = end if latest_end is None else max(end, latest_end)
    return total


def compare_ci(
    current: Mapping[str, int], candidate: Mapping[str, int], *, rate: int | None
) -> dict[str, int | None]:
    """Report wall-clock, aggregate usage and billed-cost changes separately."""
    wall_change = candidate["wall_seconds"] - current["wall_seconds"]
    runner_change = candidate["runner_minutes"] - current["runner_minutes"]
    return {
        "wall_seconds_change": wall_change,
        "runner_minutes_change": runner_change,
        "billed_cost_change": (runner_change * rate if rate is not None else None),
    }
