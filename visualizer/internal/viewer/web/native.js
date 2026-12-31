// The viewer uses only the MCP Apps iframe bridge. The parent may be an opaque sandbox proxy.
function createTransport({ setOfficeStatus, showConnection, clearOffice }) {
  const host = window.parent;
  const requests = new Map();
  let requestNumber = 0;
  let hostOrigin;
  let initialized = false;
  let closed = false;
  let statusTimer;
  let checking;
  let changing = false;
  let status = null;
  let missedReply = false;
  let sizeObserver;

  function send(message) {
    host.postMessage({ jsonrpc: "2.0", ...message }, hostOrigin && hostOrigin !== "null" ? hostOrigin : "*");
  }

  function receive(event) {
    if (event.source !== host || (hostOrigin !== undefined && event.origin !== hostOrigin)) return;
    const message = event.data;
    if (message?.jsonrpc !== "2.0") return;
    if (message.method === undefined) {
      const respond = requests.get(message.id);
      respond?.(message, event.origin);
    } else if (initialized && message.id != null && message.method === "ping") {
      send({ id: message.id, result: {} });
    } else if (initialized && message.id != null && message.method === "ui/resource-teardown") {
      send({ id: message.id, result: {} });
      close();
    }
  }

  function request(method, params, signal) {
    return new Promise((resolve, reject) => {
      if (closed || signal.aborted) {
        reject(new Error("Office request cancelled"));
        return;
      }
      const id = "agent-crew/" + (++requestNumber);
      const remove = () => {
        requests.delete(id);
        signal.removeEventListener("abort", abort);
      };
      const abort = () => {
        remove();
        reject(new Error("Office request cancelled"));
      };
      requests.set(id, (message, origin) => {
        if (!("result" in message) && !("error" in message)) return;
        remove();
        if (message.error) reject(new Error("Office host rejected the request"));
        else resolve({ result: message.result, origin });
      });
      signal.addEventListener("abort", abort, { once: true });
      try { send({ id, method, params }); }
      catch (error) { remove(); reject(error); }
    });
  }

  async function call(name, args, signal) {
    const { result } = await request("tools/call", { name, arguments: args }, signal);
    if (result?.isError || !result?.structuredContent) {
      const error = new Error("Office tool failed");
      error.code = result?.structuredContent?.code;
      error.reason = result?.structuredContent?.reason;
      throw error;
    }
    return result.structuredContent;
  }

  function reportStatus(value) {
    status = value;
    setOfficeStatus(value);
  }

  // These refusals follow the recording switch, so only its status explains them.
  const statusCodes = ["disabled", "paused", "unavailable"];

  async function read(name, args, signal) {
    try { return await call(name, args, signal); }
    catch (error) {
      if (statusCodes.includes(error.code) && !signal.aborted) checkStatus();
      throw error;
    }
  }

  async function initialize(signal) {
    const version = "2026-01-26";
    const { result, origin } = await request("ui/initialize", {
      protocolVersion: version,
      appInfo: { name: "Agent Crew", version: "1.0.0" },
      appCapabilities: { availableDisplayModes: ["inline", "fullscreen"] },
    }, signal);
    if (result?.protocolVersion !== version || !result.hostInfo || !result.hostCapabilities) {
      throw new Error("Office host has an unsupported bridge");
    }
    hostOrigin = origin;
    initialized = true;
    send({ method: "ui/notifications/initialized" });
    let lastHeight;
    let lastWidth;
    sizeObserver = new ResizeObserver(() => {
      const height = Math.ceil(document.body.getBoundingClientRect().height);
      const width = document.documentElement.clientWidth;
      if (height === lastHeight && width === lastWidth) return;
      lastHeight = height;
      lastWidth = width;
      send({ method: "ui/notifications/size-changed", params: { width, height } });
    });
    sizeObserver.observe(document.body);
  }

  async function checkStatus() {
    if (closed || document.hidden || checking || changing) return;
    clearTimeout(statusTimer);
    const controller = new AbortController();
    checking = controller;
    const timeout = setTimeout(() => controller.abort(), 8000);
    try {
      if (!initialized) await initialize(controller.signal);
      const value = await call("office_status", {}, controller.signal);
      if (checking === controller && !document.hidden) {
        if (typeof value.enabled !== "boolean") throw new Error("Office status unavailable");
        missedReply = false;
        reportStatus(value);
      }
    } catch {
      if (checking === controller && !document.hidden) {
        // One missing reply can be a slow one. It says nothing about the switch.
        const slow = controller.signal.aborted && !missedReply;
        missedReply = controller.signal.aborted;
        if (!slow || !status) reportStatus(null);
      }
    } finally {
      clearTimeout(timeout);
      if (checking === controller) {
        checking = null;
        if (!closed && !document.hidden) statusTimer = setTimeout(checkStatus, 2200);
      }
    }
  }

  function suspend() {
    clearTimeout(statusTimer);
    checking?.abort();
    checking = null;
  }

  function close() {
    closed = true;
    sizeObserver?.disconnect();
    window.removeEventListener("message", receive);
    suspend();
    reportStatus(null);
    clearOffice();
  }

  async function changeOffice(name, args, verify) {
    changing = true;
    suspend();
    // The change can delete what the office shows, whatever its reply says.
    reportStatus(null);
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort(), 6500);
    try {
      verify(await call(name, args, controller.signal));
    } finally {
      clearTimeout(timeout);
      changing = false;
      await checkStatus();
    }
  }

  return {
    native: true,
    start() {
      if (host === window) {
        showConnection("Open the Agent Crew Office", "Open the Office from the Agent Crew plugin in Codex.");
        return;
      }
      window.addEventListener("message", receive);
      window.addEventListener("pagehide", close, { once: true });
      checkStatus();
    },
    resume: checkStatus,
    suspend,
    available: () => initialized && !closed && status?.recording === "on",
    async sessions(signal, cursor, selected) {
      const args = {};
      if (cursor) args.cursor = cursor;
      if (selected) args.selected = selected;
      const value = await read("office_sessions", args, signal);
      if (!Array.isArray(value.sessions) || (Object.hasOwn(value, "nextCursor") && typeof value.nextCursor !== "string") ||
          (value.selectedSession != null && (!selected || value.selectedSession.id !== selected))) {
        throw new Error("Recorded sessions unavailable");
      }
      return value;
    },
    view: (args, signal) => read("office_view", args, signal),
    update(enabled) {
      return changeOffice("settings_update", { set: { visualization: enabled } }, (value) => {
        if (value.values?.visualization !== enabled) throw new Error("Office setting was not changed");
      });
    },
    retryCleanup() {
      return changeOffice("office_retry_cleanup", {}, (value) => {
        if (typeof value.enabled !== "boolean" || typeof value.cleanupConfirmed !== "boolean") {
          throw new Error("Office cleanup status unavailable");
        }
      });
    },
  };
}
