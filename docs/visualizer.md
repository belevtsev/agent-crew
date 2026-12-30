# Visualize Agent Crew workflows

[Install Agent Crew with visualization](install.md#agent-crew-with-visualization) · [Privacy policy](../PRIVACY.md)

The optional pixel office shows recorded activity in Codex or Claude Code. It comes with the local macOS arm64 plugin for Apple silicon Macs. Visualization is off by default, and you can use the Agent Crew orchestration skills with it off.

## Open the office in Codex

1. In the Codex desktop app, open the **Agent Crew** plugin settings and choose **Open pixel office**. The plugin declares both global and thread entry points, so a compatible host can offer the office outside a chat or beside a thread.
2. Choose **Enable visualization** in the office or turn on **Visualization** in the plugin settings. If Codex requests hook approval, review the Agent Crew definitions with `/hooks` and approve the hooks you trust.
3. Start a fresh Agent Crew chat after turning on visualization. Choose **Agent Crew** in the `$` picker and try a request that delegates to a specialist. The office lists recorded sessions. Select one to follow recorded activity or use **Replay** to step through it.

Use the session picker's older and newer controls to browse pages. Your selected recording stays pinned as you browse.

For an especially large recording, the office shows recent activity and indicates when the visible history is limited. Move **Replay** to an earlier point to see an earlier section. If a view is too large to display, use the session picker to open another recording.

The office and plugin settings use native app tools, including OpenAI structured settings. From the Codex CLI, you can ask Agent Crew for **Visualization status**, including whether cleanup is confirmed. Use the desktop app for controls. Lifecycle hooks need the local plugin files in the execution environment and user trust in the current definitions. [OpenAI plugin extensions](https://developers.openai.com/plugins/build/extensions) · [Structured settings](https://github.com/openai/mcp-extensions/blob/main/docs/spec.md#structured-settings) · [Plugin packaging and hooks](https://developers.openai.com/plugins/build/plugins)

## Open the office in Claude Code

1. In an interactive Claude Code session, enter `/agent-crew-office` by itself to open **Agent Crew Office**. Select **Enable recording** and check for **Claude recording is on.**
2. Start a fresh session and invoke `/agent-crew` with a request that delegates to a specialist.
3. Enter `/agent-crew-office` to see the latest recorded Claude workflow. The pane displays the pixel office where the host supports images and the pane is wide enough. The text summary shows the observed roles and activity even when graphics are unavailable.

The night office shows up to five workers at a time. When more workers are observed, it gives priority to active workers, then to recent workers. The pane also reports the latest observed action for the workflow.

The pane uses Claude Code's native mod interface. If the command is missing, start a fresh interactive session and check that Agent Crew is enabled and the current client and policy allow mods. [Claude Code mods](https://code.claude.com/docs/en/plugins/mods/overview) · [Claude Code interface](https://code.claude.com/docs/en/plugins/mods/interface)

## Follow the Coordinator plan

Turning on visualization allows the office to save short Coordinator plan step titles and their reported progress alongside activity metadata. Titles can contain private project details and may appear in the office, the Claude pane, or native calls that read recordings. If you already had recording on before this feature, turn it off and back on for the client you want to use. Turning it off deletes that client's saved recordings.

An eligible plan has 1–12 steps with titles of up to 80 Unicode characters each. The office saves new revisions when the host can associate a top-level plan or update with the recorded session. It cannot establish which skill requested the plan. The office shows the latest revision at the current replay position and uses the reported steps and statuses. A plan can be missing or out of date if the host does not supply an eligible update.

In Codex, expand **Coordinator plan** to see the steps and use **Replay** to see how the plan changed. In Claude Code, choose **Show plan steps** and use **Previous plan step** or **Next plan step** to browse the current plan.

## Read worker settings

In the pixel office and Claude pane, worker cards show the supported model and reasoning effort settings reported for that worker in place of the numbered badge. Two workers with the same role can have different settings. Missing fields are omitted, and older recordings may have neither field. Availability depends on what the client reports. [Codex hooks](https://learn.chatgpt.com/docs/hooks) · [Claude Code hook inputs](https://code.claude.com/docs/en/hooks#common-input-fields)

If the client reports a model and omits effort, the card can show an effort labeled **Preset**. This appears only when the reported model exactly matches the shipped default for that worker's role and client. The label describes the shipped configuration and leaves the effort used during the run unverified. If the client reports effort, the card uses the reported setting.

## What gets recorded

- Start a fresh chat after turning on visualization and invoke an Agent Crew workflow skill within ten minutes of session start. The first eligible top-level skill asks the host to call the plugin's native `begin` tool once. A verified call admits the fresh session. A successful independent call to `begin` can also enroll an eligible session. Admission relies on native events and verification, regardless of the wording of your prompts.
- Once the session is enrolled, the plugin records further eligible activity in that session, including later work outside the original topic or an Agent Crew skill. Action symbols above active workers show observed activity. Transfer history remains available when the host supplies enough information to associate dispatches and handoffs. Missing events and identities can leave gaps. Codex shows recorded token counts when its host supplies them.
- The plugin saves activity metadata and eligible Coordinator plan titles. It excludes general prompts, results, commands, assignments, and hidden reasoning. It does not import existing chats or transcripts.
- Resume detection depends on host events. Claude Code reports startup without a session creation time. A delayed duplicate startup notification can appear fresh after its original admission expires. Use a fresh chat for new recordings.

## Turn off visualization

Turn off recording in the client whose data you want to delete.

- In Codex, choose **Disable** in the **Workspace** header, or **Disable visualization** when the office has no sessions to show. Confirm with **Turn off and delete recordings**. You can also switch **Visualization** off in the plugin settings. If the office is already off and cleanup is pending, select **Retry cleanup** in the office. Check the office or **Visualization status** for the result.
- In Claude Code, enter `/agent-crew-office` and choose **Disable and delete recordings**. Check for **Recordings deleted.** If the pane shows **Retry recording cleanup**, select it and check again.

If turning visualization on fails, check the current status before retrying.

Turning off stops recording, deletes saved office recordings for that client, and removes its cleanup job. Confirm cleanup before [replacing or uninstalling the plugin](install.md#replace-or-remove-the-plugin). Codex and Claude Code have their own on/off setting, receipts, and metadata under `~/.local/state/agent-crew-office/codex` and `~/.local/state/agent-crew-office/claude`. While enabled, a local macOS job checks hourly and deletes recordings after 30 days of inactivity.

Manually deleting a client's office directory can leave its scheduled cleanup job on macOS. Use that client's cleanup retry control if cleanup is pending. The office must verify that the definition belongs to this plugin and client and match any loaded job's program and arguments to that definition. If macOS reports those details in an unsupported format or they differ from the definition, enabling can fail or cleanup can stay pending. If you also removed the scheduler files, the office may be unable to verify what is still registered. Leave unknown registrations alone.

## Client checks

On an Apple silicon Mac, the built package loaded and exposed its office through the Codex `0.180.0` app server. A separate compatibility fixture exercised the same native mechanisms on the Desktop-bundled Codex CLI `0.180.0-alpha.5.1`. Claude Code `2.1.358` checks exercised the native interactive terminal pane, including text output and image output in a graphics-capable terminal fixture. Desktop rendering in either client and live `launchd` registration remain unverified.
