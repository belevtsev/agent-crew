const office = "agent-crew-office"
const direct = "Run /agent-crew-office directly to open recording controls."
const unavailable = "Recording status is unavailable."
const privacy = "Short Coordinator plan titles can contain private details."
const compactPrivacy = "Records metadata and short, potentially private Coordinator plan titles."
const deleteQuestion = "Delete all saved Claude Code recordings on this Mac account? This cannot be undone."
const cleanupFailed = "The hourly cleanup job is not running, so recordings may stay longer than 30 days. Allow it in System Settings > General > Login Items, or turn recording off."
// The sentences are the ones in internal/office/status.go.
const reasonTexts = {
  not_confirmed: "Recording is paused until you confirm it for this installation. Saved recordings are kept.",
  install_changed: "The plugin was installed again. Recording is paused until you resume it. Saved recordings are kept.",
  other_profile: "Recording was turned on from another profile. Resume to use it here instead. Saved recordings are kept.",
  plugin_removed: "The plugin is no longer installed in this profile. Saved recordings are kept until they expire or you delete them.",
  install_unverified: "This plugin installation could not be checked, so recording is paused. Saved recordings are kept.",
  clock: "New sessions are not recorded because this Mac's clock moved back. Wait for the time to catch up, or turn recording off and on. Turning it off deletes saved recordings.",
  home_mismatch: "Recording needs your normal home folder. Start the client without changing HOME and try again.",
  launch_agents_unsafe: "Your LaunchAgents folder or a folder above it cannot be used safely. Check their owner and permissions, then try again.",
  state_dir_unsafe: "The recording folder or a folder above it is not private to your account. Fix its permissions and try again.",
  record_damaged: "The recording switch is damaged. Delete recordings to reset it. If that fails, see the visualizer guide.",
  job_unverified: "The hourly cleanup job could not be checked. Try again, or see the visualizer guide.",
  busy: "Another window is changing this setting. Try again.",
  unknown: "The recording status could not be read. Try again.",
}
const headings = {
  on: "Claude recording is on.",
  off: "Claude recording is off.",
  stopping: "Claude recording is off. Deletion is not finished.",
  paused: "Claude recording is paused.",
  unknown: "Claude recording status is unknown.",
}
const resumable = ["not_confirmed", "install_changed", "other_profile"]
const panes = new Map()

function redraw($) {
  $.ui.invalidate("ui.render")
}

// The client honors autoFocus only when the pane opens. It refuses a move while
// the person types elsewhere.
async function focus($, key) {
  try {
    await $.ui.focus({ requestId: office, key })
  } catch {}
}

// read never fails. Without a usable reply the status is unknown.
async function read($, pane, action, timeoutMs = 15000) {
  const lost = { recording: "unknown", reason: "unknown", failed: true }
  try {
    const env = await $.process.hookEnv()
    const command = [env.CLAUDE_PLUGIN_ROOT + "/bin/crew", "pane", "--client", "claude", "--action", action, "--session", pane.id]
    if (action === "status" && pane.frame) command.push("--seen", pane.token)
    const result = await $.process.run(command, { env, timeoutMs })
    if (result.isStdoutTruncated) return lost
    const status = JSON.parse(result.stdout)
    status.failed = result.exitCode !== 0
    if (!Object.hasOwn(headings, status.recording)) status.recording = "unknown"
    return status
  } catch {
    return lost
  }
}

// The office stays while recording is on, paused or unknown.
function accept(pane, status) {
  if (pane.status && pane.status.recording !== status.recording) pane.notice = ""
  if (status.recording === "off" || status.recording === "stopping") {
    pane.confirming = false
    pane.frame = null
  } else if (status.frame) {
    const plan = planKey(pane)
    pane.frame = status.frame
    pane.token = status.view_token
    if (plan !== planKey(pane)) pane.planStep = null
  }
  pane.status = status
}

function shown(pane) {
  const { status, frame, token, notice, confirming } = pane
  return JSON.stringify([status?.recording, status?.reason, frame && token, notice, confirming])
}

async function refresh($, pane) {
  if (panes.get(pane.id) !== pane || pane.refreshing || pane.changing) return
  pane.refreshing = true
  const version = pane.version
  const status = await read($, pane, "status")
  pane.refreshing = false
  if (version !== pane.version || panes.get(pane.id) !== pane) return
  const before = shown(pane)
  const step = pane.planStep
  accept(pane, status)
  if (before === shown(pane)) return
  redraw($)
  // The new plan starts closed, so the control that had the focus can be gone.
  const isPlanClosed = step !== null && pane.planStep === null
  if (isPlanClosed && status.recording === "on" && pane.frame?.plan?.steps?.length && !pane.confirming) await focus($, "show-plan")
}

// The user manager can take half a minute to answer.
async function checkCleanup($, pane) {
  const version = pane.version
  const status = await read($, pane, "check", 40000)
  if (version !== pane.version || panes.get(pane.id) !== pane || status.cleanup_check !== "failed") return
  pane.cleanupFailed = true
  redraw($)
}

function changeNotice(action, status) {
  if (status.recording === "off" && action !== "enable") return "Recordings deleted."
  if (action === "disable" && status.recording === "on") return "Recordings were not deleted. Try again."
  if (action === "enable" && status.recording === "on") return ""
  if (action === "retry-cleanup" && !status.failed && status.recording !== "stopping") return ""
  return reasonTexts[status.reason] ?? (action === "enable" ? "Recording could not be turned on. Try again." : "Recording cleanup is unconfirmed.")
}

async function changeRecording($, pane, recording, action) {
  if (panes.get(pane.id) !== pane || pane.changing || pane.status?.recording !== recording) return
  // A status read already in flight must not restore a frame after deletion.
  pane.version++
  pane.changing = true
  pane.confirming = false
  pane.cleanupFailed = false
  pane.planStep = null
  pane.notice = ""
  redraw($)
  const status = await read($, pane, action)
  // A refusal explains this reply only. The controls follow the switch itself.
  accept(pane, status.failed ? await read($, pane, "status") : status)
  pane.notice = changeNotice(action, status)
  pane.changing = false
  if (panes.get(pane.id) !== pane) return
  redraw($)
  await focus($, { off: "enable", stopping: "retry-cleanup" }[pane.status.recording] ?? "delete")
}

async function confirmDeletion($, pane, recording, confirming) {
  if (panes.get(pane.id) !== pane || pane.changing || pane.status?.recording !== recording) return
  pane.confirming = confirming
  redraw($)
  await focus($, confirming ? "cancel" : "delete")
}

function planKey(pane) {
  return JSON.stringify(pane.frame?.plan)
}

async function showPlanStep($, pane, key, step, target) {
  if (panes.get(pane.id) !== pane || pane.changing || !key || key !== planKey(pane)) return
  pane.planStep = step
  redraw($)
  await focus($, target)
}

function fitPlanLine(line, columns) {
  // Leave space for the ellipsis. Count non-ASCII characters conservatively
  // so short panes still have room for the recording and navigation buttons.
  let remaining = columns - 2
  let result = ""
  for (const character of line) {
    remaining -= character.codePointAt(0) > 126 ? 2 : 1
    if (remaining < 0) return result + "…"
    result += character
  }
  return result
}

function shortPlanButton(plan, columns) {
  const title = "Show plan steps"
  const previews = [plan.current, plan.next].filter(Boolean)
  if (!previews.length || columns < 48) return title
  const width = Math.floor((columns - title.length - 3 * previews.length - 4) / previews.length)
  return [title, ...previews.map(line => fitPlanLine(line, width))].join(" · ")
}

function forget(id) {
  const pane = panes.get(id)
  panes.delete(id)
  pane?.timer?.cancel()
}

export function register(on) {
  on("session.start", async ($, event, next) => {
    await $.command.register({ name: office, description: "Open the Agent Crew office and recording controls", immediate: true })
    return next(event)
  })
  on("session.end", async ($, event, next) => {
    forget(await $.session.id())
    return next(event)
  })
  on("ui.close", async ($, event, next) => {
    const result = await next(event)
    if (event.id === office) forget(await $.session.id())
    return result
  })
  on("command.run", { command: office }, async ($, event) => {
    if (event.origin?.kind !== "composer" || event.args?.trim()) return { text: direct, isTextDisplayOnly: true }
    const id = await $.session.id()
    if (panes.has(id)) return {}
    const pane = {
      id, status: null, frame: null, token: "", notice: "", cleanupFailed: false, confirming: false,
      version: 0, refreshing: false, changing: false, planStep: null,
    }
    panes.set(id, pane)
    try {
      const opened = await $.ui.open({ id: office, title: "Agent Crew Office", focus: true, closeOnEscape: true, rows: 18 })
      if (!opened.isPlaced) {
        forget(id)
        return { text: "The Agent Crew office requires an interactive pane.", isTextDisplayOnly: true }
      }
      pane.timer = $.clock.every(2000, () => refresh($, pane))
      await refresh($, pane)
      if (["on", "paused"].includes(pane.status?.recording)) checkCleanup($, pane)
      return {}
    } catch {
      forget(id)
      return { text: unavailable, isTextDisplayOnly: true }
    }
  })
  on("ui.render", { component: "Pane" }, async ($, event, next) => {
    if (event.requestId !== office) return next(event)
    const pane = panes.get(await $.session.id())
    const { Box, Text, Button, Image } = $.ui.resolve(event)
    if (!pane) return Text({ children: [unavailable] })
    const { status, frame, changing } = pane
    const rowsAvailable = event.viewport?.rows ?? 32
    const compact = rowsAvailable < 24
    const shortest = rowsAvailable <= 16
    const columns = Math.min(64, event.props?.bodyColumns ?? 36)
    const children = []
    const addLine = (line) => children.push(Text({ children: [line] }))
    const button = (key, label, onPress, autoFocus) => Button({ key, label, onPress, ...(autoFocus && { autoFocus }) })
    const addButton = (...options) => children.push(button(...options))
    // Two controls share a line, because a short pane has only three.
    const addPair = (...buttons) => {
      if (columns < 46) children.push(...buttons)
      else children.push(Box({ flexDirection: "row", gap: 1, children: buttons }))
    }
    const drawn = () => Box({ flexDirection: "column", children })
    if (changing) {
      // A pane without any control would lose the focus for good.
      children.push(Button({ key: "updating", label: "Updating Claude recording…", dim: true, onPress() {} }))
      return drawn()
    }
    if (!status) {
      addLine("Loading Claude recording status…")
      return drawn()
    }
    const { recording, reason } = status
    const isOn = recording === "on"
    const deleteLabel = isOn ? "Turn off and delete recordings" : "Delete recordings"
    if (pane.confirming) {
      addLine(deleteQuestion)
      addPair(
        button("cancel", "Cancel", () => confirmDeletion($, pane, recording, false), true),
        button("confirm-deletion", deleteLabel, () => changeRecording($, pane, recording, "disable")),
      )
      return drawn()
    }
    const plan = isOn ? frame?.plan : null
    const hasPlan = plan?.steps?.length > 0
    const planIdentity = planKey(pane)
    const planButton = (key, label, step, target) => addButton(key, label, () => showPlanStep($, pane, planIdentity, step, target))
    if (shortest && hasPlan && pane.planStep !== null) {
      const step = pane.planStep
      planButton("hide-plan", "Hide plan steps", null, "show-plan")
      const nextStep = (step + 1) % plan.steps.length
      if (plan.steps.length > 1) planButton("next-plan-step", nextStep === 0 ? "First plan step" : "Next plan step", nextStep, "next-plan-step")
      addLine(plan.steps[step])
      return drawn()
    }
    const explanation = pane.notice || reasonTexts[reason]
    const explain = () => { if (explanation) addLine(explanation) }
    const askDeletion = button("delete", deleteLabel, () => confirmDeletion($, pane, recording, true))
    const lost = recording === "paused" || recording === "unknown"
    if (recording === "off" && compact) addLine(`${headings.off} ${compactPrivacy}`)
    else if (!lost || rowsAvailable > 24) addLine(shortest && hasPlan ? `${headings.on} ${plan.progress}` : headings[recording])
    if (isOn) {
      children.push(askDeletion)
      explain()
    } else if (lost) {
      explain()
      if (recording === "paused" && resumable.includes(reason)) {
        addPair(button("resume", "Resume recording", () => changeRecording($, pane, recording, "enable")), askDeletion)
      } else {
        children.push(askDeletion)
      }
    } else if (recording === "stopping") {
      explain()
      addButton("retry-cleanup", "Retry recording cleanup", () => changeRecording($, pane, recording, "retry-cleanup"), true)
    } else {
      if (!compact) {
        addLine("Records activity metadata for new Agent Crew workflows in Claude.")
        addLine(privacy)
      }
      explain()
      addButton("enable", "Enable recording", () => changeRecording($, pane, recording, "enable"), true)
    }
    if (pane.cleanupFailed && (isOn || recording === "paused")) addLine(cleanupFailed)
    if (isOn) {
      if (frame?.notice) addLine(frame.notice)
      if (hasPlan) {
        const step = pane.planStep
        if (step === null) {
          planButton("show-plan", shortest ? shortPlanButton(plan, columns) : "Show plan steps", 0, plan.steps.length > 1 ? "next-plan-step" : "hide-plan")
          if (shortest) return drawn()
          addLine(fitPlanLine(plan.progress, columns))
          if (plan.current) addLine(fitPlanLine(plan.current, columns))
          if (plan.next) addLine(fitPlanLine(plan.next, columns))
        } else {
          planButton("hide-plan", "Hide plan steps", null, "show-plan")
          if (step > 0) planButton("previous-plan-step", "Previous plan step", step - 1, step > 1 ? "previous-plan-step" : "next-plan-step")
          if (step + 1 < plan.steps.length) planButton("next-plan-step", "Next plan step", step + 1, step + 2 < plan.steps.length ? "next-plan-step" : "previous-plan-step")
          addLine(fitPlanLine(plan.progress, columns))
          addLine(`Step ${step + 1} of ${plan.steps.length}`)
          addLine(plan.steps[step])
          return drawn()
        }
      } else if (frame) {
        addLine("No plan reported.")
      }
      const imageColumns = plan?.steps?.length ? Math.min(42, columns) : columns
      if (Image && frame?.png && imageColumns >= 30 && !compact) {
        const rows = Math.min(18, Math.round(imageColumns * 0.28))
        children.push(Image({ source: { png: frame.png }, columns: imageColumns, rows, alt: "Pixel office" }))
      }
      for (const line of (frame?.text || "Office activity is unavailable.").split("\n")) addLine(line)
    }
    return drawn()
  })
}
