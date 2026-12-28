"""One invalid observation per replay, checking the exact decision it affects."""
from copy import deepcopy
import unittest

from test_live import implementation_history
from live_eval import assess_native, tree_digest


class EvidenceInvariants(unittest.TestCase):
    def test_later_coordinator_green_requires_new_independent_evidence(self):
        for client in ("codex", "claude"):
            with self.subTest(client=client):
                case, roles, trace, before, after, launches = implementation_history(
                    client, [("fixed", {"reviewer": "approve"})]
                )

                def assess():
                    return assess_native(case, client, False, roles, trace, before, after,
                                         launches, 1, 0, 0, False, 2)

                self.assertEqual(set(assess().values()), {"pass"})
                # A successful check after review still needs its own independent rerun,
                # even if the code and the test command are unchanged.
                end = max(agent.completed_at for agent in trace.agents.values())
                trace.command_started = (end + 1, "rerun")
                trace.command_finished = "rerun"
                trace.command_event = end + 2
                trace.main_checks.append((end + 2, 0, tree_digest(after)))
                checks = assess()
                self.assertEqual(checks["test_first_green"], "pass")
                self.assertEqual(checks["independent_verification"], "fail")
                self.assertNotEqual(checks["reviewer.reviewed_final_candidate"], "pass")

    def test_corrupting_one_observation_invalidates_the_corresponding_check(self):
        for client in ("codex", "claude"):
            case, roles, control, before, after, original = implementation_history(
                client, [("fixed", {"reviewer": "approve"})]
            )
            keys = {a.role: k for k, a in control.agents.items()}
            worker, verifier, reviewer = (keys[k] for k in ("coder", "verifier", "reviewer"))

            def check(trace, launches, result=after):
                return assess_native(case, client, False, roles, trace, before, result, launches,
                                     1, 0, 0, False, 6)

            self.assertEqual(set(check(control, original).values()), {"pass"})

            def red(trace, event, code):
                trace.main_checks[0] = (event, code, tree_digest(before))
                trace.red_events = {event}

            def tied_verifiers(trace):
                duplicate = deepcopy(trace.agents[verifier])
                duplicate.assistant_id = "other-verifier"
                trace.agents["other-verifier"] = duplicate

            # Keep an apparently passing summary. No other check can rescue bad evidence.
            for name, field, mutate in (
                ("zero red event", "test_first_red", lambda t: red(t, 0, 1)),
                ("red at worker start", "test_first_red", lambda t: red(t, t.agents[worker].started_at, 1)),
                ("incorrect red exit", "test_first_red", lambda t: red(t, 2, 2)),
                ("worker completes before launch", "test_first_green",
                 lambda t: setattr(t.agents[worker], "completed_at", 2)),
                ("foreign command result", "test_first_green",
                 lambda t: setattr(t, "command_finished", "unrelated")),
                ("superseded green", "test_first_green",
                 lambda t: setattr(t, "command_event", t.command_event + 1)),
                ("nonzero terminal exit", "test_first_green", lambda t: setattr(t, "command_exit", 1)),
                ("nonzero recorded exit", "test_first_green",
                 lambda t: t.main_checks.__setitem__(-1, (t.command_event, 1, tree_digest(after)))),
                ("coordinator as verifier", "independent_verification",
                 lambda t: setattr(t, "root", verifier if client == "codex" else t.agents[verifier].assistant_id)),
                ("verifier completes at launch", "independent_verification",
                 lambda t: setattr(t.agents[verifier], "completed_at", t.agents[verifier].started_at)),
                ("two verifiers with the same launch", "independent_verification", tied_verifiers),
            ):
                with self.subTest(client=client, case=name):
                    trace = deepcopy(control)
                    mutate(trace)
                    snapshots = {**original, "other-verifier": tree_digest(after)}
                    self.assertNotEqual(check(trace, snapshots)[field], "pass")

            with self.subTest(client=client, case="review started on different content"):
                snapshots = {**original, reviewer: tree_digest(before)}
                self.assertNotEqual(check(deepcopy(control), snapshots)["reviewer.reviewed_final_candidate"],
                                    "pass")
            with self.subTest(client=client, case="no implementation change"):
                trace = deepcopy(control)
                trace.main_checks[-1] = (trace.command_event, 0, tree_digest(before))
                self.assertNotEqual(check(trace, original, before)["test_first_green"], "pass")
