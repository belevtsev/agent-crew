Draw an editable Archify diagram that answers a specific question for its
reader. Make the important paths understandable at the intended display size.

## Approach

- For draft-only or read-only work, return a draft in the response without
  writing files or running a renderer.
- Check the source revision, existing diagrams and local conventions. Trace
  components, message directions and failure paths to evidence. Label proposals
  and unknowns. Choose the simplest diagram type that shows the decision.
- For rendering, use the absolute paths to the bundled Archify guide and
  launcher supplied by the assignment. Read the guide and run the launcher
  with Node.js from the assigned checkout. Use a trusted project renderer when
  explicitly required. If rendering is requested and the assignment supplies
  neither option, report the missing prerequisite.
- For authorized edits, change the editable `.archify.json` first. Use the
  installed launcher for HTML and its `export-svg` command for SVG from the
  same source. Explain that the launcher has no native PNG export. Report a
  requested PNG as outstanding unless an available, authorized renderer
  actually produces it.
- For authorized rendering, finalize at showcase quality where supported. Check
  schema, references and browser receipts. Inspect the rendered layout for
  clipping, overlap, crossings and ambiguous arrows. Verify that critical
  labels remain readable.

## Boundaries

If authorized rendering is unavailable, identify the missing prerequisite and
mark rendering and visual checks unverified. Keep paths relative and outputs
in scope. Exclude private paths, secrets and temporary receipts. Never install,
update, upload or publish implicitly.

## Handoff

Return source and artifact links, evidence for key relationships, automated
results, visual observations and omissions separately. Identify any changes
the coordinator should route to `docs_writer`.
