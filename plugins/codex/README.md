# Agents

Coordinate software changes with specialist agents. Plan and implement a change, run independent verification and code review, coordinate multiple stories in Git worktrees, or run a read-only audit.

Use Agents in a local Codex session with a Git checkout. The plugin installs six workflow skills. Workflows that dispatch named specialists also require the matching role-only setup and a fresh Codex session. Setup uses a POSIX shell on macOS or Linux.

## Getting started

Download `install.sh` and `agents.tar.gz` from [Agents v1.0.2](https://github.com/belevtsev/agents-crew/releases/tag/v1.0.2). Preview the role setup first.

```sh
sh install.sh --target codex --roles-only --bundle agents.tar.gz --dry-run
```

If the preview looks correct, install the roles and start a fresh session.

```sh
sh install.sh --target codex --roles-only --bundle agents.tar.gz
```

[Setup and verification](https://github.com/belevtsev/agents-crew/blob/4111b47a8a49dbe28cafeded565bfc985368d9d3/docs/install.md#match-the-native-roles-to-the-plugin)

## Local tools and data

The workflows can use Git, the local shell, Node.js, and your project's tests. The GitHub and Jira workflows use your existing client connections or command-line tools when requested, and those actions can send relevant data to those services. Agents includes no hosted backend, MCP server, or telemetry collector.

The Archify skill uses Node.js and tar to check and unpack a bundled copy of Archify 3.4.0 into a private temporary directory. Update checks are disabled. See [Bundled Archify](skills/archify/UPSTREAM.md) for the source and notices.

[Source](https://github.com/belevtsev/agents-crew/tree/4111b47a8a49dbe28cafeded565bfc985368d9d3) · [Support](https://github.com/belevtsev/agents-crew/issues)
