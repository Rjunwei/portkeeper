**English** | [中文](README.zh-CN.md)

<p align="center">
  <img src="build/appicon.png" width="128" height="128" alt="PortKeeper">
</p>

# PortKeeper

SSH port-mapping desktop app with a patchbay UI. Windows and Ubuntu. Built with Wails v2, Go, and Vue 3.

PortKeeper keeps tunnels alive until you quit: keepalive plus automatic reconnect. One SSH session per server, shared by every mapping. Passwords go into the OS keychain, never into `config.json`.

## Features

- Local / remote / dynamic (SOCKS5) forwards
- Password, private key, and ssh-agent; ProxyJump hop chains
- Heartbeat, sleep/wake reconnect, exponential backoff
- Scenes, groups, mapping templates, health checks
- Paste `ssh -L` or import `~/.ssh/config`
- Tray resident, single instance, Ctrl+K command palette
- CLI: `pmt`

## Install

Grab a build from [Releases](https://github.com/Rjunwei/portkeeper/releases).

Ubuntu:

```bash
sudo apt install ./portkeeper_0.1.0_amd64.deb
portkeeper
pmt version
```

Runtime libraries: `libgtk-3-0`, `libwebkit2gtk-4.1-0`, `libayatana-appindicator3-1`.

Windows: run the NSIS installer or `portkeeper.exe` (needs [WebView2](https://developer.microsoft.com/microsoft-edge/webview2/)).

## Develop

Requires Go 1.23+ (Wails 2.14 pulls 1.25), Node 18+, and the Wails CLI.

Ubuntu 24.04:

```bash
sudo apt install libgtk-3-dev libwebkit2gtk-4.1-dev libayatana-appindicator3-dev pkg-config build-essential
export PATH="$HOME/sdk/go/bin:$HOME/go/bin:$PATH"
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

```bash
# Engine tests (no WebView)
go test ./internal/...

# Desktop dev (Ubuntu 24.04 needs webkit2_41)
wails dev -tags webkit2_41

# CLI
go run ./cmd/pmt list
```

## Ubuntu won't start

Older builds could SIGSEGV on Intel+NVIDIA (GTK tray racing the main loop, plus WebKit GPU). Install a current `.deb`. If it still fails:

```bash
rm -f ~/.config/portkeeper/instance.sock ~/.config/portkeeper/instance.sock.pid
WEBKIT_DISABLE_COMPOSITING_MODE=1 portkeeper
```

## Config locations

| Platform | Config | Logs |
|---|---|---|
| Windows | `%AppData%\PortKeeper\config.json` | `%AppData%\PortKeeper\logs\` |
| Ubuntu | `~/.config/portkeeper/config.json` | `~/.local/share/portkeeper/logs/` |

## Package

One-shot Ubuntu `.deb` / tarball and Windows exe (Docker, no host GTK-dev required):

```bash
bash scripts/package.sh
```

Outputs land in `dist/linux/` and `dist/windows/`. See [`docs/PACKAGING.md`](docs/PACKAGING.md).

Push a `v*` tag to build installers in CI and attach them to the GitHub Release.

Manual acceptance checklist: [`docs/ACCEPTANCE.md`](docs/ACCEPTANCE.md).

## Versions

- v0.1: local forwards, keepalive/reconnect, patchbay, tray, packaging
- v0.2: remote/SOCKS, scenes/groups, templates, ssh import, Ctrl+K, health checks
- v1.0: jump chains, agent, export/backup, update check, `cmd/pmt`
