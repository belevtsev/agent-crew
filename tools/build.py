#!/usr/bin/env python3
"""Build the standalone installer and local plugin marketplace from reviewed inputs."""

from __future__ import annotations

import argparse
import gzip
import hashlib
import io
import json
import posixpath
import re
import tarfile
import tomllib
from pathlib import Path
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

import yaml

ROOT = Path(__file__).resolve().parents[1]
PLATFORMS = {"codex": "codex", "claude": "claude-code"}
SKILLS = {
    "coding-team": "Take one change from request to reviewed result",
    "coding-teams": "Coordinate several stories in isolated checkouts",
    "team-audit": "Inspect eight areas without changing the repository",
    "archify": "Draw and verify editable diagrams with bundled Archify",
    "test-first": "Prove one behavior change with red, green and a rerun",
    "clarify": "Turn an open question into a testable brief",
}
EXPLICIT_ONLY = {"team-audit", "clarify"}
ARCHIFY_SHA256 = "5a50e2d3e0dff35dda30d6926e6fbb7439e30546ab9a8088fee0c3edc514febd"
EFFORTS = {"low", "medium", "high", "xhigh", "max"}
VERSION = re.compile(r"v(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)")
ROLE_ID = re.compile(r"[a-z][a-z0-9_]*")
CAPABILITIES = ("inspect", "execute", "edit", "draft")


def digest(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def read(path: Path) -> str:
    if path.is_symlink() or not path.resolve().is_relative_to(ROOT):
        raise ValueError(f"not a local source file: {path}")
    return path.read_text(encoding="utf-8")


def native(client: str, name: str) -> str:
    return name.replace("_", "-") if client == "claude" else name


def roles() -> dict:
    catalog = tomllib.loads(read(ROOT / "roles/catalog.toml"))
    for name, spec in catalog.items():
        if (not ROLE_ID.fullmatch(name) or name in {"common", "main"}
                or not isinstance(spec, dict) or spec.keys() != {"description", "capability"}):
            raise ValueError(f"invalid role metadata for {name}")
        description = spec["description"]
        if (not isinstance(description, str) or not description.strip()
                or re.search(r"[\t\r\n]", description) or spec["capability"] not in CAPABILITIES):
            raise ValueError(f"invalid role metadata for {name}")
    return catalog


def platform(client: str, profile: str = "balanced") -> dict:
    settings = tomllib.loads(read(ROOT / "platforms" / PLATFORMS[client] / "config.toml"))
    if profile == "premium":
        baseline = tomllib.loads(read(ROOT / "evals/premium.toml"))[client]
        settings["main"] = baseline.pop("main")
        settings["assignments"].update(baseline)
    elif profile != "balanced":
        raise ValueError(f"unknown profile {profile}")
    catalog = roles()
    if settings["assignments"].keys() != catalog.keys():
        raise ValueError(f"missing or unknown {client} role assignment")
    for role, pair in {"main": settings["main"], **settings["assignments"]}.items():
        if (not ROLE_ID.fullmatch(role) or len(pair) != 2 or pair[1] not in EFFORTS
                or not re.fullmatch(r"(gpt|claude)-[a-z0-9.-]+", pair[0])
                or pair[0].startswith("gpt-") != (client == "codex")):
            raise ValueError(f"invalid assignment for {client} {role}: {pair}")
    return settings


def render_text(text: str, client: str, names: dict) -> str:
    for role in names:
        text = text.replace(f"`{role}`", f"`{native(client, role)}`")
    return text


def frontmatter(data: dict, body: str) -> str:
    fields = yaml.safe_dump(data, sort_keys=False, width=1024, allow_unicode=True)
    return f"---\n{fields}---\n\n{body.strip()}\n"


def role_prompts(catalog: dict) -> dict[str, str]:
    prompts, sources = {}, {}
    for name in ("common", *catalog):
        path = ROOT / "roles" / f"{name}.md"
        if not path.is_file():
            raise ValueError(f"missing role prompt: {name}")
        body = read(path).strip()
        if not body:
            raise ValueError(f"empty role prompt: {name}")
        if body in sources:
            raise ValueError(f"duplicate role prompt: {name} and {sources[body]}")
        prompts[name] = body
        sources[body] = name
    return prompts


def role_files(client: str, settings: dict, catalog: dict, prompts: dict[str, str]) -> tuple[dict, str]:
    files, rows = {}, []
    for key, spec in catalog.items():
        name, purpose = native(client, key), spec["description"]
        model, effort = settings["assignments"][key]
        body = f"{prompts['common']}\n\n{prompts[key]}\n"
        body = render_text(body, client, catalog)
        values = {"name": name, "description": purpose, "model": model}
        capability = spec["capability"]
        if client == "codex":
            values.update(model_reasoning_effort=effort, developer_instructions=body)
            config = "".join(f"{k} = {json.dumps(v, ensure_ascii=False)}\n" for k, v in values.items())
            if capability == "draft":
                config += "\n[features]\nshell_tool = false\napps = false\nplugins = false\n"
            if tomllib.loads(config)["developer_instructions"] != body:
                raise ValueError(f"role failed to round-trip: {key}")
            files[f"{client}/agents/{name}.toml"] = config
        else:
            values.update(effort=effort, tools=settings["tools"][capability])
            files[f"{client}/agents/{name}.md"] = frontmatter(values, body)
        rows.append("\t".join((client, name, model, effort, purpose)) + "\n")
    return files, "".join(rows)


def skill_files(client: str, catalog: dict) -> dict[str, str]:
    files = {}
    for name, summary in SKILLS.items():
        base = ROOT / "skills" / name
        dest = f"{client}/skills/{name}"
        entry = read(base / "SKILL.md")
        if not entry.startswith("---\n") or "\n---\n" not in entry[4:]:
            raise ValueError(f"missing frontmatter: {name}")
        meta, body = entry[4:].split("\n---\n", 1)
        header = yaml.safe_load(meta)
        if (set(header) != {"name", "description"} or header["name"] != name
                or not 1 <= len(header["description"].strip()) <= 1024):
            raise ValueError(f"invalid skill metadata for {name}")
        if client == "codex":
            files[f"{dest}/agents/openai.yaml"] = yaml.safe_dump({
                "interface": {"display_name": name.replace("-", " ").title(),
                              "short_description": summary},
                "policy": {"allow_implicit_invocation": name not in EXPLICIT_ONLY},
            }, sort_keys=False)
        elif name in EXPLICIT_ONLY:
            header["disable-model-invocation"] = True
        files[f"{dest}/SKILL.md"] = frontmatter(header, render_text(body, client, catalog))
        if name == "coding-team":
            for script in ("find-guidelines.mjs", "route-skills.mjs", "candidate.sh", "push-scope.sh"):
                files[f"{dest}/scripts/{script}"] = read(base / "scripts" / script)
        if name == "archify":
            files[f"{dest}/UPSTREAM.md"] = read(base / "UPSTREAM.md")
            launcher = read(base / "bin/archify.mjs")
            if f"const expected = '{ARCHIFY_SHA256}';" not in launcher:
                raise ValueError("Archify launcher does not match the pinned runtime")
            files[f"{dest}/bin/archify.mjs"] = launcher
        for path in sorted(base.glob("references/*.md")):
            files[f"{dest}/references/{path.name}"] = render_text(read(path), client, catalog)
    for path, content in files.items():
        for link in re.findall(r"\]\(([^)#\s]+)(?:#[^)]*)?\)", content):
            resolved = posixpath.normpath(posixpath.join(posixpath.dirname(path), link))
            if not link.startswith("https://") and resolved not in files:
                raise ValueError(f"broken reference in {path}: {link}")
    return files


def defaults(settings: dict, catalog: dict) -> dict[str, str]:
    """Render public defaults from the same assignments as the native roles."""
    codex, codex_effort = settings["codex"]["main"]
    claude, claude_effort = settings["claude"]["main"]
    config = {
        "model": claude,
        "modelSettings": {claude: {"effortLevel": claude_effort}},
    }
    header = (
        "# Delegation for belevtsev/agent-crew\n\n"
        "For the following installed roles, the role definition takes precedence over any "
        "general preference to run all subagents on one model. When calling `Agent`, omit "
        "`model` and `effort` so Claude Code uses each role’s declared settings. "
        "If a required model is unavailable, ask before substituting. "
        "Leave all other agents under their existing rules.\n\n"
    )
    return {
        "settings/main.tsv": "".join(
            "\t".join((client, *config_data["main"])) + "\n"
            for client, config_data in settings.items()
        ),
        "settings/codex.toml": (
            f'model = "{codex}"\nmodel_reasoning_effort = "{codex_effort}"\n'
        ),
        "settings/claude.json": json.dumps(config, indent=2) + "\n",
        "settings/claude-rules.md": header + "".join(
            f"- `{native('claude', name)}`\n" for name in catalog
        ),
        "settings/merge_settings.py": read(ROOT / "installer/merge_settings.py"),
    }


def payload(profile: str = "balanced") -> dict[str, bytes]:
    catalog = roles()
    prompts = role_prompts(catalog)
    settings = {client: platform(client, profile) for client in PLATFORMS}
    files = defaults(settings, catalog)
    rows = []
    for client in PLATFORMS:
        agents, table = role_files(client, settings[client], catalog, prompts)
        files.update(agents)
        files.update(skill_files(client, catalog))
        files[f"{client}/skills/coding-team/references/roles.tsv"] = table
        rows.append(table)
    files["roles.tsv"] = "".join(rows)
    result = {path: content.encode() for path, content in files.items()}
    license_file = ROOT / "LICENSE"
    if license_file.is_symlink() or not license_file.is_file() or not license_file.stat().st_size:
        raise ValueError("expected a nonempty local LICENSE")
    result["LICENSE"] = license_file.read_bytes()
    runtime = ROOT / "skills/archify/runtime.tar.gz"
    if runtime.is_symlink() or not runtime.resolve().is_relative_to(ROOT):
        raise ValueError("expected a local Archify runtime")
    archive_bytes = runtime.read_bytes()
    if digest(archive_bytes) != ARCHIFY_SHA256:
        raise ValueError("Archify runtime checksum mismatch")
    for client in PLATFORMS:
        result[f"{client}/skills/archify/runtime.tar.gz"] = archive_bytes
    result["manifest.tsv"] = "".join(
        f"{digest(result[path])}\t{path}\n" for path in sorted(result)
    ).encode()
    return result


def archive(files: dict[str, bytes]) -> bytes:
    # Fixed header, order, ownership, permissions and timestamps for identical builds.
    data = io.BytesIO()
    with gzip.GzipFile(filename="", mode="wb", fileobj=data, mtime=0, compresslevel=9) as gz:
        with tarfile.open(mode="w|", fileobj=gz, format=tarfile.USTAR_FORMAT) as tar:
            for name, contents in sorted(files.items()):
                if not re.fullmatch(r"[a-zA-Z0-9_./-]+", name) or ".." in name or name.startswith("/"):
                    raise ValueError(f"unexpected payload path {name}")
                member = tarfile.TarInfo(name)
                member.size, member.mode = len(contents), 0o644
                tar.addfile(member, io.BytesIO(contents))
    return data.getvalue()


def roster() -> str:
    clients = [platform(client) for client in PLATFORMS]
    lines = ["| Assignment | Codex | Claude Code |", "| --- | --- | --- |"]
    for name in ["main", *roles()]:
        role = "Main session (`--balanced`)" if name == "main" else f"`{name}`"
        fields = [role]
        for settings in clients:
            model, effort = settings["main"] if name == "main" else settings["assignments"][name]
            fields.append(f"`{model}` · {effort}")
        lines.append("| " + " | ".join(fields) + " |")
    return "\n".join(lines)


def doctor_catalog(files: dict[str, bytes]) -> dict:
    """Use the exact native assignments in this build, including premium controls."""
    clients = {}
    for row in files["settings/main.tsv"].decode().splitlines():
        client, model, effort = row.split("\t")
        clients[client] = {"main": [model, effort], "roles": {}, "skills": sorted(SKILLS)}
    for row in files["roles.tsv"].decode().splitlines():
        client, role, model, effort, _ = row.split("\t")
        clients[client]["roles"][role] = [model, effort]
    clients["claude"]["rule_sha256"] = digest(files["settings/claude-rules.md"])
    return clients


def render(version: str, files: dict[str, bytes]) -> tuple[bytes, bytes]:
    if not VERSION.fullmatch(version):
        raise ValueError("expected vMAJOR.MINOR.PATCH")
    bundle = archive(files)
    source = read(ROOT / "installer/install.sh.in")
    for marker in ("@VERSION@", "@SHA256@", "@DOCTOR@", "@DOCTOR_CATALOG@"):
        if source.count(marker) != 1:
            raise ValueError(f"expected one {marker} marker in the installer")
    doctor = "\n".join(read(ROOT / "installer" / module) for module in ("doctor.py", "doctor_mcp.py"))
    if "AGENTS_DOCTOR" in doctor.splitlines():
        raise ValueError("doctor source collides with the installer heredoc")
    script = source.replace("@VERSION@", version).replace("@SHA256@", digest(bundle))
    script = script.replace("@DOCTOR_CATALOG@", repr(doctor_catalog(files))).replace("@DOCTOR@", doctor)
    return script.encode(), bundle


def plugin_content(path: str, data: bytes, names: set[str]) -> bytes:
    """Scope references, leaving the component names and relative file paths intact."""
    if path == "claude/skills/coding-team/references/roles.tsv":
        return b"".join(row.replace(b"claude\t", b"claude\tagent-crew:", 1)
                        for row in data.splitlines(keepends=True))
    if not path.endswith(".md") or path.endswith("/UPSTREAM.md"):
        return data
    text = data.decode()
    for name in names:
        text = text.replace(f"`{name}`", f"`agent-crew:{name}`")
    if path == "claude/skills/coding-team/references/assignments.md":
        text += ("\nWhen calling `Agent`, use the full `agent-crew:` role name and omit `model` and `effort` "
                 "so the role’s declared settings apply.\n")
    return text.encode()


def plugin_archive(version: str, files: dict[str, bytes]) -> bytes:
    """Build one local marketplace with a separate component root for each host."""
    owner = {"name": "Pavlo Belevtsev", "url": "https://github.com/belevtsev"}
    repository = owner["url"] + "/agent-crew"
    description = "Coordinate coding, verification and independent review with specialist agents."
    manifest = {
        "name": "agent-crew", "version": version.removeprefix("v"), "description": description,
        "author": owner, "repository": repository, "license": "MIT",
    }
    marketplace = "agent-crew"
    metadata = {
        ".agents/plugins/marketplace.json": {
            "name": marketplace, "interface": {"displayName": "Agent Crew"},
            "plugins": [{
                "name": "agent-crew", "source": {"source": "local", "path": "./plugins/codex"},
                "policy": {"installation": "AVAILABLE", "authentication": "ON_INSTALL"},
                "category": "Developer Tools",
            }],
        },
        ".claude-plugin/marketplace.json": {
            "name": marketplace, "owner": owner,
            "metadata": {"description": description, "version": manifest["version"]},
            "plugins": [{"name": "agent-crew", "source": "./plugins/claude", "description": description}],
        },
        "plugins/codex/.codex-plugin/plugin.json": {**manifest, "skills": "./skills/"},
        "plugins/claude/.claude-plugin/plugin.json": manifest,
    }
    members = {name: (json.dumps(value, indent=2) + "\n").encode() for name, value in metadata.items()}
    setup = {
        "codex": "Use the matching installer and archive for the native roles. Preview the change with "
                 "`--dry-run` first, especially when replacing a standalone installation.\n\n"
                 "```sh\nsh install.sh --target codex --roles-only --bundle agent-crew.tar.gz\n```\n\n"
                 "Start a new Codex session and choose the `agent-crew:coding-team` skill.",
        "claude": "Start a new Claude Code session and run `/agent-crew:coding-team` with a request. "
                  "The plugin supplies the specialist roles, including `agent-crew:reviewer`.",
    }
    for client, instructions in setup.items():
        root = "plugins/" + client
        members[f"{root}/LICENSE"] = files["LICENSE"]
        members[f"{root}/README.md"] = (
            f"# Agent Crew\n\n{description} Use one workflow for a feature or fix, coordinate several "
            f"stories, or run a read-only audit.\n\n{instructions}\n\n"
            f"[Installation and verification]({repository}/blob/main/docs/install.md#install-from-a-local-marketplace)\n"
        ).encode()
    skill_names = set(SKILLS)
    claude_names = skill_names | {native("claude", role) for role in roles()}
    for path, data in files.items():
        if path.startswith("codex/skills/"):
            members["plugins/" + path] = plugin_content(path, data, skill_names)
        elif path.startswith(("claude/agents/", "claude/skills/")):
            members["plugins/" + path] = plugin_content(path, data, claude_names)

    output = io.BytesIO()
    with ZipFile(output, "w") as package:
        for name, data in sorted(members.items()):
            member = ZipInfo("agent-crew-marketplace/" + name)
            member.create_system = 3
            member.external_attr = 0o100644 << 16
            package.writestr(member, data, compress_type=ZIP_DEFLATED)
    return output.getvalue()


def build(version: str, output: Path, profile: str) -> None:
    files = payload(profile)
    script, bundle = render(version, files)
    assets = [("agent-crew.tar.gz", bundle, 0o644), ("install.sh", script, 0o755)]
    if profile == "balanced":
        assets.append(("agent-crew-plugins.zip", plugin_archive(version, files), 0o644))
    output.mkdir(parents=True, exist_ok=True)
    for filename, _, _ in assets:
        path = output / filename
        if path.is_symlink():
            raise ValueError(f"refusing symlink: {path}")
    for filename, data, mode in assets:
        path = output / filename
        path.write_bytes(data)
        path.chmod(mode)
        print(f"{digest(data)}  {filename}")


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--version", default="v0.0.0")
    parser.add_argument("--output", type=Path, default=ROOT / "dist")
    parser.add_argument("--profile", choices=["balanced", "premium"], default="balanced",
                        help="premium is an evaluation-only comparison")
    parser.add_argument("--roster", action="store_true", help="print the README table only")
    args = parser.parse_args()
    if args.roster:
        print(roster())
    else:
        build(args.version, args.output, args.profile)


if __name__ == "__main__":
    main()
