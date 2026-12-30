const office = "agent-crew-office"
const direct = "Run /agent-crew-office directly to open recording controls."
const unavailable = "Recording status is unavailable."
const privacy = "Short Coordinator plan titles can contain private details."
const compactPrivacy = "Records metadata and short, potentially private Coordinator plan titles."
const legacyPlanNotice = "To save plan titles, turn recording off and on again. Turning it off deletes saved recordings."
const cleanupUnconfirmed = "Recording cleanup is unconfirmed."
const activationIncomplete = "Activation did not complete."
const panes = new Map()

function redraw($) {
  $.ui.invalidate("ui.render")
}

async function read($, action) {
  const env = await $.process.hookEnv()
  const result = await $.process.run(
    [env.CLAUDE_PLUGIN_ROOT + "/bin/crew", "pane", "--client", "claude", "--action", action],
    { env, timeoutMs: 15000 },
  )
  if (result.isStdoutTruncated) throw new Error()
  const status = JSON.parse(result.stdout)
  if (typeof status.enabled !== "boolean" || typeof status.cleanup_confirmed !== "boolean") throw new Error()
  return { status, failed: result.exitCode !== 0 }
}

async function refresh($, pane) {
  if (panes.get(pane.id) !== pane || pane.refreshing || pane.changing) return
  pane.refreshing = true
  const version = pane.version
  const before = pane.status
  try {
    const { status } = await read($, "status")
    if (version !== pane.version) return
    if (pane.status && pane.status.enabled !== status.enabled) pane.notice = ""
    pane.status = status
  } catch {
    if (version === pane.version) pane.status = null
  } finally {
    pane.refreshing = false
    if (version === pane.version && panes.get(pane.id) === pane) {
      const after = pane.status
      const planChanged = planKey(before) !== planKey(after)
      if (planChanged) pane.planStep = null
      const changed = !pane.loaded || before?.enabled !== after?.enabled ||
        before?.cleanup_confirmed !== after?.cleanup_confirmed || before?.frame?.text !== after?.frame?.text ||
        before?.frame?.png !== after?.frame?.png || before?.plan_titles_authorized !== after?.plan_titles_authorized || planChanged
      pane.loaded = true
      if (changed) redraw($)
    }
  }
}

async function changeRecording($, pane, before, action) {
  const current = pane.status
  if (panes.get(pane.id) !== pane || pane.changing ||
      before.enabled !== current?.enabled || before.cleanup_confirmed !== current?.cleanup_confirmed) return
  // A status read already in flight must not restore a frame after deletion.
  pane.version++
  pane.changing = true
  pane.planStep = null
  pane.status = { enabled: current.enabled, cleanup_confirmed: current.cleanup_confirmed }
  pane.notice = ""
  redraw($)
  try {
    const { status, failed } = await read($, action)
    pane.status = status
    if (action === "disable") {
      pane.notice = status.cleanup_confirmed && !status.enabled
        ? "Recordings deleted."
        : `${cleanupUnconfirmed} Retry to finish deleting Claude recordings.`
    } else if (action === "retry-cleanup") {
      if (failed) {
        pane.notice = cleanupUnconfirmed
      } else if (status.enabled) {
        pane.notice = "The active recording was kept."
      } else {
        pane.notice = status.cleanup_confirmed
          ? "Recording cleanup complete."
          : cleanupUnconfirmed
      }
    } else {
      pane.notice = failed || !status.enabled ? `Check the current recording status. ${activationIncomplete}` : ""
    }
  } catch {
    pane.status = null
    pane.notice = action === "enable"
      ? "Recording could not be enabled. Check its current status."
      : "Recording cleanup is unconfirmed. Check the status and retry."
  } finally {
    pane.changing = false
    if (panes.get(pane.id) === pane) redraw($)
  }
}

function authorizedPlan(status) {
  return status?.enabled && status.plan_titles_authorized === true ? status.frame?.plan : null
}

function planKey(status) {
  return JSON.stringify(authorizedPlan(status))
}

function showPlanStep($, pane, key, step) {
  if (panes.get(pane.id) !== pane || pane.changing || !key || key !== planKey(pane.status)) return
  pane.planStep = step
  redraw($)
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
    const pane = { id, status: null, notice: "", version: 0, loaded: false, refreshing: false, changing: false, planStep: null }
    panes.set(id, pane)
    try {
      const opened = await $.ui.open({ id: office, title: "Agent Crew Office", focus: true, closeOnEscape: true, rows: 18 })
      if (!opened.isPlaced) {
        forget(id)
        return { text: "The Agent Crew office requires an interactive pane.", isTextDisplayOnly: true }
      }
      pane.timer = $.clock.every(2000, () => refresh($, pane))
      await refresh($, pane)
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
    const { status, notice, changing } = pane
    const rowsAvailable = event.viewport?.rows ?? 32
    const compact = rowsAvailable < 24
    const shortest = rowsAvailable <= 16
    const compactOff = compact && status?.enabled === false && !changing
    const columns = Math.min(64, event.props?.bodyColumns ?? 36)
    const frame = status?.frame
    const plan = authorizedPlan(status)
    const hasPlan = plan?.steps?.length > 0
    const compactNoPlan = compact && status?.enabled && frame && !hasPlan
    const children = []
    const addLine = (line) => children.push(Text({ children: [line] }))
    const planIdentity = planKey(status)
    const planButton = (key, label, step) => children.push(Button({
      key, label, onPress: () => showPlanStep($, pane, planIdentity, step),
    }))
    if (shortest && hasPlan && pane.planStep !== null && !changing) {
      const step = pane.planStep
      planButton("hide-plan", "Hide plan steps", null)
      const nextStep = (step + 1) % plan.steps.length
      if (plan.steps.length > 1) planButton("next-plan-step", nextStep === 0 ? "First plan step" : "Next plan step", nextStep)
      addLine(plan.steps[step])
      return Box({ flexDirection: "column", children })
    }
    if (changing) {
      addLine("Updating Claude recording…")
    } else if (!status) {
      addLine(pane.loaded ? unavailable : "Loading Claude recording status…")
    } else if (status.enabled) {
      if (shortest && hasPlan) {
        addLine(`Claude recording is on. ${plan.progress}`)
      } else if (compactNoPlan && shortest && status.plan_titles_authorized === false) {
        addLine("Recording is on. No plan reported. Turn off and on again for plan titles.")
      } else if (compactNoPlan) {
        addLine("Claude recording is on. Off deletes recordings. No plan reported.")
      } else {
        addLine(compact ? "Claude recording is on. Turning it off deletes recordings." : "Claude recording is on.")
      }
    } else if (compactOff) {
      let detail = notice || "New workflows only."
      if (notice.startsWith(cleanupUnconfirmed)) detail = cleanupUnconfirmed
      if (notice.endsWith(activationIncomplete)) detail = activationIncomplete
      addLine(`Claude recording is off. ${detail}`)
    } else {
      addLine("Claude recording is off.")
    }
    if (notice && !compactOff) addLine(notice)

    if (status) {
      const enabled = status.enabled
      if (!enabled) {
        if (compact) {
          addLine(compactPrivacy)
        } else {
          addLine("Records activity metadata for new Agent Crew workflows in Claude.")
          addLine(privacy)
        }
      }
      if (enabled && !compact) addLine("Turning recording off deletes all saved Claude recordings.")
      const retry = !enabled && !status.cleanup_confirmed
      const action = retry ? "retry-cleanup" : enabled ? "disable" : "enable"
      children.push(Button({
        key: "recording-control",
        label: retry ? "Retry recording cleanup" : enabled ? "Disable and delete recordings" : "Enable recording",
        autoFocus: true,
        dim: changing,
        onPress: () => changeRecording($, pane, status, action),
      }))
    }
    if (status?.enabled && !changing) {
      if (!shortest && status.plan_titles_authorized === false) addLine(legacyPlanNotice)
      if (hasPlan) {
        const step = pane.planStep
        if (step === null) {
          planButton("show-plan", shortest ? shortPlanButton(plan, columns) : "Show plan steps", 0)
          if (shortest) return Box({ flexDirection: "column", children })
          addLine(fitPlanLine(plan.progress, columns))
          if (plan.current) addLine(fitPlanLine(plan.current, columns))
          if (plan.next) addLine(fitPlanLine(plan.next, columns))
        } else {
          planButton("hide-plan", "Hide plan steps", null)
          if (step > 0) planButton("previous-plan-step", "Previous plan step", step - 1)
          if (step + 1 < plan.steps.length) planButton("next-plan-step", "Next plan step", step + 1)
          addLine(fitPlanLine(plan.progress, columns))
          addLine(`Step ${step + 1} of ${plan.steps.length}`)
          addLine(plan.steps[step])
          return Box({ flexDirection: "column", children })
        }
      } else if (frame && !compactNoPlan) {
        addLine("No plan reported.")
      }
      const imageColumns = plan?.steps?.length ? Math.min(42, columns) : columns
      if (Image && frame?.png && imageColumns >= 30 && !compact) {
        const rows = Math.min(18, Math.round(imageColumns * 0.28))
        children.push(Image({ source: { png: frame.png }, columns: imageColumns, rows, alt: "Pixel office" }))
      }
      for (const line of (frame?.text || "Office activity is unavailable.").split("\n")) addLine(line)
    }
    return Box({ flexDirection: "column", children })
  })
}
