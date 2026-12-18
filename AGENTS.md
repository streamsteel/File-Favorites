# File Favorites 开发约定

目标是在 Windows 和 macOS 维护一个纯 Go 的本地文件收藏夹。仓库根目录也是 Go 模块根目录。先看 README.md、docs/EXECPLAN.md 和 git log。

- 本目录是 Go 模块。Go 1.27.3+，github.com/egoist/mygo 固定 v1.0.0-beta.14，使用 go tool mygo。只用 native UI，禁止 WebView、HTML、JS、TS、Bun、数据库、网络、遥测和文件内容预览。只允许开发时下载依赖和参考资料。
- 先运行 `go tool mygo skills get maintenance`，用 `go list -m -f '{{.Dir}}' github.com/egoist/mygo` 定位锁定源码，核对 ui/doc.go、具体签名和 examples。视图只挂载一次，用信号与绑定，事件内 Peek，阻塞工作移出 UI 线程，通过 Context.Post 回传，关闭时取消或丢弃过期工作。优先标准库。错误保留 %w 上下文，面向用户用简体中文说明处理方法。
- 配置只存引用。绝不移动、改名、删除或覆写被收藏的源文件。运行程序要先确认，失效可重新定位。路径用 filepath 处理，Windows 判重忽略大小写。只在启动、刷新及用户操作时读取元数据。JSON v1、RFC3339、原子写入、损坏先备份。测试始终隔离 FILE_FAVORITES_CONFIG，以临时文件及平台替身代替个人文件和真实打开操作。
- 每步按下列命令核验，变动共享状态补 go test -race ./...，UI 使用 ui.NewTester 检查 Untracked 和 StaticEffects，另启动实际应用。未验证的结果不得标完成。同一问题连续三次修复失败应停下报告。只在当前工作区的任务分支逐步本地提交，不使用额外 worktree。仅在用户明确授权的范围内设置远程、推送分支或发布标签。中间文件放被忽略的 .ai/，发版产物放 build/。更新本文件、docs/EXECPLAN.md 和 README.md。本机验收原始记录和个人路径不得随仓库、构建产物或 CI 日志公开。

```sh
gofmt -l .
go vet ./...
go tool mygo vet .
go tool mygo i18n check -generated
go test ./...
CGO_ENABLED=0 go test ./...
go tool mygo build -skip-dmg
```

交付前用 `go tool mygo build -platform darwin/arm64,windows/amd64`，按实际环境记录安装包、大小、启动与 RSS。Windows 交叉构建不代表实机运行。

## 模型与配置

- internal/model 维护唯一 ID、绝对路径、排序和组关系，internal/store 只读写配置。用空 groupId 表示未分组，“全部收藏”只作视图过滤条件。
- 合并按规范路径保留本地已有条目，同名组复用，异名同 ID 必须重映射。导入校验失败不得改写任一文件。损坏恢复只对启动加载生效。

## 视图验证

使用 MyGo 原生 GridView 和信号绑定，主题、键盘和布局优先沿用框架能力。实机截图仅限本应用窗口，截图、配置和临时探针在 .ai/，不得给发布构建接入自动化套接字。

## 添加与持久化

文件拖放、选择、粘贴共用路径校验，无法访问时给出原因。所有写入使用快照串行保存，成功后才展示，失败必须说明未保存。重复项只定位，不改分组和备注。

## 系统操作

系统选择、默认应用打开、文件管理器定位和复制经 internal/platform.Desktop。只用 MyGo Shell 传递本地绝对路径，禁止拼接 shell 命令。对可执行程序、脚本、移除、删除分组和替换导入，界面必须先得到明确确认。测试用临时路径、替身和官方 apptest，不能实际运行程序或打开个人文件。

## 交付验证

- `locales/zh-Hans.json` 声明应用及安装器的简体中文资源。修改后用 `go tool mygo generate` 重新生成 `locales/catalog_gen.go`，不要手改生成文件。桌面测试使用 apptest.Run，注入的持续性错误在 t.Cleanup 中显式重置。
- 在 macOS arm64 执行 MyGo 官方多平台构建。用 file、go version -m、codesign --verify 核对平台、工具链、依赖版本与签名，生成 DMG 后用 hdiutil verify 校验。Windows 目标使用 amd64，检查 PE GUI 类型。禁止为打包安装系统软件。制作 Windows 安装包时使用 UTF-8 语言环境和可用的 NSIS。可选项目内工具只对构建进程设置 PATH 和 NSISDIR，发布程序不依赖 NSIS。
- 启动时用临时配置，测同一进程首次可见窗口与静置约 10 秒后的 RSS。区分首次启动与复测，区分本机、模拟事件和交叉编译。对照 README 和 docs/EXECPLAN.md 的实际结果，不提交 build/ 中的产物。

## 第二阶段 · 桌面常驻

- 日常开发以 dev 为集成分支，发布分支为 main。收藏保持 JSON v1。设置独立存入同目录 settings.json，禁止用收藏导入导出写入设置。设置写入串行、原子，损坏回退并告知。开机启动仅响应用户显式更改。
- 悬浮球和分组面板使用原生透明、不抢焦点的置顶窗口，透明空白用 Window.SetInputRegion 穿透。不得申请录屏或辅助功能权限。只在交互动效期间调度帧，不扫描磁盘。面板只打开，不管理。保留运行程序和脚本的确认。
- 每步还要执行 go test -race -count=1 ./... 和双目标 MyGo 构建。测试使用隔离目录、临时收藏和单独的测试进程，清楚区分框架事件、系统事件和手工实测。
- 桌面交互约束见 README。测试时为每次运行使用独立目录，避免同目录其他配置共用 settings.json。配置路径冲突必须在损坏恢复之前拦截。开机启动读取系统实际状态，托盘切换与设置使用同一个保存入口。
- 快捷键先核对 ui/shortcutrecorder.go 与 modules.go，录制、冲突、禁用、保存失败与注销要保留一致状态。球与面板共享离开延时，只有拖动或动效时更新位置，显示器变化时重新定位。用 ui.NewTester 验证页面、动画和诊断，用 apptest 覆盖操作失败。系统命中与其他进程的输入焦点要单列实测证据。

## 自动化构建

- 在项目根目录运行 `bash scripts/check.sh`，macOS 双平台打包使用 `bash scripts/package.sh`。工作流定义在 `.github/workflows/build.yml`，Windows 原生测试独立运行。不要给 PR 和分支构建授予写入权限。
- 应用版本只有 `mygo.json` 一个来源。发布标签必须是对应的 `vX.Y.Z`，标签推送会公开发布。未经明确授权不推送标签。更新依赖后核对 `THIRD_PARTY_NOTICES.txt` 与打包资源。保留 GPL-3.0-only 声明和构建所需源码。
