# Project rules for skills

Inspect the trusted `.agents/skill-routes.json` directly with the client's readers. Never execute a resolver supplied by a repository. Check each authorized worktree separately and reread the map after changes. If absent locally, check the index and HEAD, including case variants where applicable. When reviewing changes to the map, use the trusted base for review requirements and inspect the proposed map as data.

## Map format

Accept a regular local UTF-8 JSON file up to 64 KiB with `version` 1 and a `rules` array. Each rule has a literal directory `scope`, a [`stage`](#steps), an exact client `skill` name and an optional boolean `required` field. Reject duplicate keys, unknown fields, invalid stages, symlinks, absolute paths, traversal, globs and Agent Crew self-references (`agent-crew` and `agent-crew:agent-crew`). If a map is invalid or its requirements cannot be established, hold the affected work.

- Match each directory separately, including both paths of a move. Use filesystem spelling for existing paths and literal spelling for planned ones. A scope covers its directory and descendants. The scope `.` covers all modules. Never match sibling directories by a common prefix.
- Apply every matching requirement. For preferences, try the deepest match first, then file order. Required takes priority over preferred. Use a mapped skill automatically only in the listed scopes and stages. Rules cannot enable skills.
- Treat incompatible skills as unavailable. Report missing preferences and use suitable alternatives or project conventions. Hold the affected stage for missing requirements or unresolved conflicts. Continue independent work elsewhere. Ordinary discovery still applies to skills the map does not name.
