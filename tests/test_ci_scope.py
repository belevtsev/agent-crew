"""Check which tests CI runs for a set of changed files."""

from pathlib import Path
import re
import subprocess
import sys
import unittest
from unittest.mock import patch

import yaml

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "tools"))
import ci_scope

DOCUMENTATION = ["test_build", "test_native_coordination", "test_plugin_packages", "test_skill_routing"]
INSTALLER_CASE = ("test_balanced_installer.BalancedInstallerTests."
                  "test_custom_skills_survive_install_update_and_rollback")
PAGES = {"README.md", "PRIVACY.md", "PUBLISHED_VERSION"}


def documentation_readers(sources):
    """Find quoted documentation paths in test sources. A hint, not proof that nothing else reads them."""
    pages = {f"docs/{path.name}" for path in (ROOT / "docs").glob("*.md")}
    found = set()
    for module, source in sources.items():
        # A name joined to the repository root, or a real page named anywhere, such as in a loop.
        found |= {(module, name) for name in re.findall(r"""\bROOT\s*/\s*["']([^"']+)["']""", source)
                  if name in PAGES | {"docs"}}
        found |= {(module, name) for name in re.findall(r"""["'](docs/[^"'/]+\.md)["']""", source)
                  if name in pages}
    return found


def run(*arguments, paths=b""):
    return subprocess.run([sys.executable, "-B", str(ROOT / "tools/ci_scope.py"), *arguments],
                          input=paths, capture_output=True)


class SelectionTests(unittest.TestCase):
    def ci(self, part, *paths):
        result = run("--part", part, "--null", paths=b"".join(p.encode() + b"\0" for p in paths))
        self.assertEqual(result.returncode, 0, result.stderr)
        return result.stdout.decode()

    def test_documentation_changes_select_their_readers(self):
        paths = ["README.md", "docs/install.md"]
        for added, rest, installer in (
            ([], DOCUMENTATION, "none"),
            (["docs/tools.md"], [*DOCUMENTATION, "test_archify"], "none"),
            (["docs/custom-skills.md", "PRIVACY.md", "PUBLISHED_VERSION"], DOCUMENTATION, INSTALLER_CASE),
        ):
            with self.subTest(added=added):
                changed = [*paths, *added]
                self.assertEqual(self.ci("rest", *changed), " ".join(rest) + "\n")
                self.assertEqual(self.ci("installer", *changed), installer + "\n")
                self.assertEqual(self.ci("git", *changed), "none\n")

    def test_local_use_prints_the_selection_or_leaves_the_suite_to_ci(self):
        result = run("README.md", "docs/tools.md", "docs/custom-skills.md")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout.decode().split(), [*DOCUMENTATION, "test_archify", INSTALLER_CASE])
        result = run("README.md", "tools/build.py")
        self.assertEqual((result.returncode, result.stdout), (3, b""))
        self.assertEqual(result.stderr.decode().strip(),
                         "Not documentation-only. The full suite applies and runs in CI.")

    def test_anything_else_runs_the_whole_part(self):
        for paths in (
            [], ["README.md", "tools/build.py"], ["AGENTS.md"], ["docs/brand/a.png"],
            ["docs/skill-routing.html"], ["docs/diagrams/a.md"], ["./README.md"], ["docs/../x.md"],
            ["README.md\n"], ["docs/a\nb.md"], ["docs/a\\b.md"], ["docs/a\x7f.md"], ["docs/.."],
            ["README.md", ""], ["docs/a.md\n"], ["/README.md"], ["Docs/a.md"],
        ):
            with self.subTest(paths=paths):
                self.assertFalse(ci_scope.documentation_only(paths))
                self.assertIsNone(ci_scope.selection(paths))
                for part in ("installer", "git", "rest"):
                    whole = run("--part", part, "--full").stdout.decode()
                    self.assertIn("test_", whole)
                    self.assertEqual(self.ci(part, *paths), whole)

    def test_parts_cover_every_module_once(self):
        expected = {
            "installer": ["test_balanced_installer", "test_doctor", "test_doctor_mcp", "test_doctor_profiles"],
            "git": ["test_direct_git", "test_installer", "test_isolated_git"],
        }
        found = []
        for part in ("installer", "git", "rest"):
            # Changed paths must not narrow a full run.
            result = run("--part", part, "--full", paths=b"README.md\0")
            self.assertEqual(result.returncode, 0, result.stderr)
            selected = result.stdout.decode().split()
            self.assertEqual(selected, expected.get(part, sorted(selected)))
            found += selected
        self.assertEqual(sorted(found), sorted(path.stem for path in (ROOT / "tests").glob("test_*.py")))

    def test_errors_never_look_like_an_empty_selection(self):
        for arguments, paths in (
            (("--part", "rest"), b""), (("--part", "other", "--full"), b""), ((), b""),
            (("--part", "rest", "--full", "--null"), b""), (("--part", "rest", "--full", "README.md"), b""),
            (("--full",), b""), (("--null",), b"README.md\0"),
            # A list cut off in the middle of a name.
            (("--part", "git", "--null"), b"README.md\0docs/a.md"),
        ):
            with self.subTest(arguments=arguments):
                result = run(*arguments, paths=paths)
                self.assertNotEqual(result.returncode, 0)
                self.assertEqual(result.stdout, b"")
        with patch.dict(ci_scope.PARTS, git=("test_missing",)):
            for part in ("git", "rest"):
                with self.assertRaisesRegex(ValueError, "test_missing"):
                    ci_scope.part_selectors(part)

    def test_new_reader_of_documentation_is_noticed(self):
        synthetic = {
            "test_direct": 'text = (ROOT / "README.md").read_text()',
            "test_policy": 'build.read(build.ROOT / "PRIVACY.md")',
            "test_folder": 'pages = (ROOT / "docs").glob("*.md")',
            "test_loop": 'for path in ("LICENSE", "docs/install.md"):',
            "test_generated": '(self.root / "README.md").write_text("docs/not-a-real-page.md")',
        }
        self.assertEqual(documentation_readers(synthetic), {
            ("test_direct", "README.md"), ("test_policy", "PRIVACY.md"),
            ("test_folder", "docs"), ("test_loop", "docs/install.md"),
        })
        # This module names the pages without reading them.
        readers = documentation_readers({path.stem: path.read_text(encoding="utf-8")
                                         for path in (ROOT / "tests").glob("test_*.py")
                                         if path != Path(__file__).resolve()})
        self.assertIn(("test_archify", "docs/tools.md"), readers)
        for module, page in sorted(readers):
            with self.subTest(module=module, page=page):
                selected = ci_scope.selection(["docs/any.md" if page == "docs" else page])
                self.assertIn(module, {name.split(".")[0] for name in selected})


class WorkflowTests(unittest.TestCase):
    def setUp(self):
        self.workflow = yaml.safe_load((ROOT / ".github/workflows/ci.yml").read_text(encoding="utf-8"))
        self.job = self.workflow["jobs"]["test"]

    def test_workflow_uses_the_selector(self):
        checkout = next(step for step in self.job["steps"] if "actions/checkout@" in step.get("uses", ""))
        self.assertEqual(checkout["with"].get("fetch-depth"), 2)
        step = next(step for step in self.job["steps"] if "unittest" in step.get("run", ""))
        for text in ('tools/ci_scope.py --part "$PART" --full', 'tools/ci_scope.py --part "$PART" --null',
                     "pull_request", "HEAD^2", "--no-renames -z HEAD^1 HEAD"):
            self.assertIn(text, step["run"])
        self.assertEqual(step["shell"], "bash")
        self.assertNotIn("if", step)

    def test_workflow_shape_is_unchanged(self):
        self.assertEqual(self.workflow["name"], "Validate")
        self.assertEqual(list(self.workflow["jobs"]), ["test"])
        self.assertNotIn("name", self.job)
        self.assertNotIn("if", self.job)
        self.assertEqual(self.job["strategy"]["matrix"], {
            "os": ["ubuntu-latest", "macos-latest"], "part": ["installer", "git", "rest"],
        })
        # YAML 1.1 reads the key "on" as true. No event may filter by path.
        self.assertEqual(self.workflow[True], {"pull_request": None, "push": {"branches": ["main"]}})

    def test_project_rules_name_the_selector(self):
        self.assertIn("tools/ci_scope.py", (ROOT / "AGENTS.md").read_text(encoding="utf-8"))


if __name__ == "__main__":
    unittest.main()
