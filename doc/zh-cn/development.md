# 开发

本文介绍 `github.com/YuanZhe-99/MyGo-UI` 的本地开发环境要求、热缓存迭代与完整独立验证门禁、`mobile/androidstyle` 原生模块检查、多模块工作区联合开发流程、界面测试编写规范以及持续集成与发布验证流水线。

## 环境要求

- **Go 1.27.5 及以上版本**：与 `go.mod` 中的 `go` 版本声明保持一致。`mygo` 命令行工具已通过 `go.mod` 中的 `tool github.com/egoist/mygo/cmd/mygo` 锁定，直接通过 `go tool mygo` 调用。
- **`-race` 所需的 CGO 工具链**：仅在运行 `go test -race ./...` 时需要受 Go 竞态检测器支持的目标平台（Linux `amd64`/`arm64`、macOS `amd64`/`arm64`、Windows `amd64`）。若本机架构原生不支持竞态检测（例如 `windows/arm64`），请在 WSL Linux 中运行 `go test -race ./...` 或通过 GitHub Actions CI 验证。
- **Android SDK 与 JDK（可选）**：仅在本地校验 `mobile/androidstyle/kotlin` 下的 Kotlin 原生库编译（运行 `go tool mygo native check ./mobile/androidstyle` 或打包 Android 宿主 APK）时需要；全部 Go 单元测试与无头界面测试均无需安装 Android 工具链。
- **Python 3.11+（可选）**：用于本地运行 `.github/scripts/` 下的离线持续集成与发布契约单元测试。

## 验证门禁

日常迭代修改时，优先从覆盖当前改动最小范围的可缓存包测试开始（例如 `go test ./forms ./guard/...`）。默认保持 Go 编译与测试缓存热态，仅在定向复现时按需使用 `-count=1`，切勿将其作为全仓常规参数；所有一次性渲染产物与临时文件均应写入 `t.TempDir()`。

在完成改动准备提交或发版前，请在仓库根目录下使用 `GOWORK=off` 运行完整独立验证门禁：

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

修改 `.github/workflows/*` 或 `.github/scripts/*` 时，还应运行离线流水线与验证器契约测试：

```sh
python3 -B -m unittest discover -s .github/scripts -p 'test_*.py'
```

带有 ARB 多语言目录的宿主应用还需在其自身仓库内运行 `go tool mygo i18n check -generated`。

## 原生模块检查（`mobile/androidstyle`）

`mobile/androidstyle` 是标准的 MyGo 原生模块（`//mygo:native`）：

- `mobile/androidstyle/androidstyle.go` 定义 Go 接口契约（`Display` 与 `Tones`）。
- `mobile/androidstyle/kotlin/src/main/kotlin/.../Androidstyle.kt` 基于 Android 12+ 系统颜色资源与 Jetpack Window `1.5.1`（`mobile/androidstyle/kotlin/build.gradle.kts`）实现 `makeDisplay()`。
- `androidstyle_native.go` 与 `Androidstyle.mygo.kt` 为**自动生成文件**——切勿手动编辑。

在配置好 JDK 与 Android SDK 的环境中修改 `androidstyle.go`、`Androidstyle.kt` 或 `kotlin/build.gradle.kts` 后，可在仓库根目录下校验绑定生成与 Kotlin 编译：

```sh
go tool mygo native check ./mobile/androidstyle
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
- **缩放不重挂载验证**：测试响应式布局（如 `forms.CenteredColumn`、`forms.Rows.Content`、`forms.Rows.Field`、`forms.Choices` 或 `forms.Preferences`）时，在同一个 `ui.Tester` 实例上连续调整多档窗口宽度，验证有状态子控件仅挂载一次而不会随缩放重复重建。
- **对比度回归覆盖**：任何涉及主题或表面配色的改动，均须通过 `theme.AssertPaletteContrast` 覆盖 `windows`、`darwin` 与 `linux` 的深浅色模式，并通过 `MaterialPalette.Resolve` 测试残缺或极端 Android 系统色阶下的回退可读性。

## 持续集成与发布验证

Dependabot（`.github/dependabot.yml`）每周自动检查 GitHub Actions（次版本与补丁更新）以及 Go 模块依赖。评估 `github.com/egoist/mygo` 升级时，请先执行 `go tool mygo migrate-ui .` 预览 API 迁移提示，并在合并前完整验证相关界面行为与原生模块绑定。

### 模块持续集成与变更分类（`ci.yml`）

`.github/workflows/ci.yml` 在 `main` 分支推送、拉取请求、手动触发（`workflow_dispatch`）与工作流复用（`workflow_call`）时以 `GOWORK=off` 隔离运行：

- **`Changes` 任务**：通过 `.github/scripts/ci.py changes` 分类变更路径，执行离线交付与版本选择契约单元测试（`python3 -B -m unittest discover -s .github/scripts -p 'test_*.py'`），并使用经 SHA-256 摘要校验的 `actionlint` 检查 `.github/workflows/*.yml` 语法。若提交仅修改 `README.md` 或 `doc/**.md`（不含 `version-history.md`），则直接执行 `go run ./tools/checkdocs` 并省略跨平台编译矩阵；对比基准未知、修改 `version-history.md`、标签构建或手动触发时一律运行完整代码矩阵。
- **`Test` 跨平台矩阵（`ubuntu-latest`、`windows-latest`、`macos-latest`）**：依次执行 `gofmt -l .`、`go mod tidy -diff`、`go mod verify`、`go vet ./...`、带 JSON 摘要且拦截空测试集的 `go test ./...`、`go test -race ./...`、`CGO_ENABLED=0 go test ./...`、`go run ./tools/checkdocs` 与 `go tool mygo vet .`；在 Linux 运行器上还会额外执行 `go tool mygo native check ./mobile/androidstyle` 校验 Android 原生桥接。
- **`Result` 汇总门禁**：调用 `ci.py result` 核对所有应调度任务均已成功，且仅在完整代码与原生验证矩阵全部执行通过时写入 `Full verification passed.` 标记。

### 经核验的模块源码发布（`release.yml`）

`MyGo-UI` 发布经完整验证的 Go 模块源码版本，供下游通过 `go get github.com/YuanZhe-99/MyGo-UI@vX.Y.Z` 引入：

- **发布顺序与前置预检（`release.py preflight`）**：发版时必须先将提交推送到 `main` 分支，等待该提交对应的完整 `main` 推送 CI（含 `Full verification`）通过后，再推送附注标签 `vX.Y.Z`。预检会严格校验 SemVer 标签格式、附注标签对象与 `main` 分支祖先关系、同一提交 SHA 的完整 `main` 推送 CI 成功记录（拉取请求或仅文档 CI 结果无法满足认证）、稳定版版本号单调递增，以及 `doc/zh-cn/version-history.md` 与 `doc/en-us/version-history.md` 中均存在非空的 `## vX.Y.Z` 章节。
- **双语发布预览与非破坏性公开（`release.py preview` / `publish`）**：手动触发 `Release` 或在拉取请求中修改交付脚本时，工作流会调用 `ci.yml`（`Verify module`）并上传 `release-preview` 双语预览产物，无需签名密钥也不会公开版本。仅推送附注标签 `v*` 时才会执行 `publish`：创建或续传绑定当前提交的草稿，生成双语更新说明与指定版本的 `go get` 命令，审计远端元数据，并严格拒绝覆盖任何已公开版本或回退 `Latest` 指针。

### 运行器路由与角色隔离

- **托管默认策略与回退机制**：工作流默认使用 GitHub 托管运行器，所有外部或普通拉取请求始终固定在托管运行器上执行。在受信任的 `main` 或标签任务中，可通过仓库变量（`MYGO_MACOS_ARM64_RUNNER`、`MYGO_MACOS_X64_RUNNER`、`MYGO_LINUX_ARM64_RUNNER` 与 `MYGO_MACOS_RELEASE_RUNNER`）选择 `github` 或 `self-hosted`，并借助只读 `MYGO_RUNNER_READ_TOKEN` 在派发前检查空闲容量。无可用空闲自建机时，`MYGO_RUNNER_FALLBACK=github`（默认）自动回退到同平台托管运行器，设为 `stop` 则直接报错终止。
- **单一角色一次性工作节点**：自建运行器须在注册前配置好访问控制并采用一次性隔离环境。路由逻辑强制要求角色标签互斥——测试节点使用 `mygo-native`、签名节点使用 `mygo-release`、隔离的 Linux ARM64 实验室节点使用 `mygo-apple-lab`——同时挂载多个角色标签的机器会被直接拒绝。

### 原生 macOS 构建与 Linux 托管 Darwin 辅助验证（`macos-under-linux.yml`）

`MyGo-UI` 将权威的原生 macOS 验证门禁与免 Apple SDK 的 Linux 托管 Darwin 二进制辅助检查严格区分：

- **原生 macOS 运行器的职责**：`ci.yml` 中的 `macos-latest` 使用 Apple 原生工具链与系统框架编译，直接运行 macOS 单元测试、`-race` 竞态检测与 `ui.Tester` 套件，作为正式发布门禁（在下游宿主应用中还承担 Apple 代码签名及 `.app`/`.dmg` 打包）。
- **Linux 托管 Darwin 辅助验证的能力与边界**：`.github/workflows/macos-under-linux.yml` 在 Linux 环境运行（`hosted-arm64` 对应 `ubuntu-24.04-arm`、`hosted-x64` 对应 `ubuntu-24.04`，以及 `configured` 路由）。它以 `GOOS=darwin CGO_ENABLED=0` 交叉编译全仓包（`go build -mod=readonly ./...`）并为 `arm64` 与 `amd64` 链接 `./forms` 测试二进制文件（`go test -c -mod=readonly`），随后调用 [`owngoal-dev/xcodebuild-linux-action-arm64`](https://github.com/owngoal-dev/xcodebuild-linux-action-arm64/releases) 校验 Mach-O 结构与目标架构（`arm64` 与 `x86_64`）。即使常驻实验室开关关闭，也可在 `main` 分支手动选择 `hosted-arm64` 或 `hosted-x64` 运行单次托管检查；该路径不使用 Apple SDK、不启动客体系统、不接触签名密钥、不上传发布文件，也不替代原生 macOS CI 门禁。
- **自动跟随上游最新稳定版验证器（`.github/scripts/owngoal.py`）**：每次 Linux 任务都会查询上游仓库全部发布记录，跨补丁、次版本与主版本自动选取已发布的最高稳定版 `vX.Y.Z` 标签——排除草稿（draft）、预发布/预览版（prerelease）、未发布标签以及 `toolchain-*` 工具链归档。脚本启用 `fetch.fsckObjects=true` 单次检出该标签，在任务摘要中记录实际解析的标签与提交 SHA，提取 `scripts/run-xcodebuild-linux.sh` 的 SHA-256 摘要，并在任务结束时彻底清理临时编译产物与 `.github/owngoal`。
- **可选的隔离 Linux ARM64 客体冒烟执行**：`configured` 目标遵循 `MYGO_MACOS_UNDER_LINUX` 变量（默认 `off` 关闭；`manual` 允许手动触发；`shadow` 随 `main` 推送并行运行）。仅当另行授权的独立一次性自建 Linux `aarch64` 节点（`mygo-apple-lab`）显式开启 `MYGO_APPLE_LAB_APPROVED=true` 时才会启动客体环境。运维方须在部署前核实适用的 Apple 授权并在任务结束后销毁节点：默认 `MYGO_APPLE_LAB_DRIVER=adapter` 调用 `/opt/mygo-lab/bin/macos-under-linux --source --output --commit`；`MYGO_APPLE_LAB_DRIVER=idroid`（`.github/scripts/idroid-smoke.sh`）则按检出时记录的 SHA-256 摘要校验启动器副本，获取 `/opt/mygo-lab/guest/launch.lock` 排他锁，启动预置的 `/opt/mygo-lab/guest/root` 与配套 `ikernel`，并要求 `TestPreferenceBoundary` 实际执行通过。
