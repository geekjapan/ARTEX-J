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


def leaves(value, prefix=""):
    if isinstance(value, dict):
        result = {}
        for key, child in value.items():
            result.update(leaves(child, f"{prefix}.{key}" if prefix else key))
        return result
    return {prefix: value}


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

    catalog_dir = ROOT / "web/messages"
    locales = {path.stem for path in catalog_dir.glob("*.json")}
    if locales != {"en", "ja"}:
        errors.append(f"web/messages: expected en and ja, found {sorted(locales)}")
    catalogs = {
        locale: leaves(json.loads((catalog_dir / f"{locale}.json").read_text()))
        for locale in ("en", "ja")
    }
    if catalogs["en"].keys() != catalogs["ja"].keys():
        errors.append("web/messages: English and Japanese keys differ")
    for key, value in catalogs["en"].items():
        if not isinstance(value, str) or not value.strip():
            errors.append(f"web/messages/en.json:{key}: missing English text")
        elif CJK.search(value):
            errors.append(f"web/messages/en.json:{key}: non-English source text")
    for key, value in catalogs["ja"].items():
        if not isinstance(value, str) or not value.strip():
            errors.append(f"web/messages/ja.json:{key}: missing Japanese text")

    declarations = (
        ("config/config.go", r'SupportedLanguages\s*=\s*\[\]string\{([^}]+)\}'),
        ("web/src/i18n/config.ts", r'LOCALES\s*=\s*\[([^\]]+)\]'),
    )
    for name, pattern in declarations:
        match = re.search(pattern, (ROOT / name).read_text())
        if not match or re.findall(r'"([a-z]+)"', match[1]) != ["en", "ja"]:
            errors.append(f"{name}: supported languages must be en, ja")

    if errors:
        print("Language contract failed:")
        print("\n".join(errors))
        return 1
    print(f"English/Japanese language checks passed ({scanned} repository text files).")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
