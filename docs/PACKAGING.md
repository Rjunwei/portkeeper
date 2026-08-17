# PortKeeper 打包

产物目录：`dist/`。当前版本 **0.1.0**。

| 平台 | 文件 | 说明 |
|---|---|---|
| Ubuntu 24.04 | `dist/linux/portkeeper_0.1.0_amd64.deb` | 桌面应用 + `pmt` CLI |
| Ubuntu 便携 | `dist/linux/portkeeper-0.1.0-linux-amd64.tar.gz` | 解压即可跑 |
| Windows | `dist/windows/portkeeper.exe` | 便携 exe（需 WebView2） |
| Windows | `dist/windows/*-installer.exe` | NSIS 安装包（若交叉编译成功） |
| Windows CLI | `dist/windows/pmt.exe` | 纯 Go CLI |

推送 `v*` 标签（例如 `git tag v0.1.0 && git push origin v0.1.0`）后，GitHub Actions 会构建 Linux/Windows 包并挂到该 tag 的 Release 上。

## 本机一键打包（推荐）

无需在宿主机安装 GTK/WebKit 开发包，使用 Docker：

```bash
bash scripts/package.sh
```

镜像基于 Ubuntu 24.04，带 `webkit2gtk-4.1` 与 MinGW。Linux 用 `-tags webkit2_41,systray`；Windows 用 MinGW 交叉编译（`-skipbindings`）。

## 宿主机直接编（开发机已装依赖时）

Ubuntu 24.04：

```bash
sudo apt install libgtk-3-dev libwebkit2gtk-4.1-dev libayatana-appindicator3-dev pkg-config build-essential dpkg-dev
bash scripts/build-linux.sh
```

Windows（PowerShell / Git Bash，需 Wails + NSIS + WebView2）：

```bash
bash scripts/build-windows.sh
```

在 Linux 上交叉编译 Windows 还需：

```bash
sudo apt install gcc-mingw-w64-x86-64 nsis
bash scripts/build-windows.sh
```

## 安装

Ubuntu：

```bash
sudo apt install ./dist/linux/portkeeper_0.1.0_amd64.deb
# 运行时依赖：libgtk-3-0、libwebkit2gtk-4.1-0、libayatana-appindicator3-1
portkeeper
pmt version
```

Windows：运行 NSIS 安装包，或直接双击 `portkeeper.exe`。若窗口空白，安装 [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/)。

## CI

[`.github/workflows/release.yml`](../.github/workflows/release.yml) 在 `ubuntu-24.04` 与 `windows-latest` 上分别打 Linux / Windows 包。推送 `v*` tag 或手动 `workflow_dispatch` 触发。
