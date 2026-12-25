#!/usr/bin/env bash
# Build the TeXlyre static PWA for the fnOS fnOS LaTeX app (route B1).
#
#   upstream : https://github.com/TeXlyre/texlyre
#   pin      : v0.15.0 / 323467e66957b99c3c43215f02eb0b55c003bae0
#   output   : build/texlyre-www/   (served at /app/fnos-latex/ by the fnOS app)
#
# Reproducible: the pinned tarball is fetched when vendor/texlyre is missing,
# patches/*.patch are applied, dependencies are installed from the lockfile,
# upstream's own generate:configs / update-sw-version / generate:plugins / tsc /
# setup-assets / vite build pipeline is run, and examples are copied in.
#
# Everything runs as the current user; caches live under .cache/ (local), no
# global installs, no system changes. Heavy steps run under nice -n 19 + ionice -c3.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
UPSTREAM_REPO="https://github.com/TeXlyre/texlyre"
UPSTREAM_TAG="v0.15.0"
UPSTREAM_COMMIT="323467e66957b99c3c43215f02eb0b55c003bae0"
VENDOR="$ROOT/vendor/texlyre"
BUILD_DIR="$ROOT/build"
WWW="$BUILD_DIR/texlyre-www"
CACHE="$ROOT/.cache"
PATCH="$ROOT/patches/0001-fnos-texlyre.patch"
PATCH_HTML_LANG="$ROOT/patches/0002-html-lang.patch"

# Local Node (do NOT use any Windows/other Node; this is Linux).
if [ -x /var/apps/nodejs_v24/target/bin/node ]; then
  export PATH="/var/apps/nodejs_v24/target/bin:$PATH"
fi
node_bin="$(command -v node || true)"
[ -n "$node_bin" ] || { echo "ERROR: node not found (expected /var/apps/nodejs_v24/target/bin/node)" >&2; exit 1; }
node_major="$("$node_bin" -p 'process.versions.node.split(".")[0]')"
[ "$node_major" -ge 24 ] || { echo "ERROR: TeXlyre needs Node >= 24, found $("$node_bin" --version) at $node_bin" >&2; exit 1; }
echo "Node: $("$node_bin" --version) ($node_bin)"

# Keep npm/pnpm caches local or under /tmp; never touch the system.
export npm_config_cache="$CACHE/npm"
export npm_config_store_dir="$CACHE/pnpm-store"
export XDG_CACHE_HOME="$CACHE/xdg"
export NODE_OPTIONS="${NODE_OPTIONS:---max-old-space-size=4096}"
export CI=true
mkdir -p "$CACHE/npm" "$CACHE/pnpm-store" "$CACHE/xdg"

# Upstream CI (github.com/TeXlyre/texlyre .github/workflows/deploy.yml) builds with
# Node 24 + `npm ci`, which hoists @types packages to node_modules/@types. pnpm's
# strict layout leaves @types/mdast / @types/lodash unlinked and makes `tsc` fail,
# so dependencies are installed with npm ci from the committed package-lock.json.
NODE_DIR="$(dirname "$node_bin")"
NPM="$NODE_DIR/npm"
[ -x "$NPM" ] || NPM="$(command -v npm || true)"
[ -n "$NPM" ] || { echo "ERROR: npm not found" >&2; exit 1; }
echo "npm: $("$NPM" --version)"

# Heavy commands: lowest CPU priority + idle I/O class.
heavy() {
  if command -v ionice >/dev/null 2>&1; then
    nice -n 19 ionice -c3 "$@"
  else
    nice -n 19 "$@"
  fi
}

# ---------------------------------------------------------------------------
# 1. Fetch the pinned upstream source (only when missing).
# ---------------------------------------------------------------------------
if [ ! -f "$VENDOR/package.json" ]; then
  echo "==> fetching $UPSTREAM_REPO @ $UPSTREAM_TAG ($UPSTREAM_COMMIT)"
  rm -rf "$VENDOR"
  mkdir -p "$VENDOR"
  tmp_tgz="$(mktemp -d)/texlyre.tar.gz"
  curl -fL --retry 3 --retry-delay 2 -o "$tmp_tgz" \
    "https://codeload.github.com/TeXlyre/texlyre/tar.gz/$UPSTREAM_COMMIT"
  tar -xzf "$tmp_tgz" -C "$VENDOR" --strip-components=1
  rm -rf "$(dirname "$tmp_tgz")"
fi
grep -q '"version": "0.15.0"' "$VENDOR/package.json" || {
  echo "ERROR: vendor/texlyre is not TeXlyre v0.15.0; remove vendor/texlyre and re-run" >&2; exit 1; }

# ---------------------------------------------------------------------------
# 2. Apply the fnOS patch (idempotent).
# ---------------------------------------------------------------------------
if grep -q "baseUrl: '/app/fnos-latex/'" "$VENDOR/texlyre.config.ts"; then
  echo "==> fnOS patch already applied"
else
  echo "==> applying $(basename "$PATCH")"
  patch -p1 --batch --forward -d "$VENDOR" < "$PATCH"
fi
if grep -q '<html lang="zh-CN">' "$VENDOR/index.html"; then
  echo "==> index.html lang patch already applied"
else
  echo "==> applying $(basename "$PATCH_HTML_LANG")"
  patch -p1 --batch --forward -d "$VENDOR" < "$PATCH_HTML_LANG"
fi

# ---------------------------------------------------------------------------
# 3. Install project-local Node dependencies from the lockfile.
# ---------------------------------------------------------------------------
LOCK_MARK="$VENDOR/node_modules/.package-lock.json"
if [ ! -f "$LOCK_MARK" ] || [ "$VENDOR/package-lock.json" -nt "$LOCK_MARK" ] || [ "$VENDOR/package.json" -nt "$LOCK_MARK" ]; then
  echo "==> npm ci (local cache: $CACHE/npm)"
  (cd "$VENDOR" && heavy "$NPM" ci --no-audit --no-fund --cache "$CACHE/npm")
else
  echo "==> node_modules up to date"
fi

# ---------------------------------------------------------------------------
# 4. Build: regenerate configs + SW base path, plugins, type-check, assets, Vite.
#    Core assets (busytex, drawio, tikz, fonts, grammars, tex-fmt) are fetched by
#    upstream scripts/setup-assets.cjs into vendor/texlyre/public/core|assets on
#    first run (network); later runs skip them (and they are already vendored).
# ---------------------------------------------------------------------------
echo "==> generate:configs"
(cd "$VENDOR" && heavy "$VENDOR/node_modules/.bin/tsx" scripts/generate-configs.ts)
echo "==> update-sw-version"
(cd "$VENDOR" && heavy "$VENDOR/node_modules/.bin/tsx" scripts/update-sw-version.js)
echo "==> generate:plugins"
(cd "$VENDOR" && heavy "$VENDOR/node_modules/.bin/tsx" scripts/generate-plugins-index.js)
echo "==> tsc (type check)"
(cd "$VENDOR" && heavy "$VENDOR/node_modules/.bin/tsc")
echo "==> setup-assets"
(cd "$VENDOR" && heavy node scripts/setup-assets.cjs)
echo "==> vite build"
(cd "$VENDOR" && heavy "$VENDOR/node_modules/.bin/vite" build)

# ---------------------------------------------------------------------------
# 5. Publish static site + fnOS Chinese examples/templates into build/texlyre-www.
# ---------------------------------------------------------------------------
echo "==> publishing $WWW"
rm -rf "$WWW"
mkdir -p "$BUILD_DIR"
cp -a "$VENDOR/dist" "$WWW"
[ -f "$WWW/index.html" ] || { echo "ERROR: Vite build produced no index.html" >&2; exit 1; }

# Add the fnOS HTTP insecure-context notice to the built PWA entry.
python3 "$ROOT/scripts/inject-http-warning.py" "$WWW"

mkdir -p "$WWW/examples"
cp "$ROOT/examples/templates.json" "$ROOT/examples/README.md" "$WWW/examples/"
(
  cd "$ROOT/examples/zh-ctex"
  rm -f "$WWW/examples/zh-ctex.zip"
  zip -q -r -X "$WWW/examples/zh-ctex.zip" . -x '*.zip'
)
echo "examples: $(ls -1 "$WWW/examples")"

# A small root-level entry for "what am I looking at" / offline help.
cp "$ROOT/examples/zh-ctex/README.md" "$WWW/examples/zh-ctex-README.md"

# AGPL / third-party notices must travel with the distributed static bundle.
cp "$ROOT/LICENSE" "$WWW/LICENSE"
cp "$ROOT/NOTICE.md" "$WWW/NOTICE.md"
printf 'TeXlyre %s (%s)\n' "$UPSTREAM_TAG" "$UPSTREAM_COMMIT" > "$WWW/TEXLYRE_VERSION"

# ---------------------------------------------------------------------------
# 6. Refresh dynamic fields of build/texlyre-meta.json if it exists.
# ---------------------------------------------------------------------------
if [ -f "$BUILD_DIR/texlyre-meta.json" ]; then
  ROOT="$ROOT" WWW="$WWW" node_bin="$node_bin" UPSTREAM_TAG="$UPSTREAM_TAG" UPSTREAM_COMMIT="$UPSTREAM_COMMIT" \
    python3 - <<'PY'
import json, os, subprocess, time, pathlib
root = pathlib.Path(os.environ["ROOT"]); www = pathlib.Path(os.environ["WWW"])
meta_path = root / "build/texlyre-meta.json"
try:
    meta = json.loads(meta_path.read_text(encoding="utf-8"))
except Exception as e:
    print("meta refresh skipped:", e); raise SystemExit(0)
size = sum(p.stat().st_size for p in www.rglob("*") if p.is_file())
files = [p for p in www.rglob("*") if p.is_file()]
top = sorted(((p.relative_to(www).as_posix(), p.stat().st_size) for p in files), key=lambda x: -x[1])[:12]
meta.setdefault("upstream", {})
meta["upstream"].update({"repo": "https://github.com/TeXlyre/texlyre", "tag": os.environ["UPSTREAM_TAG"], "commit": os.environ["UPSTREAM_COMMIT"]})
meta["builtAt"] = time.strftime("%Y-%m-%dT%H:%M:%S%z")
meta["buildScript"] = "scripts/build-texlyre.sh"
meta["node"] = subprocess.run([os.environ["node_bin"], "--version"], capture_output=True, text=True).stdout.strip()
meta["www"] = meta.get("www", {})
meta["www"].update({
    "path": "build/texlyre-www/",
    "routePrefix": "/app/fnos-latex/",
    "sizeBytes": size,
    "sizeMiB": round(size / 1048576, 1),
    "fileCount": len(files),
    "largestFiles": [{"path": p, "bytes": b, "MiB": round(b / 1048576, 1)} for p, b in top],
})
meta_path.write_text(json.dumps(meta, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
print("meta refreshed:", size, "bytes,", len(files), "files")
PY
fi

echo
echo "Done."
echo "  site : $WWW  ($(du -sh "$WWW" | cut -f1))"
echo "  entry: $WWW/index.html"
echo "  Next : serve $WWW at /app/fnos-latex/ and run scripts/test-texlyre.py"
