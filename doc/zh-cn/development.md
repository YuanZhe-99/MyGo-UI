# 开发

本文介绍 `github.com/YuanZhe-99/MyGo-UI` 的本地开发环境要求、独立验证门禁、Android 原生模块检查、多模块工作区联合开发流程以及界面测试编写规范。

## 环境要求

- **Go 1.27.5 及以上版本**：与 `go.mod` 中的 `go` 版本声明保持一致。`mygo` 命令行工具已通过 `go.mod` 中的 `tool github.com/egoist/mygo/cmd/mygo` 锁定，直接通过 `go tool mygo` 调用。
- **`-race` 所需的 CGO 工具链**：仅在运行 `go test -race ./...` 时需要受 Go 竞态检测器支持的目标平台（Linux `amd64`/`arm64`、macOS `amd64`/`arm64`、Windows `amd64`）。若本机架构原生不支持竞态检测（例如 `windows/arm64`），请在 WSL Linux 中运行 `go test -race ./...` 或通过 GitHub Actions CI 验证。
- **Android SDK 与 JDK（可选）**：仅在编译 `mobile/androidstyle/kotlin` 下的 Kotlin 原生库（运行 `go tool mygo native check` 或打包 Android 宿主 APK）时需要；全部 Go 单元测试与无头界面测试均无需安装 Android 工具链。

## 验证门禁

在仓库根目录下使用 `GOWORK=off` 运行完整独立验证门禁：

```sh
gofmt -l .
go mod tidy -diff
go vet ./...
go test ./...
go test -race ./...
CGO_ENABLED=0 go test ./...
go run ./tools/checkdocs
go tool mygo vet .
```

各命令的检查职责如下：

| 命令 | 检查目的 |
|---|---|
| `gofmt -l .` | 确保所有 Go 源码符合标准格式（输出必须为空） |
| `go mod tidy -diff` | 确认在 `GOWORK=off` 独立模式下 `go.mod` 与 `go.sum` 干净且自洽 |
| `go vet ./...` | 对全部包执行标准 Go 静态分析 |
| `go test ./...` | 运行全部单元测试、无头 `ui.Tester` 测试、WCAG 对比度校验以及 `guard/TestNoDomainLeak` |
| `go test -race ./...` | 检查并发访问安全性（例如 `tray.FlyoutHost` 快照读写锁） |
| `CGO_ENABLED=0 go test ./...` | 确认所有包与非 Android 平台桩代码在纯 Go 环境下可移植且全部通过 |
| `go run ./tools/checkdocs` | 校验 `doc/en-us/` 与 `doc/zh-cn/` 的文件集合及 Markdown 结构完全镜像 |
| `go tool mygo vet .` | 检测未追踪的信号读取、在视图作用域外创建元素等 MyGo 响应式常见错误 |

带有 ARB 多语言目录的宿主应用还需在其自身仓库内运行 `go tool mygo i18n check -generated`。

## 原生模块检查（`mobile/androidstyle`）

`mobile/androidstyle` 是标准的 MyGo 原生模块（`//mygo:native`）：

- `mobile/androidstyle/androidstyle.go` 定义 Go 接口契约（`Display` 与 `Tones`）。
- `mobile/androidstyle/kotlin/src/main/kotlin/.../Androidstyle.kt` 基于 Android 12+ 系统颜色资源与 Jetpack Window `1.5.1` 实现 `makeDisplay()`。
- `androidstyle_native.go` 与 `Androidstyle.mygo.kt` 为**自动生成文件**——切勿手动编辑。

在配置好 Android 工具链的环境中修改 `androidstyle.go` 或 `Androidstyle.kt` 后，进入 `mobile/androidstyle` 校验绑定生成与 Kotlin 编译：

```sh
cd mobile/androidstyle
go tool mygo native check
```

完整的原生模块约定请参阅 `mobile/androidstyle/AGENTS.md`。

## 多模块联合开发

在配合下游 MyGo 宿主应用进行多仓联调时：

1. 使用同级目录检出多个仓库，并在 `MyGo-UI` 仓库外部维护未纳入版本控制的 `go.work`。
2. 切勿在 `go.mod` 中提交本地 `replace` 指令，也切勿直接修改 `GOMODCACHE` 缓存目录中的文件。
3. 先在 `MyGo-UI` 中实现并验证通用界面原语，运行 `go test ./guard/...` 确保未引入任何下游特定领域术语。
4. 提交前务必在 `GOWORK=off` 下重新跑通完整[验证门禁](#验证门禁)，确保 `go.mod` 与 `go.sum` 独立构建完全通过。

## 界面与对比度测试规范

- **确定性虚拟时钟**：使用 `ui.NewTester`（或 `uitest.Render`），通过 `tt.Advance(d)` 推进计时器，切勿调用 `time.Sleep`。`ui.Tester` 从固定时间戳启动，每帧推进 `16 ms`。
- **响应式卫生性断言**：在挂载和交互测试后调用 `uitest.AssertReactive(t, tt)`，确保 `tt.Untracked()`、`tt.StaticEffects()` 与 `tt.OwnedWrites()` 均为空。
- **缩放不重挂载验证**：测试响应式布局（如 `forms.CenteredColumn` 或随行宽不足自动折行的 `forms.Rows`）时，在同一个 `ui.Tester` 实例上连续调整多档窗口宽度，验证子视图仅挂载一次而不会随缩放重复重建。
- **对比度回归覆盖**：任何涉及主题或表面配色的改动，均须通过 `theme.AssertPaletteContrast` 覆盖 `windows`、`darwin` 与 `linux` 的深浅色模式，并通过 `MaterialPalette.Resolve` 测试残缺或极端 Android 系统色阶下的回退可读性。

## 持续集成与发布验证

Dependabot 每周检查 GitHub Actions 和 Go 模块。更新 MyGo 时，用 `go tool mygo migrate-ui .` 预览迁移建议，并在合并前验证实际界面行为。

`CI` 检查拉取请求、推送到 `main` 的提交和手动运行。`Result` 按变更分类检查各任务的结果。普通文档改动可跳过平台任务。基准不明、修改版本历史或手动检查时运行完整矩阵。`GOWORK=off` 隔离当前模块。CI 执行 `python3 -B -m unittest discover -s .github/scripts`，并使用经过摘要校验的 actionlint 检查工作流语法。

手动运行 `Release` 可预览发布结果，无需正式签名密钥，也不会公开版本。修改交付脚本的拉取请求同样会生成预览。仅推送附注标签 `vX.Y.Z` 才能发布。先推送提交，等待 `main` 的完整 CI 通过，再推送标签。预检核对同一提交、版本号和两种语言的版本历史。发布时检查远端草稿和公开后的文件，不覆盖有冲突的草稿或已公开版本。可在 `release-preview` 产物中查看双语页面。

标签工作流调用 `ci.yml` 执行模块测试矩阵，并创建包含指定版本 `go get` 命令的源码发布页。

### 运行器选择

默认使用 GitHub 托管运行器。`MYGO_MACOS_ARM64_RUNNER`、`MYGO_MACOS_X64_RUNNER` 和 `MYGO_LINUX_ARM64_RUNNER` 可为已有目标选择 `github` 或 `self-hosted`。有签名需求时，`MYGO_MACOS_RELEASE_RUNNER` 单独选择发布用 Mac。自建机清单查询需要只读的 `MYGO_RUNNER_READ_TOKEN`。派发前若找不到符合条件的空闲主机，默认的 `MYGO_RUNNER_FALLBACK=github` 会选择同平台托管机。设为 `stop` 则停止。任务派发后由 GitHub 排队，主机中途离线时需要取消并重跑。

自建机应使用隔离的一次性环境，仅对受信任的工作流开放。在系统、架构及 `self-hosted` 标签外，测试机使用 `mygo-native`，签名机使用 `mygo-release`，独立的 Linux ARM64 实验任务使用 `mygo-apple-lab`。仅靠标签无法限制访问。注册前需配置访问控制，来自外部的拉取请求继续使用托管环境。

在 `main` 手动运行 **macOS under Linux** 时，选择 `hosted-arm64` 或 `hosted-x64` 即可在 GitHub 托管机器上检查一次，无需开启常驻实验。工作流使用 `CGO_ENABLED=0` 交叉编译 Darwin ARM64 / x86_64，链接 `./forms`，再用固定版本的 [owngoal 验证器](https://github.com/owngoal-dev/xcodebuild-linux-action-arm64/tree/v1.3.0/actions/verify) 核对 Mach-O 架构。编译用时见任务摘要，环境准备和验证用时见对应步骤。该路径不使用 Apple SDK、客体系统或签名密钥，也不上传发布文件。

`configured` 遵循 `MYGO_MACOS_UNDER_LINUX`。默认 `off` 关闭这条路径，`manual` 允许手动运行，`shadow` 还会随 `main` 推送并行运行。只有另行授权的独立一次性 Linux ARM64 运行器设置 `MYGO_APPLE_LAB_APPROVED=true` 后才可启动客体。默认的 `adapter` 驱动向 `/opt/mygo-lab/bin/macos-under-linux` 传入 `--source`、`--output` 和 `--commit`。使用 `MYGO_APPLE_LAB_DRIVER=idroid` 时，将 v1.3.0 启动脚本置于 `/opt/mygo-lab/bin/run-xcodebuild-linux.sh`，并预置隔离的 `/opt/mygo-lab/guest/root` 和配套的 `/opt/mygo-lab/guest/build-ikernel/ikernel`。脚本校验启动文件摘要，独占客体，并要求 `TestPreferenceBoundary` 实际通过。部署前须核实适用的 Apple 授权，任务结束后销毁运行器。原生 macOS 检查和发布签名保持独立。
