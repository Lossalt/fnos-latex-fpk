#!/usr/bin/env python3
"""Copy the HTTP insecure-context warning into a built TeXlyre www tree.

Usage: python3 scripts/inject-http-warning.py <www-dir>
"""
import os
import shutil
import sys
from pathlib import Path

MARKER = "<!-- fnos-latex-http-warning -->"
SNIPPET = f'  {MARKER}\n  <script src="./http-warning.js" defer></script>\n'


def main() -> int:
    if len(sys.argv) != 2:
        print(f"usage: {Path(sys.argv[0]).name} <www-dir>", file=sys.stderr)
        return 2

    root = Path(__file__).resolve().parent.parent
    www = Path(sys.argv[1]).resolve()
    index = www / "index.html"
    source = root / "web" / "http-warning.js"

    if not index.is_file():
        print(f"inject-http-warning: missing {index}", file=sys.stderr)
        return 1
    if not source.is_file():
        print(f"inject-http-warning: missing {source}", file=sys.stderr)
        return 1

    shutil.copyfile(source, www / "http-warning.js")
    os.chmod(www / "http-warning.js", 0o644)

    html = index.read_text(encoding="utf-8")
    if MARKER not in html:
        if "</head>" not in html:
            print(f"inject-http-warning: no </head> in {index}", file=sys.stderr)
            return 1
        html = html.replace("</head>", SNIPPET + "</head>", 1)
        index.write_text(html, encoding="utf-8")

    print(f"http warning: {www / 'http-warning.js'} (index marker present)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
