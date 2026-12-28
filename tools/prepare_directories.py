"""Prepare public directory packages from the balanced Agents marketplace build."""

import argparse
import json
from pathlib import Path, PurePosixPath
import re
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

if __package__:
    from . import claude_directory
else:
    import claude_directory

ROOT = Path(__file__).resolve().parents[1]
REPOSITORY = "https://github.com/belevtsev/agents-crew"
CLAUDE_DIRECTORY_NAME = "agents-crew"
CLAUDE_NAMESPACE = re.compile(rb"(?<![a-zA-Z0-9_-])agents:")
DESCRIPTION = (
    "Coordinate software changes with specialist agents. Plan and implement a change, "
    "run independent verification and code review, coordinate multiple stories in Git "
    "worktrees, or run a read-only audit."
)
SERVICE_DATA = (
    "The GitHub and Jira workflows use your existing client connections or command-line "
    "tools when requested, and those actions can send relevant data to those services. "
    "Agents includes no hosted backend, MCP server, or telemetry collector."
)
LOCAL_TOOLS = (
    "The workflows can use Git, the local shell, Node.js, and your project's tests. "
    f"{SERVICE_DATA}\n\n"
    "The Archify skill uses Node.js and tar to check and unpack a bundled copy of "
    "Archify 3.4.0 into a private temporary directory. Update checks are disabled. "
    "See [Bundled Archify](skills/archify/UPSTREAM.md) for the source and notices."
)


def marketplace_files(archive: ZipFile, client: str) -> dict[str, bytes]:
    prefix = f"agents-marketplace/plugins/{client}/"
    files = {}
    for entry in archive.infolist():
        if not entry.filename.startswith(prefix):
            continue
        name = entry.filename.removeprefix(prefix)
        path = PurePosixPath(name)
        if (
            path.is_absolute() or path.as_posix() != name or ".." in path.parts
            or any(part == ".git" for part in path.parts)
            or name in files or entry.external_attr >> 16 != 0o100644
        ):
            raise ValueError(f"unexpected marketplace entry: {entry.filename}")
        files[name] = archive.read(entry)
    return files


def listing(archive: ZipFile, client: str, version: str, commit: str, icon: bytes) -> dict[str, bytes]:
    files = marketplace_files(archive, client)
    manifest_path = f".{client}-plugin/plugin.json"
    manifest = json.loads(files[manifest_path])
    if manifest["name"] != "agents" or manifest["version"] != version.removeprefix("v"):
        raise ValueError(f"{client} manifest does not match Agents {version}")
    display_name = "Agents"
    if client == "claude":
        files = claude_directory.instructions(files, manifest)
        display_name = "Agents Crew"
        manifest["name"] = CLAUDE_DIRECTORY_NAME
    docs = f"{REPOSITORY}/blob/{commit}/docs/install.md"
    support = f"{REPOSITORY}/issues"
    manifest.update(
        homepage=REPOSITORY,
        keywords=["coding", "review", "testing", "subagents", "orchestration"],
    )
    if client == "codex":
        local_tools = LOCAL_TOOLS
        setup = (
            "Use Agents in a local Codex session with a Git checkout. The plugin installs "
            "six workflow skills. Workflows that dispatch named specialists also require the "
            "matching role-only setup and a fresh Codex session. Setup uses a POSIX shell "
            "on macOS or Linux."
        )
        manifest.update(
            requires_local_executor=True,
            interface={
                "displayName": "Agents",
                "shortDescription": "Coordinate coding teams",
                "longDescription": f"{DESCRIPTION} {setup}",
                "developerName": manifest["author"]["name"],
                "category": "Developer Tools",
                "capabilities": ["Coding workflows", "Independent review", "Read-only audits"],
                "websiteURL": REPOSITORY,
                "supportURL": support,
                "defaultPrompt": "Audit this repository's agent setup without editing.",
                "brandColor": "#BC451F",
                "composerIcon": "./icon.png",
                "logo": "./icon.png",
            },
        )
        quick_start = (
            f"Download `install.sh` and `agents.tar.gz` from [Agents {version}]"
            f"({REPOSITORY}/releases/tag/{version}). Preview the role setup first.\n\n"
            "```sh\n"
            "sh install.sh --target codex --roles-only --bundle agents.tar.gz --dry-run\n"
            "```\n\n"
            "If the preview looks correct, install the roles and start a fresh session.\n\n"
            "```sh\n"
            "sh install.sh --target codex --roles-only --bundle agents.tar.gz\n"
            "```\n\n"
            f"[Setup and verification]({docs}#match-the-native-roles-to-the-plugin)"
        )
    else:
        local_tools = (
            "The plugin includes no hooks, executable helpers or automatic downloads. "
            "Diagrams default to editable Mermaid source and need no renderer. "
            "Archify rendering is optional and requires an existing, trusted installation "
            "and your explicit request.\n\n"
            "Workflows can use Git, the local shell and your project's tests. "
            f"{SERVICE_DATA}"
        )
        setup = (
            "The plugin supplies six skills and fourteen named specialists. Use Claude Code "
            "in a Git checkout for the full coding, verification, and review workflows. "
            "Local tools and specialist roles depend on the Claude surface and session."
        )
        manifest.update(
            displayName=display_name,
            icon="./icon.png",
            documentationUrl=f"{docs}#lightweight-claude-directory-plugin",
            supportUrl=support,
            privacyPolicyUrl=f"{REPOSITORY}/blob/main/PRIVACY.md",
        )
        quick_start = (
            "Start a fresh Claude Code session in a Git checkout and try a read-only handoff.\n\n"
            "```text\n"
            "/agents:coding-team Ask agents:lookup to find the README title without editing.\n"
            "```\n\n"
            "To draft a diagram, try this command.\n\n"
            "```text\n"
            "/agents:archify Draft a Mermaid flowchart of the build process.\n"
            "```\n\n"
            f"[Setup and verification]({manifest['documentationUrl']})"
        )
    files[manifest_path] = (json.dumps(manifest, indent=2) + "\n").encode()
    files["icon.png"] = icon
    files["README.md"] = (
        f"# {display_name}\n\n{DESCRIPTION}\n\n{setup}\n\n"
        f"## Getting started\n\n{quick_start}\n\n"
        f"## Local tools and data\n\n{local_tools}\n\n"
        f"[Source]({REPOSITORY}/tree/{commit}) · [Support]({support})\n"
    ).encode()
    if client == "claude":
        namespace = f"{CLAUDE_DIRECTORY_NAME}:".encode()
        files = {name: CLAUDE_NAMESPACE.sub(namespace, data) if name.endswith(".md") else data
                 for name, data in files.items()}
        claude_directory.validate(files)
    return files


def write_files(root: Path, files: dict[str, bytes]) -> None:
    for name, data in files.items():
        target = root / name
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(data)


def prepare(package: Path, output: Path, version: str, commit: str) -> None:
    if not re.fullmatch(r"v[0-9]+\.[0-9]+\.[0-9]+", version):
        raise ValueError("expected vMAJOR.MINOR.PATCH")
    if not re.fullmatch(r"(?:[0-9a-f]{40}|[0-9a-f]{64})", commit):
        raise ValueError("expected a full commit SHA")

    brand = ROOT / "docs/brand"
    codex_icon = (brand / "agents-codex-icon.png").read_bytes()
    claude_icon = (brand / "agents-icon.png").read_bytes()
    catalog_path = ".agents/plugins/marketplace.json"
    with ZipFile(package) as archive:
        codex = listing(archive, "codex", version, commit, codex_icon)
        claude = listing(archive, "claude", version, commit, claude_icon)
        catalog = archive.read("agents-marketplace/" + catalog_path)
    marketplace = json.loads(catalog)
    plugin, = marketplace["plugins"]
    if (
        marketplace["name"] != "belevtsev-agents"
        or plugin["name"] != "agents"
        or plugin["source"] != {"source": "local", "path": "./plugins/codex"}
    ):
        raise ValueError("unexpected Codex marketplace entry")

    output.mkdir(parents=True, exist_ok=False)
    with ZipFile(output / f"agents-codex-{version}.zip", "w") as archive:
        for name, data in sorted(codex.items()):
            entry = ZipInfo(name)
            entry.create_system = 3
            entry.external_attr = 0o100644 << 16
            archive.writestr(entry, data, compress_type=ZIP_DEFLATED)
    # The Git marketplace serves the same plugin files as the directory ZIP.
    write_files(output / "codex", {catalog_path: catalog})
    write_files(output / "codex/plugins/codex", codex)
    write_files(output / "claude", claude)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--package", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--version", required=True)
    parser.add_argument("--commit", required=True)
    args = parser.parse_args()
    prepare(args.package, args.output, args.version, args.commit)


if __name__ == "__main__":
    main()
