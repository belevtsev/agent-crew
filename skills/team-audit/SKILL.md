---
name: team-audit
description: Run an explicitly requested read-only repository audit. Find evidence-backed opportunities to improve agent effectiveness, tooling, code, performance, tests, CI, costs, or the issue and pull request backlog.
disable-model-invocation: true
---

# Team Audit

Resolve [skill routing](../coding-team/references/skill-routing.md) for each affected directory and stage as the audit scope develops. Search for relevant project guidelines, including unlinked docs and decisions. Match only eligible guidance compatible with the requested read-only audit. Include material sources, skills used, evidence and gaps with each finding. Never start implementation or publication through a matched skill.

Start only on an explicit audit request. Confirm scope from the request and available evidence, then record the repository and revision, selected focus, and a stopping condition such as the agreed time, set of checks, or run budget. Use the narrowest adequate evidence and read the matching sections of the [audit playbook](references/audit-playbook.md).

1. Keep one coordinator. Use direct inspection where sufficient. Delegate bounded evidence or measurement to the relevant roles. Use one queue and at most six open specialists, or the client's lower limit. Close a finished specialist after reading its final result, and do not start a duplicate. Respect shared services and queue heavy jobs when they contend. Keep the role's configured model and effort. Report a substitution or unavailable role and hold the affected work unless the user approves a substitute.
2. Establish the baseline before recommending changes. Record the commands or source records that support each result and what could invalidate it. Run experiments in disposable copies using approved inputs, isolated test services, and the requested budget. Use only authorized evidence for comparisons.
3. Have a fresh `agents-crew:reviewer` or `agents-crew:risk-reviewer` challenge material findings. Check indirect consumers, compare against a working control, and look for alternative explanations. An inconclusive challenge limits confidence. Keep measurements, estimates, and unknowns separate.
4. Stop at the agreed boundary. Return a ranked report with the finding, revision, supporting evidence, impact, risk, confidence, and smallest next experiment. State what was inspected and what remains untested. An audit may find no verified improvements.

Keep the target checkout, remote state, account settings, and history intact. Authorized read operations are sufficient for triage. The audit does not open or close issues or pull requests, implement fixes, merge, or deploy. Hand a selected recommendation to the coding workflow only when the user requests implementation.
