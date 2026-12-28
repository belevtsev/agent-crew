"""Exercise the installed project-guideline search in real Git worktrees."""

import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

from tools import build


class GuidelineTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.payload = build.payload()

    def test_coordinator_contract_reaches_both_clients(self):
        for client in build.PLATFORMS:
            base = f"{client}/skills/coding-team"
            guide = self.payload[f"{base}/references/skill-routing.md"].decode()
            self.assertIn("find-guidelines.mjs", guide)
            self.assertIn(f"{base}/scripts/find-guidelines.mjs", self.payload)
            for term in ("Even without links or skills", "native search from root through each directory",
                         "CONTRIBUTING.md", ".github", "README", "nested docs/", "ADR", "regardless of case",
                         "accepted decisions unless superseded", "source and CI", "skip symlinks",
                         "Optional [installed helper]", "lists filenames only", "incomplete searches"):
                self.assertIn(term, guide)

    def setUp(self):
        tmp = tempfile.TemporaryDirectory(prefix="project guidelines ")
        self.addCleanup(tmp.cleanup)
        self.work = Path(tmp.name)
        self.root = self.work / "checkout"
        self.root.mkdir()
        self.git("init", "-q")

    def git(self, *args):
        return subprocess.run(["git", *args], cwd=self.root, check=True, capture_output=True).stdout

    def write(self, name, body="This text must never appear in a filename inventory."):
        file = self.root / name
        file.parent.mkdir(parents=True, exist_ok=True)
        file.write_text(body, encoding="utf-8")
        return file

    def search(self, module, *, client="codex", valid=True, cwd=None, env=None):
        node = shutil.which("node")
        if not node:
            self.skipTest("Node.js is required for the optional inventory helper")
        script = self.work / f"{client}.mjs"
        script.write_bytes(self.payload[f"{client}/skills/coding-team/scripts/find-guidelines.mjs"])
        result = subprocess.run([node, str(script), module], cwd=cwd or self.root, env=env,
                                text=True, capture_output=True, timeout=15)
        if not valid:
            self.assertNotEqual(result.returncode, 0)
            self.assertFalse(result.stdout)
            self.assertIn("native search", result.stderr)
            self.assertNotIn("private-path", result.stderr)
            return
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertNotIn("This text must never appear", result.stdout)
        return json.loads(result.stdout)

    def test_unlinked_documents_on_the_affected_path_only(self):
        shared = ["CONTRIBUTING.md", ".github/CONTRIBUTING.md", "readme.rst",
                  "docs/quality/Review Guide.md", "architecture/decisions/001-retries.adoc",
                  "ADRs/0001-checks.md", "ADR-002-retry.md"]
        local = ["systems/README.md", "systems/docs/policy.txt", "systems/order flow/Readme.MD",
                 "systems/.github/CONTRIBUTING.md", "systems/order flow/.github/CONTRIBUTING.md",
                 "systems/order flow/CONTRIBUTING.md", "systems/order flow/adr/42.md",
                 "systems/order flow/docs/guide.mdx", "systems/order flow/src/README"]
        for name in shared:
            self.write(name)
        self.git("add", "--force", ".")
        for name in local + ["systems/order flow-extra/README.md", "systems/other/docs/check.md",
                             "elsewhere/README.md", "systems/other/.github/CONTRIBUTING.md",
                             "systems/order flow/private/policy.md",
                             "docs/assets/poster.png", "docs/ignored.md", "docs/run.sh",
                             ".agents/skills/extra/SKILL.md"]:
            self.write(name)
        self.write(".gitignore", "docs/ignored.md\n")
        self.git("add", "-f", "systems/.github/CONTRIBUTING.md")
        before = self.git("status", "--porcelain=v1", "-uall")
        for client in build.PLATFORMS:
            self.assertEqual(self.search("systems/order flow/src", client=client), sorted(shared + local))
            self.assertEqual(self.search(".", client=client), sorted(shared))
        self.assertEqual(self.git("status", "--porcelain=v1", "-uall"), before)

    def test_git_warning_cannot_produce_a_partial_success(self):
        # Simulate the zero-exit permission warning even under a privileged runner.
        stub = self.work / "git"
        stub.write_text("#!/bin/sh\ncase \"$*\" in *rev-parse*) pwd -P ;;\n*ls-files*)\n"
                        "  printf 'README.md\\000'\n"
                        "  echo 'warning: cannot open private-path' >&2\nesac\nexit 0\n")
        stub.chmod(0o755)
        self.write("README.md")
        self.search(".", valid=False, env={**os.environ, "PATH": f"{self.work}:{os.environ['PATH']}"})

    def test_pathspec_environment_and_filesystem_spelling(self):
        self.write("Services/Orders/docs/notes.md")
        expected = ["Services/Orders/docs/notes.md"]
        for mode in ("LITERAL", "NOGLOB"):
            env = {**os.environ, f"GIT_{mode}_PATHSPECS": "1"}
            self.assertEqual(self.search("Services/Orders", env=env), expected)
        if (self.root / "services/orders").is_dir():
            self.assertEqual(self.search("services/orders"), expected)
        else:
            self.search("services/orders", valid=False)

    def test_redirected_git_and_nested_checkouts_require_separate_searches(self):
        self.write("CONTRIBUTING.md")
        self.write("nested/README.md")
        self.write("nested/src/ADR-001.md")
        self.git("init", "-q", "nested")
        nested = self.root / "nested"
        redirected = {**os.environ, "GIT_DIR": str(nested / ".git"), "GIT_WORK_TREE": str(nested)}
        self.search(".", valid=False, env=redirected)
        for module in ("nested", "nested/src"):
            self.search(module, valid=False)
        self.assertEqual(self.search("src", cwd=nested), ["README.md", "src/ADR-001.md"])
        self.assertEqual(self.search("."), ["CONTRIBUTING.md"])

    def test_changes_inside_a_documentation_tree_keep_its_guidance(self):
        self.write("docs/decisions/004-replay.md")
        self.write("docs/quality/fixtures.rst")
        self.write("docs/archive/superseded.md")
        self.assertEqual(self.search("docs/decisions"), self.search("."))
        self.assertEqual(len(self.search("docs")), 3)

    def test_no_stale_results_or_links_outside_checkout(self):
        target = self.work / "outside"
        target.mkdir()
        (target / "secret.md").write_text("External guidance")
        self.write("part/docs/removed.md")
        self.git("add", "--force", ".")
        self.assertEqual(self.search("part"), ["part/docs/removed.md"])
        (self.root / "part/docs/removed.md").unlink()
        (self.root / "part/docs/alias.md").symlink_to(target / "secret.md")
        (self.root / "part/adr").symlink_to(target, target_is_directory=True)
        self.assertEqual(self.search("part"), [])
        self.write("part/docs/current.md")
        self.assertEqual(self.search("part"), ["part/docs/current.md"])
        # A tracked directory may have become a symlink since the index was written.
        (self.root / "part/docs/alias.md").unlink()
        self.write("part/docs/secret.md")
        self.git("add", "--force", "part/docs")
        shutil.rmtree(self.root / "part/docs")
        (self.root / "part/docs").symlink_to(target, target_is_directory=True)
        self.assertEqual(self.search("part"), [])

    def test_invalid_paths_and_unavailable_checkout_report_failure(self):
        self.write("pkg/README.md")
        for value in ("", "..", "pkg/../x", "/tmp", "pkg/*", "a//b", "a\\b", ":(glob)**", "pkg/README.md"):
            self.search(value, valid=False)
        (self.root / "aliased").symlink_to(self.root / "pkg", target_is_directory=True)
        self.search("aliased", valid=False)
        self.search(".", cwd=self.root / "pkg", valid=False)
        self.search(".", cwd=self.work, valid=False)
