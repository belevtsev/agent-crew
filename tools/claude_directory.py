"""Derive the instructions-only Claude listing from the balanced marketplace."""

from pathlib import PurePosixPath
import re

import yaml

if __package__:
    from . import build
else:
    import build


TEMPLATES = build.ROOT / "platforms/claude-code/directory"
REFERENCES = "skills/coding-team/references"
OMIT = {
    "skills/archify/UPSTREAM.md", "skills/archify/bin/archify.mjs", "skills/archify/runtime.tar.gz",
    "skills/coding-team/scripts/candidate.sh", "skills/coding-team/scripts/push-scope.sh",
    "skills/coding-team/scripts/find-guidelines.mjs", "skills/coding-team/scripts/route-skills.mjs",
    f"{REFERENCES}/direct-git.md", f"{REFERENCES}/isolated-git.md", f"{REFERENCES}/roles.tsv",
}


def component(path: str, data: bytes) -> tuple[dict, str]:
    text = data.decode()
    header, separator, body = text[4:].partition("\n---\n")
    if not text.startswith("---\n") or not separator or not body.strip():
        raise ValueError(f"invalid Claude component: {path}")
    try:
        fields = yaml.safe_load(header)
    except yaml.YAMLError as error:
        raise ValueError(f"invalid Claude frontmatter: {path}") from error
    expected = {"name", "description"}
    if path.startswith("agents/"):
        name = PurePosixPath(path).stem
        expected.update({"model", "effort", "tools"})
    else:
        name = PurePosixPath(path).parent.name
        if name in build.EXPLICIT_ONLY:
            expected.add("disable-model-invocation")
    if (not isinstance(fields, dict) or fields.keys() != expected or fields["name"] != name
            or fields.get("disable-model-invocation", True) is not True):
        raise ValueError(f"unexpected Claude frontmatter: {path}")
    return fields, body.strip()


def instructions(files: dict[str, bytes], manifest: dict) -> dict[str, bytes]:
    if manifest.keys() != {"name", "description", "version", "author", "repository", "license"}:
        raise ValueError("unexpected Claude manifest fields")
    catalog = build.roles()
    roles = {build.native("claude", role) for role in catalog}
    entries = {f"agents/{role}.md" for role in roles}
    entries.update(f"skills/{skill}/SKILL.md" for skill in build.SKILLS)
    replacements = {"review", "operations", "skill-routing", "skill-routes"}
    keep = entries | {
        ".claude-plugin/plugin.json", "LICENSE", "README.md",
        f"{REFERENCES}/assignments.md", f"{REFERENCES}/review-cases.md",
        "skills/coding-teams/references/batch-execution.md",
        "skills/team-audit/references/audit-playbook.md",
        "skills/test-first/references/exceptions.md", "skills/test-first/references/findings.md",
        "skills/test-first/references/review-policy.md",
    } | {f"{REFERENCES}/{name}.md" for name in replacements}
    if changed := (keep - files.keys()) | (files.keys() - keep - OMIT):
        raise ValueError(f"missing or unexpected Claude marketplace files: {sorted(changed)}")
    result = {path: files[path] for path in keep}
    validate(result)
    for name in replacements:
        target = f"{REFERENCES}/{name}.md"
        text = build.read(TEMPLATES / f"{name}.md")
        if name == "skill-routes":
            # Keep the canonical, namespaced stage assignments from the marketplace.
            sections = re.split(r"^## Steps$", files[target].decode(), flags=re.MULTILINE)
            if len(sections) != 2:
                raise ValueError(f"expected one Steps heading in {target}")
            text = f"{text.rstrip()}\n\n## Steps{sections[1]}"
        result[target] = text.encode()

    common = build.render_text(build.read(build.ROOT / "roles/common.md").strip(), "claude", catalog)
    common = build.plugin_content("claude/agents/common.md", common.encode(), roles | build.SKILLS.keys()).decode()
    for path in entries:
        fields, body = component(path, files[path])
        name = fields["name"]
        if path == "skills/archify/SKILL.md":
            result[path] = build.read(TEMPLATES / "archify.md").encode()
            component(path, result[path])
        elif path in {"agents/diagram-writer.md", "agents/github.md"}:
            if not body.startswith(common + "\n\n"):
                raise ValueError(f"unexpected Claude role prelude in {path}")
            if name == "diagram-writer":
                fields["description"] = "Draw editable diagrams in Mermaid by default, with optional Archify rendering."
            replacement = build.read(TEMPLATES / f"{name}.md")
            result[path] = build.frontmatter(fields, f"{common}\n\n{replacement}").encode()
    return result


def validate(files: dict[str, bytes]) -> None:
    for path, data in files.items():
        if path == "icon.png":
            if len(data) >= 5 * 1024 * 1024 or not data.startswith(b"\x89PNG\r\n\x1a\n"):
                raise ValueError("expected a Claude PNG icon under 5 MiB")
        elif len(data) >= 256 * 1024 or b"\x00" in data:
            raise ValueError(f"invalid or oversized Claude directory text: {path}")
        elif re.search(r"!\s*`|```[ \t]*!", data.decode()):
            raise ValueError(f"automatic command in Claude directory text: {path}")
