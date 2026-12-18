# File Favorites

[English](README.md) · 简体中文 · [下载最新版](https://github.com/streamsteel/File-Favorites/releases/latest)

[![Build](https://github.com/streamsteel/File-Favorites/actions/workflows/build.yml/badge.svg?branch=main)](https://github.com/streamsteel/File-Favorites/actions/workflows/build.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0--only-blue)](LICENSE)

File Favorites 是一款支持 **Windows x64** 和 **macOS Apple 芯片** 的本地文件收藏夹。把鼠标移到屏幕边缘的星标悬浮球上，就能从分组九宫格里打开常用文件、文件夹和应用。双击悬浮球，回到主窗口搜索或整理收藏。

界面使用 Go 和 MyGo 原生组件，路径保存在本地 JSON 文件里。无需账号，不上传文件或路径，也不在后台扫描磁盘。移除收藏只删除记录，源文件保持原样。

[![File Favorites 演示，悬停展开收藏、快捷键和搜索](docs/media/File-Favorites.webp)](https://github.com/streamsteel/File-Favorites/raw/refs/heads/main/docs/media/File-Favorites.mp4)

[▶ 观看 24 秒有声演示](https://github.com/streamsteel/File-Favorites/raw/refs/heads/main/docs/media/File-Favorites.mp4)

## 下载安装

打开 [GitHub 最新发布页](https://github.com/streamsteel/File-Favorites/releases/latest)，在 **Assets** 里下载适合你电脑的安装包。

| 平台 | 选择文件 | 安装方式 |
| --- | --- | --- |
| Windows x64 | `file-favorites-setup-*-amd64.exe` | 运行安装向导 |
| Windows x64 便携版 | `file-favorites-*-windows-amd64.zip` | 完整解压后运行 `File Favorites.exe` |
| macOS Apple 芯片 | `file-favorites-*-arm64.dmg` | 打开磁盘映像，将应用拖入「应用程序」 |

要试用 `main` 分支的最新构建，登录 GitHub，打开 [Build](https://github.com/streamsteel/File-Favorites/actions/workflows/build.yml?query=branch%3Amain)，选择一次成功的运行。在 **Artifacts** 下下载 `File-Favorites-<提交哈希>`，解压后按上表选择安装包。

请用同一次构建的 `SHA256SUMS` 核对下载文件。macOS 包使用本地签名，尚未公证。Windows 包没有发行商签名。

## 第一次使用

1. 把文件或目录拖进主窗口。也可以点「添加」，从系统选择器选取或粘贴绝对路径。
2. 在左下角新建分组，把卡片拖进分组。右键卡片可以改显示名、写备注或重新定位失效文件。
3. 把悬浮球拖到屏幕边缘，松手后它会吸附并露出半球。悬停展开面板，单击打开文件。程序和脚本会先要求确认。
4. 在「设置」里调整球体、主题、启动方式或快捷键。默认关闭主窗口后，应用仍会运行。要彻底退出，右键单击 Windows 通知区域或 macOS 菜单栏的星标，选择「退出」。

| 操作 | Windows | macOS |
| --- | --- | --- |
| 展开或收起面板 | `Ctrl + Alt + F` | `⌘ + ⌥ + F` |
| 唤回主窗口 | 双击悬浮球 | 双击悬浮球 |
| 打开选中的收藏 | `Enter` | `Return` |

[使用指南](docs/USAGE.md) 介绍多屏停靠、独立翻页、失效修复和导入导出。收藏保存在 `favorites.json`，设置保存在同目录的 `settings.json`。便携版也使用当前用户的配置目录。导出文件含路径和备注，分享前请检查内容。

## 从源码运行

需要 Go 1.27.3 或更高版本。仓库已通过 `go.mod` 固定 [MyGo v1.0.0-beta.14](https://github.com/egoist/mygo/tree/v1.0.0-beta.14)。首次构建会下载 Go 模块。

```sh
git clone https://github.com/streamsteel/File-Favorites.git
cd File-Favorites
go run .
```

开发时建议使用[隔离配置](docs/USAGE.md#使用隔离配置开发)。在 macOS 上运行完整检查和双平台打包命令前，确保 Xcode 命令行工具和 NSIS 的 `makensis` 可用。

```sh
bash scripts/check.sh
bash scripts/package.sh
```

安装包和校验文件生成在 `build/packages/`。在 Windows 上可直接运行 `go test ./...` 和 `go tool mygo build -platform windows/amd64`。更多构建步骤和手工验收项见[开发与发布记录](docs/EXECPLAN.md)。

## 自动构建与发布

- 每次推送分支、向 `main` 提交 Pull Request 或手动触发 [Build 工作流](.github/workflows/build.yml)，都会运行 macOS 检查和 Windows 测试。macOS 构建任务生成两个平台的安装包、Windows 便携版、对应源码和 SHA-256 校验文件，构建产物保留 30 天。
- 推送与 `mygo.json` 一致的 `vX.Y.Z` 标签时，两个平台的任务全部通过后才创建 GitHub Release。普通分支推送只生成构建产物。

## 许可证

Copyright © 2026 streamsteel。File Favorites 使用 [GNU GPL 第 3 版](LICENSE)（`GPL-3.0-only`）。第三方组件的版权和许可条款见 [THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt)。
