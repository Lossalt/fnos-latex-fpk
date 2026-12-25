#!/usr/bin/env bash
# Build fnos-latex .fpk packages from the prebuilt TeXlyre PWA.
#
# Usage: scripts/build.sh [--arch x86|arm|all] [--version X] [--allow-placeholder]
#                         [--sign] [--dist DIR] [--fnpack PATH] [--go PATH]
#
# The frontend payload must exist at build/texlyre-www/index.html. Build it with
# scripts/build-texlyre.sh first. --allow-placeholder is only for smoke-testing
# the package skeleton before the frontend exists; such a package must not be
# published.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

ARCH_ARG="x86"
VERSION_ARG=""
ALLOW_PLACEHOLDER=0
SIGN=0
DIST="$ROOT/dist"
FNPACK_ARG=""
GO_ARG="${GO:-go}"

usage() {
    sed -n '2,9p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

fail() {
    echo "build: ERROR: $*" >&2
    exit 1
}

while [ "$#" -gt 0 ]; do
    case "$1" in
        --arch)
            [ "$#" -ge 2 ] || fail "--arch needs a value"
            ARCH_ARG="$2"
            shift 2
            ;;
        --arch=*)
            ARCH_ARG="${1#*=}"
            shift
            ;;
        --version)
            [ "$#" -ge 2 ] || fail "--version needs a value"
            VERSION_ARG="$2"
            shift 2
            ;;
        --version=*)
            VERSION_ARG="${1#*=}"
            shift
            ;;
        --allow-placeholder)
            ALLOW_PLACEHOLDER=1
            shift
            ;;
        --sign)
            SIGN=1
            shift
            ;;
        --nosign)
            SIGN=0
            shift
            ;;
        --dist)
            [ "$#" -ge 2 ] || fail "--dist needs a value"
            DIST="$2"
            shift 2
            ;;
        --dist=*)
            DIST="${1#*=}"
            shift
            ;;
        --fnpack)
            [ "$#" -ge 2 ] || fail "--fnpack needs a value"
            FNPACK_ARG="$2"
            shift 2
            ;;
        --go)
            [ "$#" -ge 2 ] || fail "--go needs a value"
            GO_ARG="$2"
            shift 2
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        *)
            fail "unknown argument: $1 (try --help)"
            ;;
    esac
done

case "$DIST" in
    /*) ;;
    *) DIST="$ROOT/$DIST" ;;
esac

# Resolve the package version: explicit --version, else VERSION, else manifest.
VERSION_FILE=""
if [ -f "$ROOT/VERSION" ]; then
    VERSION_FILE="$(tr -d '[:space:]' < "$ROOT/VERSION")"
fi
MANIFEST_VERSION="$(awk -F= '/^[[:space:]]*version[[:space:]]*=/{gsub(/[[:space:]]/,"",$2); print $2; exit}' "$ROOT/manifest")"
VERSION="${VERSION_ARG:-${VERSION_FILE:-$MANIFEST_VERSION}}"
[ -n "$VERSION" ] || fail "cannot determine version (VERSION file and manifest are empty)"
if ! printf '%s' "$VERSION" | grep -E '^[0-9A-Za-z][0-9A-Za-z._+-]*$' >/dev/null; then
    fail "invalid version string: $VERSION"
fi
if [ -n "$VERSION_FILE" ] && [ "$VERSION" != "$VERSION_FILE" ]; then
    echo "build: version $VERSION overrides VERSION file ($VERSION_FILE)" >&2
fi

# Validate and expand architectures.
ARCHES=()
case "$ARCH_ARG" in
    all) ARCHES=(x86 arm) ;;
    *)
        IFS=',' read -r -a _parts <<< "$ARCH_ARG"
        for _part in "${_parts[@]}"; do
            case "$_part" in
                x86|arm) ARCHES+=("$_part") ;;
                "") ;;
                *) fail "unsupported arch: $_part (supported: x86, arm, all)" ;;
            esac
        done
        ;;
esac
[ "${#ARCHES[@]}" -gt 0 ] || fail "no target architecture selected"

# Locate fnpack. Prefer an explicit path, then PATH, then the fnOS install path.
FNPACK_BIN=""
candidate="${FNPACK_ARG:-${FNPACK:-}}"
if [ -n "$candidate" ]; then
    if [ -x "$candidate" ]; then
        FNPACK_BIN="$candidate"
    elif command -v "$candidate" >/dev/null 2>&1; then
        FNPACK_BIN="$(command -v "$candidate")"
    else
        fail "fnpack not found at: $candidate"
    fi
elif command -v fnpack >/dev/null 2>&1; then
    FNPACK_BIN="$(command -v fnpack)"
elif [ -x /usr/trim/bin/fnpack ]; then
    FNPACK_BIN=/usr/trim/bin/fnpack
else
    fail "fnpack not found (install it or pass --fnpack /path/to/fnpack)"
fi
echo "build: using fnpack $FNPACK_BIN" >&2

# The Go toolchain must be available before we create any staging files.
if ! command -v "$GO_ARG" >/dev/null 2>&1; then
    fail "Go toolchain not found: $GO_ARG (install Go 1.22+ or pass --go /path/to/go)"
fi
GO_BIN="$(command -v "$GO_ARG")"
echo "build: using $("$GO_BIN" version)" >&2

# Locate the frontend payload. A placeholder is allowed only for local smoke
# tests of the packaging skeleton, never for a release.
WWW_SRC="$ROOT/build/texlyre-www"
PLACEHOLDER_DIR=""
USING_PLACEHOLDER=0
if [ ! -f "$WWW_SRC/index.html" ]; then
    if [ "$ALLOW_PLACEHOLDER" -ne 1 ]; then
        fail "frontend missing: $WWW_SRC/index.html (run scripts/build-texlyre.sh first; --allow-placeholder only for local smoke tests)"
    fi
    PLACEHOLDER_DIR="$(mktemp -d "${TMPDIR:-/tmp}/fnos-latex-placeholder.XXXXXX")"
    cat > "$PLACEHOLDER_DIR/index.html" <<'HTML'
<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <base href="/app/fnos-latex/">
  <title>FNOS_LATEX_PLACEHOLDER - fnos-latex skeleton smoke test</title>
</head>
<body>
  <h1>fnos-latex placeholder</h1>
  <p>FNOS_LATEX_PLACEHOLDER: packaging smoke test only; do not publish.</p>
</body>
</html>
HTML
    WWW_SRC="$PLACEHOLDER_DIR"
    USING_PLACEHOLDER=1
    echo "build: WARNING: frontend missing; using a temporary placeholder page (do not release this package)" >&2
fi

WORK_DIR="$(mktemp -d "${TMPDIR:-/tmp}/fnos-latex-build.XXXXXX")"
cleanup() {
    rm -rf "$WORK_DIR"
    if [ -n "$PLACEHOLDER_DIR" ]; then
        rm -rf "$PLACEHOLDER_DIR"
    fi
}
trap cleanup EXIT

BUILT_FILES=()

tar_list() { tar -tzf "$1"; }
tar_cat() { tar -xzf "$1" -O "${2:?entry name required}"; }

require_entry() {
    local list="$1" entry="$2" what="$3"
    if ! printf '%s\n' "$list" | grep -xF -- "$entry" >/dev/null; then
        fail "$what is missing required entry: $entry"
    fi
}

build_one() {
    local arch="$1" goarch stage fpk_list fpk log out
    case "$arch" in
        x86) goarch=amd64 ;;
        arm) goarch=arm64 ;;
        *) fail "unsupported arch: $arch" ;;
    esac

    echo "build: staging $arch (GOARCH=$goarch)" >&2
    stage="$WORK_DIR/stage-$arch"
    mkdir -p "$stage/app/ui" "$stage/app/bin" "$stage/app/www" "$stage/wizard"

    cp -a "$ROOT/cmd" "$stage/cmd"
    cp -a "$ROOT/config" "$stage/config"
    cp -a "$ROOT/app/ui/." "$stage/app/ui/"
    cp -a "$ROOT/ICON.PNG" "$ROOT/ICON_256.PNG" "$stage/"
    cp -a "$WWW_SRC/." "$stage/app/www/"
    # The frontend tree is a build artifact; drop editor/OS junk if a local build
    # left any, and never let a git placeholder become package content.
    find "$stage" -name '.gitkeep' -type f -delete
    find "$stage/app/www" -name '.DS_Store' -type f -delete

    # Source files may have restrictive local umasks; the framework and gateway
    # users must be able to read ui/config, config/* and the web payload.
    chmod -R u+rwX,go+rX "$stage/cmd" "$stage/config" "$stage/app/ui" "$stage/app/www" "$stage/wizard"
    chmod 0755 "$stage/cmd/"*
    chmod 0644 "$stage/ICON.PNG" "$stage/ICON_256.PNG"

    # Generate the manifest of this build. checksum is deliberately absent: fnpack
    # computes it from app.tgz.
    awk -v ver="$VERSION" -v plat="$arch" '
        /^[[:space:]]*version[[:space:]]*=/ { print "version = " ver; next }
        /^[[:space:]]*platform[[:space:]]*=/ { print "platform = " plat; next }
        /^[[:space:]]*checksum[[:space:]]*=/ { next }
        { print }
    ' "$ROOT/manifest" > "$stage/manifest"
    grep -Eq '^[[:space:]]*version[[:space:]]*=' "$stage/manifest" || fail "manifest has no version field"
    grep -Eq '^[[:space:]]*platform[[:space:]]*=' "$stage/manifest" || fail "manifest has no platform field"
    if grep -Eq '^[[:space:]]*checksum[[:space:]]*=' "$stage/manifest"; then
        fail "staged manifest must not contain a checksum field"
    fi
    chmod 0644 "$stage/manifest"

    echo "build: compiling server for $arch" >&2
    (
        cd "$ROOT"
        CGO_ENABLED=0 GOOS=linux GOARCH="$goarch" "$GO_BIN" build -trimpath -ldflags "-s -w" \
            -o "$stage/app/bin/fnos-latex-server" ./server
    )
    chmod 0755 "$stage/app/bin/fnos-latex-server"
    if command -v file >/dev/null 2>&1; then
        local finfo
        finfo="$(file -b "$stage/app/bin/fnos-latex-server" 2>/dev/null || true)"
        case "$arch:$finfo" in
            x86:*x86-64*|x86:*AMD64*) ;;
            arm:*aarch64*|arm:*ARM\ aarch64*) ;;
            *) fail "unexpected binary format for $arch: $finfo" ;;
        esac
    fi

    log="$WORK_DIR/fnpack-$arch.log"
    if [ "$SIGN" -eq 1 ]; then
        if [ -z "${FNPACK_KEY:-}" ] || [ -z "${FNPACK_CERT:-}" ]; then
            fail "signing requested; set FNPACK_KEY and FNPACK_CERT to certificate file paths"
        fi
        if ! ( cd "$stage" && "$FNPACK_BIN" build --key "$FNPACK_KEY" --cert "$FNPACK_CERT" ) >"$log" 2>&1; then
            cat "$log" >&2
            fail "fnpack build failed for $arch"
        fi
    else
        if ! ( cd "$stage" && "$FNPACK_BIN" build --nosign ) >"$log" 2>&1; then
            cat "$log" >&2
            fail "fnpack build failed for $arch"
        fi
    fi
    cat "$log" >&2

    # Be strict about which .fpk we pick up: exactly one, created by this run.
    mapfile -t fpk_list < <(find "$stage" -maxdepth 1 -type f -name '*.fpk' -print)
    [ "${#fpk_list[@]}" -eq 1 ] || fail "expected exactly one .fpk in stage, found ${#fpk_list[@]}"
    fpk="${fpk_list[0]}"

    echo "build: verifying $arch package" >&2
    local outer inner pkg_manifest manifest_version manifest_platform manifest_checksum app_md5
    outer="$(tar_list "$fpk")"
    for entry in manifest app.tgz config/privilege config/resource \
        cmd/main cmd/install_init cmd/install_callback \
        cmd/upgrade_init cmd/upgrade_callback \
        cmd/uninstall_init cmd/uninstall_callback \
        cmd/config_init cmd/config_callback \
        ICON.PNG ICON_256.PNG; do
        require_entry "$outer" "$entry" "outer package ($arch)"
    done
    if ! printf '%s\n' "$outer" | grep -E '^wizard(/)?$' >/dev/null; then
        fail "outer package ($arch) is missing the wizard/ directory"
    fi
    if printf '%s\n' "$outer" | grep -E '(^|/)\.gitkeep$' >/dev/null; then
        fail "outer package ($arch) contains .gitkeep"
    fi

    pkg_manifest="$(tar_cat "$fpk" manifest)"
    manifest_version="$(printf '%s\n' "$pkg_manifest" | awk -F= '/^[[:space:]]*version[[:space:]]*=/{gsub(/[[:space:]]/,"",$2); print $2; exit}')"
    manifest_platform="$(printf '%s\n' "$pkg_manifest" | awk -F= '/^[[:space:]]*platform[[:space:]]*=/{gsub(/[[:space:]]/,"",$2); print $2; exit}')"
    manifest_checksum="$(printf '%s\n' "$pkg_manifest" | awk -F= '/^[[:space:]]*checksum[[:space:]]*=/{gsub(/[[:space:]]/,"",$2); print $2; exit}')"
    [ "$manifest_version" = "$VERSION" ] || fail "packaged version $manifest_version != $VERSION"
    [ "$manifest_platform" = "$arch" ] || fail "packaged platform $manifest_platform != $arch"
    [ -n "$manifest_checksum" ] || fail "packaged manifest has no checksum"

    app_md5="$(tar_cat "$fpk" app.tgz | md5sum | awk '{print $1}')"
    [ "$manifest_checksum" = "$app_md5" ] || fail "checksum mismatch: manifest=$manifest_checksum md5(app.tgz)=$app_md5"

    inner="$(tar_cat "$fpk" app.tgz | tar -tzf -)"
    for entry in bin/fnos-latex-server www/index.html config/privilege config/resource \
        ui/config ui/images/icon_64.png ui/images/icon_256.png; do
        require_entry "$inner" "$entry" "app.tgz ($arch)"
    done
    # Only the root-level build inputs are forbidden inside app.tgz. In
    # particular www/manifest.json is a legitimate PWA web manifest and must
    # not be confused with the FPK manifest at the package root.
    for forbidden in '^manifest$' '^cmd(/|$)' '^server(/|$)' '^vendor(/|$)' '(^|/)\.gitkeep$' '(^|/)node_modules(/|$)'; do
        if printf '%s\n' "$inner" | grep -E "$forbidden" >/dev/null; then
            fail "app.tgz ($arch) contains forbidden entry matching: $forbidden"
        fi
    done

    if [ "$USING_PLACEHOLDER" -eq 0 ]; then
        local index_tmp="$WORK_DIR/index-$arch.html"
        if tar_cat "$fpk" app.tgz | tar -xzf - -O www/index.html > "$index_tmp" 2>/dev/null; then
            if grep -F 'FNOS_LATEX_PLACEHOLDER' "$index_tmp" >/dev/null; then
                fail "app.tgz ($arch) contains the skeleton placeholder page"
            fi
        else
            fail "cannot extract www/index.html from app.tgz ($arch)"
        fi
    fi

    if [ "$SIGN" -eq 0 ]; then
        if printf '%s\n' "$outer" | grep -E '^META-INF(/|$)' >/dev/null; then
            fail "unsigned package ($arch) unexpectedly contains META-INF"
        fi
    else
        if ! printf '%s\n' "$outer" | grep -E '^META-INF/' >/dev/null; then
            fail "signed package ($arch) has no META-INF"
        fi
    fi

    mkdir -p "$DIST"
    out="$DIST/fnos-latex-${VERSION}-${arch}.fpk"
    cp -f "$fpk" "$out"
    chmod 0644 "$out"
    BUILT_FILES+=("$(basename "$out")")
    local bytes sha
    bytes="$(wc -c < "$out" | tr -d ' ')"
    sha="$(sha256sum "$out" | awk '{print $1}')"
    echo "build: $arch -> $out (${bytes} bytes, sha256 ${sha})" >&2
}

[ -f "$ROOT/manifest" ] || fail "manifest not found"
[ -f "$ROOT/go.mod" ] || fail "go.mod not found"
[ -f "$ROOT/server/main.go" ] || fail "server/main.go not found"

for arch in "${ARCHES[@]}"; do
    build_one "$arch"
done

(
    cd "$DIST"
    sha256sum "${BUILT_FILES[@]}" > SHA256SUMS
    chmod 0644 SHA256SUMS
)
echo "build: wrote $DIST/SHA256SUMS" >&2
cat "$DIST/SHA256SUMS" >&2
if [ "$USING_PLACEHOLDER" -eq 1 ]; then
    echo "build: NOTE: artifacts contain a placeholder frontend; delete them before release" >&2
fi
