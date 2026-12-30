# Agent Crew privacy policy

Agent Crew provides a workflow skill and role instructions for Codex and Claude. The plugins have no telemetry and use no project-operated service to receive or retain workflow data.

## Workspace and client data

The workflows may read files, Git history, test output, and other project context available to the client. When you authorize a change, the client may write files or create commits in your repository. Repositories, commits, issues, and reviews can contain personal information such as names or email addresses. The client handles conversation and workspace data under its own settings and terms.

## Optional workflow visualization

Visualization in the [local macOS arm64 plugins](docs/install.md#agent-crew-with-visualization) is off by default. With visualization on, the first eligible Agent Crew skill asks the host to call the plugin's native `begin` tool. A verified call admits an eligible fresh session, including when the tool is called independently of a skill. The plugin then records further eligible activity in that session, including later work outside an Agent Crew skill. Admission relies on native events and verification, regardless of the wording of your prompts.

Records can include timestamps, local session, agent and project identifiers, roles, tool categories, and observed links between agents. They can also include supported model identifiers and reasoning effort settings supplied by the client and linked to individual workers. The plugin derives the identifiers for sessions, agents and projects locally from host metadata and excludes raw project paths from the recording. Codex can include token counts supplied by the host.

Turning on visualization now also allows the plugin to save short Coordinator plan step titles and their reported progress. The titles can contain private project details and can appear in the office, the Claude pane, or native calls that read recordings. The plugin excludes general prompts, conversation text, assignment text, hidden reasoning, commands, other tool arguments and output, and transcript contents. A client with recording already on must turn it off and back on to start saving titles. Turning it off deletes that client's saved recordings.

Codex and Claude Code keep their office data and recording settings in their own private directories under `~/.local/state/agent-crew-office/`. The plugin uses these records locally. An hourly cleanup removes recordings after 30 days of inactivity. Turn off visualization in the client and confirm cleanup before uninstalling the plugin. This stops recording and deletes that client's saved office recordings. See the [visualization guide](docs/visualizer.md) for controls and recovery.

## Connected services

When you request work that uses GitHub or Jira, the client may use your existing connections or command-line tools to read or send relevant project data. Those services process and retain the data under their own settings and terms. The plugins supply no GitHub or Jira credentials and no built-in remote server. The Claude directory package also contains no hooks, executable helpers, or automatic downloads.

For general privacy questions, open a [GitHub issue](https://github.com/belevtsev/agent-crew/issues). Avoid posting personal information or private project data there.
