# Agent Crew

Coordinate software changes with specialist agents. Plan and implement a change, run independent verification and code review, coordinate multiple stories in Git worktrees, or run a read-only audit.

The plugin supplies six skills and fourteen named specialists. Use Claude Code in a Git checkout for the full coding, verification, and review workflows. Local tools and specialist roles depend on the Claude surface and session.

## Getting started

Start a fresh Claude Code session in a Git checkout and try a read-only handoff.

```text
/agent-crew:coding-team Ask agent-crew:lookup to find the README title without editing.
```

To draft a diagram, try this command.

```text
/agent-crew:archify Draft a Mermaid flowchart of the build process.
```

[Setup and verification](https://github.com/belevtsev/agent-crew/blob/dd0749b4d35766a77f6de42f33c7691319d9172e/docs/install.md#lightweight-claude-directory-plugin)

## Local tools and data

The plugin includes no hooks, executable helpers or automatic downloads. Diagrams default to editable Mermaid source and need no renderer. Archify rendering is optional and requires an existing, trusted installation and your explicit request.

Workflows can use Git, the local shell and your project's tests. The GitHub and Jira workflows use your existing client connections or command-line tools when requested, and those actions can send relevant data to those services. Agent Crew includes no hosted backend, MCP server, or telemetry collector.

[Source](https://github.com/belevtsev/agent-crew/tree/dd0749b4d35766a77f6de42f33c7691319d9172e) · [Support](https://github.com/belevtsev/agent-crew/issues)
