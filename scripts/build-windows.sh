#!/usr/bin/env bash
# Build PortKeeper Windows desktop + CLI.
# On Windows: native Wails + NSIS.
# On Linux: MinGW cross-compile (bindings skipped; generate them on Linux first).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
export PATH="${GOROOT:-$HOME/sdk/go}/bin:/usr/local/go/bin:$HOME/go/bin:/go/bin:$PATH"

VERSION="${PORTKEEPER_VERSION:-0.1.0}"
HOST="$(uname -s)"
EXTRA=()
TAGS="${WAILS_TAGS:-systray}"

is_windows_host() {
  case "$HOST" in
    MINGW*|MSYS*|CYGWIN*|Windows_NT) return 0 ;;
    *) return 1 ;;
  esac
}

if ! is_windows_host; then
  export CGO_ENABLED=1
  export GOOS=windows
  export GOARCH="${GOARCH:-amd64}"
  export CC="${CC:-x86_64-w64-mingw32-gcc}"
  export CXX="${CXX:-x86_64-w64-mingw32-g++}"
  EXTRA+=(-skipbindings -platform windows/amd64)
  if ! command -v "$CC" >/dev/null 2>&1; then
    echo "missing MinGW compiler: $CC" >&2
    exit 1
  fi
fi

build_wails() {
  local tags="$1"
  shift || true
  wails build -nsis -tags "$tags" -o portkeeper.exe "${EXTRA[@]}" "$@"
}

if ! build_wails "$TAGS"; then
  echo "NSIS+systray failed, retrying without NSIS..." >&2
  if ! wails build -tags "$TAGS" -o portkeeper.exe "${EXTRA[@]}"; then
    echo "systray failed, retrying without tray tag..." >&2
    wails build -o portkeeper.exe "${EXTRA[@]}"
  fi
fi

mkdir -p dist/windows
shopt -s nullglob
cp -a build/bin/*.exe dist/windows/ 2>/dev/null || true
shopt -u nullglob

# Portable CLI (pure Go, no CGO).
(
  unset GOOS GOARCH CC CXX CGO_ENABLED
  CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o dist/windows/pmt.exe ./cmd/pmt
)

ls -lah dist/windows || true
file dist/windows/* 2>/dev/null || true
echo "built dist/windows/ (v${VERSION})"
