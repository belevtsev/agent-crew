"""A missing parent wait event must not invent simultaneous assignments."""

import json
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest

from tools.activity import active_window, measured_peak, peak_active, relative_windows


class ActivityTests(unittest.TestCase):
    def test_later_reviewers_do_not_overlap_a_completed_worker(self):
        windows = relative_windows([
            ("worker", 100, 120), ("correctness", 128, 140), ("risk", 135, 149),
        ])
        self.assertEqual(peak_active(windows, ["worker", "risk", "correctness"]), 2)
        windows[2]["end_ms"] = 50
        self.assertEqual(peak_active(windows, ["worker", "risk", "correctness"]), 3)

    def test_all_roles_and_positive_intervals_are_required(self):
        self.assertIsNone(peak_active([], []))
        valid = relative_windows([("check", 1, 3), ("check", 3, 5)])
        self.assertEqual(peak_active(valid, ["check", "check"]), 2)
        self.assertIsNone(peak_active(valid, ["check", "other"]))
        self.assertIsNone(peak_active(valid, ["check"]))
        for end in (0, -1, True, 9_000_000, "100"):
            valid[0]["end_ms"] = end
            self.assertIsNone(peak_active(valid, ["check", "check"]))

    def test_evidence_must_fit_the_observed_duration(self):
        windows = relative_windows([("role", 100, 1110)])
        self.assertEqual(measured_peak(windows, ["role"], 1), 1)
        for duration in (None, True, 0.99, float("nan"), float("inf"), -1, "2"):
            self.assertIsNone(measured_peak(windows, ["role"], duration))
        windows[0]["start_ms"] = 5
        self.assertIsNone(measured_peak(windows, ["role"], 2))

    def test_task_windows_require_matching_identity_and_completed_native_turns(self):
        with TemporaryDirectory() as folder:
            path = Path(folder) / "session.jsonl"

            def record(*events):
                lines = [json.dumps({"type": "session_meta", "payload": {"id": "child"}})]
                for second, kind in events:
                    lines.append(json.dumps({
                        "timestamp": f"2026-01-01T00:00:{second:02d}.000Z",
                        "type": "event_msg", "payload": {"type": kind},
                    }))
                path.write_text("\n".join(lines))

            record((1, "task_started"), (2, "task_complete"),
                   (4, "task_started"), (6, "task_complete"))
            start, finish = active_window(path, "child")
            self.assertEqual(finish - start, 5000)
            self.assertIsNone(active_window(path, "unrelated"))
            record((1, "task_started"), (2, "turn_aborted"),
                   (4, "task_started"), (6, "task_complete"))
            lines = path.read_text().splitlines()
            header = json.dumps({"type": "session_meta", "payload": {"id": "root"}})
            lines.insert(1, header)
            path.write_text("\n".join(lines))
            self.assertIsNone(active_window(path, "child", "unrelated"))
            self.assertIsNone(active_window(path, "child"))
            start, finish = active_window(path, "child", "root")
            self.assertEqual(finish - start, 5000)
            path.write_text("\n".join([*lines, header]))
            self.assertIsNone(active_window(path, "child", "root"))
            record((1, "task_started"), (2, "turn_aborted"),
                   (4, "task_started"), (6, "task_complete"))
            start, finish = active_window(path, "child")
            self.assertEqual(finish - start, 5000)
            for events in [[(1, "task_started")], [(1, "task_started"), (2, "turn_aborted")],
                           [(1, "task_complete")], [(2, "task_started"), (1, "task_complete")],
                           [(1, "task_started"), (2, "task_complete"), (4, "task_started"),
                            (6, "turn_aborted")]]:
                record(*events)
                self.assertIsNone(active_window(path, "child"))

    def test_activity_rejects_foreign_or_failed_native_lifecycles(self):
        with TemporaryDirectory() as folder:
            path = Path(folder) / "session.jsonl"
            for change in ({}, {"thread_id": "other"}, {"turn_id": "other"}, {"status": "failed"},
                           {"is_error": True}, {"interrupted": True}):
                with self.subTest(change=change):
                    path.write_text("\n".join(map(json.dumps, [
                        {"type": "session_meta", "payload": {"id": "child"}},
                        {"type": "event_msg", "timestamp": "2026-01-01T00:00:01Z", "payload": {
                            "type": "task_started", "thread_id": "child", "turn_id": "work"}},
                        {"type": "event_msg", "timestamp": "2026-01-01T00:00:02Z", "payload": {
                            "type": "task_complete", "thread_id": "child", "turn_id": "work", **change}},
                    ])))
                    self.assertEqual(active_window(path, "child") is not None, not change)
