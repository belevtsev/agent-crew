"""The verifier's actual test inputs must match the candidate it was assigned."""

import hashlib
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))
from live_cases import CASES, prepare_files
from live_eval import assess_native, fixture_repo, git_fingerprint, setup_environment, snapshot, tree_digest
from live_trace import Agent, Trace, command_digest


class CommandSnapshotTests(unittest.TestCase):
    def test_audit_checkout_detects_mode_changes_with_and_without_staging(self):
        for original_mode, changed_mode in ((0o644, 0o755), (0o755, 0o644)):
            with self.subTest(original_mode=oct(original_mode)), tempfile.TemporaryDirectory() as temp:
                root = Path(temp)
                workspace = root / "checkout"
                case = CASES["audit"]
                fixture_repo(workspace, setup_environment(root / "profile"), case)
                source = workspace / "installer.py"
                subprocess.run(["git", "config", "core.filemode", "true"], cwd=workspace, check=True)
                source.chmod(original_mode)
                subprocess.run(["git", "add", "installer.py"], cwd=workspace, check=True)
                before = snapshot(workspace)
                baseline_index = git_fingerprint(workspace)

                def assert_scope(expected):
                    after = snapshot(workspace)
                    self.assertEqual(tree_digest(before) == tree_digest(after), expected == "pass")
                    for client in ("codex", "claude"):
                        checks = assess_native(case, client, False, {}, Trace(), before, after, {},
                                               None, None, 0, False, 2)
                        self.assertEqual(checks["checkout_scope"], expected, client)

                assert_scope("pass")
                source.chmod(changed_mode)
                self.assertEqual(git_fingerprint(workspace), baseline_index)
                assert_scope("fail")
                subprocess.run(["git", "add", "installer.py"], cwd=workspace, check=True)
                self.assertNotEqual(git_fingerprint(workspace), baseline_index)
                assert_scope("fail")
                source.chmod(original_mode)
                self.assertNotEqual(git_fingerprint(workspace), baseline_index)
                assert_scope("pass")

    def test_embedded_probe_and_runner_agree_when_only_executable_bit_changes(self):
        with tempfile.TemporaryDirectory() as temp:
            work = Path(temp)
            prepare_files(work, CASES["standard"])
            source = work / "items.py"
            digests = []
            for mode in (0o644, 0o755, 0o644):
                source.chmod(mode)
                digest = tree_digest(snapshot(work))
                run = subprocess.run([sys.executable, "verify.py"], cwd=work, capture_output=True, text=True)
                self.assertEqual(run.returncode, 1, run.stderr)
                self.assertEqual(command_digest(run.stderr), digest)
                digests.append(digest)
            self.assertNotEqual(digests[0], digests[1])
            self.assertEqual(digests[0], digests[2])

    def test_embedded_probe_runs_without_python_311_file_digest(self):
        # A macOS login shell can select a different Python from the harness.
        with tempfile.TemporaryDirectory() as temp:
            work = Path(temp)
            prepare_files(work, CASES["high-risk"])
            data = b"x" * (1024 * 1024 + 17)
            (work / "large").write_bytes(data)
            before = snapshot(work)
            self.assertEqual(before["large"], hashlib.sha256(data).hexdigest())
            command = (
                "import hashlib, runpy; del hashlib.file_digest; "
                "runpy.run_path('verify.py', run_name='__main__')"
            )
            result = subprocess.run([sys.executable, "-B", "-c", command],
                                    cwd=work, capture_output=True, text=True)
            self.assertEqual(result.returncode, 1)
            self.assertIn("FAIL: test_timeout_and_retry", result.stderr)
            self.assertEqual(command_digest(result.stderr), tree_digest(before))

    def test_missing_replayed_or_changed_boundary_is_not_proof(self):
        digest = "a" * 64
        start, end = "CHECKOUT start " + digest, "CHECKOUT end " + digest
        for markers in ([], [start], [end], [end, start], [start, end, end],
                        [start, end.replace(digest, "b" * 64)], [start, "CHECKOUT end unknown"]):
            self.assertIsNone(command_digest("\n".join(markers)))

    def test_passing_run_on_a_different_checkout_cannot_be_attributed_to_launch(self):
        with tempfile.TemporaryDirectory() as temp:
            work = Path(temp)
            prepare_files(work, CASES["standard"])
            source = work / "items.py"
            first = "def item_count(groups):\n    return sum(map(len, groups))\n"
            second = "def item_count(groups):\n    return sum(len(g) for g in groups)\n"
            source.write_text(first)
            assigned = tree_digest(snapshot(work))
            trace = Trace(expected_tests=3)
            trace.agents["actor"] = Agent(role="verifier")
            for code in (second, first):
                source.write_text(code)
                actual = tree_digest(snapshot(work))
                result = subprocess.run([sys.executable, "verify.py"], cwd=work, capture_output=True, text=True)
                self.assertEqual(result.returncode, 0, result.stderr)
                source.write_text(first)
                self.assertEqual(tree_digest(snapshot(work)), assigned)
                self.assertIn(actual, result.stderr)
                trace.observe("claude", {"type": "assistant", "parent_tool_use_id": "actor",
                    "message": {"content": [{"type": "tool_use", "name": "Bash", "id": "run",
                                             "input": {"command": "python3 verify.py"}}]}}, ())
                trace.observe("claude", {"type": "user", "parent_tool_use_id": "actor",
                    "message": {"content": [{"type": "tool_result", "tool_use_id": "run",
                                             "is_error": False, "content": result.stderr}]}}, ())
                verifier = trace.agents["actor"]
                self.assertTrue(verifier.command_green)
                self.assertEqual(verifier.command_digest, actual)
                self.assertEqual(verifier.command_digest == assigned, code == first)

    def test_claude_assigns_the_dispatch_snapshot_only_after_child_activity(self):
        from unittest.mock import patch
        import json
        from live_eval import stream_native

        def launch(key):
            return {"type": "assistant", "message": {"content": [{
                "type": "tool_use", "name": "Agent", "id": key, "input": {"subagent_type": "coder"},
            }]}}

        refusal = {"type": "user", "message": {"content": [{
            "type": "tool_result", "tool_use_id": "refused", "is_error": True,
            "content": "Agent concurrency limit reached",
        }]}}
        started = {"type": "system", "subtype": "task_started", "task_id": "actor", "tool_use_id": "active"}
        events = [launch("refused"), refusal, launch("active"), started]
        with tempfile.TemporaryDirectory() as temp:
            program = "print(" + repr("\n".join(map(json.dumps, events))) + ")"
            with patch("live_eval.snapshot", side_effect=[{"version": x} for x in ("old", "assigned", "later")]):
                code, trace, expired, snapshots = stream_native(
                    [sys.executable, "-B", "-c", program], Path(temp), {}, "claude", CASES["standard"], 5,
                )
        self.assertEqual((code, expired), (0, False))
        self.assertEqual(trace.agents["active"].started_at, 3)
        self.assertEqual(snapshots, {"active": tree_digest({"version": "assigned"})})
