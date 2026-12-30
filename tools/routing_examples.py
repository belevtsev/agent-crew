"""Render the interactive examples as GitHub-native, expandable tables."""

from html import escape
import json
from pathlib import Path
import re

DOCS = Path(__file__).resolve().parents[1] / "docs"


def render():
    source = (DOCS / "skill-routing.html").read_text(encoding="utf-8")
    marker = '<script type="application/json" id="routing-examples">'
    data = json.loads(source.split(marker, 1)[1].split("</script>", 1)[0])
    labels = dict(re.findall(r'<option value="([a-z]+)">([^<]+)</option>', source))
    lines = [
        "<!-- Generated from skill-routing.html by tools/routing_examples.py -->",
        "# One coordinator, different project rules", "",
        "[One change](#one-change) · [Several stories](#several-stories) · [Read-only audit](#read-only-audit)",
        "",
        "Start with Agent Crew and describe the work. Expand a module to see the workflow and "
        "project guidance for each assignment. Project names are examples. "
        "The last option shows the same workflow without a matching project skill. "
        "A missing required skill holds the affected step.",
        "",
        "Roles use Codex spelling. Claude Code uses hyphens in compound names. "
        "See [how skills are selected](custom-skills.md#automatic-routing) and "
        "[how the work flows](workflows.md). To use the selectors offline, download "
        "[the self-contained viewer](skill-routing.html) with GitHub’s **Download raw file** "
        "button and open it in a browser.",
    ]
    headings = {"change": "One change", "stories": "Several stories", "audit": "Read-only audit"}
    for key, steps in data["workflows"].items():
        lines.extend(["", "## " + headings[key], "", labels[key], ""])
        for module, examples in data["examples"].items():
            lines.extend([
                "<details>", f"<summary>{escape(labels[module])}</summary>", "",
                "| Step and role | Workflow guidance | Project example |", "| --- | --- | --- |",
            ])
            for i, (step, example) in enumerate(zip(steps, examples[key], strict=True), 1):
                title, role, guidance, task = step
                name, outcome = example
                project = f"`{name}`<br>" if name else ""
                lines.append(f"| **{i}. {title}**<br>{role} | **{guidance}**<br>{task} | {project}{outcome} |")
            lines.extend(["", "</details>", ""])
    return "\n".join(lines).rstrip() + "\n"


if __name__ == "__main__":
    (DOCS / "skill-routing.md").write_text(render(), encoding="utf-8")
