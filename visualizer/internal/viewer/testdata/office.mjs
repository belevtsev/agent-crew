// Runs the office scripts without a page, then one test script that can use
// their functions and the data. The page is a stand-in that accepts anything.
import { readFileSync } from "node:fs"
import vm from "node:vm"

const { html, scripts, data, test } = JSON.parse(readFileSync(0, "utf8"))
const anything = () => new Proxy(function () {}, {
  get: (_, name) => name === Symbol.toPrimitive ? () => "" : name === Symbol.iterator ? [][Symbol.iterator].bind([]) : anything(),
  set: () => true,
  apply: () => anything(),
  construct: () => anything(),
})
// known keeps the values given for it. Anything else on it is a stand-in.
const known = (values) => new Proxy(values, { get: (target, name) => name in target ? target[name] : anything() })
const elements = new Map([...html.matchAll(/ id="([\w-]+)"/g)].map(([, id]) => [id, known({ id, textContent: "" })]))
const context = vm.createContext({
  data, timers: new Map(), sent: [], listeners: {},
  document: known({ querySelectorAll: () => [...elements.values()], getElementById: (id) => elements.get(id), hidden: false }),
  location: { hash: "", origin: "" }, ResizeObserver: anything(), matchMedia: anything(), Option: anything(),
  settle: () => new Promise(setImmediate), AbortController,
})
vm.runInContext(`
  window = globalThis;
  parent = { postMessage: (message) => sent.push(message) };
  addEventListener = (name, listener) => { listeners[name] = listener; };
  removeEventListener = () => {};
  setTimeout = (run, delay) => { const id = {}; timers.set(id, { run, delay }); return id; };
  clearTimeout = (id) => timers.delete(id);
`, context)
for (const script of scripts) vm.runInContext(script, context)
console.log(JSON.stringify(await vm.runInContext(`(async () => {${test}})()`, context)))
