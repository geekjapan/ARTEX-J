#!/usr/bin/env python3
"""Focused checks for the language guard and document-link checker."""
from pathlib import Path
import runpy
import subprocess
import tempfile
import unittest

SCRIPTS = Path(__file__).resolve().parent
WEB = runpy.run_path(str(SCRIPTS / "check-web-cjk.py"))


class CheckTests(unittest.TestCase):
    def test_english_html_allows_japanese_payload_and_language_label(self):
        parser = WEB["EnglishHTML"]()
        parser.feed('<p>Hello</p><script>{"ja":"日本語"}</script>'
                    '<span lang="ja">日本語</span><style>/* 日本語 */</style>')
        self.assertEqual(parser.offenders, [])

    def test_english_html_rejects_untranslated_text_and_labels(self):
        parser = WEB["EnglishHTML"]()
        parser.feed('<p>設定</p><input aria-label="設定"><p>&#35373;&#23450;</p>')
        self.assertEqual(len(parser.offenders), 3)

    def test_deleted_source_is_skipped_but_deleted_target_is_reported(self):
        with tempfile.TemporaryDirectory() as folder:
            root = Path(folder)
            subprocess.run(["git", "init", "-q", folder], check=True)
            source = root / "README.md"
            target = root / "target.md"
            source.write_text('[target](target.md#heading)\n')
            target.write_text('# Heading\n')
            subprocess.run(["git", "add", "."], cwd=root, check=True)
            command = ["python3", "-I", str(SCRIPTS / "check-doc-links.py")]
            result = subprocess.run(command, cwd=root, capture_output=True, text=True)
            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
            target.unlink()
            result = subprocess.run(command, cwd=root, capture_output=True, text=True)
            self.assertEqual(result.returncode, 1, result.stdout + result.stderr)
            self.assertIn("target.md#heading", result.stdout)
            source.unlink()
            result = subprocess.run(command, cwd=root, capture_output=True, text=True)
            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)


if __name__ == "__main__":
    unittest.main()
