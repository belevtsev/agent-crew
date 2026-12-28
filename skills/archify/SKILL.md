---
name: archify
description: Draw or update an editable Archify diagram from requirements, code, a workflow, a schema or Mermaid. Render a local HTML viewer and check the output. Use for architecture, sequence, workflow, data flow and other technical diagrams.
---

# Archify

Resolve [skill routing](../coding-team/references/skill-routing.md) for each affected directory during discovery, diagram authoring and verification. Reuse covered scopes. A specialist reports new paths to the coordinator before proceeding and returns evidence without delegating. Apply local diagram conventions only within the requested scope.

Work from the caller's checkout. Resolve `bin/archify.mjs` next to this SKILL.md and use its absolute path in place of `<cli>`. This package includes Archify 3.4.0. Use the included CLI directly with Node.js 18 or newer. No global command, package manager, network download, or environment setup is needed for Archify.

1. Establish the question, evidence, audience and allowed outputs. Read existing diagram sources and project conventions. Distinguish verified relationships from proposals. Respect draft-only and read-only requests by answering in the response without writing files or running a renderer.
2. For a new diagram select the simplest suitable type. Use `node "<cli>" guide --draft <type>` for the matching schema, example and layout guidance. Use `node "<cli>" --reference` for upstream instructions, or append a file such as `references/authoring-defaults.md`. For repository evidence, consult `references/repository-authoring.md` and use the actual revision. Never invent source links.
3. Keep an editable `.archify.json` file. Check the main path, exception, arrow directions, labels and relative output location. Keep the output and sidecars inside the authorized directory, outside the installed skill. Preserve existing user edits.
4. Run `node "<cli>" finalize <type> <source.archify.json> <output.html> --quality showcase --json` for a showcase diagram. Match the requested quality and source metadata. Include `--repo-root <checkout>` for a repository-backed candidate. Inspect the exit status and receipt. Repair the source and rerun affected checks.
5. For SVG, use `node "<cli>" export-svg <type> <source.archify.json> <output.svg> --theme light --quality showcase --json` with the same source. Use `--theme dark` for a dark export. Check the receipt and open the SVG to inspect labels and arrow directions. The launcher unpacks its runtime temporarily, so invoke the command through the launcher. It has no native PNG export. If PNG is requested, explain this and report it as outstanding unless an already available, authorized renderer produces the file.
6. If a browser is unavailable, use `validate` and `render` for local output when permitted and report the unverified visual check. Check readability at the intended size before claiming visual review. Return links to the source and requested exports, the evidence used, and any unresolved limitations.

No remote publication, software installation, or account changes are implied. See [distribution notes](UPSTREAM.md) for the source, notices and reproducibility details.
