"use strict";

(() => {
  const root = document.getElementById("coordinator-plan");
  const labels = new Map([
    ["pending", "Pending"],
    ["in_progress", "In progress"],
    ["completed", "Completed"],
    ["blocked", "Blocked"],
    ["skipped", "Skipped"],
  ]);
  let identity;
  let revision;
  let panel;

  function element(tag, className, text) {
    const node = document.createElement(tag);
    node.className = className;
    if (text !== undefined) node.textContent = text;
    return node;
  }

  function mark(className) {
    const node = element("span", className);
    node.setAttribute("aria-hidden", "true");
    return node;
  }

  function label() {
    const node = element("span", "plan-label");
    node.append(mark("plan-board-mark"), element("strong", "plan-label-text", "Coordinator plan"));
    return node;
  }

  function makePanel() {
    const details = element("details", "plan-disclosure");
    const summary = element("summary", "plan-summary");
    const rail = element("span", "plan-rail");
    const segments = mark("plan-segments");
    const progress = element("span", "plan-progress-text");
    rail.append(segments, progress);
    const glance = element("span", "plan-glance");
    const current = element("span", "plan-current");
    const next = element("span", "plan-next");
    glance.append(current, next);
    summary.append(label(), rail, glance, mark("plan-caret"));
    const list = element("ol", "plan-steps");
    details.append(summary, list);
    return { details, segments, progress, glance, current, next, list };
  }

  function valid(plan) {
    return Number.isSafeInteger(plan?.revision) && plan.revision > 0 &&
      Array.isArray(plan.steps) && plan.steps.length >= 1 && plan.steps.length <= 12 &&
      plan.steps.every((step) => typeof step?.title === "string" && step.title.trim() !== "" &&
        Array.from(step.title).length <= 80 && labels.has(step.status));
  }

  function showGlance(node, label, title) {
    node.hidden = !title;
    node.replaceChildren();
    if (title) {
      node.append(element("span", "plan-glance-label", label), element("bdi", "plan-glance-title", title));
    }
  }

  function stepRow(step) {
    const row = element("li", "plan-step");
    const content = element("div", "plan-step-content");
    const status = element("span", "plan-step-status");
    status.dataset.status = step.status;
    status.append(mark("plan-status-mark"), element("span", "plan-status-label", labels.get(step.status)));
    content.append(element("bdi", "plan-step-title", step.title), status);
    row.append(content);
    return row;
  }

  function render(plan, { visible, identity: session }) {
    root.hidden = !visible;
    if (session !== identity) {
      root.replaceChildren();
      panel = undefined;
      revision = undefined;
    }
    identity = session;
    if (!visible) return;

    const nextRevision = valid(plan) ? plan.revision : 0;
    if (revision === nextRevision) return;
    const shown = revision > 0;
    revision = nextRevision;
    if (revision === 0) {
      const empty = element("div", "plan-empty");
      empty.append(label(), element("span", "plan-empty-text", "No plan reported"));
      // The panel waits outside the page, so it returns open if it was open.
      root.replaceChildren(empty);
      return;
    }

    panel ??= makePanel();
    if (!shown) root.replaceChildren(panel.details);
    const steps = plan.steps;
    const completed = steps.filter((step) => step.status === "completed").length;
    panel.progress.textContent = `${completed} of ${steps.length} completed`;
    panel.segments.replaceChildren(...steps.map((step) => {
      const segment = element("span", "plan-segment");
      segment.dataset.status = step.status;
      return segment;
    }));

    const current = steps.filter((step) => step.status === "in_progress");
    const blocked = steps.filter((step) => step.status === "blocked");
    const next = steps.find((step) => step.status === "pending");
    if (current.length) {
      showGlance(panel.current, "Current", current.length === 1 ? current[0].title : `${current.length} steps in progress`);
    } else {
      showGlance(panel.current, "Blocked", blocked.length > 1 ? `${blocked.length} steps blocked` : blocked[0]?.title);
    }
    showGlance(panel.next, "Next pending", next?.title);
    panel.glance.hidden = panel.current.hidden && panel.next.hidden;
    panel.list.replaceChildren(...steps.map(stepRow));
  }

  window.agentCrewPlan = { render };
})();
