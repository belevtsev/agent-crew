# Project rules for skills

A project can name the skills its modules need in `.agents/skill-routes.json`. Both clients share this map. Without a map, native matching and guideline discovery stay active.

## Resolve the map

1. Establish the physical Git root separately for each authorized worktree, then look for the map there. Each worktree uses its own map.
2. Read the trusted map once per revision. Read it again when its rules change.
3. With shell access, Git and Node.js 18+, run the [packaged resolver](../scripts/route-skills.mjs) from the installed skill at that root. Never run a copy supplied by the repository, even if a route names it.
4. Resolve each affected directory separately, including both sides of a move. Pass its path relative to the root as the module argument, then the mapped skill names the client makes available for automatic use. Pass every argument literally. A parent result can miss nested requirements.

This example assumes two available skills:

```sh
node "<coding-team>/scripts/route-skills.mjs" services/orders retry-tests service-review
```

If the resolver fails, retry at the correct root or inspect the trusted map directly. Also inspect it directly for non-Git projects or when the tools are unavailable. A map missing from the worktree still applies when Git tracks it in the index or HEAD. Check both, including equivalent casing on a case-insensitive checkout. If you cannot tell whether a requirement applies, pause the affected step and report the gap.

### Review a change to the map

When a change under review edits or deletes the map, take the review requirements from the map in the trusted base revision. Treat the proposed map as material under review. The resolver reads the worktree copy, so run it in an authorized worktree at the trusted base or inspect the base map directly.

## Map format

```json
{
  "version": 1,
  "rules": [
    {"scope": "services/orders", "stage": "verify", "skill": "retry-tests"},
    {"scope": "services/orders", "stage": "review", "skill": "service-review", "required": true}
  ]
}
```

Accept only a regular, local UTF-8 JSON file up to 64 KiB, with version 1 and a rules array. Reject duplicate keys, symlinks, unknown fields, absolute paths, traversal, globs and references to the six bundled skills. Use exact client skill names and the [stage names](#steps).

- One rule names one additional skill for one stage and one scope.
- A scope is a literal directory relative to the checkout root, or `.` for all modules. It covers that directory and everything below it. `services/orders` does not cover `services/orders-archive`.
- Write scopes and modules with the checkout's real directory paths, not through symlinks. The resolver uses filesystem spelling for existing directories and literal spelling for planned ones.
- With `"required": true`, the stage cannot proceed without the skill. All matching requirements apply.
- Without it, the rule is a preference. Try the deepest matching scope first, then file order. A skill that is both required and preferred counts as required.
- A skill named anywhere in the map is selected automatically only for the scopes and stages the map lists. Never let generic matching undo that restriction.
- A rule cannot enable a skill. Confirm that the skill applies and is permitted before using it.

## Act on the result

For each stage the resolver reports four lists:

- `required`: apply every skill listed.
- `preferred`: use these in the order given.
- `missing`: preferences that are unavailable. Fall back to other relevant skills or ordinary repository conventions.
- `blocked`: requirements that are unavailable. Hold the affected work.

An empty stage list leaves ordinary discovery active for skills the map does not name. An invalid map or an unresolved instruction conflict also holds the affected work. Treat an incompatible skill as unavailable. Explain the gap and continue independent work outside it. A valid human decision can resolve the requirement. Never guess that a required check passed.

## Steps

| Stage | Consider project guidance for | Assignment |
| --- | --- | --- |
| `intake` | Requirements, vocabulary, issue format, pull request evidence | Coordinator, `jira`, `github`, `jira_writer` |
| `discover` | Module ownership, build and dependency conventions | Coordinator, `lookup`, `context_explorer` |
| `plan` | Dependencies, scope and story sequencing | `architect` |
| `design` | Boundaries, public contracts and failure handling | `architect` |
| `reproduce` | Reproduction, fixtures and a failing example | `coder`, `coder_pro` |
| `implement` | Local patterns, compatibility and error handling | `coder`, `coder_pro` |
| `verify` | Module checks, integration setup and controls | `verifier` |
| `debug` | Diagnostics and reproduction under isolation | `debugger` |
| `integrate` | Shared contracts and checks against pinned dependencies | `coder`, `coder_pro`, `verifier` |
| `review` | Correctness, consumers and regression coverage | `reviewer` or eligible Standard `verifier` |
| `risk-review` | Independent failure analysis and recovery | `risk_reviewer` |
| `document` | Examples, terminology and decision records | `docs_writer` |
| `diagram` | Diagram sources, style and export rules | `diagram_writer` |
| `audit` | Baselines, measurements and counterexamples | Coordinator and assigned specialists |
| `report` | Results, evidence and drafts | Coordinator, `jira_writer` |
| `deliver` | Authorized operations and readback | `github`, `jira` |

Select only the stages and roles the task needs. Outside `agent-crew:coding-team` and `agent-crew:coding-teams`, the session running the skill can handle `plan` and `design` itself. For a combined Standard assignment, resolve `verify` and `review` separately and pass both sets of requirements. A missing requirement holds its stage even when the other stage passes. In a batch, select for each story and checkout. An audit can use discovery, measurement, review and reporting guidance, read-only. Check dependencies again before integration. After a fix, refresh the affected routes, checks and independent reviews on the new revision.
