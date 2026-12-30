---
name: test-first
description: Prove one behavior change with a failing check, the fix and an independent rerun. Use for TDD or one regression. For a whole feature use coding-team.
---

# Test first

Mark proposals unrun. Follow [review policy](references/review-policy.md), [routing](../coding-team/references/skill-routing.md) for each affected directory and stage, and [assignments](../coding-team/references/assignments.md). Specialists report evidence without delegating.

Team writers run red, green and repairs. Non-coordinators may implement authorized standalone work.

Before edits [check the starting state](../coding-team/references/review.md) or reuse baseline. Share module, caller outcome, baseline, passing control, test ID, exact command, inputs and assertions per behavior. Log revision, expected and actual results, exit code, counts and skips per run.

**Red.** Before implementation, see the assertion fail for the expected reason on original behavior. Setup failures leave red pending. Repair only in-scope tests or environment. For missing entry points, infeasible red or waivers use [exceptions](references/exceptions.md). Alternatives need project or user authorization.

Make the smallest fix. Recheck routing and freeze tests, material documentation and code. Guard identity through delivery. Test in place. Isolate mixed or uncertain inputs and repeat green and affected checks there.

**Green.** Rerun unchanged or use authorized alternatives. Require executed, passing assertions and zero exit. Run control and assigned checks. If no others are assigned, run affected suites and project checks. Never weaken expectations. Changed checks or requirements restart red on original behavior.

**Independent verification.** Finish the writer's checks before dispatch. Unless waived, `agent-crew:verifier` reruns unchanged in the same checkout without edits. Compare frozen inputs read-only before and after verification and review. Never rerun tests to check identity. Later reruns require fresh verification and review except hooks and CI on the unchanged candidate.

Report per-behavior evidence without secrets or private logs. After checks and approvals use **Verified**, **Self-verified** (user waiver, name tester and missing rerun) or **Verified with exception** (independently verified alternative, residual risk). Otherwise **Pending** with reasons.
