#!/usr/bin/env python3
"""Check the static export's default English text, excluding script payloads.

Japanese catalog text in scripts and explicitly Japanese elements is valid.
This checks rendered HTML text and accessible labels, not hydrated client data.
Run with python3 -I scripts/check-web-cjk.py [output-directory].
"""
import os
import re
import subprocess
import sys
from html.parser import HTMLParser

NON_ENGLISH = re.compile(r"[\u1100-\u11ff\u3040-\u30ff\u3130-\u318f\u3400-\u9fff\uac00-\ud7af\uf900-\ufaff\U00020000-\U0002ffff]")
VOID_TAGS = {"area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "param", "source", "track", "wbr"}


class EnglishHTML(HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.stack = []
        self.offenders = []

    def handle_starttag(self, tag, attrs):
        values = dict(attrs)
        hidden = (self.stack and self.stack[-1][1]) or tag in {"script", "style"} or "hidden" in values
        language = values.get("lang", "").lower()
        japanese = (self.stack and self.stack[-1][2]) or language == "ja" or language.startswith("ja-")
        if not hidden and not japanese:
            for key in ("alt", "title", "aria-label", "placeholder"):
                self.check(values.get(key, "") or "")
        if tag not in VOID_TAGS:
            self.stack.append((tag, hidden, japanese))

    def handle_startendtag(self, tag, attrs):
        self.handle_starttag(tag, attrs)
        if tag not in VOID_TAGS:
            self.handle_endtag(tag)

    def handle_endtag(self, tag):
        for index in range(len(self.stack) - 1, -1, -1):
            if self.stack[index][0] == tag:
                del self.stack[index:]
                break

    def handle_data(self, data):
        if not self.stack or not any(self.stack[-1][1:]):
            self.check(data)

    def check(self, text):
        if NON_ENGLISH.search(text):
            self.offenders.append(text.strip()[:100])


def find_out_dir():
    if len(sys.argv) > 1:
        return os.path.abspath(sys.argv[1])
    root = subprocess.check_output(["git", "rev-parse", "--show-toplevel"], text=True).strip()
    return os.path.join(root, "web", "out")


def main():
    out_dir = find_out_dir()
    if not os.path.isdir(out_dir):
        print(f"Missing output directory: {out_dir}. Run npm run build:static first.")
        return 2
    checked = 0
    offenders = []
    for dirpath, _, filenames in os.walk(out_dir):
        for name in filenames:
            if not name.endswith(".html"):
                continue
            checked += 1
            path = os.path.join(dirpath, name)
            parser = EnglishHTML()
            with open(path, encoding="utf-8") as source:
                parser.feed(source.read())
            parser.close()
            if parser.offenders:
                offenders.append((os.path.relpath(path, out_dir), parser.offenders))
    print(f"Checked {checked} HTML files in {out_dir}")
    for path, snippets in offenders:
        print(f"  {path}: unexpected non-English text: {snippets!r}")
    if offenders:
        return 1
    if not checked:
        print("No HTML files found. Check the static build output.")
        return 2
    print("Default English HTML passed; Japanese catalog payloads are allowed.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
