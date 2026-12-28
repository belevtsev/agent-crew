"""Offline profile checks embedded in the release installer. Only report trusted labels."""

from collections import Counter
from contextlib import contextmanager
import hashlib
import json
import os
from pathlib import Path
import re
import stat
import tomllib


@contextmanager
def _directory(path):
    # Resolve every component relative to the open parent. Never traverse a
    # symlink, even if a directory changes between discovery and inspection.
    flags = os.O_DIRECTORY | os.O_NOFOLLOW
    # Parents such as /home can be searchable without being listable.
    parent = flags | getattr(os, "O_PATH", os.O_RDONLY)
    fd = os.open(path.anchor, parent)
    try:
        for index, part in enumerate(path.parts[1:], 2):
            last = index == len(path.parts)
            child = os.open(part, flags | os.O_RDONLY if last else parent, dir_fd=fd)
            os.close(fd)
            fd = child
        yield fd
    finally:
        os.close(fd)


def _read_profile_file(path):
    with _directory(path.parent) as parent:
        if not stat.S_ISREG(os.stat(path.name, dir_fd=parent, follow_symlinks=False).st_mode):
            raise ValueError
        flags = os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK | os.O_NOCTTY
        with os.fdopen(os.open(path.name, flags, dir_fd=parent), "rb") as stream:
            if not stat.S_ISREG(os.fstat(stream.fileno()).st_mode):
                raise ValueError
            limit = 16 * 1024 * 1024
            data = stream.read(limit + 1)
            if len(data) > limit:
                raise ValueError
            return data.decode()


def _mapping(value):
    if not isinstance(value, dict):
        raise ValueError
    return value


def _setting(data, key):
    if key not in data:
        return None
    value = data[key]
    if not isinstance(value, str) or not value.strip():
        raise ValueError
    return value


def _settings(path):
    def unique(pairs):
        result = dict(pairs)
        if len(result) != len(pairs):
            raise ValueError
        return result

    def invalid(_):
        raise ValueError

    try:
        source = _read_profile_file(path)
    except FileNotFoundError:
        return {}
    if path.suffix == ".toml":
        return tomllib.loads(source)
    if not source:
        return {}  # The installer accepts an empty file too, but no blank lines.
    return _mapping(json.loads(source, object_pairs_hook=unique, parse_constant=invalid))


def _codex_settings(data, expected, balanced, report):
    profile = _setting(data, "profile")
    profiles = _mapping(data.get("profiles", {}))
    active = _mapping(profiles.get(profile, {}))
    if profile and profile not in profiles:
        report("WARN", "MODEL_OVERRIDE", "The selected profile is missing from config.toml.")
    for section in (data, active):
        if "experimental_use_rmcp_client" in section:
            report("WARN", "LEGACY_SETTING", "Review obsolete experimental_use_rmcp_client.")
        if "multi_agent" in _mapping(section.get("features", {})):
            report("WARN", "LEGACY_SETTING", "Review obsolete features.multi_agent.")
        enabled = _mapping(section.get("agents", {})).get("enabled", True)
        if not isinstance(enabled, bool):
            raise ValueError
        if not enabled:
            report("WARN", "AGENTS_DISABLED", "Check agents.enabled before delegating.")
    for field, wanted in zip(("model", "model_reasoning_effort"), expected):
        if _setting(active, field) not in (None, wanted):
            report("WARN" if balanced else "INFO", "MODEL_OVERRIDE", f"The selected profile sets {field}.")
    return _setting(data, "model"), _setting(data, "model_reasoning_effort")


def _claude_settings(data):
    model = _setting(data, "model")
    settings = _mapping(data.get("modelSettings", {}))
    per_model = _mapping(settings.get(model, {}))
    effort = _setting(per_model, "effortLevel") or _setting(data, "effortLevel")
    return model, effort


def _claude_overrides(env, source, expected, balanced, report):
    for key in (
        "ANTHROPIC_MODEL", "CLAUDE_CODE_SUBAGENT_MODEL", "CLAUDE_CODE_EFFORT_LEVEL",
        "ANTHROPIC_DEFAULT_HAIKU_MODEL", "ANTHROPIC_DEFAULT_SONNET_MODEL",
        "ANTHROPIC_DEFAULT_OPUS_MODEL",
    ):
        value = str(env.get(key, "")).strip()
        main = key == "ANTHROPIC_MODEL"  # The other variables can change specialists too.
        if value and not (main and value == expected[0]):
            report("INFO" if main and not balanced else "WARN", "MODEL_OVERRIDE", f"Check {key} in {source} for a model or effort override.")


def _check_main(client, data, expected, balanced, report):
    if client == "codex":
        actual = _codex_settings(data, expected, balanced, report)
    else:
        _claude_overrides(_mapping(data.get("env", {})), "settings.json env", expected, balanced, report)
        actual = _claude_settings(data)
    if list(actual) == expected:
        report("PASS", "MAIN_SETTINGS", f"Main defaults match {expected[0]} at {expected[1]} effort.")
        return
    if None in actual:
        report("WARN" if balanced else "INFO", "MAIN_SETTINGS",
               "Main model or effort is unset. Use --balanced to install both defaults.")
    for field, current, wanted in zip(("MODEL", "EFFORT"), actual, expected):
        if current is not None and current != wanted:
            # Only --balanced asks for the release defaults.
            report("WARN" if balanced else "INFO", "MAIN_" + field, f"Configured main {field.lower()} differs from {wanted}.")


def _check_mcp(client, home, root, data, report):
    if client == "codex":
        servers = _mapping(data.get("mcp_servers", {}))
    else:
        # Claude keeps user MCP servers separately from settings.json.
        directory = root if os.environ.get("CLAUDE_CONFIG_DIR") else home
        user = _settings(directory / ".claude.json")
        servers = _mapping(user.get("mcpServers", {}))
    enabled_names = set()
    missing = deprecated = 0
    for name, server in servers.items():
        enabled = _mapping(server).get("enabled", True)
        if not isinstance(enabled, bool):
            raise ValueError
        if not enabled:
            continue
        enabled_names.add(name)
        if client == "codex":
            key = _setting(server, "bearer_token_env_var")
            if key and not os.environ.get(key, "").strip():
                missing += 1
        elif server.get("type") == "sse":
            deprecated += 1
    disabled = len(servers) - len(enabled_names)
    if disabled:
        report("INFO", "MCP_DISABLED", f"Skipped {disabled} disabled MCP server(s).")
    if missing:
        report("WARN", "MCP_TOKEN", f"Check bearer_token_env_var for {missing} unset or empty token(s).")
    if deprecated:
        report("WARN", "LEGACY_SETTING", "MCP over SSE is deprecated. Check for an HTTP endpoint.")
    report("INFO", "MCP_CONFIG", f"Found {len(servers)} user MCP server definition(s).")
    return enabled_names


def _check_claude_rule(root, expected, report):
    try:
        text = _read_profile_file(root / "rules/belevtsev-agents.md")
    except FileNotFoundError:
        report("WARN", "CLAUDE_RULE", "The balanced delegation rule is missing.")
    except (OSError, ValueError):
        report("ERROR", "CLAUDE_RULE", "Cannot safely read rules/belevtsev-agents.md.")
    else:
        if hashlib.sha256(text.encode()).hexdigest() != expected:
            report("WARN", "CLAUDE_RULE", "Review changes to rules/belevtsev-agents.md.")
        else:
            report("PASS", "CLAUDE_RULE", "The delegation rule matches this release.")


def _frontmatter(source, name_only=False):
    """Read the release's flat YAML scalars without parsing instructions or nested fields."""
    lines = iter(source.splitlines())
    if next(lines, "").rstrip() != "---":
        if name_only:
            return {}  # An unrelated Markdown document.
        raise ValueError
    fields = {}
    for line in lines:
        if line.rstrip() == "---":
            return fields
        if not line or line.startswith((" ", "#", "\t", "-")):
            continue  # Nested values, including unindented lists.
        key, colon, value = line.partition(":")
        if not colon and not name_only:
            raise ValueError
        match = re.fullmatch(r"""(['"]?)(name|model|effort)\1""", key.rstrip())
        if match and (not name_only or match[2] == "name"):
            key = match[2]
            scalar = re.fullmatch(r"""(['"]?)([][a-zA-Z0-9_.:/-]+)\1(?:\s+#.*)?""", value.strip())
            if name_only:
                return {"name": scalar[2]} if scalar else {}
            if not scalar or key in fields:
                raise ValueError
            fields[key] = scalar[2]
    if name_only:
        return {}  # Text after a horizontal rule, not metadata.
    raise ValueError


def _entries(root, kind, client, expected):
    """Match the installer's discovery scopes. For Claude roles, also enter linked directories."""
    pending = [root]
    seen = {root}
    budget = 20000
    while pending:
        directory = pending.pop()
        try:
            with _directory(directory) as fd, os.scandir(fd) as entries:
                for entry in entries:
                    budget -= 1
                    if budget < 0:
                        raise OSError  # A link can lead to a huge tree.
                    path = directory / entry.name
                    if kind == "SKILL":
                        if entry.name in expected or (not entry.name.startswith(".") and
                                (entry.is_symlink() or entry.is_dir(follow_symlinks=False))):
                            yield path / "SKILL.md", entry.name
                    elif client == "claude" and entry.is_dir():
                        # A linked directory can hold role declarations too. Visit each once.
                        target = Path(os.path.realpath(path))
                        if target not in seen:
                            seen.add(target)
                            pending.append(target)
                    elif path.suffix == (".md" if client == "claude" else ".toml"):
                        yield path, path.stem if directory == root else None
        except FileNotFoundError:
            continue


def _occupied_skill_root(root, expected):
    # Match resolve_codex_skills in the installer. Let this directory's
    # filesystem resolve each package name, including empty slots and links.
    try:
        with _directory(root) as fd:
            for name in expected:
                try:
                    os.stat(name, dir_fd=fd, follow_symlinks=False)
                except FileNotFoundError:
                    continue
                return True
    except FileNotFoundError:
        pass  # The discovery root itself is absent.
    return False


def _check_install(client, roots, kind, expected, report, legacy=False):
    declarations = Counter()
    present = set()
    locations = set()
    clean = scanned = True
    for root in roots:
        try:
            if kind == "SKILL" and client == "codex" and _occupied_skill_root(root, expected):
                locations.add(root)
            for path, slot in _entries(root, kind, client, expected):
                managed = slot in expected
                try:
                    # Personal definitions may be links. Read only their name, as the installer does.
                    source = _read_profile_file(path if managed else Path(os.path.realpath(path)))
                    if path.suffix == ".toml":
                        fields = tomllib.loads(source)
                    else:
                        fields = _frontmatter(source, name_only=not managed)
                    name = _setting(fields, "name")
                except FileNotFoundError:
                    continue
                except (OSError, ValueError, RecursionError) as error:
                    if not managed:
                        if isinstance(error, NotADirectoryError):
                            continue  # A link to a file is not a skill directory.
                        report("ERROR", "SCAN_INCOMPLETE",
                               f"Cannot safely check a possible duplicate {kind.lower()} declaration.")
                        clean = False
                        continue
                    name = None
                if name in expected:
                    declarations[name] += 1
                if (legacy and slot == "context-explorer" and name == "context_explorer"
                        and not path.is_symlink()):
                    with _directory(root) as fd:
                        try:
                            os.stat("context_explorer.toml", dir_fd=fd, follow_symlinks=False)
                        except FileNotFoundError:
                            slot = name
                if slot not in expected:
                    continue
                present.add(slot)
                if name != slot:
                    report("ERROR", kind + "_INVALID", f"{slot} is unreadable or has an invalid declaration.")
                    clean = False
                elif kind == "ROLE":
                    effort = "model_reasoning_effort" if client == "codex" else "effort"
                    for key, label, value in zip(("model", effort), ("MODEL", "EFFORT"), expected[slot]):
                        if fields.get(key) != value:
                            report("WARN", "ROLE_" + label, f"{slot} should set {key} to {value}.")
                            clean = False
        except OSError:
            report("ERROR", "SCAN_INCOMPLETE",
                   f"Cannot safely scan a {kind.lower()} directory. Check permissions and symbolic links.")
            clean = scanned = False
    if kind == "SKILL" and len(locations) > 1:
        report("ERROR", "SKILL_ROOTS", "Managed skills span both discovery roots. Keep them together.")
        clean = False
    for name in expected:
        if declarations[name] > 1:
            report("ERROR", kind + "_DUPLICATE", f"{name} is declared more than once.")
            clean = False
    missing = sorted(set(expected) - present)
    if missing and scanned:
        report("WARN", kind + "_MISSING", ", ".join(missing) + " missing from managed locations.")
    elif clean:
        label = "role assignments match" if kind == "ROLE" else "skill entry points found"
        report("PASS", kind + "S", f"{len(expected)} {label}.")
    return locations


def diagnose(client, home, root, expected, balanced, report):
    failed = False

    def emit(level, code, message):
        nonlocal failed
        if level == "ERROR":
            failed = True
        report(level, code, message)

    if client == "claude":
        _claude_overrides(os.environ, "the environment", expected["main"], balanced, emit)
    filename = "config.toml" if client == "codex" else "settings.json"
    data = None
    try:
        data = _settings(root / filename)
        _check_main(client, data, expected["main"], balanced, emit)
    except (OSError, ValueError, RecursionError):
        emit("ERROR", "MAIN_SETTINGS",
             f"Cannot safely read {filename}. Check syntax, permissions and symbolic links.")
    if client == "claude" and balanced:
        _check_claude_rule(root, expected["rule_sha256"], emit)
    enabled = set()
    if data is not None or client == "claude":
        try:
            enabled = _check_mcp(client, home, root, data, emit)
        except (OSError, ValueError, RecursionError):
            emit("ERROR", "MCP_CONFIG", "Cannot safely read the user MCP configuration.")
    skills = [root / "skills"]
    if client == "codex" and home / ".agents/skills" not in skills:
        skills.append(home / ".agents/skills")
    locations = _check_install(client, skills, "SKILL", expected["skills"], emit)
    legacy = client == "codex" and locations == {root / "skills"}
    _check_install(client, [root / "agents"], "ROLE", expected["roles"], emit, legacy)
    return set() if failed else enabled
