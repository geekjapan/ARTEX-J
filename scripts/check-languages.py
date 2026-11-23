#!/usr/bin/env python3
"""Check the repository's English/Japanese language contract."""

import json
import re
import subprocess
from pathlib import Path


ROOT = Path(__file__).resolve().parent.parent
HANGUL = re.compile(r"[\u1100-\u11ff\u3130-\u318f\uac00-\ud7af]")
CJK = re.compile(r"[\u3400-\u9fff\u3040-\u30ff]")
RETIRED_LOCALE = re.compile(r"[.-](?:ko|zh|es)(?:[.-]|$)")


def main():
    errors = []
    paths = subprocess.check_output(
        ["git", "ls-files", "--cached", "--others", "--exclude-standard", "-z"], cwd=ROOT
    ).decode().split("\0")
    scanned = 0
    for name in filter(None, paths):
        if Path(name).parts[0] in {".codegraph", ".serena", "graphify-out"}:
            continue
        path = ROOT / name
        if not path.is_file():
            continue
        if RETIRED_LOCALE.search(path.name):
            errors.append(f"{name}: retired locale filename")
        try:
            text = path.read_text(encoding="utf-8")
        except UnicodeError:
            continue
        scanned += 1
        for number, line in enumerate(text.splitlines(), 1):
            if HANGUL.search(line):
                errors.append(f"{name}:{number}: unsupported Korean text")

    # UI strings use English source text as keys (web/src/i18n); the Japanese
    # dictionary must exist and translate every entry. Key parity across locale
    # files is enforced by web/scripts/check-i18n.mjs.
    ja_path = ROOT / "web/src/i18n/locales/ja.json"
    if not ja_path.is_file():
        errors.append("web/src/i18n/locales/ja.json: missing Japanese dictionary")
    else:
        for key, value in json.loads(ja_path.read_text(encoding="utf-8")).items():
            if not isinstance(value, str) or not value.strip():
                errors.append(f"web/src/i18n/locales/ja.json:{key}: missing Japanese text")

    match = re.search(r'SupportedLanguages\s*=\s*\[\]string\{([^}]+)\}', (ROOT / "config/config.go").read_text())
    if not match or re.findall(r'"([a-z]+)"', match[1]) != ["en", "ja"]:
        errors.append("config/config.go: supported languages must be en, ja")
    match = re.search(r'LOCALES:[^=]*=\s*\[(.*?)\];', (ROOT / "web/src/i18n/index.ts").read_text(), re.S)
    codes = re.findall(r'code:\s*"([A-Za-z-]+)"', match[1]) if match else []
    if not {"en", "ja"} <= set(codes):
        errors.append("web/src/i18n/index.ts: LOCALES must include en and ja")

    if errors:
        print("Language contract failed:")
        print("\n".join(errors))
        return 1
    print(f"English/Japanese language checks passed ({scanned} repository text files).")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
