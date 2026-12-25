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
- `mobile/androidstyle/kotlin/src/main/kotlin/.../Androidstyle.kt` 基于 Android 12+ 系统颜色资源与 Jetpack Window `1.4.0` 实现 `makeDisplay()`。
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
- **缩放不重挂载验证**：测试响应式布局（如 `forms.CenteredColumn` 或 `< 600` pt 自动折行的 `forms.Rows`）时，在同一个 `ui.Tester` 实例上连续调整多档窗口宽度，验证子视图仅挂载一次而不会随缩放重复重建。
- **对比度回归覆盖**：任何涉及主题或表面配色的改动，均须通过 `theme.AssertPaletteContrast` 覆盖 `windows`、`darwin` 与 `linux` 的深浅色模式，并通过 `MaterialPalette.Resolve` 测试残缺或极端 Android 系统色阶下的回退可读性。
