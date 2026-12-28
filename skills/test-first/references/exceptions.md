# Evidence exceptions

Keep all other checks and approvals. Neither exception authorizes model changes or external actions. Neither qualifies as release evidence. For release qualification require measured red and a passing independent rerun.

## Missing entry point

Try test-only setup first. If the assertion still cannot run, record the original state and a minimal stub separately. Add only the required declaration or inert placeholder with no business logic, side effects or changes to existing behavior. Observe the intended assertion fail before replacing the stub. Compile, import and setup failures cannot establish red.

## Infeasible red

A passing test, empty selection, timeout or existing fix provides no exception. A replay cannot prove historical ordering. Hold implementation unless an applicable project rule or the user explicitly authorizes a scoped red exception with a runnable alternative.

Before editing production code, verify and record the authority, exact behavior, reason, supporting evidence, alternative regression check, what it proves, residual risk and follow-up. Require green and a passing independent rerun of that alternative before separate review. Include the justification and risk in the report.

## Verifier waiver

Only the user can explicitly waive the independent rerun for a bounded low-risk Standard behavior change outside an implemented Jira story, subject to stricter rules. Require genuine red and green. Never combine a waiver with a red exception. Missing access or capacity grants no waiver. A waiver cannot erase a failed rerun.

Record the user decision, scope, risk and exact candidate. Give that evidence and passing checks to a fresh `agents-crew:reviewer`. Require approval of the candidate and waiver evidence. Report who ran the checks and the missing independent rerun. Reassess the waiver on any change.
