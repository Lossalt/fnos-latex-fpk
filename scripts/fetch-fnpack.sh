#!/usr/bin/env bash
# Download the pinned fnOS fnpack build tool (Linux x86_64) and verify its hash.
# Usage: scripts/fetch-fnpack.sh [destination]
# The tool only runs on the build host/runner; it is never installed into the app.
set -euo pipefail

FNPACK_VERSION="${FNPACK_VERSION:-1.3.4}"
FNPACK_SHA256="${FNPACK_SHA256:-f1c8579c161b4dea79cbe193343a32a52b238a77312c73ade7672880408a0269}"
FNPACK_URL="${FNPACK_URL:-https://static2.fnnas.com/fnpack/fnpack-${FNPACK_VERSION}-linux-amd64}"
DEST="${1:-${RUNNER_TEMP:-/tmp}/fnpack-${FNPACK_VERSION}}"

# Refuse to run if the pin was changed without updating the checksum URL pair.
if [ "$FNPACK_VERSION" = "1.3.4" ] && [ "$FNPACK_SHA256" != "f1c8579c161b4dea79cbe193343a32a52b238a77312c73ade7672880408a0269" ]; then
    echo "fetch-fnpack: checksum does not match the pinned 1.3.4 build" >&2
    exit 1
fi

if [ -x "$DEST" ] && printf '%s  %s\n' "$FNPACK_SHA256" "$DEST" | sha256sum -c - >/dev/null 2>&1; then
    printf '%s\n' "$DEST"
    exit 0
fi

mkdir -p "$(dirname "$DEST")"
tmp="${DEST}.download.$$"
trap 'rm -f "$tmp"' EXIT

echo "fetch-fnpack: downloading fnpack ${FNPACK_VERSION} from ${FNPACK_URL}" >&2
if ! curl -fsSL --retry 3 --retry-delay 2 -o "$tmp" "$FNPACK_URL"; then
    echo "fetch-fnpack: download failed" >&2
    exit 1
fi
printf '%s  %s\n' "$FNPACK_SHA256" "$tmp" | sha256sum -c - >&2
chmod 0755 "$tmp"
mv -f "$tmp" "$DEST"
trap - EXIT
printf '%s\n' "$DEST"
