#!/usr/bin/env python3
"""Tiny static server that mimics the fnOS gateway for local B1 testing.

Serves build/texlyre-www/ under the /app/fnos-latex/ prefix with the headers the
fnOS app's Go server sends: COOP/COEP/CORP, Service-Worker-Allowed, no-cache for
HTML/SW/JSON, immutable for hashed assets. Missing files with an extension are
404 (no SPA fallback), like the Go server.

Usage: python3 scripts/serve-texlyre.py [--root build/texlyre-www] [--port 8765]
"""
import argparse
import hashlib
import http.server
import mimetypes
import os
import re
import socketserver
import sys
from pathlib import Path

PREFIX = "/app/fnos-latex"
HASH_RE = re.compile(r"-[A-Za-z0-9_-]{8,}\.(js|css|woff2?|ttf|otf|png|jpg|svg|wasm)$")

mimetypes.add_type("application/wasm", ".wasm")
mimetypes.add_type("text/javascript", ".mjs")
mimetypes.add_type("application/manifest+json", ".webmanifest")
mimetypes.add_type("image/x-icon", ".ico")


class Handler(http.server.BaseHTTPRequestHandler):
    root: Path = Path("build/texlyre-www").resolve()
    protocol_version = "HTTP/1.1"

    def log_message(self, fmt, *args):  # quiet, but keep errors visible
        if args and str(args[1]).startswith(("4", "5")):
            super().log_message(fmt, *args)

    def _send(self, code, body=b"", ctype="text/plain; charset=utf-8", headers=None, head=False):
        self.send_response(code)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(body)))
        self.send_header("X-Content-Type-Options", "nosniff")
        for k, v in (headers or {}).items():
            self.send_header(k, v)
        self.end_headers()
        if not head:
            self.wfile.write(body)

    def _serve(self, head=False):
        path = self.path.split("?", 1)[0]
        if path in ("/", PREFIX, PREFIX + "/"):
            loc = PREFIX + "/"
            if path != loc:
                self._send(302, headers={"Location": loc, "Cache-Control": "no-cache"}, head=head)
                return
        if not path.startswith(PREFIX + "/"):
            self._send(404, b"not found", head=head)
            return
        rel = path[len(PREFIX) + 1:]
        if ".." in rel.split("/") or rel.startswith("/"):
            self._send(400, b"bad path", head=head)
            return
        target = (self.root / rel).resolve()
        if rel == "" or rel.endswith("/"):
            target = target / "index.html"
        if not target.is_file():
            # SPA fallback only for extension-less HTML routes.
            base = rel.rsplit("/", 1)[-1]
            if rel == "" or "." not in base:
                target = self.root / "index.html"
            else:
                self._send(404, b"not found", head=head)
                return
        try:
            data = target.read_bytes()
        except OSError:
            self._send(404, b"not found", head=head)
            return
        ctype = mimetypes.guess_type(target.name)[0] or "application/octet-stream"
        if ctype.startswith("text/") or ctype in ("application/javascript", "application/json"):
            ctype += "; charset=utf-8"
        base_name = target.name
        if base_name in ("index.html", "manifest.json", "sw.js") or target.suffix in (".html", ".webmanifest"):
            cache = "no-cache"
        elif HASH_RE.search(base_name) and target.parent.name == "assets":
            cache = "public, max-age=31536000, immutable"
        else:
            cache = "public, max-age=3600"
        headers = {
            "Cache-Control": cache,
            "Cross-Origin-Opener-Policy": "same-origin",
            "Cross-Origin-Embedder-Policy": "require-corp",
            "Cross-Origin-Resource-Policy": "same-origin",
            "Service-Worker-Allowed": PREFIX + "/",
        }
        self._send(200, data, ctype, headers, head=head)

    def do_GET(self):
        self._serve()

    def do_HEAD(self):
        self._serve(head=True)


class Server(socketserver.ThreadingMixIn, http.server.HTTPServer):
    daemon_threads = True
    allow_reuse_address = True


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=str(Path(__file__).resolve().parent.parent / "build/texlyre-www"))
    ap.add_argument("--port", type=int, default=8765)
    ap.add_argument("--host", default="127.0.0.1")
    a = ap.parse_args()
    Handler.root = Path(a.root).resolve()
    if not (Handler.root / "index.html").is_file():
        sys.exit(f"no index.html under {Handler.root}; run scripts/build-texlyre.sh first")
    with Server((a.host, a.port), Handler) as s:
        print(f"serving {Handler.root} at http://{a.host}:{a.port}{PREFIX}/", flush=True)
        try:
            s.serve_forever()
        except KeyboardInterrupt:
            pass


if __name__ == "__main__":
    main()
