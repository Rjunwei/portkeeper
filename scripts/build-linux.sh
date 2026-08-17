#!/usr/bin/env bash
# Build PortKeeper Linux desktop + CLI, then emit .deb and portable tarball.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
export PATH="${GOROOT:-$HOME/sdk/go}/bin:/usr/local/go/bin:$HOME/go/bin:/go/bin:$PATH"

VERSION="${PORTKEEPER_VERSION:-0.1.0}"
ARCH="${PORTKEEPER_ARCH:-amd64}"

# Headless Docker/CI has no DISPLAY; generating bindings with the systray tag
# starts GTK and fails. Compile tray into the app with -skipbindings instead.
if wails build -tags webkit2_41,systray -skipbindings -o portkeeper; then
  :
elif command -v xvfb-run >/dev/null 2>&1 && xvfb-run -a wails build -tags webkit2_41,systray -o portkeeper; then
  :
elif wails build -tags webkit2_41,systray -o portkeeper; then
  :
else
  echo "systray build failed, retrying without tray tag..." >&2
  wails build -tags webkit2_41 -o portkeeper
fi

BIN=""
for candidate in build/bin/portkeeper build/bin/PortKeeper; do
  if [[ -f "$candidate" ]]; then
    BIN="$candidate"
    break
  fi
done
if [[ -z "$BIN" ]]; then
  BIN="$(find build/bin -maxdepth 1 -type f ! -name '*.exe' | head -n1 || true)"
fi
if [[ -z "$BIN" || ! -f "$BIN" ]]; then
  echo "linux binary not found under build/bin" >&2
  exit 1
fi

mkdir -p dist/linux
cp -f "$BIN" dist/linux/portkeeper
chmod 755 dist/linux/portkeeper

go build -trimpath -ldflags "-s -w" -o dist/linux/pmt ./cmd/pmt
chmod 755 dist/linux/pmt

PKG="dist/linux/deb/portkeeper_${VERSION}_${ARCH}"
rm -rf "$PKG"
mkdir -p \
  "$PKG/DEBIAN" \
  "$PKG/usr/bin" \
  "$PKG/usr/share/applications" \
  "$PKG/usr/share/icons/hicolor/256x256/apps" \
  "$PKG/usr/share/pixmaps" \
  "$PKG/usr/share/doc/portkeeper"

cp dist/linux/portkeeper "$PKG/usr/bin/portkeeper"
cp dist/linux/pmt "$PKG/usr/bin/pmt"
cp packaging/linux/portkeeper.desktop "$PKG/usr/share/applications/"
if [[ -f build/appicon.png ]]; then
  cp build/appicon.png "$PKG/usr/share/icons/hicolor/256x256/apps/portkeeper.png"
  cp build/appicon.png "$PKG/usr/share/pixmaps/portkeeper.png"
fi
if [[ -f README.md ]]; then
  cp README.md "$PKG/usr/share/doc/portkeeper/"
fi
cat > "$PKG/usr/share/doc/portkeeper/copyright" <<EOF
PortKeeper
Copyright PortKeeper
EOF

SIZE_KB="$(du -sk "$PKG" | awk '{print $1}')"
cat > "$PKG/DEBIAN/control" <<EOF
Package: portkeeper
Version: ${VERSION}
Section: utils
Priority: optional
Architecture: ${ARCH}
Depends: libgtk-3-0 | libgtk-3-0t64, libwebkit2gtk-4.1-0, libayatana-appindicator3-1
Maintainer: PortKeeper <portkeeper@local>
Homepage: https://github.com/portkeeper/portkeeper
Installed-Size: ${SIZE_KB}
Description: SSH port mapping patchbay desktop app
 PortKeeper keeps SSH local/remote/dynamic forwards alive with a patchbay UI.
 Includes the desktop app and the pmt CLI.
EOF

cp packaging/linux/postinst "$PKG/DEBIAN/postinst"
cp packaging/linux/postrm "$PKG/DEBIAN/postrm"
chmod 755 "$PKG/DEBIAN/postinst" "$PKG/DEBIAN/postrm"

dpkg-deb --root-owner-group --build "$PKG" "dist/linux/portkeeper_${VERSION}_${ARCH}.deb"

STAGE="dist/linux/portkeeper-${VERSION}-linux-${ARCH}"
rm -rf "$STAGE"
mkdir -p "$STAGE/icons"
cp dist/linux/portkeeper dist/linux/pmt "$STAGE/"
cp packaging/linux/portkeeper.desktop "$STAGE/"
[[ -f build/appicon.png ]] && cp build/appicon.png "$STAGE/icons/portkeeper.png"
cat > "$STAGE/README.txt" <<EOF
PortKeeper ${VERSION} (Linux ${ARCH})

Run:
  ./portkeeper
  ./pmt version

Runtime libraries (Ubuntu 24.04):
  sudo apt install libgtk-3-0 libwebkit2gtk-4.1-0 libayatana-appindicator3-1

Optional desktop entry: copy portkeeper.desktop into ~/.local/share/applications
and icons/portkeeper.png into ~/.local/share/icons/hicolor/256x256/apps/.
EOF
tar -C dist/linux -czf "dist/linux/portkeeper-${VERSION}-linux-${ARCH}.tar.gz" "$(basename "$STAGE")"
rm -rf "$STAGE"

file dist/linux/portkeeper dist/linux/pmt "dist/linux/portkeeper_${VERSION}_${ARCH}.deb"
echo "built dist/linux/"
