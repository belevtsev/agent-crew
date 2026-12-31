"use strict";

// Stands in for native.js in the HTTP tests. The recording is always on.
function createTransport({ setOfficeStatus }) {
  const token = new URLSearchParams(location.hash.slice(1)).get("token");
  const status = { enabled: true, recording: "on", reason: "", cleanupCheck: "unknown" };

  async function readJSON(path, signal, code) {
    const response = await fetch(path, {
      headers: { Authorization: "Bearer " + token }, credentials: "omit", cache: "no-store", redirect: "error", signal,
    });
    if (response.ok) return response.json();
    if (response.status === 401) setOfficeStatus(null);
    throw Object.assign(new Error("Viewer request failed"), { code: response.status === 401 ? "unavailable" : code });
  }

  return {
    start: () => setOfficeStatus(status),
    resume() {},
    suspend() {},
    available: () => true,
    sessions: async (signal) => ({ sessions: await readJSON("/api/sessions", signal, "sessions_unavailable"), nextCursor: "" }),
    view: (args, signal) => readJSON("/api/view?" + new URLSearchParams(args), signal, "view_unavailable"),
  };
}
