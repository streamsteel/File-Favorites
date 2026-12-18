# 开发、构建与验收

[项目首页](../README.md) · [使用指南与配置格式](USAGE.md) · [构建工作流](../.github/workflows/build.yml)

## 源码布局

仓库根目录包含 `go.mod`、`main.go` 和 `mygo.json`，克隆后直接在根目录执行命令。`go.mod` 锁定工具链下限和 MyGo 版本，发布版本取自 `mygo.json`。

| 目录 | 职责 |
| --- | --- |
| `internal/app` | 主窗口、悬浮球、分组面板、托盘和快捷键的状态及交互 |
| `internal/model` | 收藏、分组、校验、合并及排序 |
| `internal/platform` | 系统选择器、默认应用、剪贴板和可执行文件判断 |
| `internal/settings` | 设置默认值、范围及停靠偏好 |
| `internal/store` | 收藏与设置独立读写、原子保存和损坏恢复 |
| `internal/testutil` | 测试共用的收藏持久化断言，发布程序不引用 |
| `locales`、`resources` | 简体中文资源、生成的语言目录和应用图标 |
| `scripts`、`.github/workflows` | 本地与 CI 共用的检查、打包及发布流程 |

## 开发检查

使用隔离的 `FILE_FAVORITES_CONFIG`。只对临时文件和桌面替身执行测试。变更 `locales/zh-Hans.json` 后运行 `go tool mygo generate`，提交同步生成的 `locales/catalog_gen.go`。

```sh
bash scripts/check.sh
go tool mygo build -skip-dmg
```

[检查脚本](../scripts/check.sh) 在 macOS 运行格式检查、模块校验、Go 与 MyGo 静态检查、语言目录检查、常规测试、禁用 CGO 测试、竞态检测和 Windows x64 交叉静态检查。独立的 Windows runner 以 `CGO_ENABLED=0` 执行 `go test -count=1 ./...`，其中包括 Windows 路径用例。macOS 符号链接测试只在 macOS 执行。

## 打包与发布流程

1. 在 macOS 上准备 Go、Xcode 命令行工具和 [NSIS](https://formulae.brew.sh/formula/makensis)。`makensis` 必须在当前进程的 `PATH` 中。使用可移植的 NSIS 时将 `NSISDIR` 指向它的 `share/nsis` 目录。
2. 运行 `bash scripts/package.sh`。脚本用新的临时输出目录执行 `go tool mygo build -platform darwin/arm64,windows/amd64`，检查 DMG、应用签名、可执行文件架构、许可文件及 ZIP 内容，最后写入 `build/packages/`。找不到 Windows 安装包时直接报错。
3. macOS 下在产物目录运行 `shasum -a 256 -c SHA256SUMS`。Windows 可用 `Get-FileHash -Algorithm SHA256` 对照指定文件。GitHub Actions 额外生成当前提交的 `source.zip` 并将其纳入校验。
4. 合并到 `main` 后核对 [Actions](https://github.com/streamsteel/File-Favorites/actions/workflows/build.yml) 中的 macOS 和 Windows 任务。仅在准备正式发布时，为目标提交创建并推送名称与 `mygo.json` 版本一致的 `vX.Y.Z` 标签。版本不符时构建失败。发布任务只在标签推送时取得写权限，重新校验同一工作流的产物后创建 Release。

## 历次验收范围

- **文件收藏夹**　分组、路径校验与去重、拖放、备注、排序、导入导出、损坏备份和运行前确认均有回归用例。界面通过 `ui.NewTester` 与 `apptest` 测试，保留真实用户文件和系统设置。
- **桌面常驻**　macOS 上用隔离数据与框架事件验证双屏、四边吸附、半隐藏、输入区域、前台焦点、分组翻页、改键、登录项注册与撤销。发布程序重复启动恢复同一主窗口，球窗数量保持为一。一次后台采样使用 5 组 12 条收藏，球体可见、主窗口隐藏，10 至 30 秒内 21 次采样的平均 RSS 为 103.38 MiB，平均 CPU 为 0.20%。该数据只代表这次 macOS 测量。
- **首次公开构建**　模块和文档移到仓库根目录，模块路径与 GitHub 地址一致。Go 1.27.3 和 MyGo v1.0.0-beta.14 保持不变。macOS arm64 本地完成检查、双平台打包和应用启动。两个安装包均随附 GPL 正文及第三方许可。登录启动、全屏输入和系统打开的自动化验证采用隔离环境或替身。

## 跨平台测试约定

- 配置往返测试按 JSON v1 完整比较字段，保留 RFC3339 时间偏移和纳秒。UTC 环境下 Go 将零偏移的本地时间写为 `Z`，读回时内部时区对象可能变化。另有零、正、负偏移三个固定样本，可用 `TZ=UTC go test -count=1 ./internal/store ./internal/app` 复现 CI 时区。
- 小窗口中的标题和计数使用当前系统字体的自然宽度作为基准。Windows 和 macOS 的字形宽度可以不同，实际文本框必须能容纳完整文字。

## 手工验收清单

CI 通过不能覆盖真实桌面交互。正式发布前，在各目标系统记录版本、架构、安装来源及以下检查结果。

- [ ] 安装后首次启动、再次启动、托盘退出与卸载。
- [ ] 从访达或资源管理器拖入临时文件，验证去重、修复失效路径和真实默认应用接收。
- [ ] 跨不同缩放比例拖动，检查四边停靠、半隐藏、透明区域穿透、动画和屏幕热插拔。
- [ ] 在其他应用输入时实按全局快捷键，检查焦点、冲突提示和全屏行为。
- [ ] 使用系统登录项启动，确认主窗口隐藏、托盘与悬浮球符合设置。复测空闲 CPU 和 RSS。
