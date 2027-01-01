# Agent Crew privacy policy

Agent Crew provides a workflow skill and role instructions for Codex, Claude Code, Gemini CLI, Cursor, and Antigravity. The standalone packages and plugins have no telemetry and use no project-operated service to receive or retain workflow data. Optional visualization is only available in the local macOS arm64 plugins for Codex and Claude Code.

## Workspace and client data

The workflows may read files, Git history, test output, and other project context available to the client. When you authorize a change, the client may write files or create commits in your repository. Repositories, commits, issues, and reviews can contain personal information such as names or email addresses. The client handles conversation and workspace data under its own settings and terms.

## Optional workflow visualization

Visualization in the [local macOS arm64 plugins](docs/install.md#agent-crew-with-visualization) is off by default. With visualization on, the first eligible Agent Crew skill asks the host to call the plugin's native `begin` tool. A verified call admits an eligible fresh session, including when the tool is called independently of a skill. The plugin then records further eligible activity in that session, including later work outside an Agent Crew skill. Admission relies on native events and verification, regardless of the wording of your prompts.

While recording is on, each new session, and each resumed or continued Claude Code session, gets a row with keyed identifiers, also when it never uses Agent Crew. For a new session the row allows recording to begin within ten minutes. For a resumed one it only marks that the session cannot be recorded. In Claude Code, a call to the recording tools also stores a keyed link between the call and the session. The link works for five minutes. It is deleted the next time the plugin uses the recording database after that, or at the next hourly cleanup.

When a Codex subagent starts, the plugin reads the first line of that subagent's local transcript to find its parent and task path. That line can hold other session details. The plugin reads it in memory and saves only keyed identifiers and the role.

To tell which installation you allowed to record, the plugin saves a local file with the client's configuration folder path and, for Claude Code, the install scope and time, or, for Codex, the identity and creation time of the plugin's install folder.

Records can include timestamps, local session, agent and project identifiers, roles, tool categories, and observed links between agents. They can also include supported model identifiers and reasoning effort settings supplied by the client and linked to individual workers. The plugin derives the identifiers for sessions, agents and projects locally from host metadata and excludes raw project paths from the recording. Codex can include token counts supplied by the host.

Turning on visualization also allows the plugin to save short Coordinator plan step titles and their reported progress. The titles can contain private project details and can appear in the office, the Claude pane, or native calls that read recordings. The plugin excludes general prompts, conversation text, assignment text, hidden reasoning, commands, other tool arguments and output, and transcript contents apart from the fields described above. Turning it off deletes that client's saved recordings.

Codex and Claude Code keep their office data and recording settings in their own private directories under `~/.local/state/agent-crew-office/`. The plugin uses these records locally. An hourly cleanup removes recordings after 30 days of inactivity. If the recording switch or the recording database is damaged, or macOS does not run the cleanup, saved data can stay longer, including the session rows and call links described above. Delete the recordings yourself in that case. Turn off visualization in the client and confirm cleanup before uninstalling the plugin. This stops recording and deletes that client's saved office recordings. If you uninstall with recording on, recording pauses and the saved recordings stay until they expire or you delete them. See the [visualization guide](docs/visualizer.md) for controls and recovery.

## Connected services

When you request work that uses GitHub or Jira, the client may use your existing connections or command-line tools to read or send relevant project data. Those services process and retain the data under their own settings and terms. The plugins supply no GitHub or Jira credentials and no built-in remote server. The Claude directory package also contains no hooks, executable helpers, or automatic downloads.

For general privacy questions, open a [GitHub issue](https://github.com/belevtsev/agent-crew/issues). Avoid posting personal information or private project data there.
