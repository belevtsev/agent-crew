"""Exercise the isolated settings merger with disposable snapshots."""

from pathlib import Path
import stat
import subprocess
import sys
import tempfile
import unittest


HELPER = Path(__file__).resolve().parents[1] / "installer" / "merge_settings.py"
CODEX = b'model = "gpt-6.2-sol"\nmodel_reasoning_effort = "high"\n'
CLAUDE = b'{"model":"claude-sonnet-5-6","modelSettings":{"claude-sonnet-5-6":{"effortLevel":"high"}}}'
GEMINI = b'{"model":{"name":"gemini-3-pro-preview"}}'
DIAGNOSTIC = b"agent-crew installer: could not merge settings\n"


class MergeSettingsTests(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.root = Path(directory.name)
        self.output = self.root / "output"

    def run_merge(self, client, snapshot, *, template=None):
        release = self.root / "release"
        source = self.root / "snapshot"
        if template is None:
            template = {"codex": CODEX, "claude": CLAUDE, "gemini": GEMINI}[client]
        release.write_bytes(template)
        source.write_bytes(snapshot)
        result = subprocess.run(
            [sys.executable, "-I", "-S", "-B", str(HELPER), client,
             str(release), str(source), str(self.output)],
            capture_output=True, check=False, cwd=self.root, timeout=10,
        )
        self.assertEqual(source.read_bytes(), snapshot)
        self.assertEqual(release.read_bytes(), template)
        self.assertEqual(result.stdout, b"")
        return result

    def assert_merge(self, client, snapshot, expected, **kwargs):
        result = self.run_merge(client, snapshot, **kwargs)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stderr, b"")
        self.assertEqual(self.output.read_bytes(), expected)
        self.assertEqual(stat.S_IMODE(self.output.stat().st_mode), 0o600)
        self.output.unlink()

    def assert_rejected(self, client, snapshot, **kwargs):
        result = self.run_merge(client, snapshot, **kwargs)
        self.assertEqual(result.returncode, 1)
        self.assertEqual(result.stderr, DIAGNOSTIC)
        self.assertFalse(self.output.exists())

    def test_codex_changes_only_root_scalars_with_quoted_keys_and_crlf(self):
        unrelated = (
            b'token = "private-placeholder"\r\n'
            b'"a=b" = { model = "inline" }\r\n'
            b'notes = """first line\r\n'
            b'model = "inside multiline"\r\n'
            b'[fake.table]\r\n'
            b'escaped delimiter: \\"""\r\n'
            b'five end quotes: """""\r\n'
            b"attachment = '''\r\n[another.fake.table]\r\nmodel = 'literal'\r\n'''\r\n"
            b'list = [\r\n  { model = "array member" }, # ]\r\n  -nan, 1e-234,\r\n]\r\n'
        )
        tail = (
            b'[profiles.work]\r\nmodel = "profile model"\r\n'
            b'model_reasoning_effort = "profile effort"\r\n'
            b'[plugins.example]\r\nenabled = true'
        )
        original = (unrelated + b'"mo\\u0064el" = \'root old\'  # explanatory\r\n'
                    b"'model_reasoning_effort'\t=\t'''\r\nold effort'''\t# keep\r\n" + tail)
        expected = (unrelated + b'"mo\\u0064el" = "gpt-6.2-sol"  # explanatory\r\n'
                    b"'model_reasoning_effort'\t=\t\"high\"\t# keep\r\n" + tail)
        self.assert_merge("codex", original, expected)
        self.assert_merge("codex", expected, expected)

    def test_codex_inserts_missing_root_defaults_before_first_real_table(self):
        header = b'# config\r\nnotes = """\r\n[[not.a.table]]\r\n"""\r\n'
        tail = b'  [[profiles.work]] # first real table\r\nmodel = "profile"\r\n'
        self.assert_merge("codex", header + tail, header + CODEX.replace(b"\n", b"\r\n") + tail)
        self.assert_merge("codex", b'count = 3 # comment', b'count = 3 # comment\n' + CODEX)
        self.assert_merge("codex", b'model = "old"', CODEX)

    def test_codex_semantic_no_op_preserves_literal_spelling_and_line_endings(self):
        original = b"'model' = 'gpt-6.2-sol'\r\nmodel_reasoning_effort = \"h\\u0069gh\" # original"
        self.assert_merge("codex", original, original)

    def test_codex_invalid_duplicate_and_ambiguous_input_fails_closed(self):
        for original in (
            b'model = "private-placeholder"\n"mo\\u0064el" = "duplicate"\n',
            b'model = "private-placeholder\n',
            b'model = ["private-placeholder"]',
            b'model.variant = "private-placeholder"',
            b'[model_reasoning_effort]\noption = "private-placeholder"',
            b'[plugins]\n"name" = true\nname = false',
            b'\xff',
        ):
            with self.subTest(original=original):
                self.assert_rejected("codex", original)

    def test_claude_changes_only_target_values_preserving_escape_and_number_tokens(self):
        original = (
            b' \r\n{ "m\\u006fdel" : "custom-model", "token" : "private-placeholder",\r\n'
            b'  "modelSettings": {"custom-model":{"effortLevel":"leave alone"},\r\n'
            b'  "claude-sonnet-5-6":{"other":-0,"effort\\u004cevel":"custom-effort"}},\r\n'
            b'  "deep":{"model":"inside","precision":1.2345678901234567890e+99999},\r\n'
            b'  "manyDigits": ' + b"7" * 4500 + b', "plugins": [true, null, "\\ud800"]}\t\r\n'
        )
        expected = original.replace(b'"custom-model",', b'"claude-sonnet-5-6",', 1)
        expected = expected.replace(b'"custom-effort"', b'"high"')
        self.assert_merge("claude", original, expected)
        self.assert_merge("claude", expected, expected)

    def test_claude_inserts_missing_settings_at_each_level(self):
        cases = (
            (b"{ }", b'{"model": "claude-sonnet-5-6", "modelSettings": '
             b'{"claude-sonnet-5-6": {"effortLevel": "high"}} }'),
            (b'{"model": "old", "modelSettings":{"another":true}}',
             b'{"model": "claude-sonnet-5-6", "modelSettings":{"another":true, '
             b'"claude-sonnet-5-6": {"effortLevel": "high"}}}'),
            (b'{"model": "claude-sonnet-5-6", "modelSettings":{"claude-sonnet-5-6": {"other":[]}}}',
             b'{"model": "claude-sonnet-5-6", "modelSettings":{"claude-sonnet-5-6": '
             b'{"other":[], "effortLevel": "high"}}}'),
        )
        for original, expected in cases:
            with self.subTest(original=original):
                self.assert_merge("claude", original, expected)

    def test_claude_semantic_no_op_preserves_escaped_values(self):
        original = CLAUDE.replace(b"sonnet", b"s\\u006fnnet").replace(b"high", b"h\\u0069gh")
        self.assert_merge("claude", original, original)

    def test_claude_malformed_duplicate_and_ambiguous_input_fails_closed(self):
        for original in (
            b'{"model":"private-placeholder","m\\u006fdel":"duplicate"}',
            b'{"plugins":{"name":"private-placeholder","name":[]}}',
            b'{"modelSettings":{"claude-sonnet-5-6":{"effortLevel":[],"effort\\u004cevel":true}}}',
            b'{"model":null}',
            b'{"modelSettings":[]}',
            b'{"modelSettings":{"claude-sonnet-5-6":false}}',
            b'{"modelSettings":{"claude-sonnet-5-6":{"effortLevel":{}}}}',
            b'{"token":"private-placeholder","invalid":NaN}',
            b'{"token":"private-placeholder"} {}',
            b'{"token":"private-placeholder",}',
            b'["private-placeholder"]',
            b'\xff',
        ):
            with self.subTest(original=original):
                self.assert_rejected("claude", original)

    def test_release_templates_supply_values_and_must_have_exact_shape(self):
        self.assert_merge("codex", CODEX, b'model = "future"\nmodel_reasoning_effort = "medium"\n',
                          template=b'model = "future"\nmodel_reasoning_effort = "medium"\n')
        self.assert_merge("claude", b"{}", b'{"model": "future", "modelSettings": '
                          b'{"future": {"effortLevel": "medium"}}}',
                          template=b'{"model":"future","modelSettings":{"future":{"effortLevel":"medium"}}}')
        self.assert_rejected("codex", CODEX, template=CODEX + b'other = "private-placeholder"\n')
        self.assert_rejected("codex", CODEX, template=b'model = "private-placeholder"\n')
        self.assert_rejected("claude", CLAUDE, template=CLAUDE[:-1] + b',"other":"private-placeholder"}')
        self.assert_rejected("claude", CLAUDE, template=b'{"model":"private-placeholder","modelSettings":{}}')

    def test_output_already_present_or_symlink_is_never_replaced(self):
        kept = b"private-placeholder"
        self.output.write_bytes(kept)
        result = self.run_merge("codex", CODEX)
        self.assertEqual((result.returncode, result.stderr), (1, DIAGNOSTIC))
        self.assertEqual(self.output.read_bytes(), kept)
        self.output.unlink()

        destination = self.root / "destination"
        self.output.symlink_to(destination)
        result = self.run_merge("claude", CLAUDE)
        self.assertEqual((result.returncode, result.stderr), (1, DIAGNOSTIC))
        self.assertEqual(self.output.readlink(), destination)
        self.assertFalse(destination.exists())

    def test_gemini_merges_only_model_name_and_rejects_malformed(self):
        self.assert_merge(
            "gemini",
            b'{"theme":"dark","model":{"maxSessionTurns":50,"name":"gemini-2.5-flash"},"mcpServers":{}}',
            b'{"theme":"dark","model":{"maxSessionTurns":50,"name":"gemini-3-pro-preview"},"mcpServers":{}}',
        )
        self.assert_merge(
            "gemini",
            b'{"theme":"dark"}',
            b'{"theme":"dark", "model": {"name": "gemini-3-pro-preview"}}',
        )
        for original in (
            b'{"model":"gemini-2.5-flash"}',
            b'{"model":[]}',
            b'{"model":{"name":null}}',
            b'{"model":{"name":123}}',
            b'{"theme":"dark",}',
            b'["not-an-object"]',
        ):
            with self.subTest(original=original):
                self.assert_rejected("gemini", original)
        self.assert_rejected("gemini", b"{}", template=b'{"model":{}}')
        self.assert_rejected("gemini", b"{}", template=b'{"model":{"name":"x","extra":"y"}}')
