<!-- Generated from skill-routing.html by tools/routing_examples.py -->
# One coordinator, different project rules

[One change](#one-change) · [Several stories](#several-stories) · [Read-only audit](#read-only-audit)

Expand a module to see which skills guide each assignment. Project names are examples. The last option shows the same workflow without a matching project skill. A missing required skill holds the affected step.

Roles use Codex spelling. Claude Code uses hyphens in compound names. See [how skills are selected](custom-skills.md#automatic-routing) and [how the work flows](workflows.md). To use the selectors offline, download [the self-contained viewer](skill-routing.html) with GitHub’s **Download raw file** button and open it in a browser.

## One change

coding-team · Order retry

<details>
<summary>Order service</summary>

| Step and role | Bundled skill | Project example |
| --- | --- | --- |
| **1. Define the outcome**<br>Coordinator | `coding-team`<br>State observable acceptance criteria. Ask only when a missing answer changes the outcome, a shared contract or what is authorized. Use clarify only on request. | A client retry after a lost reply returns the same order ID. |
| **2. Trace and plan**<br>Coordinator · lookup · context_explorer · architect | `coding-team`<br>Assign the trace and inspect the findings against current decisions. Show the plan and continue. Use an architect for a plan across components or a design choice that is costly to reverse. | `service-design`<br>ADR 004 requires the original ID on replay. Trace who owns the retry key. |
| **3. Reproduce the bug**<br>coder_pro | `test-first`<br>Red. Record the command and the expected and actual results before the fix. | `retry-tests`<br>Use the lost-reply fixture in docs/testing.md. Compare the duplicate with a successful first request. |
| **4. Fix the behavior**<br>coder_pro | `test-first`<br>Implement the fix and keep the original regression assertions. | `service-implementation`<br>Reuse the existing order for a matching key, even on concurrent retries. |
| **5. Document the change**<br>docs_writer · diagram_writer | `coding-team` · `archify`<br>Include requested prose and diagrams before freezing the candidate. | Document when a retry returns an existing order. |
| **6. Freeze and check the candidate**<br>Coordinator · coder_pro | `test-first`<br>The coordinator records the frozen candidate. The coder_pro reruns the same assertions to green and reports the broader checks. | `retry-tests`<br>Rerun the lost-reply test. Check the related order tests and updated examples before handing off. |
| **7. Verify the revision**<br>fresh verifier | `test-first`<br>Independently rerun the focused check on the frozen candidate. Record the result. | `retry-tests`<br>Independently run the retry suite named in the order module’s README. |
| **8. Review independently**<br>reviewer · risk_reviewer for Critical work | `coding-team`<br>Start after verification passes. Record each required disposition against the candidate. The coordinator assigns repairs and implementation checks to the applicable writer, then assigns fresh verification and review on the repaired candidate. | `service-review`<br>Check duplicate writes and rollback against the verified order revision. |
| **9. Report and deliver**<br>Coordinator · github · jira | `coding-team`<br>Report checks, accepting dispositions and any pending gates. Assign authorized Git operations, including commits and pushes, to github. External writes need authorization. | Record the revision, checks and review decisions. Keep this change local. |

</details>

<details>
<summary>Shared library</summary>

| Step and role | Bundled skill | Project example |
| --- | --- | --- |
| **1. Define the outcome**<br>Coordinator | `coding-team`<br>State observable acceptance criteria. Ask only when a missing answer changes the outcome, a shared contract or what is authorized. Use clarify only on request. | Retrying a timed-out order through the library returns the original result ID. |
| **2. Trace and plan**<br>Coordinator · lookup · context_explorer · architect | `coding-team`<br>Assign the trace and inspect the findings against current decisions. Show the plan and continue. Use an architect for a plan across components or a design choice that is costly to reverse. | `library-design`<br>Trace ownership of the retry key across the public call and its caller. |
| **3. Reproduce the bug**<br>coder_pro | `test-first`<br>Red. Record the command and the expected and actual results before the fix. | `library-tests`<br>Simulate a lost reply through the public call. Retain a normal success case. |
| **4. Fix the behavior**<br>coder_pro | `test-first`<br>Implement the fix and keep the original regression assertions. | `library-implementation`<br>Carry the original retry key across attempts and reuse the result. |
| **5. Document the change**<br>docs_writer · diagram_writer | `coding-team` · `archify`<br>Include requested prose and diagrams before freezing the candidate. | Show callers how to reuse the retry key. |
| **6. Freeze and check the candidate**<br>Coordinator · coder_pro | `test-first`<br>The coordinator records the frozen candidate. The coder_pro reruns the same assertions to green and reports the broader checks. | `library-tests`<br>Rerun the public retry regression and check compatibility with existing callers. |
| **7. Verify the revision**<br>fresh verifier | `test-first`<br>Independently rerun the focused check on the frozen candidate. Record the result. | `library-tests`<br>Run retry and compatibility checks through the public entry point. |
| **8. Review independently**<br>reviewer · risk_reviewer for Critical work | `coding-team`<br>Start after verification passes. Record each required disposition against the candidate. The coordinator assigns repairs and implementation checks to the applicable writer, then assigns fresh verification and review on the repaired candidate. | `library-review`<br>Check existing callers, error behavior, and cancellation during a retry. |
| **9. Report and deliver**<br>Coordinator · github · jira | `coding-team`<br>Report checks, accepting dispositions and any pending gates. Assign authorized Git operations, including commits and pushes, to github. External writes need authorization. | Record the revision, caller coverage and local verification. |

</details>

<details>
<summary>Command-line tool</summary>

| Step and role | Bundled skill | Project example |
| --- | --- | --- |
| **1. Define the outcome**<br>Coordinator | `coding-team`<br>State observable acceptance criteria. Ask only when a missing answer changes the outcome, a shared contract or what is authorized. Use clarify only on request. | Retrying order submission from the command line returns the original order ID. |
| **2. Trace and plan**<br>Coordinator · lookup · context_explorer · architect | `coding-team`<br>Assign the trace and inspect the findings against current decisions. Show the plan and continue. Use an architect for a plan across components or a design choice that is costly to reverse. | `command-design`<br>Trace how the submission key is supplied and passed on to the order API. |
| **3. Reproduce the bug**<br>coder_pro | `test-first`<br>Red. Record the command and the expected and actual results before the fix. | `command-tests`<br>Run the command against a lost reply and check that a retry keeps the key. |
| **4. Fix the behavior**<br>coder_pro | `test-first`<br>Implement the fix and keep the original regression assertions. | `command-implementation`<br>Reuse the original key for a retried submission. |
| **5. Document the change**<br>docs_writer · diagram_writer | `coding-team` · `archify`<br>Include requested prose and diagrams before freezing the candidate. | Document how to resume a timed-out submission from the command line. |
| **6. Freeze and check the candidate**<br>Coordinator · coder_pro | `test-first`<br>The coordinator records the frozen candidate. The coder_pro reruns the same assertions to green and reports the broader checks. | `command-tests`<br>Rerun the lost-reply command and test its updated usage example. |
| **7. Verify the revision**<br>fresh verifier | `test-first`<br>Independently rerun the focused check on the frozen candidate. Record the result. | `command-tests`<br>Verify a normal submission, a retry and the exit status for persistent failures. |
| **8. Review independently**<br>reviewer · risk_reviewer for Critical work | `coding-team`<br>Start after verification passes. Record each required disposition against the candidate. The coordinator assigns repairs and implementation checks to the applicable writer, then assigns fresh verification and review on the repaired candidate. | `command-review`<br>Check output and exit-code compatibility alongside failed retries. |
| **9. Report and deliver**<br>Coordinator · github · jira | `coding-team`<br>Report checks, accepting dispositions and any pending gates. Assign authorized Git operations, including commits and pushes, to github. External writes need authorization. | Record the revision and checks for the command and output format. |

</details>

<details>
<summary>Order service · no skill match</summary>

| Step and role | Bundled skill | Project example |
| --- | --- | --- |
| **1. Define the outcome**<br>Coordinator | `coding-team`<br>State observable acceptance criteria. Ask only when a missing answer changes the outcome, a shared contract or what is authorized. Use clarify only on request. | A client retry after a lost reply returns the same order ID. |
| **2. Trace and plan**<br>Coordinator · lookup · context_explorer · architect | `coding-team`<br>Assign the trace and inspect the findings against current decisions. Show the plan and continue. Use an architect for a plan across components or a design choice that is costly to reverse. | Use the accepted replay decision in ADR 004. Trace the service entry point and order write. |
| **3. Reproduce the bug**<br>coder_pro | `test-first`<br>Red. Record the command and the expected and actual results before the fix. | Use the project’s existing test runner and retry fixtures. |
| **4. Fix the behavior**<br>coder_pro | `test-first`<br>Implement the fix and keep the original regression assertions. | Follow existing order-write conventions when fixing the retry path. |
| **5. Document the change**<br>docs_writer · diagram_writer | `coding-team` · `archify`<br>Include requested prose and diagrams before freezing the candidate. | Describe the retry behavior using the repository’s documentation conventions. |
| **6. Freeze and check the candidate**<br>Coordinator · coder_pro | `test-first`<br>The coordinator records the frozen candidate. The coder_pro reruns the same assertions to green and reports the broader checks. | Rerun the regression and any required documentation checks. |
| **7. Verify the revision**<br>fresh verifier | `test-first`<br>Independently rerun the focused check on the frozen candidate. Record the result. | Run the documented checks for the order module. |
| **8. Review independently**<br>reviewer · risk_reviewer for Critical work | `coding-team`<br>Start after verification passes. Record each required disposition against the candidate. The coordinator assigns repairs and implementation checks to the applicable writer, then assigns fresh verification and review on the repaired candidate. | Give reviewers the criteria, candidate, project rules and independent check results. |
| **9. Report and deliver**<br>Coordinator · github · jira | `coding-team`<br>Report checks, accepting dispositions and any pending gates. Assign authorized Git operations, including commits and pushes, to github. External writes need authorization. | Record the revision, check results and any gaps. |

</details>


## Several stories

coding-teams · Related stories

<details>
<summary>Order service</summary>

| Step and role | Bundled skill | Project example |
| --- | --- | --- |
| **1. Read the stories**<br>Coordinator · jira | `coding-teams`<br>Record criteria and gaps per story. Use clarify only when requested. | One story adds an order ID to the API. Another includes it in the export. |
| **2. Map dependencies**<br>architect · context_explorer | `coding-teams`<br>Identify shared contracts and the order of work. | `service-design`<br>Trace the order ID from its source to the API and export tests. |
| **3. Assign worktrees**<br>Coordinator | `coding-teams`<br>Record each base and owned paths. Record the local rules for each assignment. Use one shared queue. | Assign the independent help update to docs_writer while the order ID is implemented. |
| **4. Implement each story**<br>coder or coder_pro | `coding-team` · `test-first`<br>Record the intended failure before fixing each behavior. | `service-implementation`<br>Pin the API revision before implementing and checking the export. |
| **5. Document each story**<br>docs_writer · diagram_writer | `coding-team` · `archify`<br>Include requested docs and diagram exports in each story before freezing its candidate. | `guide-style`<br>Update the API and export examples and include the help changes in the docs story. |
| **6. Freeze and check each candidate**<br>Coordinator · coder or coder_pro | `coding-team` · `test-first`<br>The coordinator records each frozen candidate and its pinned dependencies. The assigned coder or coder_pro runs the required checks and reports green on the same assertions for each behavior. | `service-tests`<br>Check the API response, exported ID and help links on their respective candidates. |
| **7. Verify each candidate**<br>fresh verifier | `coding-team` · `test-first`<br>Independently rerun each focused check on its frozen candidate with pinned dependencies. | `link-checks`<br>Independently verify API and export behavior and check the help story’s links. |
| **8. Review each story**<br>reviewer · risk_reviewer for Critical work | `coding-team`<br>Start after verification passes. Record each required disposition. The coordinator assigns repairs and implementation checks to the applicable writer, then assigns fresh verification and review on affected candidates. | `service-review`<br>Check existing clients and older orders before accepting the new field. |
| **9. Report each outcome**<br>Coordinator · jira_writer · github | `coding-teams`<br>Report checks, dispositions and integration gaps per story. Assign authorized Git operations for accepted candidates to github. | If the API revision changes, assign the export writer to rerun its checks and send the updated candidate to a fresh verifier. |

</details>

<details>
<summary>Shared library</summary>

| Step and role | Bundled skill | Project example |
| --- | --- | --- |
| **1. Read the stories**<br>Coordinator · jira | `coding-teams`<br>Record criteria and gaps per story. Use clarify only when requested. | One story adds a stable result ID to the library. Another adds it to a reporting adapter. |
| **2. Map dependencies**<br>architect · context_explorer | `coding-teams`<br>Identify shared contracts and the order of work. | `library-design`<br>Trace the public return value and consumers through the adapter tests. |
| **3. Assign worktrees**<br>Coordinator | `coding-teams`<br>Record each base and owned paths. Record the local rules for each assignment. Use one shared queue. | Assign separate checkouts for the library and adapter. Assign the independent setup guide update to docs_writer. |
| **4. Implement each story**<br>coder or coder_pro | `coding-team` · `test-first`<br>Record the intended failure before fixing each behavior. | `library-implementation`<br>Build the adapter against the recorded library revision. |
| **5. Document each story**<br>docs_writer · diagram_writer | `coding-team` · `archify`<br>Include requested docs and diagram exports in each story before freezing its candidate. | `guide-style`<br>Document the result ID in the library and adapter guides and finish the setup guide. |
| **6. Freeze and check each candidate**<br>Coordinator · coder or coder_pro | `coding-team` · `test-first`<br>The coordinator records each frozen candidate and its pinned dependencies. The assigned coder or coder_pro runs the required checks and reports green on the same assertions for each behavior. | `library-tests`<br>Rerun the library and adapter assertions and check the setup guide commands. |
| **7. Verify each candidate**<br>fresh verifier | `coding-team` · `test-first`<br>Independently rerun each focused check on its frozen candidate with pinned dependencies. | `library-tests`<br>Exercise the adapter and verify compatibility with existing callers. |
| **8. Review each story**<br>reviewer · risk_reviewer for Critical work | `coding-team`<br>Start after verification passes. Record each required disposition. The coordinator assigns repairs and implementation checks to the applicable writer, then assigns fresh verification and review on affected candidates. | `library-review`<br>Inspect how callers handle responses with and without the result ID. |
| **9. Report each outcome**<br>Coordinator · jira_writer · github | `coding-teams`<br>Report checks, dispositions and integration gaps per story. Assign authorized Git operations for accepted candidates to github. | Record which library revision the adapter checks covered. |

</details>

<details>
<summary>Command-line tool</summary>

| Step and role | Bundled skill | Project example |
| --- | --- | --- |
| **1. Read the stories**<br>Coordinator · jira | `coding-teams`<br>Record criteria and gaps per story. Use clarify only when requested. | One story adds an order ID to structured command output. Another updates the export parser. |
| **2. Map dependencies**<br>architect · context_explorer | `coding-teams`<br>Identify shared contracts and the order of work. | `command-design`<br>Trace the output schema through the parser and existing fixtures. |
| **3. Assign worktrees**<br>Coordinator | `coding-teams`<br>Record each base and owned paths. Record the local rules for each assignment. Use one shared queue. | Assign the independent setup instructions story to docs_writer while the output format is defined. |
| **4. Implement each story**<br>coder or coder_pro | `coding-team` · `test-first`<br>Record the intended failure before fixing each behavior. | `command-implementation`<br>Pin the tool revision before implementing and checking the parser change. |
| **5. Document each story**<br>docs_writer · diagram_writer | `coding-team` · `archify`<br>Include requested docs and diagram exports in each story before freezing its candidate. | `guide-style`<br>Update the command output examples and finish the setup instructions. |
| **6. Freeze and check each candidate**<br>Coordinator · coder or coder_pro | `coding-team` · `test-first`<br>The coordinator records each frozen candidate and its pinned dependencies. The assigned coder or coder_pro runs the required checks and reports green on the same assertions for each behavior. | `command-tests`<br>Rerun the output and parser assertions and smoke-test the setup commands. |
| **7. Verify each candidate**<br>fresh verifier | `coding-team` · `test-first`<br>Independently rerun each focused check on its frozen candidate with pinned dependencies. | `command-tests`<br>Run the command and parser together against the pinned revision. |
| **8. Review each story**<br>reviewer · risk_reviewer for Critical work | `coding-team`<br>Start after verification passes. Record each required disposition. The coordinator assigns repairs and implementation checks to the applicable writer, then assigns fresh verification and review on affected candidates. | `command-review`<br>Check compatibility with output from older tool versions. |
| **9. Report each outcome**<br>Coordinator · jira_writer · github | `coding-teams`<br>Report checks, dispositions and integration gaps per story. Assign authorized Git operations for accepted candidates to github. | Report which old and new tool versions the parser checks covered. |

</details>

<details>
<summary>Order service · no skill match</summary>

| Step and role | Bundled skill | Project example |
| --- | --- | --- |
| **1. Read the stories**<br>Coordinator · jira | `coding-teams`<br>Record criteria and gaps per story. Use clarify only when requested. | One story adds an order ID to the API. Another includes it in the export. |
| **2. Map dependencies**<br>architect · context_explorer | `coding-teams`<br>Identify shared contracts and the order of work. | Use repository instructions and existing API and export tests to map dependencies. |
| **3. Assign worktrees**<br>Coordinator | `coding-teams`<br>Record each base and owned paths. Record the local rules for each assignment. Use one shared queue. | Use the repository’s branch and worktree conventions. |
| **4. Implement each story**<br>coder or coder_pro | `coding-team` · `test-first`<br>Record the intended failure before fixing each behavior. | Follow existing implementation patterns and pin the API revision for the export. |
| **5. Document each story**<br>docs_writer · diagram_writer | `coding-team` · `archify`<br>Include requested docs and diagram exports in each story before freezing its candidate. | Use project conventions to update the guides and include them in the story candidates. |
| **6. Freeze and check each candidate**<br>Coordinator · coder or coder_pro | `coding-team` · `test-first`<br>The coordinator records each frozen candidate and its pinned dependencies. The assigned coder or coder_pro runs the required checks and reports green on the same assertions for each behavior. | Rerun the regressions and other required checks on each frozen candidate. |
| **7. Verify each candidate**<br>fresh verifier | `coding-team` · `test-first`<br>Independently rerun each focused check on its frozen candidate with pinned dependencies. | Run the documented checks on each candidate. |
| **8. Review each story**<br>reviewer · risk_reviewer for Critical work | `coding-team`<br>Start after verification passes. Record each required disposition. The coordinator assigns repairs and implementation checks to the applicable writer, then assigns fresh verification and review on affected candidates. | Give reviewers the project rules, pinned dependency and independent check results. |
| **9. Report each outcome**<br>Coordinator · jira_writer · github | `coding-teams`<br>Report checks, dispositions and integration gaps per story. Assign authorized Git operations for accepted candidates to github. | Report open integration gaps against the recorded revisions. |

</details>


## Read-only audit

team-audit · CI vs. runner time

<details>
<summary>Order service</summary>

| Step and role | Bundled skill | Project example |
| --- | --- | --- |
| **1. Set scope and budget**<br>Coordinator | `team-audit`<br>Start on explicit request. Record the revision and stopping point. | Compare two order service CI runs and report the difference. |
| **2. Collect the baseline**<br>github · verifier | `team-audit`<br>Use authorized run records. Check that the runs are comparable. | `ci-baseline`<br>Record job timing, runner types, cache state and revision for both runs. |
| **3. Measure both outcomes**<br>verifier · debugger if needed | `team-audit`<br>Measure elapsed time and sum job durations, including parallel jobs. | Elapsed time drops from 120 to 85 s. Runner time rises from 130 to 190 s. |
| **4. Challenge the finding**<br>reviewer or risk_reviewer | `team-audit`<br>Independently check controls and alternative explanations. | `service-review`<br>Check that both runs cover the same order and retry cases. |
| **5. Report and stop**<br>Coordinator | `team-audit`<br>Report evidence, confidence and the next experiment. Keep the audit read-only. | The faster run uses more runner time. Billing impact needs rates and rules. |

</details>

<details>
<summary>Shared library</summary>

| Step and role | Bundled skill | Project example |
| --- | --- | --- |
| **1. Set scope and budget**<br>Coordinator | `team-audit`<br>Start on explicit request. Record the revision and stopping point. | Compare two shared library CI runs and report the difference. |
| **2. Collect the baseline**<br>github · verifier | `team-audit`<br>Use authorized run records. Check that the runs are comparable. | `ci-baseline`<br>Record matrix jobs, runner types, cache state and revision for both runs. |
| **3. Measure both outcomes**<br>verifier · debugger if needed | `team-audit`<br>Measure elapsed time and sum job durations, including parallel jobs. | Elapsed time drops from 120 to 85 s. Runner time rises from 130 to 190 s. |
| **4. Challenge the finding**<br>reviewer or risk_reviewer | `team-audit`<br>Independently check controls and alternative explanations. | `library-review`<br>Check whether both runs test the same supported environments and callers. |
| **5. Report and stop**<br>Coordinator | `team-audit`<br>Report evidence, confidence and the next experiment. Keep the audit read-only. | Check runner rates and billing rules before estimating the cost. |

</details>

<details>
<summary>Command-line tool</summary>

| Step and role | Bundled skill | Project example |
| --- | --- | --- |
| **1. Set scope and budget**<br>Coordinator | `team-audit`<br>Start on explicit request. Record the revision and stopping point. | Compare two command-line tool CI runs and report the difference. |
| **2. Collect the baseline**<br>github · verifier | `team-audit`<br>Use authorized run records. Check that the runs are comparable. | `ci-baseline`<br>Record build and smoke-test jobs, runner types and revision for each run. |
| **3. Measure both outcomes**<br>verifier · debugger if needed | `team-audit`<br>Measure elapsed time and sum job durations, including parallel jobs. | Elapsed time drops from 120 to 85 s. Runner time rises from 130 to 190 s. |
| **4. Challenge the finding**<br>reviewer or risk_reviewer | `team-audit`<br>Independently check controls and alternative explanations. | `command-review`<br>Check that both runs cover the same build targets and command smoke tests. |
| **5. Report and stop**<br>Coordinator | `team-audit`<br>Report evidence, confidence and the next experiment. Keep the audit read-only. | Report the faster feedback and extra runner time. Check rates before estimating cost. |

</details>

<details>
<summary>Order service · no skill match</summary>

| Step and role | Bundled skill | Project example |
| --- | --- | --- |
| **1. Set scope and budget**<br>Coordinator | `team-audit`<br>Start on explicit request. Record the revision and stopping point. | Compare two order service CI runs and report the difference. |
| **2. Collect the baseline**<br>github · verifier | `team-audit`<br>Use authorized run records. Check that the runs are comparable. | Use the repository’s CI definitions and authorized run records. |
| **3. Measure both outcomes**<br>verifier · debugger if needed | `team-audit`<br>Measure elapsed time and sum job durations, including parallel jobs. | Elapsed time drops from 120 to 85 s. Runner time rises from 130 to 190 s. |
| **4. Challenge the finding**<br>reviewer or risk_reviewer | `team-audit`<br>Independently check controls and alternative explanations. | Give the reviewer the CI jobs, comparison controls and run evidence. |
| **5. Report and stop**<br>Coordinator | `team-audit`<br>Report evidence, confidence and the next experiment. Keep the audit read-only. | Record the timing evidence and what remains untested. |

</details>
