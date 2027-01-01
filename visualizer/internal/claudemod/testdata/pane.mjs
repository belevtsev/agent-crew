// Runs register.js for one session as Claude Code does, against a real crew
// program. Each input line is a command. Each output line is the drawn pane.
import { execFile } from "node:child_process"
import { readFileSync } from "node:fs"
import { createInterface } from "node:readline"

const [source, pluginRoot] = process.argv.slice(2)
const module = await import("data:text/javascript;base64," + readFileSync(source).toString("base64"))

const handlers = new Map()
const calls = []
const running = new Set()
const redraws = []
let answers = {}
let tick
let node
let focus = null
let focusPosition = 0
let isFocusLost = false
let size = { rows: 40, columns: 80 }

const host = {
  command: { register: async () => {} },
  session: { id: async () => "fixture" },
  clock: { every: (_, callback) => ((tick = callback), { cancel: () => (tick = null) }) },
  process: {
    hookEnv: async () => ({ ...process.env, CLAUDE_PLUGIN_ROOT: pluginRoot }),
    run([program, ...args], { env, timeoutMs }) {
      const action = args[args.indexOf("--action") + 1]
      const answer = answers[action]
      const reply = answer === undefined
        ? new Promise((resolve) => {
          execFile(program, args, { env, timeout: timeoutMs, maxBuffer: 8 << 20 }, (error, stdout) => {
            resolve({ exitCode: error ? error.code ?? 1 : 0, stdout, isStdoutTruncated: false })
          })
        })
        : answer === null ? Promise.reject(new Error("the program did not answer")) : Promise.resolve(answer)
      calls.push({ action, args, timeoutMs })
      const call = calls.at(-1)
      const done = reply.then((result) => { call.stdout = result.stdout; call.exitCode = result.exitCode }, () => {})
      running.add(done)
      done.finally(() => running.delete(done))
      return reply
    },
  },
  ui: {
    open: async (options) => ((host.opened = options), { isPlaced: true }),
    invalidate: () => redraws.push(render()),
    async focus({ key }) { redraws.push(key) },
    resolve: () => Object.fromEntries(["Box", "Text", "Button", "Image"].map((type) => [type, (props) => ({ type, ...props })])),
  },
}
module.register((name, ...rest) => handlers.set(name, rest.at(-1)))

function walk(item, visit) {
  visit(item)
  for (const child of item.children ?? []) if (typeof child === "object") walk(child, visit)
}

const render = () => handlers.get("ui.render")(host, {
  requestId: "agent-crew-office", viewport: { rows: size.rows }, props: { bodyColumns: size.columns },
})

const line = (item) => item.type === "Button" ? "[ " + item.label + " ]" : item.type === "Image" ? item.alt : item.children.join("")

function controls(drawing) {
  const found = []
  walk(drawing, (item) => { if (item.type === "Button") found.push(item) })
  if (new Set(found.map((item) => item.key)).size !== found.length) throw new Error("two controls share a key")
  return found
}

// This is how Claude Code 2.1.358 moves the focus. A control keeps it while it
// stays. When the pane opens, a control may ask for it. Later the first control
// takes over from the first one. After any other one the focus is lost, unless
// the module moves it. Enter then goes to the first control as the worst case.
function moveFocus(buttons) {
  const position = buttons.findIndex((item) => item.key === focus)
  if (position >= 0) {
    focusPosition = position
    return
  }
  isFocusLost = focus !== null && (focusPosition > 0 || !buttons.length)
  const next = focus === null ? buttons.find((item) => item.autoFocus) : undefined
  focus = (next ?? buttons[0])?.key ?? null
  focusPosition = 0
}

async function draw() {
  // Let everything that a reply started finish as well.
  do await Promise.all(running)
  while (await new Promise((resolve) => setTimeout(() => resolve(running.size), 5)))
  isFocusLost = false
  let buttons = []
  for (const step of await Promise.all(redraws.splice(0))) {
    if (typeof step === "string") {
      focusPosition = buttons.findIndex((item) => item.key === step)
      if (focusPosition < 0) throw new Error("no such control to focus")
      focus = step
      isFocusLost = false
    } else {
      buttons = controls(step)
      moveFocus(buttons)
    }
  }
  node = await render()
  const lines = []
  buttons = controls(node)
  walk(node, (item) => {
    if (item.type === "Text") lines.push(item.children.join(""))
    if (item.type === "Image") lines.push("[image]")
  })
  moveFocus(buttons)
  const layout = node.children.map((item) => item.type === "Box" ? item.children.map(line).join(" ") : line(item))
  return {
    lines, focus, layout, isFocusLost,
    buttons: buttons.map(({ key, label, autoFocus = false }) => ({ key, label, autoFocus })),
    calls: calls.splice(0),
  }
}

async function press(match) {
  const buttons = controls(node)
  focusPosition = buttons.findIndex(match)
  if (focusPosition < 0) throw new Error("no such control")
  focus = buttons[focusPosition].key
  await buttons[focusPosition].onPress()
}

const commands = {
  async open(options) {
    size = options
    await handlers.get("command.run")(host, { origin: { kind: "composer" } })
  },
  tick: () => tick(),
  enter: () => press((item) => item.key === focus),
  press: ({ label }) => press((item) => item.label === label),
  answer: ({ replies }) => { answers = replies },
}
for await (const line of createInterface({ input: process.stdin })) {
  const command = JSON.parse(line)
  try {
    await commands[command.do](command)
    console.log(JSON.stringify(await draw()))
  } catch (error) {
    console.log(JSON.stringify({ error: String(error?.stack ?? error) }))
  }
}
