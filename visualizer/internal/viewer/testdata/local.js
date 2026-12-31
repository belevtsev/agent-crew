"use strict";

// Transport used by the standalone HTTP test fixture.
function createTransport({ refresh, showConnection }) {
  const supplied = new URLSearchParams(location.hash.slice(1)).get("token");
  let token = supplied;
  try {
    if (supplied) {
      sessionStorage.setItem("agent-crew.viewer", supplied);
      history.replaceState(null, "", location.pathname);
    } else token = sessionStorage.getItem("agent-crew.viewer");
  } catch { /* Browser storage is optional. */ }

  async function readJSON(path, signal) {
    const response = await fetch(path, {
      headers: { Authorization: "Bearer " + token }, credentials: "omit", cache: "no-store", redirect: "error", signal,
    });
    if (!response.ok) {
      const error = new Error("Viewer request failed");
      error.status = response.status;
      throw error;
    }
    return response.json();
  }

  return {
    native: false,
    start() {
      if (token) refresh();
      else showConnection("Open the local viewer", "Open the full link from the viewer command.");
    },
    available: () => Boolean(token),
    sessions: (signal) => readJSON("/api/sessions", signal),
    view(args, signal) { return readJSON("/api/view?" + new URLSearchParams(args), signal); },
    forget() {
      token = null;
      try { sessionStorage.removeItem("agent-crew.viewer"); } catch { /* Browser storage is optional. */ }
    },
  };
}
