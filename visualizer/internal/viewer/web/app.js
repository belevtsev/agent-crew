"use strict";

const elements = Object.fromEntries(
  Array.from(document.querySelectorAll("[id]"), (node) => [node.id, node]),
);
const pageSize = 75;
const mapSize = 14;
const dispatchPageSize = 4;
const seatPositions = officeDesign.seats;
const maximumSliderStops = 1000n;
const noAssignment = "No assignment text was recorded here. Message excerpts require detailed capture.";
const state = {
  sessions: [], session: null, cursor: null, view: null, model: null, viewError: null,
  sessionLabels: new Map(),
  sessionPageCursors: [""], sessionPageRequest: null, nextSessionCursor: "", sessionPageError: null, pagedSessions: false,
  agent: null, desk: true, observation: null, observationOrigin: null, activityLimit: pageSize, initialized: false, stepping: 0n,
  officePage: 0, dispatchOffset: 0, traceReturn: null,
  panel: "list", replayOpen: false, mapEnd: null, collapsed: new Set(),
};
const teamNodes = new Map();
const activityNodes = new Map();
const mapPins = new Map();
const sessionTime = new Intl.DateTimeFormat(undefined, { hour: "2-digit", minute: "2-digit", hourCycle: "h23" });
const sessionTimeWithSeconds = new Intl.DateTimeFormat(undefined, { hour: "2-digit", minute: "2-digit", second: "2-digit", hourCycle: "h23" });
const sessionDate = new Intl.DateTimeFormat(undefined, { month: "short", day: "numeric", year: "numeric" });
const officeSeats = new Map();
const dispatchNodes = new Map();
const sessionLane = Symbol("Session");
const userLane = Symbol("User");
const unknownLane = Symbol("Unknown actor");
const statusLabels = new Map([
  ["started", "Started"], ["stopped", "Stopped"], ["completed", "Completed"],
  ["interrupted", "Interrupted"], ["end_not_observed", "End not observed"], ["conflicting", "Conflicting status"],
]);
const roleLabels = new Map([
  ["coder_pro", "Coder Pro"], ["context_explorer", "Context Explorer"], ["diagram_writer", "Diagram Writer"],
  ["docs_writer", "Docs Writer"], ["github", "GitHub"], ["jira", "Jira"], ["jira_writer", "Jira Writer"],
  ["risk_reviewer", "Risk Reviewer"],
]);
const modelFamilies = new Map([
  ["astra", "Astra"], ["sol", "Sol"], ["terra", "Terra"], ["luna", "Luna"],
  ["opus", "Opus"], ["sonnet", "Sonnet"], ["haiku", "Haiku"],
]);
const effortLabels = new Map([
  ["none", "None"], ["minimal", "Minimal"], ["low", "Low"], ["medium", "Medium"],
  ["high", "High"], ["xhigh", "Extra high"], ["max", "Max"],
]);
const toolLabels = new Map([
  ["agent", "Agent"], ["shell", "Shell"], ["file", "File"], ["search", "Search"],
  ["skill", "Skill"], ["web", "Web"], ["mcp", "MCP"], ["other", "Other"],
]);

const reasonTexts = {
  not_confirmed: "Recording is paused until you confirm it for this installation. Saved recordings are kept.",
  install_changed: "The plugin was installed again. Recording is paused until you resume it. Saved recordings are kept.",
  other_profile: "Recording was turned on from another profile. Resume to use it here instead. Saved recordings are kept.",
  plugin_removed: "The plugin is no longer installed in this profile. Saved recordings are kept until they expire or you delete them.",
  install_unverified: "This plugin installation could not be checked, so recording is paused. Saved recordings are kept.",
  clock: "New sessions are not recorded because this Mac's clock moved back. Wait for the time to catch up, or turn recording off and on. Turning it off deletes saved recordings.",
  home_mismatch: "Recording needs your normal home folder. Start the client without changing HOME and try again.",
  launch_agents_unsafe: "Other users can change your LaunchAgents folder. Fix its permissions and try again.",
  state_dir_unsafe: "The recording folder is not private to your account. Fix its permissions and try again.",
  record_damaged: "The recording switch is damaged. Delete recordings to reset it. If that fails, see the visualizer guide.",
  job_unverified: "The hourly cleanup job could not be checked. Try again, or see the visualizer guide.",
  busy: "Another window is changing this setting. Try again.",
  unknown: "The recording status could not be read. Try again.",
};
const cleanupFailedText = "The hourly cleanup job is not running, so recordings may stay longer than 30 days. Allow it in System Settings > General > Login Items, or turn recording off.";
const resumable = ["not_confirmed", "install_changed", "other_profile"];

let polling;
let pending;
let officeStatus;
let shownRecording;
let settingsBusy = false;
const transport = createTransport({ refresh, setOfficeStatus, showConnection, clearOffice });

function text(node, value) {
  if (node.textContent !== value) node.textContent = value;
}

function element(tag, value, className) {
  const node = document.createElement(tag);
  if (value !== undefined) text(node, value);
  if (className) node.className = className;
  return node;
}

function button(className) {
  const node = element("button", undefined, className);
  node.type = "button";
  return node;
}

function clientName(value) {
  if (value === "codex") return "Codex";
  if (value === "claude") return "Claude Code";
  return "Unknown client";
}

function formatTime(value, includeDate = true) {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "—";
  return includeDate ? date.toLocaleString() : date.toLocaleTimeString();
}

function formatEventTime(at, lastActivity) {
  const date = new Date(at);
  if (lastActivity && date.toDateString() !== new Date(lastActivity).toDateString()) {
    return date.toLocaleDateString(undefined, { month: "short", day: "numeric" }) + " · " + formatTime(at, false);
  }
  return formatTime(at, false);
}

function showConnection(heading, message, empty = false) {
  text(elements["connection-heading"], heading);
  text(elements.notice, message);
  elements.connection.toggleAttribute("data-empty", empty);
  elements.connection.toggleAttribute("data-office-off", ["off", "stopping"].includes(recordingState()));
  elements["empty-office-art"].hidden = !empty;
  elements["retry-view"].hidden = state.viewError === null;
  elements.connection.hidden = !message;
  elements["session-workspace"].hidden = Boolean(message);
  if (transport.native) renderSettings();
}

function stopPolling() {
  clearTimeout(polling);
  pending?.abort();
  pending = null;
}

function followLatest() {
  state.cursor = null;
  state.stepping = 0n;
}

function clearOffice() {
  resetSelection();
  state.sessions = [];
  state.session = null;
  followLatest();
  state.initialized = false;
  state.sessionPageCursors = [""];
  state.sessionPageRequest = null;
  state.nextSessionCursor = "";
  state.sessionPageError = null;
  state.pagedSessions = false;
  renderSelection();
  renderWorkspace();
}

function showSettingsNotice(message) {
  text(elements["visualization-notice"], message);
  elements["visualization-notice"].hidden = !message;
}

// recordingState is empty while the plugin has not said how the switch stands.
function recordingState() {
  if (!officeStatus) return "";
  return ["on", "off", "stopping", "paused"].includes(officeStatus.recording) ? officeStatus.recording : "unknown";
}

function officeOpen() {
  return !transport.native || (recordingState() === "on" && !settingsBusy);
}

function renderSettings() {
  const toggle = elements["visualization-toggle"];
  const recording = settingsBusy ? "" : recordingState();
  const paused = recording === "paused";
  const inWorkspace = recording === "on" && !elements["session-workspace"].hidden;
  const slot = elements[inWorkspace ? "visualization-active-slot" : "visualization-inactive-slot"];
  if (toggle.parentElement !== slot) {
    const focused = document.activeElement === toggle;
    slot.prepend(toggle);
    if (focused) toggle.focus({ preventScroll: true });
  }
  const confirming = !elements["visualization-confirm"].hidden;
  toggle.hidden = confirming || !recording || recording === "unknown" || (paused && !resumable.includes(officeStatus.reason));
  if (inWorkspace) toggle.setAttribute("aria-label", "Disable visualization");
  else toggle.removeAttribute("aria-label");
  text(toggle, recording === "on" ? (inWorkspace ? "Disable" : "Disable visualization") :
    paused ? "Resume visualization" : recording === "stopping" ? "Retry cleanup" : "Enable visualization");
  elements["visualization-delete"].hidden = confirming || !(paused || recording === "unknown");
  text(elements["visualization-disable"], recording === "on" ? "Turn off and delete recordings" : "Delete recordings");
  const warnings = [];
  if (recording === "on" && officeStatus.reason === "clock") warnings.push(reasonTexts.clock);
  if ((recording === "on" || paused) && officeStatus.cleanupCheck === "failed") warnings.push(cleanupFailedText);
  text(elements["visualization-warning"], warnings.join(" "));
  elements["visualization-warning"].hidden = !warnings.length;
  elements["visualization-feedback"].hidden = !confirming && !warnings.length && elements["visualization-notice"].hidden;
}

function setOfficeStatus(value) {
  const authorized = officeStatus?.planTitlesAuthorized;
  officeStatus = value;
  if (settingsBusy) return;
  showRecordingState();
  if (value && value.planTitlesAuthorized !== authorized) renderCoordinatorPlan();
}

// Only off and stopping mean that the recordings are gone. Every other state
// keeps the session, the position and the open panels for later.
function showRecordingState() {
  const recording = recordingState();
  const changed = recording !== shownRecording;
  shownRecording = recording;
  if (changed) {
    elements["visualization-confirm"].hidden = true;
    showSettingsNotice("");
  }
  if (recording === "on") {
    if (changed) {
      state.viewError = null;
      if (state.view) showConnection("", "");
      else showConnection("Loading the office", "Checking recorded sessions…");
      renderSelection();
      refresh();
    }
    renderSettings();
    return;
  }
  stopPolling();
  if (changed && (recording === "off" || recording === "stopping")) clearOffice();
  if (changed) renderSelection();
  if (!recording) showConnection("Office disconnected", "The Agent Crew plugin is unavailable. Retrying…");
  else if (recording === "paused") showConnection("Visualization is paused", reasonTexts[officeStatus.reason] ?? reasonTexts.unknown);
  else if (recording === "unknown") showConnection("Visualization status is unknown", reasonTexts[officeStatus.reason] ?? reasonTexts.unknown);
  else showConnection("Visualization is off", recording === "stopping"
      ? "Recording cleanup is pending. Retry cleanup to finish deleting recordings from this installation."
      : "Enable visualization to record new Agent Crew workflows. Recording includes session metadata and Coordinator step titles, which can contain private details. Turning it off deletes recordings from this installation.", true);
}

async function changeVisualization(action) {
  if (settingsBusy) return;
  settingsBusy = true;
  stopPolling();
  elements["visualization-confirm"].hidden = true;
  showSettingsNotice("");
  renderSelection();
  showConnection("Updating visualization", "Waiting for the plugin settings to update…");
  let notice = "";
  try { await action(); }
  catch (error) {
    notice = reasonTexts[error.reason] ??
      (error.code === "cleanup_unconfirmed" ? "" : "The setting could not be confirmed. Check the Agent Crew plugin settings.");
  }
  settingsBusy = false;
  shownRecording = undefined;
  showRecordingState();
  showSettingsNotice(notice);
  renderSettings();
  const toggle = elements["visualization-toggle"];
  (toggle.hidden ? elements["visualization-delete"] : toggle).focus();
}

function askDeletion() {
  elements["visualization-confirm"].hidden = false;
  renderSettings();
  elements["visualization-cancel"].focus();
}

function resetSelection() {
  state.viewError = null;
  state.view = null;
  state.model = null;
  state.agent = null;
  state.desk = true;
  state.observation = null;
  state.observationOrigin = null;
  state.officePage = 0;
  state.dispatchOffset = 0;
  state.traceReturn = null;
  state.activityLimit = pageSize;
  state.mapEnd = null;
  state.collapsed.clear();
  state.replayOpen = false;
  elements["game-history"].open = false;
  elements.technical.open = false;
  elements["transfer-history"].open = false;
  elements["replay-issues"].open = false;
  elements["inspect-technical"].open = false;
  showTeam(false);
}

function selectSession(id) {
  state.session = state.sessions.find((session) => session.id === id) ?? (state.session?.id === id ? state.session : null);
  state.sessionPageRequest = null;
  followLatest();
  resetSelection();
  renderSelection();
  showConnection("Choose a session", state.session ? "" : "Select a recorded session from the menu.");
  renderWorkspace();
  refresh();
}

function changeSessionPage(direction) {
  const cursors = state.sessionPageCursors;
  if (direction < 0 && cursors.length > 1) state.sessionPageRequest = cursors.slice(0, -1);
  else if (direction > 0 && state.nextSessionCursor) state.sessionPageRequest = [...cursors, state.nextSessionCursor];
  else return;
  refresh();
}

async function refresh() {
  stopPolling();
  if (!transport.available() || document.hidden) return;

  const controller = new AbortController();
  pending = controller;
  const timeout = setTimeout(() => controller.abort(), 6500);
  let readingView = false;
  try {
    const previous = state.session;
    if (!state.sessionPageError || state.sessionPageRequest) {
      const cursors = state.sessionPageRequest ?? state.sessionPageCursors;
      const cursor = cursors.at(-1);
      // A legacy backend accepts only the empty session-list request.
      const selected = state.pagedSessions && /^[a-f0-9]{64}$/.test(previous?.id ?? "") ? previous.id : "";
      const value = await transport.sessions(controller.signal, cursor, selected);
      if (pending !== controller) return;
      const page = Array.isArray(value) ? { sessions: value } : value;
      state.pagedSessions = Object.hasOwn(page, "nextCursor");
      state.sessionPageCursors = state.pagedSessions ? cursors : [""];
      state.nextSessionCursor = page.nextCursor ?? "";
      state.sessionPageRequest = null;
      state.sessionPageError = null;
      state.sessions = page.sessions;
      state.session = previous
        ? page.sessions.find((session) => session.id === previous.id) ?? page.selectedSession ?? null
        : (state.initialized ? null : page.sessions[0] ?? null);
      state.initialized = page.sessions.length > 0 || Boolean(state.session);
      if (cursor && !page.sessions.length) {
        // A key can outlive every recording on its page after pruning.
        if (!state.session) {
          resetSelection();
          followLatest();
          showConnection("Session unavailable", "These recordings are no longer available. Loading the latest recordings…");
          renderSelection();
          renderWorkspace();
        }
        state.sessionPageRequest = [""];
        refresh();
        return;
      }
    }
    renderSelection();

    if (!state.session) {
      resetSelection();
      followLatest();
      if (state.sessionPageError) showConnection("Recorded sessions unavailable", "Retry the recording list to continue.");
      else if (!state.sessions.length) showConnection("No recorded sessions", transport.native
        ? "Start a new Codex chat and run an Agent Crew skill within 10 minutes. Activity appears here automatically. If Codex requests hook approval, review the Agent Crew hooks in /hooks."
        : "Start a fresh Codex or Claude session and ask the agent to enroll through the visualizer tool within 10 minutes. Earlier sessions are not imported. This page updates automatically.", true);
      else if (previous) showConnection("Session unavailable", "The selected session is no longer available. Choose another recording.");
      else showConnection("Choose a session", "Select a recorded session from the menu.");
      renderWorkspace();
      return;
    }

    if (state.viewError) return;
    const desired = state.cursor ?? state.session.through;
    if (!state.view || state.view.through !== desired) {
      const args = { session: state.session.id };
      if (state.cursor !== null) args.through = state.cursor;
      readingView = true;
      let view = await transport.view(args, controller.signal);
      while (pending === controller && passHiddenRow(view)) {
        view = await transport.view({ ...args, through: state.cursor }, controller.signal);
      }
      if (pending !== controller) return;
      state.view = view;
      state.model = snapshotModel(view);
      if (state.cursor === null) state.session = view.session;
      if (state.agent && !state.model.agents.has(state.agent)) {
        state.agent = null;
        state.desk = true;
        state.officePage = 0;
        state.dispatchOffset = 0;
        elements["transfer-history"].open = false;
      }
      if (!state.model.events.has(state.observation)) state.observation = null;
      if (!state.model.events.has(state.traceReturn?.observation)) state.traceReturn = null;
      showConnection("", "");
      renderSelection();
      renderWorkspace(true);
    } else {
      showConnection("", "");
    }
  } catch (error) {
    if (pending !== controller || document.hidden) return;
    if (transport.native) {
      // The transport is already reading the status that explains these.
      if (["disabled", "paused", "unavailable"].includes(error.code)) return;
      if (!readingView && error.code === "sessions_unavailable" && transport.available()) {
        state.sessionPageError = state.sessionPageRequest ?? state.sessionPageCursors;
        state.sessionPageRequest = null;
        renderSelection();
        if (!state.sessions.length && !state.session) showConnection("Recorded sessions unavailable", "Retry the recording list to continue.");
      } else if (readingView && ["view_too_large", "view_unavailable"].includes(error.code)) {
        resetSelection();
        state.viewError = error.code;
        state.replayOpen = true;
        const tooLarge = error.code === "view_too_large";
        showConnection(tooLarge ? "Recording view too large" : "Recorded activity unavailable", tooLarge
          ? "This position is too large to display. Choose an earlier replay position or another recorded session."
          : "Retry this position, move Replay, or choose another recorded session.");
        renderSelection();
        renderWorkspace();
      } else {
        showConnection("Office disconnected", "Recorded activity is unavailable. Retrying…");
      }
      return;
    }
    resetSelection();
    state.sessions = [];
    if (error.status === 401) {
      transport.forget?.();
      state.session = null;
      followLatest();
      showConnection("Viewer link expired", "Reopen the full link from the viewer command.");
    } else if (error.status === 404) {
      state.session = null;
      followLatest();
      showConnection("Session unavailable", "The selected session is no longer available.");
    } else showConnection("Viewer disconnected", "The local viewer is unavailable. Retrying…");
    renderSelection();
    renderWorkspace();
  } finally {
    clearTimeout(timeout);
    if (pending === controller) {
      pending = null;
      if (transport.available() && !document.hidden) polling = setTimeout(refresh, 2200);
    }
  }
}

function sessionLabel(session, includeSeconds = false, tie = "") {
  const date = new Date(session.startedAt);
  const hasDate = Boolean(session.startedAt) && !Number.isNaN(date.getTime());
  const clock = includeSeconds ? sessionTimeWithSeconds : sessionTime;
  const time = hasDate ? clock.format(date) : "—";
  const label = [tie ? time + " (" + tie + ")" : time];
  if (hasDate) label.push(sessionDate.format(date));
  return label.join(" · ");
}

function sessionHeadingText(session) {
  return session ? state.sessionLabels.get(session.id) ?? sessionLabel(session) : "Session overview";
}

function letterLabel(index) {
  let label = "";
  for (let position = index + 1; position > 0; position = Math.floor((position - 1) / 26)) {
    label = String.fromCharCode(65 + (position - 1) % 26) + label;
  }
  return label;
}

function groupByLabel(entries, labelFor) {
  const groups = new Map();
  for (const entry of entries) {
    const label = labelFor(entry);
    if (!groups.has(label)) groups.set(label, []);
    groups.get(label).push(entry);
  }
  return groups;
}

function sessionPickerLabels(sessions) {
  const labels = new Map();
  for (const [label, group] of groupByLabel(sessions, (session) => sessionLabel(session))) {
    if (group.length === 1) {
      labels.set(group[0].id, label);
      continue;
    }
    for (const [precise, ties] of groupByLabel(group, (session) => sessionLabel(session, true))) {
      if (ties.length === 1) {
        labels.set(ties[0].id, precise);
        continue;
      }
      // Stable private identity breaks a displayed-time tie even after polling reorders the options.
      ties.sort((left, right) => left.id.localeCompare(right.id));
      ties.forEach((session, index) => labels.set(session.id, sessionLabel(session, true, letterLabel(index))));
    }
  }
  return labels;
}

function renderSelection() {
  const picker = elements["session-picker"];
  const sessions = state.pagedSessions && state.session && !state.sessions.some((session) => session.id === state.session.id)
    ? [state.session, ...state.sessions] : state.sessions;
  state.sessionLabels = sessionPickerLabels(sessions);
  const options = sessions.map((session) => [session.id, state.sessionLabels.get(session.id)]);
  // Keep the select and its options stable when polling returns the same list.
  if (picker.options.length !== options.length + 1 ||
      options.some(([id, label], index) => picker.options[index + 1]?.value !== id || picker.options[index + 1]?.textContent !== label)) {
    picker.replaceChildren(new Option("Select a session", ""), ...options.map(([id, label]) => new Option(label, id)));
  }
  if (picker.value !== (state.session?.id ?? "")) picker.value = state.session?.id ?? "";
  const heading = elements["context-title"];
  // The current recording can keep its replay view when paging changes its picker label.
  if (state.session && heading.dataset.sessionTitle === state.session.id) text(heading, sessionHeadingText(state.session));
  picker.disabled = options.length === 0;
  const hasNewer = state.sessionPageCursors.length > 1;
  const hasOlder = Boolean(state.nextSessionCursor);
  const hasPageError = Boolean(state.sessionPageError);
  elements["newer-sessions"].disabled = !hasNewer;
  elements["older-sessions"].disabled = !hasOlder;
  elements["session-page-navigation"].hidden = !hasNewer && !hasOlder;
  elements["session-page-notice"].hidden = !hasPageError;
  elements["retry-sessions"].hidden = !hasPageError;
  elements["session-pages"].hidden = !hasNewer && !hasOlder && !hasPageError;
  elements["session-bar"].hidden = !officeOpen() || (!options.length && elements["session-pages"].hidden);
  elements["replay-toggle"].hidden = !state.session;
  elements["replay-toggle"].setAttribute("aria-expanded", String(state.replayOpen));
  elements.playback.hidden = !officeOpen() || !state.session || !state.replayOpen;
  renderPlayback(options.length && officeOpen() ? state.session : null);
}

function renderPlayback(session) {
  const replaying = session && state.cursor !== null;
  const ended = session?.ended && !replaying;
  elements.mode.dataset.mode = session && !state.viewError && !ended ? (replaying ? "replay" : "live") : "";
  text(elements.mode, session && state.viewError ? "Activity unavailable" :
    session ? (replaying ? "Replay" : ended ? "Session ended" : "Following latest") : transport.native ? "Office" : "Local viewer");
  const latest = BigInt(session?.through ?? 0);
  const requested = BigInt(state.cursor ?? state.view?.through ?? latest);
  const current = requested > latest ? latest : requested;
  const stops = latest < maximumSliderStops ? latest : maximumSliderStops;
  const max = stops.toString();
  const value = latest ? ((current * stops + latest / 2n) / latest).toString() : "0";
  if (elements.timeline.max !== max) elements.timeline.max = max;
  if (elements.timeline.value !== value) elements.timeline.value = value;
  elements.timeline.disabled = !session || latest === 0n;
  const description = recordedEventDescription(state.model?.events.get(current.toString()));
  const position = !session ? "No session selected" : current === 0n ? "Before the first recorded event" :
    "Recorded event " + current.toLocaleString() + " of " + latest.toLocaleString();
  elements.timeline.setAttribute("aria-valuetext", description ? position + " · " + description : position);
  elements.previous.disabled = !session || current === 0n;
  elements.next.disabled = !session || current >= latest;
  elements["return-live"].disabled = !replaying;
  text(elements.position, position);
}

function replayAt(cursor, stepping = 0n) {
  if (!state.session) return;
  const next = cursor === null ? null : cursor.toString();
  if (state.cursor === next) return;
  const recovering = state.viewError !== null;
  state.viewError = null;
  state.cursor = next;
  state.stepping = stepping;
  state.mapEnd = null;
  // The earlier cursor must never render fields from the previous snapshot.
  state.view = null;
  state.model = null;
  state.activityLimit = pageSize;
  renderSelection();
  renderWorkspace();
  if (recovering) showConnection("Loading recorded activity", "Loading the selected replay position…");
  refresh();
}

function step(delta) {
  if (!state.session) return;
  const latest = BigInt(state.session.through);
  const point = BigInt(state.cursor ?? latest) + delta;
  if (point >= 0n && point <= latest) replayAt(point, delta);
}

// passHiddenRow moves a replay step past the rows that the timeline leaves out.
function passHiddenRow(view) {
  if (state.cursor === null) return false;
  const through = BigInt(view.through);
  const shown = BigInt(view.activity.at(-1)?.sequence ?? (view.activityTruncated ? through : 0));
  const next = state.stepping < 0n ? shown : through + state.stepping;
  if (!state.stepping || shown === through || next > BigInt(state.session.through)) return false;
  state.cursor = next.toString();
  return true;
}

function snapshotModel(view) {
  const agents = new Map(view.agents
    .filter((agent) => characterDesigns.has(agent.role) && ["started", "stopped", "completed", "interrupted", "end_not_observed"].includes(agent.status))
    .map((agent) => [agent.id, agent]));
  const excludedAgents = new Set(view.agents.filter((agent) => !agents.has(agent.id)).map((agent) => agent.id));
  const events = new Map();
  const activity = [];
  const sessionMessages = new Map();
  let finished = 0;
  let handoffs = 0;
  const ordinal = new Map();
  const latest = new Map();
  const related = new Map();
  const assignment = new Map();
  const handoff = new Map();
  const relationshipNotes = new Map();
  const sessionTransfers = [];
  const agentTransfers = new Map();
  let prompt;
  function remember(id) {
    if (id && !ordinal.has(id)) ordinal.set(id, ordinal.size + 1);
  }
  for (const item of view.activity) {
    const identities = new Set([item.actor, item.target, item.parent]);
    // Encounter order remains stable when a previously ineligible agent becomes visible.
    for (const id of identities) remember(id);
    if (item.actor) latest.set(item.actor, item);
    const sessionEvent = ["startup", "resume", "prompt", "enroll", "turn_end", "session_end"].includes(item.kind);
    if ((!sessionEvent && item.actor && !agents.has(item.actor)) || excludedAgents.has(item.target)) continue;
    events.set(item.sequence, item);
    activity.push(item);
    for (const id of identities) {
      if (!agents.has(id)) continue;
      if (!related.has(id)) related.set(id, []);
      related.get(id).push(item);
    }
    if (item.kind === "dispatch" && item.target) assignment.set(item.target, item);
    if (isTransfer(item)) {
      if (isSessionTransfer(item)) {
        sessionTransfers.push(item);
        if (agents.has(item.target)) {
          sessionMessages.set(item.target, item);
        }
      }
      if (item.kind === "handoff" && agents.has(item.target)) handoffs++;
      for (const endpoint of new Set([item.actor, item.target])) {
        if (!endpoint) continue;
        if (!agentTransfers.has(endpoint)) agentTransfers.set(endpoint, []);
        agentTransfers.get(endpoint).push(item);
      }
    }
    if (item.kind === "handoff" && item.target) handoff.set(item.target, item);
    if (item.kind === "prompt") prompt = item;
  }
  for (const agent of view.agents) {
    remember(agent.id);
    if (view.activityTruncated && Number.isSafeInteger(agent.ordinal) && agent.ordinal > 0) ordinal.set(agent.id, agent.ordinal);
    if (agents.has(agent.id) && ["stopped", "completed"].includes(agent.status)) finished++;
  }
  const issues = view.issues.filter((issue) => !issue.agent || agents.has(issue.agent));
  for (const issue of issues) {
    if (["Parent not observed", "Conflicting agent parents", "Cyclic parent links"].includes(issue.kind)) {
      relationshipNotes.set(issue.agent, issue.kind);
    }
  }
  const rows = hierarchy(agents, ordinal, relationshipNotes);
  const officeRoster = [...agents.values()].sort((left, right) => ordinal.get(left.id) - ordinal.get(right.id));
  const officeIndex = new Map(officeRoster.map((agent, index) => [agent.id, index]));
  const agentNames = new Map();
  for (const [role, group] of groupByLabel(officeRoster, (agent) => roleName(agent.role))) {
    group.forEach((agent, index) => agentNames.set(agent.id, group.length > 1 ? role + " " + letterLabel(index) : role));
  }
  return { agents, events, activity, sessionMessages, finished, handoffs, issues, ordinal, latest, related, assignment, handoff,
    relationshipNotes, rows, prompt, officeRoster, officeIndex, agentNames, sessionTransfers, agentTransfers };
}

function hierarchy(agents, ordinal, notes) {
  const ordered = [...agents.values()].sort((left, right) => ordinal.get(left.id) - ordinal.get(right.id));
  const parentLinks = new Map(ordered.filter((agent) => agents.has(agent.parent)).map((agent) => [agent.id, agent.parent]));
  // The replay reducer already withholds cyclic links. Keep the navigator
  // finite and explicit if a reader supplies an inconsistent snapshot.
  const visited = new Set();
  for (const agent of ordered) {
    const path = new Set();
    let id = agent.id;
    while (id && !visited.has(id) && !path.has(id)) {
      path.add(id);
      id = parentLinks.get(id);
    }
    if (path.has(id)) {
      let member = id;
      do {
        const parent = parentLinks.get(member);
        parentLinks.delete(member);
        notes.set(member, "Cyclic parent links");
        member = parent;
      } while (member !== id);
    }
    for (const member of path) visited.add(member);
  }
  const children = new Map();
  const roots = [];
  for (const agent of ordered) {
    const parent = parentLinks.get(agent.id);
    if (!parent) roots.push(agent);
    else {
      if (!children.has(parent)) children.set(parent, []);
      children.get(parent).push(agent);
    }
  }
  const rows = [];
  const stack = roots.reverse().map((agent) => ({ agent, depth: 0, last: true, guides: [] }));
  while (stack.length) {
    const row = stack.pop();
    const descendants = children.get(row.agent.id) ?? [];
    rows.push({ ...row, children: descendants.length });
    const guides = row.last || row.depth >= 4 ? row.guides : [...row.guides, row.depth];
    for (let i = descendants.length - 1; i >= 0; i--) {
      stack.push({ agent: descendants[i], depth: row.depth + 1, last: i === descendants.length - 1, guides });
    }
  }
  return rows;
}

function roleName(role) {
  return roleLabels.get(role) ?? (role ? role[0].toUpperCase() + role.slice(1) : "Agent");
}

function agentName(id) {
  return state.model?.agentNames.get(id) ?? "Agent";
}

function agentSettingsLabel(agent, compact = false) {
  if (!agent) return "";
  const model = agent.model ?? "";
  let modelName = model;
  const codex = model.match(/^gpt-([\d.]+)-(astra|sol|terra|luna)$/);
  const claude = model.match(/^claude-(opus|sonnet|haiku)-(\d+)-(\d+)(?:-(\d{4})(\d{2})(\d{2}))?$/);
  if (codex) {
    const family = modelFamilies.get(codex[2]);
    modelName = compact ? family + " " + codex[1] : "GPT-" + codex[1] + " " + family;
  } else if (claude) {
    const family = modelFamilies.get(claude[1]);
    const date = !compact && claude[4] ? " (" + claude.slice(4).join("-") + ")" : "";
    modelName = family + " " + claude[2] + "." + claude[3] + date;
  } else if (model.startsWith("gpt-")) {
    modelName = "GPT-" + model.slice(4).replace(/-(mini|codex)$/, (_, family) => " " + roleName(family));
  }
  const effort = compact && agent.effort === "xhigh" ? "XHigh" : effortLabels.get(agent.effort);
  const effortName = effort && (agent.effortPreset ? "Preset " : "") + effort;
  return [modelName, effortName].filter(Boolean).join(" · ");
}

function parentName(agent) {
  const note = state.model.relationshipNotes.get(agent.id);
  if (note) return note;
  if (agent.parent) return state.model.agents.has(agent.parent) ? agentName(agent.parent) : "Parent not observed";
  const dispatch = state.model.related.get(agent.id)?.find((item) => item.kind === "dispatch" && item.target === agent.id);
  return dispatch && !dispatch.actor ? "Session dispatch" : "Parent not recorded";
}

function agentStatus(agent) {
  const status = statusLabels.get(agent.status);
  return agent.startObserved ? status : status + " · start not observed";
}

function eventInfo(item) {
  const tool = toolLabels.get(item.tool) ?? "Tool";
  switch (item.kind) {
    case "startup": return ["Session started", "started", "↳"];
    case "resume": return ["Session resumed", "resumed", "↻"];
    case "prompt": return ["User request", "submitted a request", "“", "message"];
    case "plan_update": return ["Plan updated", "updated the plan", "≡"];
    case "enroll": return ["Recording enabled", "enabled recording", "◇"];
    case "start": return ["Agent started", "started", "▶"];
    case "stop": return ["Agent stopped", "stopped", "■"];
    case "complete": return ["Agent completed", "completed", "✓", "complete"];
    case "interrupted": return ["Agent interrupted", item.target ? "interrupted" : "interrupted an agent", "■"];
    case "dispatch": return ["Dispatch", "dispatched", "↗", "message"];
    case "handoff": return ["Handoff", "handed off to", "→", "message"];
    case "turn_end": return ["Turn ended", "ended a turn", "■"];
    case "session_end": return ["Session ended", "ended", "■"];
    case "tool":
      if (item.toolPhase === "before") return [tool + " call", "requested " + (item.tool ? "the " + tool + " tool" : "a tool call"), "⌘"];
      if (item.toolPhase === "after") return [tool + " result", "received " + (item.tool ? "a result from the " + tool + " tool" : "a tool result"), "⌘"];
      if (item.toolPhase === "failure") return [tool + " failure", "recorded " + (item.tool ? "a failure from the " + tool + " tool" : "a tool failure"), "!", "failure"];
      return [item.tool ? tool + " tool activity" : "Tool activity", "recorded tool activity", "⌘"];
    default: return ["Recorded event", "recorded an event", "·"];
  }
}

function observedAction(agent) {
  // The last recorded action of these is not what they are doing now.
  if (["interrupted", "end_not_observed"].includes(agent.status)) return statusLabels.get(agent.status);
  const item = state.model.latest.get(agent.id);
  if (!item) {
    const { actionIcon, actionPhase } = agent;
    if (actionIcon === "transfer") return "Sent a transfer";
    if (actionIcon === "working") return "Started";
    const toolPhase = actionPhase === "working" ? "before" : actionPhase === "result" ? "after" : actionPhase;
    return actionIcon ? eventInfo({ kind: "tool", tool: actionIcon, toolPhase })[0] : agentStatus(agent);
  }
  // A row that the timeline leaves out can reopen a finished worker.
  if (agent.status === "started" && ["stop", "complete"].includes(item.kind)) return statusLabels.get(agent.status);
  switch (item.kind) {
    case "start": return "Started";
    case "stop": return "Stopped";
    case "complete": return "Completed";
    case "dispatch": return "Sent a task";
    case "handoff": return "Sent handoff";
    default: return latestAction(item);
  }
}

// An agent's latest row is one that it caused. The timeline names the target
// of an interrupt instead.
function latestAction(item) {
  return item.kind === "interrupted" ? "Sent an interrupt" : eventInfo(item)[0];
}

function toolActivity(item) {
  const tool = toolLabels.get(item.tool);
  const name = item.tool === "file" ? "file operation" : tool ? tool.toLowerCase() + " tool" : "tool";
  if (item.toolPhase === "after") {
    if (item.tool === "file") return "Got file results";
    if (item.tool === "search") return "Got search results";
    if (item.tool === "shell") return "Got command output";
    return "Got output from the " + name;
  }
  if (item.toolPhase === "before") return "Requested the " + name;
  if (item.toolPhase === "failure") return "Recorded a failure from the " + name;
  return "Used the " + name;
}

function activityDescription(item) {
  if (item.kind !== "tool") return recordedEventDescription(item);
  const action = toolActivity(item);
  return state.model.agents.has(item.actor) ? agentName(item.actor) + " · " + action : action;
}

function compactExcerpt(value, limit) {
  const characters = Array.from(value?.replace(/\s+/gu, " ").trim() ?? "");
  return characters.slice(0, limit).join("") + (characters.length > limit ? "…" : "");
}

function recordedEventDescription(item) {
  if (!item) return "";
  if (isTransfer(item)) {
    const recipient = state.model.agents.has(item.target) ? " to " + agentName(item.target) : " · " + transferTarget(item).toLowerCase();
    const action = item.actor ? actorName(item) + (item.kind === "dispatch" ? " dispatched" : " handed off") :
      "Session " + item.kind;
    return action + recipient;
  }
  const [label] = eventInfo(item);
  const subject = item.kind === "interrupted" ? item.target : item.actor;
  return state.model.agents.has(subject) ? agentName(subject) + " · " + label : label;
}

function actorName(item) {
  if (item.kind === "prompt") return "User";
  if (state.model?.agents.has(item.actor)) return agentName(item.actor);
  if (isTransfer(item) || ["start", "stop", "complete"].includes(item.kind)) return "Actor not recorded";
  return "Session";
}

function isTransfer(item) {
  return item?.kind === "dispatch" || item?.kind === "handoff";
}

function isSessionTransfer(item) {
  return isTransfer(item) && !item.actor;
}

function transferLabel(item) {
  const label = eventInfo(item)[0];
  return item.actor ? label : "Session-level " + label.toLowerCase();
}

function transferTarget(item) {
  if (!item.target) return "Target not recorded";
  return state.model.agents.has(item.target) ? agentName(item.target) : "Target not observed";
}

function showTeam(expanded) {
  elements["team-toggle"].setAttribute("aria-expanded", String(expanded));
  elements["team-content"].hidden = !expanded;
  text(elements["team-toggle-label"], expanded ? "Hide team" : "Show team");
}

function selectAgent(id, moveMobileFocus = true, desk = false) {
  const narrowLayout = matchMedia("(max-width: 980px)").matches;
  if (state.agent === id && state.desk === desk && !narrowLayout) return;
  const item = state.model?.events.get(state.observation);
  if (isTransfer(item) && (state.agent !== id || state.desk !== desk)) {
    if (desk && isSessionTransfer(item)) return followTransferEndpoint("session");
    if (id && item.actor === id) return followTransferEndpoint("sender");
    if (id && item.target === id) return followTransferEndpoint("recipient");
  }
  state.traceReturn = null;
  state.agent = id;
  state.desk = desk;
  const seat = state.model?.officeIndex.get(id);
  if (seat !== undefined) state.officePage = Math.floor(seat / seatPositions.length);
  state.dispatchOffset = 0;
  state.observation = null;
  state.observationOrigin = null;
  elements["transfer-history"].open = false;
  state.activityLimit = pageSize;
  renderWorkspace();
  if (moveMobileFocus && narrowLayout) {
    showTeam(false);
    elements["context-title"].focus();
  }
}

function reconcile(list, data, cache, identify, create, update) {
  const kept = new Set(data.map(identify));
  for (const [key, node] of cache) {
    if (kept.has(key)) continue;
    node.root.remove();
    cache.delete(key);
  }
  // Keep existing DOM nodes for unchanged identities, including focused buttons.
  let next = null;
  for (let i = data.length - 1; i >= 0; i--) {
    const entry = data[i];
    const key = identify(entry);
    let node = cache.get(key);
    if (!node) {
      node = create(key);
      cache.set(key, node);
    }
    update(node, entry);
    if (node.root.parentNode !== list || node.root.nextElementSibling !== next) list.insertBefore(node.root, next);
    next = node.root;
  }
}

function createAgent(id) {
  const root = element("li", undefined, "team-item");
  const control = button("agent-row");
  control.dataset.agent = id;
  control.addEventListener("click", () => selectAgent(state.agent === id ? null : id));
  const icon = element("span", "", "agent-icon");
  icon.setAttribute("aria-hidden", "true");
  const copy = element("span", undefined, "agent-copy");
  const name = element("span", "", "agent-name");
  const status = element("span", "", "agent-state");
  const settings = element("span", "", "agent-settings");
  const last = element("span", "", "agent-last");
  const relation = element("span", "", "agent-relation");
  copy.append(name, settings, status, last, relation);
  control.append(icon, copy);
  const guides = [1, 2, 3].map((level) => {
    const guide = element("span", "", "branch-guide");
    guide.dataset.level = level;
    guide.setAttribute("aria-hidden", "true");
    return guide;
  });
  const collapse = button("branch-toggle");
  collapse.dataset.collapse = id;
  collapse.addEventListener("click", () => {
    if (state.collapsed.has(id)) state.collapsed.delete(id);
    else state.collapsed.add(id);
    renderTeam(state.model?.agents.get(state.agent));
  });
  root.append(control, collapse, ...guides);
  return { root, control, collapse, icon, name, settings, status, last, relation, guides };
}

function updateAgent(node, row) {
  const agent = row.agent;
  node.root.dataset.depth = Math.min(row.depth, 4);
  node.root.toggleAttribute("data-branch-end", row.last);
  for (const guide of node.guides) guide.hidden = !row.guides.includes(Number(guide.dataset.level));
  node.control.dataset.state = agent.status;
  node.control.setAttribute("aria-pressed", String(agent.id === state.agent));
  const name = agentName(agent.id);
  let collapsed = state.collapsed.has(agent.id);
  if (!row.children) collapsed = false;
  node.root.toggleAttribute("data-branch", row.children > 0);
  node.collapse.hidden = row.children === 0;
  const collapseLabel = (collapsed ? "Expand " : "Collapse ") + name + " (" + row.children + (row.children === 1 ? " child)" : " children)");
  node.collapse.setAttribute("aria-expanded", String(!collapsed));
  node.collapse.setAttribute("aria-label", collapseLabel);
  node.collapse.title = collapseLabel;
  text(node.name, name);
  node.name.title = name;
  const settings = agentSettingsLabel(agent);
  text(node.settings, settings);
  node.settings.hidden = !settings;
  text(node.icon, agent.role ? agent.role.split("_").map((word) => word[0]).join("").slice(0, 2).toUpperCase() : "?");
  text(node.status, agentStatus(agent));
  const latest = state.model.latest.get(agent.id);
  text(node.last, latest ? latestAction(latest) + " · " + formatTime(latest.at, false) :
    state.view?.activityTruncated ? "No direct activity in this view" : "No direct activity observed");
  node.last.title = node.last.textContent;
  const parent = parentName(agent);
  const note = state.model.relationshipNotes.get(agent.id);
  const hasParent = agent.parent && state.model.agents.has(agent.parent) && !note;
  node.relation.hidden = parent === "Session dispatch" || Boolean(hasParent);
  text(node.relation, parent);
  node.control.setAttribute("aria-label", [
    name, settings, node.status.textContent, node.last.textContent, hasParent ? "Parent " + parent : parent,
  ].filter(Boolean).join(", "));
}

function renderTeam(agent) {
  const rows = state.model?.rows ?? [];
  const active = document.activeElement;
  elements.overview.setAttribute("aria-pressed", String(!agent && !state.desk));
  text(elements["agent-count"], state.view ? rows.length.toLocaleString() : "");
  text(elements["team-empty"], state.view ? "No agent desks at this position." : "Loading recorded agents…");
  elements["team-empty"].hidden = rows.length > 0;
  let collapsedDepth = Infinity;
  const visible = [];
  const counts = new Map();
  for (const row of rows) {
    const status = row.agent.status;
    counts.set(status, (counts.get(status) ?? 0) + 1);
    if (row.depth > collapsedDepth) continue;
    visible.push(row);
    collapsedDepth = state.collapsed.has(row.agent.id) ? row.depth : Infinity;
  }
  const badges = [];
  for (const status of ["started", "stopped", "completed", "interrupted", "end_not_observed"]) {
    const count = counts.get(status);
    if (!count) continue;
    const badge = element("li", count.toLocaleString() + " " + (statusLabels.get(status) ?? "Unknown"), "team-status");
    badge.dataset.state = status;
    badges.push(badge);
  }
  elements["team-statuses"].replaceChildren(...badges);
  reconcile(elements.team, visible, teamNodes, (row) => row.agent.id, createAgent, updateAgent);
  if ((active?.dataset.agent || active?.dataset.collapse) && document.activeElement !== active) {
    (active.isConnected ? active : elements.overview).focus({ preventScroll: true });
  }

  const issues = state.model?.issues ?? [];
  elements["replay-issues"].hidden = !issues.length;
  text(elements["issue-summary"], "Recording notes (" + issues.length.toLocaleString() + ")");
  const notes = document.createDocumentFragment();
  for (const issue of issues) {
    const range = issue.from === issue.through ? issue.from : issue.from + "–" + issue.through;
    const kind = issue.kind.replace(/observation(s)?/gi, "recorded event$1");
    notes.append(element("li", kind + " · Event " + range + (issue.agent ? " · " + agentName(issue.agent) : "")));
  }
  elements["issue-list"].replaceChildren(notes);
}

function renderContext(agent) {
  const session = state.view?.session;
  const hasView = Boolean(session);
  elements["session-meta"].hidden = !hasView || Boolean(agent);
  elements["agent-meta"].hidden = !agent;
  elements.assignment.hidden = !hasView;
  elements.technical.hidden = !hasView;
  text(elements["session-id"], session?.id || "");
  elements["agent-id-label"].hidden = !agent;
  elements["agent-id"].hidden = !agent;
  text(elements["agent-id"], agent?.id || "");

  text(elements.client, clientName(session?.client));
  text(elements.started, formatTime(session?.startedAt));
  text(elements["last-activity"], formatTime(session?.lastActivity));
  const latest = agent ? state.model.latest.get(agent.id) : null;
  text(elements["agent-parent"], agent ? parentName(agent) : "");
  text(elements["agent-latest"], latest ? latestAction(latest) :
    state.view?.activityTruncated ? "No direct activity in this view" : "No direct activity observed");
  text(elements["agent-time"], formatTime(latest?.at));

  const incoming = agent ? state.model.assignment.get(agent.id) : state.model?.prompt;
  text(elements["assignment-heading"], agent ? "Recorded assignment" : "Latest recorded request");
  text(elements["assignment-text"], incoming?.text || (transport.native
    ? "Assignment and request text are excluded by metadata mode." : noAssignment));
  elements.assignment.dataset.excerpt = String(Boolean(incoming?.text));
  elements["assignment-source"].hidden = !incoming;
  const source = incoming?.kind === "prompt" ? "User" : incoming ? transferLabel(incoming) + (incoming.actor ? " from " + actorName(incoming) : " · actor not recorded") : "";
  text(elements["assignment-source"], incoming ? source + " · " + formatTime(incoming.at) : "");
  const handoff = agent ? state.model.handoff.get(agent.id) : null;
  elements.handoff.hidden = !handoff;
  elements.handoff.dataset.excerpt = String(Boolean(handoff?.text));
  text(elements["handoff-text"], handoff ? handoff.text || "No handoff text was recorded here." : "");
  const handoffSource = handoff ? transferLabel(handoff) + (handoff.actor ? " from " + actorName(handoff) : " · actor not recorded") : "";
  text(elements["handoff-source"], handoff ? handoffSource + " · " + formatTime(handoff.at) : "");
  renderDispatches(agent);
}

function renderDialogue(message) {
  const model = state.model;
  const agent = model?.agents.get(state.agent);
  const recipient = message ? model.agents.get(message.target) : undefined;
  const avatar = recipient ?? agent;
  const avatarKey = avatar?.id ?? "";
  const sprite = elements["context-avatar"];
  if (sprite.dataset.avatarAgent !== avatarKey) {
    sprite.dataset.avatarAgent = avatarKey;
    sprite.replaceChildren(avatar ? agentSprite(avatar.role, model.ordinal.get(avatar.id)) :
      elements["session-desk"].querySelector("svg").cloneNode(true));
  }
  const session = state.view?.session ?? state.session;
  const subject = recipient ?? agent;
  const overview = !state.desk && !agent && !isTransfer(model?.events.get(state.observation));
  const heading = elements["context-title"];
  const usesSessionTitle = overview || (!subject && !state.desk);
  if (usesSessionTitle && session) heading.dataset.sessionTitle = session.id;
  else delete heading.dataset.sessionTitle;
  text(heading, usesSessionTitle ? sessionHeadingText(session) : subject ? agentName(subject.id) : "Coordinator / session");
  const settings = overview ? "" : agentSettingsLabel(subject);
  text(elements["context-settings"], settings);
  elements["context-settings"].hidden = !settings;
  const excerpt = message?.text?.trim();
  const observed = subject ? model.latest.get(subject.id) : null;
  const activity = observed?.kind === "tool" ? toolActivity(observed) :
    subject ? observedAction(subject) : "";
  elements["context-observed"].hidden = !excerpt || !activity;
  text(elements["context-observed"], excerpt && activity ? "Last activity · " + activity : "");
  const fromSession = isSessionTransfer(message);
  const labels = [
    ["context-incoming-label", message ? (fromSession ? "Session" : actorName(message)) + " → " + transferTarget(message) : ""],
    ["context-message-kind", message ? message.kind === "handoff" ? "Handoff" : "Assignment" : ""],
    ["context-message-sender", fromSession ? "Actor not recorded" : ""],
    ["context-message-time", message ? formatEventTime(message.at, state.view.session.lastActivity) : ""],
  ];
  for (const [id, label] of labels) {
    elements[id].hidden = !label;
    text(elements[id], label);
  }
  elements["context-message-kind"].dataset.kind = message?.kind ?? "";
  elements["context-message-time"].dateTime = message?.at ?? "";
  const paragraph = elements["context-incoming-text"];
  const key = message?.sequence ?? "";
  if (paragraph.dataset.event !== key) {
    paragraph.dataset.event = key;
    paragraph.removeAttribute("data-expanded");
    elements["context-more"].setAttribute("aria-expanded", "false");
    text(elements["context-more"], "Read full message");
  }
  text(paragraph, excerpt || (activity ? "Last activity · " + activity :
    message ? "" : model ? "Choose a desk to review its activity." : "Loading recorded messages…"));
  paragraph.hidden = !paragraph.textContent;
  for (const [control, endpoint, label] of [
    ["context-recipient", message?.target, "Show recipient"],
    ["context-sender", message?.actor, "Show sender"],
  ]) {
    const jump = elements[control];
    const index = model?.officeIndex.get(endpoint);
    jump.hidden = index === undefined || officeSeats.has(endpoint);
    jump.dataset.endpoint = jump.hidden ? "" : endpoint;
    text(jump, jump.hidden ? "" : label + " · page " + (Math.floor(index / seatPositions.length) + 1));
  }
  updateMessageDisclosure();
}

function updateMessageDisclosure() {
  const paragraph = elements["context-incoming-text"];
  elements["context-more"].hidden = !paragraph.hasAttribute("data-expanded") &&
    paragraph.scrollHeight <= paragraph.clientHeight + 1;
}

function makeSVG(tag, attributes) {
  const node = document.createElementNS("http://www.w3.org/2000/svg", tag);
  for (const [name, value] of Object.entries(attributes)) node.setAttribute(name, value);
  return node;
}

// Every recorded role has a distinct silhouette, accessory, or tool at desk scale.
const characterDesigns = new Map(Object.entries(officeDesign.roles));
const coordinatorDesk = elements["session-desk"];
const coordinatorSprite = coordinatorDesk.querySelector(".desk-avatar");
coordinatorSprite.setAttribute("viewBox", "0 0 " + officeDesign.coordinatorSize.join(" "));
coordinatorSprite.append(...officeDesign.coordinator.map(([fill, d]) => makeSVG("path", { fill, d })));
coordinatorDesk.style.setProperty("--desk-left", officeDesign.coordinatorLocation[0] / 10 + "%");
coordinatorDesk.style.setProperty("--desk-top", officeDesign.coordinatorLocation[1] / 10 + "%");
coordinatorDesk.style.setProperty("--compact-desk-top", officeDesign.compactCoordinatorLocation[1] / 10 + "%");

function agentSprite(role, ordinal) {
  const { colors: [coat, trim], paths: accessories } = characterDesigns.get(role);
  const sprite = makeSVG("svg", {
    viewBox: "0 0 " + officeDesign.characterSize.join(" "), "aria-hidden": "true", "shape-rendering": "crispEdges",
    class: "pixel-agent", "data-character": role,
  });
  const skin = officeDesign.skinTones[(ordinal - 1) % officeDesign.skinTones.length];
  const fills = { coat, trim, skin };
  const paths = [...officeDesign.base.map(([fill, d]) => [fills[fill] ?? fill, d]), ...accessories];
  sprite.append(...paths.map(([fill, d]) => makeSVG("path", { fill, d })));
  return sprite;
}

function createSeat(id) {
  const control = button("office-station agent-desk");
  control.dataset.officeAgent = id;
  control.addEventListener("click", () => selectAgent(id));
  const portrait = element("span", undefined, "seat-portrait");
  const badge = element("span", undefined, "seat-activity");
  badge.setAttribute("aria-hidden", "true");
  badge.hidden = true;
  portrait.append(badge);
  const tag = element("span", undefined, "station-tag");
  const roleLabel = element("strong", undefined, "seat-role");
  const shortRole = element("strong", undefined, "seat-role-compact");
  shortRole.setAttribute("aria-hidden", "true");
  const settings = element("span", undefined, "seat-settings");
  const status = element("span", undefined, "seat-status");
  const message = element("span", undefined, "seat-message");
  tag.append(roleLabel, shortRole, settings, status, message);
  control.append(portrait, tag);
  return { root: control, portrait, badge, roleLabel, shortRole, settings, status, message, role: null };
}

function actionSprite(name, className = "activity-icon") {
  const sprite = makeSVG("svg", {
    viewBox: "0 0 " + officeDesign.actionSize.join(" "), class: className,
    "aria-hidden": "true", focusable: "false", "shape-rendering": "crispEdges",
  });
  sprite.append(...officeDesign.actions[name].map(([fill, d]) => makeSVG("path", { fill, d })));
  return sprite;
}

function updateSeatActivity(badge, { actionIcon, actionPhase }) {
  const validPhase = ["working", "result", "failure", "sent"].includes(actionPhase);
  const visible = validPhase && Object.hasOwn(officeDesign.actions ?? {}, actionIcon);
  badge.hidden = !visible;
  if (!visible) {
    if (badge.dataset.action) {
      delete badge.dataset.action;
      delete badge.dataset.phase;
      badge.replaceChildren();
    }
    return;
  }
  if (badge.dataset.action === actionIcon && badge.dataset.phase === actionPhase) return;
  badge.dataset.action = actionIcon;
  badge.dataset.phase = actionPhase;
  const glyph = actionSprite(actionIcon);
  badge.replaceChildren(glyph);
  if (actionPhase === "result" || actionPhase === "failure") {
    badge.append(actionSprite(actionPhase, "activity-icon activity-outcome"));
  }
}

function updateSeat(node, { agent, position }) {
  const { root } = node;
  const role = agent.role ?? "";
  if (node.role !== role) {
    node.sprite?.remove();
    node.sprite = agentSprite(role, state.model.ordinal.get(agent.id));
    node.portrait.prepend(node.sprite);
    node.role = role;
  }
  root.style.left = position[0] / 10 + "%";
  root.style.top = position[1] / 10 + "%";
  root.dataset.state = agent.status;
  const name = agentName(agent.id);
  const status = agentStatus(agent);
  const action = observedAction(agent);
  updateSeatActivity(node.badge, agent);
  root.dataset.lastKind = state.model.latest.get(agent.id)?.kind ?? "";
  text(node.roleLabel, name);
  root.toggleAttribute("data-compact-role", role === "context_explorer");
  text(node.shortRole, role === "context_explorer" ? name.replace("Context Explorer", "Explorer") : "");
  const settings = agentSettingsLabel(agent, true);
  text(node.settings, settings);
  node.settings.hidden = !settings;
  text(node.status, action);
  const incoming = state.model.sessionMessages.get(agent.id);
  const excerpt = compactExcerpt(incoming?.text, 45);
  root.toggleAttribute("data-message", Boolean(excerpt));
  root.dataset.messageKind = incoming?.kind ?? "";
  text(node.message, excerpt);
  const fullSettings = agentSettingsLabel(agent);
  root.title = name + (fullSettings ? " · " + fullSettings : "") + " · Last observed: " + action + " · Lifecycle: " + status +
    (excerpt ? " · Session " + (incoming.kind === "handoff" ? "handoff: " : "assignment: ") + excerpt : "");
  root.setAttribute("aria-label", root.title);
  root.setAttribute("aria-pressed", String(agent.id === state.agent));
}

function locateOfficeEndpoint() {
  const item = state.model?.events.get(state.observation);
  if (!item) return;
  const nearby = [item.target, item.actor].map((id) => state.model.officeIndex.get(id))
    .filter((index) => index !== undefined).map((index) => Math.floor(index / seatPositions.length));
  if (nearby.length && !nearby.includes(state.officePage)) state.officePage = nearby[0];
}

function renderOffice() {
  const model = state.model;
  const roster = model?.officeRoster ?? [];
  const pageSize = seatPositions.length;
  const lastPage = Math.max(0, Math.ceil(roster.length / pageSize) - 1);
  if (model) state.officePage = Math.min(state.officePage, lastPage);
  const start = state.officePage * pageSize;
  const seats = roster.slice(start, start + pageSize).map((agent, index) => ({ agent, position: seatPositions[index] }));
  const focused = document.activeElement;
  reconcile(elements["office-seats"], seats, officeSeats, ({ agent }) => agent.id, createSeat, updateSeat);
  if (focused?.dataset.officeAgent && document.activeElement !== focused) {
    (focused.isConnected ? focused : elements["session-desk"]).focus({ preventScroll: true });
  }
  elements["session-desk"].setAttribute("aria-pressed", String(state.desk));
  elements["office-pagination"].hidden = lastPage === 0;
  elements["office-previous"].disabled = state.officePage === 0;
  elements["office-next"].disabled = state.officePage >= lastPage;
  text(elements["office-page"], (state.officePage + 1) + " / " + (lastPage + 1));
  text(elements["game-agents"], model ? roster.length.toLocaleString() : "—");
  text(elements["game-finished"], model ? model.finished.toLocaleString() : "—");
  text(elements["game-handoffs"], model ? model.handoffs.toLocaleString() : "—");
  const truncated = Boolean(state.view?.activityTruncated);
  text(elements["game-handoff-label"], truncated ? "Handoffs shown" : "Handoffs");
  elements["office-stats"].setAttribute("aria-label", truncated ? "Recorded session totals and handoffs shown" : "Recorded session totals");
  elements["activity-window"].hidden = !truncated;
  text(elements["activity-window"], truncated ? "Older activity is outside this view. Use Replay to load an earlier position." : "");
  const reported = state.view?.recordedTokens;
  const hasTokens = typeof reported === "string" && /^\d+$/.test(reported);
  elements["recorded-token-stat"].hidden = !hasTokens;
  text(elements["game-tokens"], hasTokens ? BigInt(reported).toLocaleString() : "");
  const request = compactExcerpt(model?.prompt?.text, 125);
  elements["view-request"].hidden = !request;
  elements["board-request-row"].hidden = !request;
  text(elements["board-request"], request);
  const latestEvent = state.view?.activity.at(-1);
  const visibleEvent = model?.events.get(latestEvent?.sequence);
  text(elements["board-position"], visibleEvent ? activityDescription(visibleEvent) :
    latestEvent ? eventInfo(latestEvent)[0] : model ? (truncated ? "No activity in this view" : "No recorded activity yet") : "Loading recorded activity");
  elements["board-time"].hidden = !latestEvent?.at;
  elements["board-time"].dateTime = latestEvent?.at ?? "";
  text(elements["board-time"], latestEvent?.at ? formatEventTime(latestEvent.at, state.view.session.lastActivity) : "");

  const selected = model?.events.get(state.observation);
  const assigned = state.agent ? model?.sessionMessages.get(state.agent) :
    state.desk ? model?.sessionTransfers.findLast((item) => officeSeats.has(item.target)) : undefined;
  const message = isTransfer(selected) ? selected : assigned;
  elements["session-desk"].toggleAttribute("data-endpoint", isSessionTransfer(message));
  for (const [id, node] of officeSeats) {
    node.root.toggleAttribute("data-endpoint", message?.actor === id || message?.target === id);
  }
  renderDialogue(message);
  let caption = !model ? "Loading recorded desks…" : roster.length ? "" : "No desks to show at this position.";
  if (selected) {
    if (isTransfer(selected)) {
      const source = selected.actor ? actorName(selected) + " → " : "";
      caption = transferLabel(selected) + " #" + selected.sequence + " · " + source + transferTarget(selected);
      if ([selected.actor, selected.target].some((id) => model.agents.has(id) && !officeSeats.has(id))) {
        caption += " · Endpoint on another desk page";
      }
    } else {
      caption = recordedEventDescription(selected);
    }
  }
  text(elements["office-caption"], caption);
  elements["office-caption"].hidden = !caption;
}

function changeOfficePage(direction) {
  state.officePage += direction;
  renderOffice();
  const control = direction > 0 ? elements["office-next"] : elements["office-previous"];
  if (control.disabled) elements["office-seats"].firstElementChild?.focus({ preventScroll: true });
}

function createDispatch(sequence) {
  const root = element("li");
  const control = button("dispatch-row");
  control.dataset.officeObservation = sequence;
  control.onclick = () => openObservation(sequence, "desk");
  const mark = element("span", undefined, "dispatch-mark");
  mark.setAttribute("aria-hidden", "true");
  const copy = element("span", undefined, "dispatch-copy");
  const label = element("strong");
  const target = element("span");
  copy.append(label, target);
  const time = element("time");
  control.append(mark, copy, time);
  root.append(control);
  return { root, control, mark, label, target, time };
}

function transferScope(agent = state.model?.agents.get(state.agent)) {
  if (agent) return state.model.agentTransfers.get(agent.id) ?? [];
  return state.desk ? state.model?.sessionTransfers ?? [] : [];
}

function updateDispatch(node, item, agent) {
  node.control.dataset.kind = item.kind;
  text(node.mark, item.kind === "dispatch" ? "↗" : "→");
  const direction = item.actor === agent?.id && item.target === agent?.id ? "Self-directed" :
    item.actor === agent?.id ? "Outgoing" : "Incoming";
  const label = agent && item.actor ? direction + " " + item.kind : transferLabel(item);
  text(node.label, label + " #" + item.sequence);
  text(node.target, (agent || item.actor ? actorName(item) + " → " : "") + transferTarget(item));
  text(node.time, formatEventTime(item.at, state.view.session.lastActivity));
  node.time.dateTime = item.at;
  node.time.title = formatTime(item.at);
}

function renderDispatches(agent = state.model?.agents.get(state.agent)) {
  const all = transferScope(agent);
  const lastPage = Math.max(0, Math.ceil(all.length / dispatchPageSize) - 1);
  const expanded = state.observationOrigin === "desk" ? all.findIndex((item) => item.sequence === state.observation) : -1;
  if (expanded >= 0) state.dispatchOffset = Math.floor((all.length - expanded - 1) / dispatchPageSize);
  state.dispatchOffset = Math.min(state.dispatchOffset, lastPage);
  const end = all.length - state.dispatchOffset * dispatchPageSize;
  const items = all.slice(Math.max(0, end - dispatchPageSize), end).reverse();
  elements["transfer-history"].hidden = (!state.desk && !agent) || !state.view;
  const historyItemSelected = state.observationOrigin === "desk" && expanded >= 0;
  if (historyItemSelected) elements["transfer-history"].open = true;
  elements["session-dispatches"].hidden = elements["transfer-history"].hidden;
  text(elements["dispatch-heading"], agent ? "Recorded dispatches & handoffs" : "Session dispatches & handoffs");
  const scope = state.view?.activityTruncated ? "in this view." : "at this position.";
  text(elements["dispatch-empty"], agent ? "No dispatches or handoffs involving this agent " + scope :
    "No session-level dispatches or handoffs " + scope);
  elements["dispatch-list"].setAttribute("aria-label", agent ? "Agent dispatches and handoffs, newest first" :
    "Session-level dispatches and handoffs, newest first");
  elements["dispatch-empty"].hidden = all.length !== 0;
  elements["dispatch-order"].hidden = !all.length;
  elements["dispatch-pagination"].hidden = lastPage === 0;
  elements["dispatch-newer"].disabled = state.dispatchOffset === 0;
  elements["dispatch-older"].disabled = state.dispatchOffset >= lastPage;
  text(elements["dispatch-page"], (state.dispatchOffset + 1) + " / " + (lastPage + 1));
  const focused = document.activeElement;
  const focusKey = focused?.dataset.officeObservation;
  reconcile(elements["dispatch-list"], items, dispatchNodes, (item) => item.sequence, createDispatch,
    (node, item) => updateDispatch(node, item, agent));
  if (focusKey && document.activeElement !== focused) {
    (focused.isConnected ? focused : elements["context-title"]).focus({ preventScroll: true });
  }
}

function changeDispatchPage(direction) {
  state.dispatchOffset += direction;
  if (state.observationOrigin === "desk") {
    state.observation = null;
    state.traceReturn = null;
  }
  renderDispatches();
  renderObservationSelection();
  const control = direction > 0 ? elements["dispatch-older"] : elements["dispatch-newer"];
  if (control.disabled) elements["dispatch-list"].querySelector("button")?.focus();
}

function focusTraceSelection() {
  const control = state.observationOrigin === "desk" ? dispatchNodes.get(state.observation)?.control :
    state.panel === "map" ? mapPins.get(state.observation) : activityNodes.get(state.observation)?.control;
  (control ?? elements["context-title"]).focus();
}

function followTransferEndpoint(destination) {
  const item = state.model?.events.get(state.observation);
  if (!isTransfer(item)) return;
  const desk = destination === "session";
  const agent = desk ? null : destination === "sender" ? item.actor : item.target;
  if (desk ? !isSessionTransfer(item) : !state.model.agents.has(agent)) return;

  if (state.agent !== agent || state.desk !== desk || state.observationOrigin !== "desk") {
    state.traceReturn ??= {
      agent: state.agent, desk: state.desk, officePage: state.officePage, panel: state.panel,
      mapEnd: state.mapEnd, observation: state.observation, observationOrigin: state.observationOrigin,
    };
    state.agent = agent;
    state.desk = desk;
    if (agent) state.officePage = Math.floor(state.model.officeIndex.get(agent) / seatPositions.length);
    state.observationOrigin = "desk";
    state.dispatchOffset = 0;
    showTeam(false);
    renderWorkspace();
  }
  focusTraceSelection();
}

function returnToTransfer() {
  const origin = state.traceReturn;
  if (!origin || !state.model?.events.has(origin.observation)) return;
  Object.assign(state, origin);
  state.traceReturn = null;
  renderWorkspace();
  focusTraceSelection();
}

function adjacentTransfer(indexChange) {
  const items = transferScope();
  const index = items.findIndex((item) => item.sequence === state.observation);
  return index >= 0 ? items[index + indexChange] : undefined;
}

function stepTransfer(indexChange) {
  const next = adjacentTransfer(indexChange);
  if (!next) return;
  state.observation = next.sequence;
  state.observationOrigin = "desk";
  locateOfficeEndpoint();
  renderWorkspace();
  focusTraceSelection();
}

function renderTransferNavigation(item) {
  const transfer = isTransfer(item);
  elements["trace-navigation"].hidden = !transfer;
  const canOpenSender = transfer && state.model.agents.has(item.actor);
  const canOpenRecipient = transfer && state.model.agents.has(item.target);
  elements["trace-sender"].hidden = !canOpenSender;
  elements["trace-recipient"].hidden = !canOpenRecipient;
  elements["trace-session"].hidden = !isSessionTransfer(item);
  text(elements["trace-sender"], canOpenSender ? (officeSeats.has(item.actor) ? "Sender desk · " : "Show sender on another page · ") + agentName(item.actor) : "");
  text(elements["trace-recipient"], canOpenRecipient ? (officeSeats.has(item.target) ? "Recipient desk · " : "Show recipient on another page · ") + agentName(item.target) : "");
  const earlier = transfer && adjacentTransfer(-1);
  const later = transfer && adjacentTransfer(1);
  elements["trace-earlier"].hidden = !earlier;
  elements["trace-later"].hidden = !later;
  text(elements["trace-earlier"], earlier ? "Earlier #" + earlier.sequence : "");
  text(elements["trace-later"], later ? "Later #" + later.sequence : "");
  elements["trace-return"].hidden = !transfer || !state.traceReturn;
  elements["trace-endpoints"].hidden = !canOpenSender && !canOpenRecipient && !isSessionTransfer(item);
  elements["trace-steps"].hidden = !earlier && !later && !state.traceReturn;
  elements["trace-navigation"].hidden = elements["trace-endpoints"].hidden && elements["trace-steps"].hidden;
}

function createObservation(sequence) {
  const root = element("li", undefined, "activity-item");
  const control = button("observation");
  control.dataset.observation = sequence;
  control.setAttribute("aria-expanded", "false");
  const icon = element("span", "", "event-icon");
  icon.setAttribute("aria-hidden", "true");
  const copy = element("span", undefined, "event-copy");
  const line = element("span", undefined, "event-line");
  const actor = element("strong");
  const action = element("span");
  const target = element("strong");
  line.append(actor, action, target);
  const context = element("span", "", "event-context");
  copy.append(line, context);
  const time = element("time");
  const chevron = element("span", "", "event-chevron");
  chevron.setAttribute("aria-hidden", "true");
  control.append(icon, copy, time, chevron);
  control.addEventListener("click", () => {
    openObservation(sequence, "activity");
  });
  root.append(control);
  return { root, control, icon, actor, action, target, context, time };
}

function updateObservation(node, item) {
  const [label, verb, icon, tone] = eventInfo(item);
  const target = item.target ? transferTarget(item) : "";
  node.control.dataset.tone = tone || "";
  text(node.icon, icon);
  const sessionTransfer = isSessionTransfer(item);
  text(node.actor, sessionTransfer ? transferLabel(item) : actorName(item));
  text(node.action, sessionTransfer ? (target ? " to " : "") : " " + verb + (target ? " " : ""));
  text(node.target, target);
  const context = [];
  if ((item.kind === "handoff" || item.kind === "dispatch") && !item.target) context.push("Target not recorded");
  if (state.model.agents.has(item.parent)) context.push("Parent · " + agentName(item.parent));
  if (item.text) context.push("Excerpt available");
  node.context.hidden = !context.length;
  text(node.context, context.join(" · "));
  text(node.time, formatEventTime(item.at, state.view.session.lastActivity));
  node.time.dateTime = item.at;
  node.time.title = formatTime(item.at);
  node.control.title = label;
}

function fillMetadata(parent, entries) {
  const nodes = [];
  for (const [label, value] of entries) {
    if (value) nodes.push(element("dt", label), element("dd", value));
  }
  parent.replaceChildren(...nodes);
}

function openObservation(sequence, origin) {
  state.observation = state.observation === sequence && origin === state.observationOrigin ? null : sequence;
  state.observationOrigin = origin;
  state.traceReturn = null;
  if (origin === "desk" && state.observation) elements["transfer-history"].open = true;
  locateOfficeEndpoint();
  renderObservationSelection();
}

function openRecordedRequest() {
  const request = state.model?.prompt;
  if (!request?.text?.trim()) return;
  const opening = state.observation !== request.sequence || state.observationOrigin !== "request";
  state.observation = opening ? request.sequence : null;
  state.observationOrigin = "request";
  state.traceReturn = null;
  renderObservationSelection();
  (opening ? elements["inspect-excerpt-label"] : elements["view-request"]).focus();
}

function renderObservationSelection() {
  const requestInspector = elements["request-inspector"];
  const requestHadFocus = requestInspector.contains(document.activeElement);
  renderOffice();
  const item = state.model?.events.get(state.observation);
  const activityControl = state.panel === "map" ? mapPins.get(item?.sequence) : activityNodes.get(item?.sequence)?.control;
  const deskControl = dispatchNodes.get(item?.sequence)?.control;
  const requestOpen = state.observationOrigin === "request" && item?.kind === "prompt" && Boolean(item.text?.trim());
  const expanded = requestOpen ? elements["view-request"] :
    state.observationOrigin === "desk" ? deskControl : state.observationOrigin === "activity" ? activityControl : null;
  requestInspector.hidden = !requestOpen;
  const controls = [elements["view-request"], ...mapPins.values(), ...Array.from(activityNodes.values(), (node) => node.control),
    ...Array.from(dispatchNodes.values(), (node) => node.control)];
  for (const control of controls) {
    control.setAttribute("aria-expanded", String(control === expanded));
    if (control === expanded) control.setAttribute("aria-controls", "inspector");
    else control.removeAttribute("aria-controls");
  }
  const inspector = elements.inspector;
  inspector.hidden = !expanded;
  if (requestHadFocus && !requestOpen && !expanded) {
    (elements["view-request"].hidden ? elements["replay-toggle"] : elements["view-request"]).focus({ preventScroll: true });
  }
  renderTransferNavigation(expanded ? item : null);
  if (!expanded) {
    if (inspector.parentElement !== elements["activity-body"]) elements["activity-body"].append(inspector);
    fillMetadata(elements["inspect-values"], []);
    fillMetadata(elements["inspect-ids"], []);
    text(elements["inspect-text"], "");
    return;
  }
  const parent = requestOpen ? requestInspector :
    state.panel === "map" && expanded === activityControl ? elements["activity-body"] : expanded.closest("li");
  if (inspector.parentElement !== parent) {
    elements["inspect-technical"].open = false;
    parent.append(inspector);
  }
  fillMetadata(elements["inspect-values"], [
    ["Event", isTransfer(item) ? transferLabel(item) : eventInfo(item)[0]], ["Event number", "#" + item.sequence],
    ["Time", formatTime(item.at)], ["Actor", actorName(item)],
    ["Parent", state.model.agents.has(item.parent) && agentName(item.parent)],
    ["Target", isTransfer(item) ? transferTarget(item) : state.model.agents.has(item.target) && agentName(item.target)],
    ["Tool", toolLabels.get(item.tool)], ["Tool phase", item.toolPhase],
  ]);
  elements["inspect-text"].hidden = !item.text;
  elements["inspect-excerpt-label"].hidden = !item.text;
  elements["inspect-missing"].hidden = Boolean(item.text);
  text(elements["inspect-text"], item.text || "");
  fillMetadata(elements["inspect-ids"], [
    ["Position", item.sequence], ["Actor ID", state.model.agents.has(item.actor) && item.actor],
    ["Parent ID", state.model.agents.has(item.parent) && item.parent], ["Target ID", state.model.agents.has(item.target) && item.target],
    ["Role field", item.role], ["Kind field", item.kind],
  ]);
}

function renderActivity(agent) {
  const rows = agent ? state.model.related.get(agent.id) ?? [] : state.model?.activity ?? [];
  const active = document.activeElement;
  const focusKey = active?.dataset.observation;
  const list = elements["activity-list"];
  const preserve = rows.findIndex((item) => item.sequence === state.observation || item.sequence === focusKey);
  const limit = Math.max(state.activityLimit, rows.length - (preserve < 0 ? rows.length : preserve));
  const mapView = state.panel === "map";
  elements["activity-filter"].hidden = !agent;
  text(elements["activity-filter"], agent ? (mapView ? "Highlighted · " : "Activity involving ") + agentName(agent.id) : "");
  const count = mapView ? state.model?.activity.length : rows.length;
  const truncated = Boolean(state.view?.activityTruncated);
  text(elements["activity-count"], state.view ? count.toLocaleString() + (truncated ? " in view" : "") : "");
  elements["activity-order"].hidden = mapView || !rows.length;
  elements["activity-empty"].hidden = count > 0;
  text(elements["activity-empty"], state.view ? (truncated ? "No activity in this view." : "No activity at this position.") : "Loading recorded activity…");
  elements.older.hidden = mapView || rows.length <= limit;
  list.hidden = mapView;
  reconcile(list, mapView ? [] : rows.slice(-limit).reverse(), activityNodes, (item) => item.sequence, createObservation, updateObservation);
  if (focusKey && document.activeElement !== active && active.isConnected) active.focus({ preventScroll: true });
}

function eventLane(item) {
  if (item.kind === "prompt") return userLane;
  if (state.model.agents.has(item.actor)) return item.actor;
  return isSessionTransfer(item) || actorName(item) === "Session" ? sessionLane : unknownLane;
}

function mapWindow() {
  const history = state.model?.activity ?? [];
  const anchor = state.mapEnd ? history.findIndex((item) => item.sequence === state.mapEnd) : -1;
  const end = anchor < 0 ? history.length : anchor + 1;
  const start = Math.max(0, end - mapSize);
  return { history, start, end, items: history.slice(start, end) };
}

function shiftMap(direction) {
  const { history, start, end } = mapWindow();
  if (direction < 0 && start === 0 || direction > 0 && end === history.length) return;
  const next = Math.min(history.length, Math.max(mapSize, end + direction * mapSize));
  state.mapEnd = next >= history.length ? null : history[next - 1].sequence;
  renderAgentTimeline(state.model?.agents.get(state.agent), true);
  renderObservationSelection();
  const origin = direction < 0 ? elements["map-older"] : elements["map-newer"];
  if (origin.disabled) (direction < 0 ? elements["map-newer"] : elements["map-older"]).focus();
}

function selectMapObservation(item, end) {
  const current = state.observationOrigin === "activity" ? state.observation : null;
  state.observation = current === item.sequence ? null : item.sequence;
  state.observationOrigin = "activity";
  state.traceReturn = null;
  locateOfficeEndpoint();
  if (state.observation) {
    state.mapEnd = end;
    if (state.agent && ![item.actor, item.parent, item.target].includes(state.agent)) state.agent = null;
  }
  renderWorkspace();
}

function renderAgentTimeline(agent, alignNewest = false) {
  const table = elements["map-table"];
  const viewport = elements["map-scroll"];
  const active = document.activeElement;
  const focusKey = active?.dataset.mapObservation;
  const focusLane = active?.dataset.mapAgent;
  const oldScroll = viewport.scrollLeft;
  const visible = state.panel === "map";
  const { history, items, start, end } = visible ? mapWindow() : {};
  elements["agent-timeline"].hidden = !items?.length;
  elements["show-agent-timeline"].setAttribute("aria-pressed", String(visible));
  elements["show-activity-list"].setAttribute("aria-pressed", String(!visible));
  mapPins.clear();
  if (!items?.length) {
    table.replaceChildren();
    return;
  }

  text(elements["map-caption"], "Recorded events · #" + items[0].sequence + "–" + items.at(-1).sequence);
  elements["map-older"].disabled = start === 0;
  elements["map-newer"].disabled = end >= history.length;

  const header = element("thead");
  const headings = element("tr");
  const actorColumn = element("th", "Actor", "map-lane");
  actorColumn.scope = "col";
  headings.append(actorColumn);
  for (const item of items) {
    const step = element("th", "#" + item.sequence);
    step.scope = "col";
    step.title = formatTime(item.at);
    headings.append(step);
  }
  header.append(headings);

  const lanes = new Set(items.map(eventLane));
  const order = [sessionLane, userLane, ...state.model.rows.map(({ agent }) => agent.id)];
  const sorted = new Set([...order.filter((id) => lanes.has(id)), ...lanes]);
  const body = element("tbody");
  let restore;
  for (const id of sorted) {
    const lane = element("tr");
    lane.toggleAttribute("data-selected", id === agent?.id);
    const name = id === sessionLane ? "Session" : id === userLane ? "User" : id === unknownLane ? "Actor not recorded" : agentName(id);
    const label = element("th", undefined, "map-lane");
    label.scope = "row";
    if (state.model.agents.has(id)) {
      const control = button("map-lane-button");
      text(control, name);
      control.title = name + " · " + agentStatus(state.model.agents.get(id));
      control.dataset.mapAgent = id;
      control.setAttribute("aria-pressed", String(id === state.agent));
      control.addEventListener("click", () => selectAgent(state.agent === id ? null : id, false));
      label.append(control);
      if (id === focusLane) restore = control;
    } else {
      text(label, name);
    }
    lane.append(label);
    for (const item of items) {
      const point = element("td", undefined, "map-point");
      if (eventLane(item) === id) {
        const [, , icon, tone] = eventInfo(item);
        const control = button("map-marker");
        control.dataset.mapObservation = item.sequence;
        control.dataset.tone = tone || "";
        const description = recordedEventDescription(item) + " · " + formatTime(item.at);
        control.title = description;
        control.setAttribute("aria-label", description);
        text(control, icon);
        control.addEventListener("click", () => selectMapObservation(item, items.at(-1).sequence));
        point.append(control);
        mapPins.set(item.sequence, control);
        if (item.sequence === focusKey) restore = control;
      }
      lane.append(point);
    }
    body.append(lane);
  }
  table.replaceChildren(header, body);
  viewport.scrollLeft = alignNewest ? viewport.scrollWidth : oldScroll;
  restore?.focus({ preventScroll: true });
}

function selectPanel(panel) {
  if (state.panel === panel) return;
  state.panel = panel;
  if (panel === "map") {
    const items = state.model?.activity ?? [];
    const selected = items.findIndex((item) => item.sequence === state.observation);
    state.mapEnd = selected >= 0 && selected < items.length - mapSize ? state.observation : null;
  }
  renderWorkspace();
  if (panel === "map") elements["map-scroll"].scrollLeft = elements["map-scroll"].scrollWidth;
}

function renderCoordinatorPlan() {
  const { view, cursor } = state;
  const authorized = !transport.native || officeStatus?.planTitlesAuthorized === true;
  window.agentCrewPlan.render(authorized ? view?.plan : undefined, {
    visible: Boolean(view), identity: view?.session.id ?? "", replay: cursor !== null,
  });
}

function renderWorkspace(preserveScroll = false) {
  const list = elements["activity-list"];
  // Preserve the first visible row when newer activity is prepended above a scrolled timeline.
  const anchor = preserveScroll && window.scrollY > 0 && list.getBoundingClientRect().top < 0
    ? [...list.children].find((row) => row.getBoundingClientRect().bottom > 0)
    : null;
  const anchorTop = anchor?.getBoundingClientRect().top;
  const agent = state.model?.agents.get(state.agent);
  renderCoordinatorPlan();
  renderTeam(agent);
  renderContext(agent);
  renderActivity(agent);
  renderAgentTimeline(agent);
  renderObservationSelection();
  if (anchor?.isConnected) window.scrollBy(0, anchor.getBoundingClientRect().top - anchorTop);
}

elements["replay-toggle"].addEventListener("click", () => {
  state.replayOpen = !state.replayOpen;
  renderSelection();
});
elements["visualization-toggle"].addEventListener("click", (event) => {
  if (!event.isTrusted || settingsBusy) return;
  switch (recordingState()) {
    case "on": askDeletion(); break;
    case "stopping": changeVisualization(() => transport.retryCleanup()); break;
    case "off": case "paused": changeVisualization(() => transport.update(true));
  }
});
elements["visualization-delete"].addEventListener("click", askDeletion);
elements["visualization-cancel"].addEventListener("click", () => {
  elements["visualization-confirm"].hidden = true;
  renderSettings();
  elements[recordingState() === "on" ? "visualization-toggle" : "visualization-delete"].focus();
});
elements["visualization-disable"].addEventListener("click", (event) => {
  if (event.isTrusted && !elements["visualization-confirm"].hidden) {
    changeVisualization(() => transport.update(false));
  }
});
elements["context-more"].addEventListener("click", () => {
  const expanded = elements["context-incoming-text"].toggleAttribute("data-expanded");
  elements["context-more"].setAttribute("aria-expanded", String(expanded));
  text(elements["context-more"], expanded ? "Show less" : "Read full message");
});
elements["session-picker"].addEventListener("change", (event) => selectSession(event.currentTarget.value));
elements["newer-sessions"].addEventListener("click", () => changeSessionPage(-1));
elements["older-sessions"].addEventListener("click", () => changeSessionPage(1));
elements["retry-sessions"].addEventListener("click", () => {
  if (!state.sessionPageError) return;
  state.sessionPageRequest = state.sessionPageError;
  refresh();
});
elements["retry-view"].addEventListener("click", () => {
  if (!state.viewError) return;
  state.viewError = null;
  showConnection("Loading recorded activity", "Retrying the selected replay position…");
  refresh();
});
elements.overview.addEventListener("click", () => selectAgent(null));
elements["session-desk"].addEventListener("click", () => selectAgent(null, true, true));
elements["office-previous"].addEventListener("click", () => changeOfficePage(-1));
elements["office-next"].addEventListener("click", () => changeOfficePage(1));
for (const id of ["context-recipient", "context-sender"]) {
  elements[id].addEventListener("click", (event) => {
    const agent = event.currentTarget.dataset.endpoint;
    const index = state.model?.officeIndex.get(agent);
    if (index === undefined) return;
    state.officePage = Math.floor(index / seatPositions.length);
    renderOffice();
    officeSeats.get(agent)?.root.focus({ preventScroll: true });
  });
}
elements["view-request"].addEventListener("click", openRecordedRequest);
elements["dispatch-newer"].addEventListener("click", () => changeDispatchPage(-1));
elements["dispatch-older"].addEventListener("click", () => changeDispatchPage(1));
elements["trace-sender"].addEventListener("click", () => followTransferEndpoint("sender"));
elements["trace-recipient"].addEventListener("click", () => followTransferEndpoint("recipient"));
elements["trace-session"].addEventListener("click", () => followTransferEndpoint("session"));
elements["trace-return"].addEventListener("click", returnToTransfer);
elements["trace-earlier"].addEventListener("click", () => stepTransfer(-1));
elements["trace-later"].addEventListener("click", () => stepTransfer(1));
elements["show-activity-list"].addEventListener("click", () => selectPanel("list"));
elements["show-agent-timeline"].addEventListener("click", () => selectPanel("map"));
elements["map-older"].addEventListener("click", () => shiftMap(-1));
elements["map-newer"].addEventListener("click", () => shiftMap(1));
elements["team-toggle"].addEventListener("click", () => {
  showTeam(elements["team-toggle"].getAttribute("aria-expanded") !== "true");
});
elements.timeline.addEventListener("change", () => {
  const stops = BigInt(elements.timeline.max);
  const latest = BigInt(state.session?.through ?? 0);
  if (stops) replayAt((BigInt(elements.timeline.value) * latest + stops / 2n) / stops);
});
elements.previous.addEventListener("click", () => step(-1n));
elements.next.addEventListener("click", () => step(1n));
elements["return-live"].addEventListener("click", () => {
  replayAt(null);
  if (!elements.timeline.disabled) elements.timeline.focus();
});
elements.older.addEventListener("click", () => {
  const list = elements["activity-list"];
  const firstOlder = list.children.length;
  state.activityLimit = firstOlder + pageSize;
  renderActivity(state.model?.agents.get(state.agent));
  renderObservationSelection();
  list.children[firstOlder]?.querySelector("button")?.focus();
});
document.addEventListener("visibilitychange", () => {
  if (document.hidden) {
    stopPolling();
    transport.suspend?.();
  } else {
    transport.resume?.();
    refresh();
  }
});

new ResizeObserver(updateMessageDisclosure).observe(elements["office-scene"]);

if (transport.native) {
  renderSelection();
  showConnection("Connecting to the Office", "Checking the Agent Crew plugin…");
}
transport.start();
