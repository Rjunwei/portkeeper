#!/usr/bin/env bash
# Enable user autostart (XDG).
set -euo pipefail
mkdir -p "$HOME/.config/autostart"
cp /usr/share/applications/portkeeper.desktop "$HOME/.config/autostart/portkeeper.desktop"
sed -i 's/X-GNOME-Autostart-enabled=false/X-GNOME-Autostart-enabled=true/' "$HOME/.config/autostart/portkeeper.desktop" || true
echo "autostart installed → ~/.config/autostart/portkeeper.desktop"
