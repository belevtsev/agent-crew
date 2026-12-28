---
name: archify
description: Draft or update an editable technical diagram from requirements, code, workflows or schemas. Use Mermaid by default. Archify rendering is optional.
---

# Archify

Follow [skill routing](../coding-team/references/skill-routing.md) for the source and output directories. A specialist reports newly discovered scope to the coordinator and never delegates.

1. Establish the reader's question, source revision, evidence, permitted edits and requested format. Distinguish observed behavior from proposed changes.
2. For a new diagram, draft readable Mermaid unless the user requests another format. Use a sequence diagram for ordered messages or a flowchart for branching behavior. Label the main path, boundaries and meaningful failures. For read-only work, return the source in the response.
3. For authorized edits, preserve the project's existing format and unrelated content. For an existing Archify source, use its schema and conventions. If the required schema is unavailable, offer a Mermaid draft and explain the gap. Never overwrite an Archify file with Mermaid.
4. Check labels, arrow directions and exceptional paths against the evidence. Return the editable source or its path. Identify any rendering or visual checks that remain unverified.

## Optional rendering

Only render on explicit request with a trusted renderer the user already has and authorizes. For Archify, use its installed guidance to verify the schema, render from the editable source, and check the resulting files. Keep sidecars and exports inside the authorized destination. Inspect any requested visual output at its intended size before claiming visual verification.

This plugin includes no renderer. Never download, install or update one. If the renderer is unavailable, deliver the editable draft and report any requested exports as outstanding. Keep private data local and never send a diagram to an online renderer.
