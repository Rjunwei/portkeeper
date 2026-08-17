#!/usr/bin/env bash
# Runs inside packaging/docker (or a host that already has Wails deps).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
export PATH="/usr/local/go/bin:/go/bin:$HOME/go/bin:$PATH"
export GOTOOLCHAIN="${GOTOOLCHAIN:-local}"

echo "==> toolchain"
go version
node --version
npm --version
wails version
pkg-config --exists gtk+-3.0 && echo gtk+-3.0 OK
pkg-config --exists webkit2gtk-4.1 && echo webkit2gtk-4.1 OK

echo "==> go test"
go test ./internal/... ./cmd/...

echo "==> linux desktop + deb + tarball"
bash scripts/build-linux.sh

echo "==> windows exe + nsis (cross) + pmt.exe"
bash scripts/build-windows.sh

echo "==> artifacts"
find dist -type f | sort
echo "package-inside done"
