# Agent Crew

Coordinate software changes with specialist agents. Plan and implement a change, run independent verification and code review, coordinate multiple stories in Git worktrees, or run a read-only audit.

Use Agent Crew in a local Codex session with a Git checkout. The plugin installs six workflow skills. Workflows that dispatch named specialists also require the matching role-only setup and a fresh Codex session. Setup uses a POSIX shell on macOS or Linux.

## Getting started

Download `install.sh` and `agent-crew.tar.gz` from [Agent Crew v2.0.0](https://github.com/belevtsev/agent-crew/releases/tag/v2.0.0). Preview the role setup first.

```sh
sh install.sh --target codex --roles-only --bundle agent-crew.tar.gz --dry-run
```

If the preview looks correct, install the roles and start a fresh session.

```sh
sh install.sh --target codex --roles-only --bundle agent-crew.tar.gz
```

[Setup and verification](https://github.com/belevtsev/agent-crew/blob/dd0749b4d35766a77f6de42f33c7691319d9172e/docs/install.md#match-the-native-roles-to-the-plugin)

## Local tools and data

The workflows can use Git, the local shell, Node.js, and your project's tests. The GitHub and Jira workflows use your existing client connections or command-line tools when requested, and those actions can send relevant data to those services. Agent Crew includes no hosted backend, MCP server, or telemetry collector.

The Archify skill uses Node.js and tar to check and unpack a bundled copy of Archify 3.4.0 into a private temporary directory. Update checks are disabled. See [Bundled Archify](skills/archify/UPSTREAM.md) for the source and notices.

[Source](https://github.com/belevtsev/agent-crew/tree/dd0749b4d35766a77f6de42f33c7691319d9172e) · [Support](https://github.com/belevtsev/agent-crew/issues)
