[English](README.md) | **中文**

<p align="center">
  <img src="build/appicon.png" width="128" height="128" alt="PortKeeper">
</p>

# PortKeeper

SSH 端口映射桌面工具（配线板 UI）。Windows + Ubuntu。Wails v2 + Go + Vue 3。

未主动关闭则 keepalive + 自动重连。一服务器一 SSH 会话，多映射共用。密码进系统钥匙串，不进 `config.json`。

## 功能

- Local / Remote / Dynamic(SOCKS5) 转发
- 密码、私钥、ssh-agent；跳板链 ProxyJump
- 心跳、休眠唤醒、指数退避重连
- 场景 Scene、分组、映射模板、健康检查
- 粘贴 `ssh -L` / 导入 `~/.ssh/config`
- 托盘常驻、单实例、Ctrl+K 命令面板
- CLI：`pmt`

## 安装

从 [Releases](https://github.com/Rjunwei/portkeeper/releases) 下载构建产物。

Ubuntu：

```bash
sudo apt install ./portkeeper_0.1.0_amd64.deb
portkeeper
pmt version
```

运行时依赖：`libgtk-3-0`、`libwebkit2gtk-4.1-0`、`libayatana-appindicator3-1`。

Windows：运行 NSIS 安装包，或直接双击 `portkeeper.exe`（需要 [WebView2](https://developer.microsoft.com/microsoft-edge/webview2/)）。

## 开发

依赖：Go 1.23+（Wails 2.14 会自动拉 1.25）、Node 18+、Wails CLI。

Ubuntu 24.04：

```bash
sudo apt install libgtk-3-dev libwebkit2gtk-4.1-dev libayatana-appindicator3-dev pkg-config build-essential
export PATH="$HOME/sdk/go/bin:$HOME/go/bin:$PATH"
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

```bash
# 引擎测试（无需 WebView）
go test ./internal/...

# 桌面开发（Ubuntu 24.04 需 webkit2_41）
wails dev -tags webkit2_41

# CLI
go run ./cmd/pmt list
```

## Ubuntu 启动不了

若点图标没窗口：旧版会在核显/独显上 SIGSEGV（GTK 托盘抢主循环 + WebKit GPU）。请安装较新的 deb。仍异常时可：

```bash
rm -f ~/.config/portkeeper/instance.sock ~/.config/portkeeper/instance.sock.pid
WEBKIT_DISABLE_COMPOSITING_MODE=1 portkeeper
```

## 配置位置

| 平台 | 配置 | 日志 |
|---|---|---|
| Windows | `%AppData%\PortKeeper\config.json` | `%AppData%\PortKeeper\logs\` |
| Ubuntu | `~/.config/portkeeper/config.json` | `~/.local/share/portkeeper/logs/` |

## 打包

一键打出 Ubuntu deb / 便携 tar.gz 与 Windows exe（Docker，无需本机 GTK 开发包）：

```bash
bash scripts/package.sh
```

产物在 `dist/linux/`、`dist/windows/`。安装与交叉编译说明见 [`docs/PACKAGING.md`](docs/PACKAGING.md)。

推送 `v*` 标签后，CI 会构建安装包并挂到 GitHub Release。

手工验收清单：[`docs/ACCEPTANCE.md`](docs/ACCEPTANCE.md)。

## 版本

- v0.1：Local 转发、保活重连、配线板、托盘、打包脚本
- v0.2：Remote/SOCKS、Scene/Group、模板、导入 ssh、Ctrl+K、健康检查
- v1.0：Jump 链、agent、导出/备份、检查更新、`cmd/pmt`
