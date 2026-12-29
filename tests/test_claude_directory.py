"""Consumer checks for the public, instructions-only Claude directory package."""

import json
from pathlib import Path
import posixpath
import re
import tempfile
import unittest
from zipfile import ZipFile, ZipInfo

import yaml

from tools import build, prepare_directories


class ClaudeDirectory(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.version = "v3.14.15"
        cls.commit = "a" * 64
        cls.root = Path(cls.enterClassContext(tempfile.TemporaryDirectory()))
        cls.package = cls.root / "agent-crew-plugins.zip"
        cls.package.write_bytes(build.plugin_archive(cls.version, build.payload()))
        cls.output = cls.root / "output"
        prepare_directories.prepare(cls.package, cls.output, cls.version, cls.commit)
        cls.claude = cls.output / "claude"
        cls.files = {p.relative_to(cls.claude).as_posix(): p.read_bytes()
                     for p in cls.claude.rglob("*") if p.is_file()}

    def test_only_directory_variant_is_lightweight(self):
        self.assertLess(len(self.files), 512)
        for name, content in self.files.items():
            with self.subTest(name=name):
                if name == "icon.png":
                    self.assertLess(len(content), 5 * 1024 * 1024)
                    self.assertTrue(content.startswith(b"\x89PNG\r\n\x1a\n"))
                    continue
                self.assertLess(len(content), 256 * 1024)
                self.assertTrue(name in {"README.md", "LICENSE", ".claude-plugin/plugin.json"}
                                or re.fullmatch(r"agents/[^/]+\.md|skills/[^/]+/(?:SKILL\.md|references/[^/]+\.md)", name))
                self.assertNotIn("\x00", content.decode())
        for client in ("codex", "claude"):
            with ZipFile(self.package) as source:
                prefix = f"agent-crew-marketplace/plugins/{client}/skills/"
                for path in ("archify/runtime.tar.gz", "archify/bin/archify.mjs",
                             "coding-team/scripts/candidate.sh", "coding-team/scripts/push-scope.sh"):
                    data = source.read(prefix + path)
                    if client == "codex":
                        self.assertEqual(data, (self.output / "codex/plugins/codex/skills" / path).read_bytes())

    def test_catalog_and_role_settings_match_the_marketplace(self):
        skills = {f"skills/{skill}/SKILL.md" for skill in build.SKILLS}
        agents = {f"agents/{build.native('claude', role)}.md" for role in build.roles()}
        self.assertEqual((len(skills), len(agents)), (6, 14))
        self.assertEqual({p for p in self.files if p.startswith("agents/") or p.endswith("/SKILL.md")},
                         skills | agents)
        self.assertNotIn("agents/openspec-writer.md", self.files)
        with ZipFile(self.package) as source:
            for path in skills | agents:
                with self.subTest(path=path):
                    old = source.read("agent-crew-marketplace/plugins/claude/" + path)
                    before = yaml.safe_load(old.split(b"---\n", 2)[1])
                    after = yaml.safe_load(self.files[path].split(b"---\n", 2)[1])
                    for fields in (before, after):
                        self.assertTrue(fields.pop("description").strip())
                    self.assertEqual(before, after)
        self.assertIn(b"agent-crew:diagram-writer", self.files["skills/coding-team/SKILL.md"])
        self.assertIn(b"The coordinator is orchestration-only.", self.files["skills/coding-team/SKILL.md"])
        self.assertIn(b"agent-crew:archify", self.files["agents/diagram-writer.md"])
        self.assertIn(b"`agent-crew:architect` writes every plan", self.files["skills/coding-team/SKILL.md"])
        self.assertIn(b"If unavailable, report it and hold.", self.files["skills/coding-team/SKILL.md"])
        stages = self.files["skills/coding-team/references/skill-routes.md"].decode()
        for stage in ("plan", "design"):
            self.assertRegex(stages, rf"(?m)^\| `{stage}` \|.*\| `agent-crew:architect` \|$")

    def test_instructions_are_self_contained_without_installed_helpers(self):
        for name, content in self.files.items():
            if not name.endswith(".md"):
                continue
            with self.subTest(name=name):
                text = content.decode()
                self.assertIsNone(re.search(
                    r"scripts/|\.mjs\b|\.sh\b|runtime\.tar|\$helper|\b(?:npx|uvx)\b|!`|```(?:!|sh\b|bash\b)", text))
                for link in re.findall(r"\]\(([^)#\s]+)", text):
                    if not link.startswith("https://"):
                        self.assertIn(posixpath.normpath(posixpath.join(posixpath.dirname(name), link)), self.files)
        for path in ("skills/archify/SKILL.md", "agents/diagram-writer.md", "README.md"):
            text = self.files[path].decode().lower()
            with self.subTest(path=path):
                self.assertIn("mermaid", text)
                self.assertIn("optional", text)
        review = self.files["skills/coding-team/references/review.md"].decode().lower()
        for term in ("untracked", "staged", "diff", "commit", "verification"):
            self.assertIn(term, review)
        for rule in ("for a default or detached checkout, use an authorized task branch.",
                     "for isolated work, commit only on a dedicated task branch with separate user authorization."):
            with self.subTest(rule=rule):
                self.assertIn(rule, review)
        self.assertIn(b"lease", self.files["agents/github.md"])
        self.assertIn(b"remote readback", self.files["agents/github.md"])
        self.assertIn(b"agent-crew:github", self.files["skills/coding-team/references/operations.md"])

    def test_listing_has_no_automatic_execution_or_remote_service(self):
        manifest = json.loads(self.files[".claude-plugin/plugin.json"])
        self.assertEqual(manifest["name"], "agent-crew")
        self.assertEqual(manifest["displayName"], "Agent Crew")
        self.assertEqual(manifest["repository"], "https://github.com/belevtsev/agent-crew")
        self.assertEqual(manifest["version"], self.version[1:])
        self.assertEqual(manifest["privacyPolicyUrl"],
                         "https://github.com/belevtsev/agent-crew/blob/main/PRIVACY.md")
        self.assertEqual(manifest["license"], "MIT")
        self.assertEqual(self.files["LICENSE"], (build.ROOT / "LICENSE").read_bytes())
        self.assertEqual(manifest["icon"], "./icon.png")
        self.assertFalse({"hooks", "mcpServers", "lspServers", "commands", "mods"} & manifest.keys())
        readme = self.files["README.md"].decode()
        self.assertTrue(readme.startswith("# Agent Crew\n"))
        self.assertIn("/agent-crew:coding-team Ask agent-crew:lookup", readme)
        for name, content in self.files.items():
            if name.endswith(".md"):
                self.assertNotRegex(content, rb"(?<![a-zA-Z0-9_-])agents:", name)
        self.assertGreaterEqual(len(re.sub(r"```.*?```", "", readme, flags=re.S).split()), 40)
        for term in ("GitHub", "Jira", "data"):
            self.assertIn(term, readme)

    def test_rejects_unexpected_execution_surfaces_in_source(self):
        prefix = "agent-crew-marketplace/plugins/claude/"
        for target, extra in (("hooks/hooks.json", b'{"hooks":{}}'),
                              (".claude-plugin/plugin.json", None),
                              ("skills/clarify/SKILL.md", b"\n!`echo surprise`\n"),
                              ("skills/team-audit/SKILL.md", b"\n```!\necho surprise\n```\n"),
                              ("skills/test-first/SKILL.md", b"x" * (256 * 1024))):
            with self.subTest(target=target), tempfile.TemporaryDirectory() as temp:
                src = Path(temp) / "modified.zip"
                output = Path(temp) / "listing"
                with ZipFile(self.package) as original, ZipFile(src, "w") as changed:
                    for entry in original.infolist():
                        body = original.read(entry)
                        if entry.filename == prefix + target:
                            if extra is None:
                                body = json.dumps({**json.loads(body), "hooks": "./hooks.json"}).encode()
                            else:
                                body += extra
                        changed.writestr(entry, body)
                    if prefix + target not in original.namelist():
                        item = ZipInfo(prefix + target)
                        item.external_attr = 0o100644 << 16
                        changed.writestr(item, extra)
                with self.assertRaises(ValueError):
                    prepare_directories.prepare(src, output, self.version, self.commit)
                self.assertFalse(output.exists())
