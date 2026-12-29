# 平台说明

`MyGo-UI` 将 **Windows**、**macOS**、**Linux** 与 **Android** 均作为一等公民目标平台。各平台通过 [MyGo](https://github.com/egoist/mygo) 接入系统原生窗口材质、取色与输入能力，同时在纯 Go 层共享完全一致的响应式布局与无障碍对比度规则。

## 平台支持矩阵

| 平台 | 窗口材质与面板圆角 | 窗口标题栏与导航外框 | 托盘与系统集成 | 动态取色与屏幕姿态 |
|---|---|---|---|---|
| **Windows**（`amd64`、`arm64`） | `VibrancyMica`，`#F3F3F5` / `#111113` 底色，`4` pt 面板圆角（全屏 `0` pt） | 自绘 `40×30` pt `WindowButtons`（`OwnWindowButtons = true`），支持按窗口分层恢复原生贴靠布局命中区域、`PanelButtons` 与 `ScrimWindowButtons` | `ClickRouter` `250 ms` 单击/双击/右键分流，非毛玻璃浮窗采用纯色 `Surface` `PanelChrome`，支持彩色/模板/纯白/自定义 PNG 图标 | 跟随系统深浅色切换；WCAG `4.5:1` 桌面调色板 |
| **macOS**（`arm64`、`amd64`） | `VibrancySidebar`，`#ECECEF` / `#1B1B1F` 底色，`14` pt 面板圆角（全屏 `0` pt） | 使用系统原生红黄绿按钮（`OwnWindowButtons = false`）；`TitleBarMetrics` 与 `PaneTop` 对齐内嵌按钮底边 | 菜单栏 `ClickRouter.PanelClosed` 协同处理 `NSPopover` 提前收起；仅用 Alpha 通道的模板图标；`SetDockVisible` 程序坞显隐控制 | 跟随系统深浅色切换；WCAG `4.5:1` 桌面调色板 |
| **Linux**（`amd64`、`arm64`） | `VibrancyNone`，`#F3F3F5` / `#111113` 底色，`4` pt 面板圆角（全屏 `0` pt） | 自绘 `40×30` pt `WindowButtons`（`OwnWindowButtons = true`）、`PanelButtons` 与 `ScrimWindowButtons` 模态透出 | StatusNotifier / 系统托盘多状态 PNG 图标；非毛玻璃浮窗使用 `1` pt 描边圆角 `PanelChrome` | 跟随桌面环境深浅色切换；WCAG `4.5:1` 桌面调色板 |
| **Android**（`arm64`，API 29+） | Material 3 六级表面色阶梯级（`SurfaceLowest` 至 `SurfaceHighest`） | `FloatingIsland`（距底部安全区 `12` dp）或左右侧边导航栏（`Placement.Rail`）、`TopBar`、原生底部面板与预测式 `BackRouter.FollowStack` | 通过 `reactive.VisibilityGate` 合并前后台重绘，并通过 `reactive.Demand` 跨界面共享任务生命周期 | Android 12+（API 31+）`android.R.color.system_*` 系统色阶提取与 Jetpack Window `1.5.1` 垂直 `HALF_OPENED` 半开铰链监听 |

## Windows

- **Mica 材质、早期窗口归属与自绘窗口标题栏按钮**：`chrome.WindowOptions` 启用 `TitleBarHiddenInset`、隐藏默认 Win32 标题栏按钮并开启 `mygo.VibrancyMica`。`chrome.WindowButtons` 绘制最小化、最大化/还原与关闭三键（尺寸 `40×30` pt、键间距 `4` pt、`10` pt SVG 图标、关闭悬停色 `#C42B1C`），并为最大化/还原按钮标记 `.MaximizeButton()`，悬停或长按时可呼出 Windows 11 原生贴靠布局（Snap Layouts）菜单。若首帧渲染早于宿主保存 `*mygo.Window` 引用（`win == nil`），`WindowButtons` 会通过 `mygo.CurrentWindow()` 绑定当前视图所属窗口，避免误取其他全局焦点窗口。
- **分层模态窗口按钮可达性与贴靠区域恢复**：当全窗口模态浮层（`forms.FormDialog`、`forms.SettingsSheet` 或 `forms.CommandPalette`）打开时，`chrome.ScrimWindowButtons` 会在遮罩层上方投射高对比度浅色标题栏按钮，用户无需丢弃草稿即可最小化、最大化或关闭窗口。在 `forms.Preferences` 受保护的偏好设置面板中，可通过 `Panel.Caption` 挂载 `chrome.PanelButtons`，将标题栏按钮置于同一模态层 `48` pt 拖动区上方，同时让底层顶栏按钮在原位置保持隐藏占位。`chrome` 按窗口（`*ui.Context`）维护底层顶栏与各浮层按钮的有序栈，关闭嵌套面板或切换底层顶栏布局后，自动将 Windows 11 贴靠布局原生命中区交还给当前最上层存活按钮。
- **托盘浮窗与模板图标**：Windows 原生浮窗自带窗口边框，因此非毛玻璃模式下的 `tray.PanelChrome(false, "windows", radius)` 不再叠加内层描边。模板托盘图标（`TrayIconMonochrome` 或开启 `customTemplate = true` 的 `TrayIconCustom`）输出纯黑 RGB 像素与 Alpha 遮罩，在浅色任务栏上呈黑色，在深色任务栏上由 MyGo 自动反白显示。

## macOS

- **红黄绿窗口按钮对齐与全屏圆角**：macOS 保留系统原生窗口按钮（`OwnWindowButtons == false`）。由于新版 macOS 的 `ui.TitleBar.Height` 包含额外工具栏高度，`chrome.TitleBarMetrics` 与 `chrome.PaneTop` 依据窗口按钮下沿 `tb.Bottom` 计算垂直居中与顶部边距。`chrome.PaneCorner("darwin", fullscreen)` 采用与 macOS 窗口曲率匹配的 `14` pt 圆角，并在 `chrome.WatchFullScreen` 报告进入全屏时自动归零。
- **菜单栏 `NSPopover` 点击时序协同**：当菜单栏 `NSPopover` 处于展开状态时，再次点击状态栏图标会由 AppKit 先自动关闭弹窗，随后才触发状态栏点击回调。宿主在弹窗关闭钩子中调用 `ClickRouter.PanelClosed()` 记录 `closedAt` 时间戳后，`250 ms` 内的快速二次点击即可准确识别为双击并聚焦主窗口，而不会误将弹窗重新打开。
- **程序坞图标显隐控制**：`tray.SetDockVisible` 在主线程封装 `mygo.App.Dock.Show()` 与 `mygo.App.Dock.Hide()`，供支持常驻菜单栏的应用动态切换程序坞图标可见性。

## Linux

- **高对比度纯色表面**：`chrome.WindowMaterial("linux")` 选用 `mygo.VibrancyNone`，不依赖特定窗口合成器的模糊扩展。`theme.Desktop("linux", dark, brand)` 将浅色（`#F3F3F5` / `#FFFFFF`）与深色（`#111113` / `#18181B`）面板同细腻边框（`11%` / `9.5%` 透明度）及自绘 `WindowButtons`、`PanelButtons`、`ScrimWindowButtons` 搭配，保证在各桌面环境下均清晰可读。
- **托盘浮窗描边**：在缺少客户端阴影的 X11 或 Wayland 窗口管理器下，`tray.PanelChrome(false, "linux", radius)` 为非毛玻璃浮窗显式绘制 `1` pt `Palette.Border` 边框与圆角，使浮动面板边界始终清晰分明。

## Android 与折叠屏姿态

- **零权限动态取色（Android 12+ / API 31+）**：`mobile/androidstyle` 通过 `Native.context.getColor(...)` 读取 23 个公开系统色阶资源（`system_accent1_*`、`system_accent2_*`、`system_neutral1_*`、`system_neutral2_*`），并插值生成 Material 3 各级容器表面色（`Tones.Palette`），全程无需申请存储或壁纸权限。
- **Android 10–11 与不完整厂商主题的优雅回退**：在 SDK `< 31`、非 Android 宿主（`mobile/display_other.go`）或系统资源缺失/含半透明颜色的设备上，`Tones.Palette()` 返回 `MaterialPalette.Available = false`，完整保留 `theme.StaticMaterial`。若部分定制系统仅提供了有效的强调色而遗漏容器前景色，或六级中性表面色阶梯级中有任一层无法达到 `4.5:1` 文字对比度，`MaterialPalette.Resolve` 会单独修复缺失前景色，或将整组中性表面色统一回退到静态方案。
- **折叠屏半开铰链追踪（`androidx.window:window:1.5.1`）**：`AndroidDisplay.watchHinge` 注册 `Application.ActivityLifecycleCallbacks`，仅在当前 `Activity` 处于前台恢复态时于 `Dispatchers.Main.immediate` 启动单个 `WindowInfoTracker.getOrCreate(activity).windowLayoutInfo(activity)` 数据流收集器，妥善兼容无界面后台启动与 Activity 重建。当检测到分隔型垂直 `FoldingFeature` 进入 `HALF_OPENED` 状态时，`mobile.ObserveDisplay` 向界面线程投递 `Posture{HalfOpened: true, Vertical: true}`，使折叠屏内屏（`width >= 520` dp）自动启用 `mobile.CanSplit` 双栏布局；平展或无铰链设备则按平板宽高比规则（`width >= 600` dp、`height >= 480` dp、`width/height >= 0.82`）判定分栏。

## 验证覆盖范围与已知限制

- **跨平台自动化 CI 与 Android 原生桥接校验**：GitHub Actions（`.github/workflows/ci.yml`）在 `ubuntu-latest`、`windows-latest` 与 `macos-latest` 三大运行器上自动执行格式检查、`go mod tidy -diff`、`go mod verify`、`go vet`、单元测试与无头 `ui.Tester` 测试、`-race` 竞态检测、`CGO_ENABLED=0 go test`、`tools/checkdocs` 及 `go tool mygo vet .`，并在 Linux 运行器上执行 `go tool mygo native check ./mobile/androidstyle`，校验原生桥接生成文件与针对 AndroidX Window `1.5.1` 的 Kotlin/Gradle 编译。
- **原生 macOS 运行器与 Linux 托管 Darwin 辅助验证分工**：`ci.yml` 中的原生 `macos-latest` 运行器提供完整的 Apple SDK/系统框架支持、真实 macOS 测试运行与 `-race` 覆盖。作为补充校验，`.github/workflows/macos-under-linux.yml` 在 Linux 上以 `GOOS=darwin CGO_ENABLED=0` 交叉编译 `arm64` 与 `amd64` 包并链接 `./forms` 测试二进制文件，自动拉取 `owngoal-dev/xcodebuild-linux-action-arm64` 已发布的最高稳定版 `vX.Y.Z` 校验 Mach-O 结构与目标架构；该路径不依赖 Apple SDK、不接触签名密钥且不产生发布产物（详见 [development.md](development.md)）。
- **无头界面渲染与对比度验证**：离屏 `ui.Tester` 测试套件覆盖多语种文字渲染（`Settings`、`设置`、`設定`、`環境設定`）、各桌面平台与品牌色在深浅色下的 WCAG `4.5:1` 对比度、连续多档缩放下的限宽居中列与对齐选择字段重排稳定性、受保护的偏好设置面板焦点锁定与紧凑目录切换、多窗口及嵌套模态层贴靠目标恢复、`Demand` 共享任务上下文取消、跨页面滚动位置恢复、托盘点击时序以及预测式返回手势取消与浮层拦截。
- **开发机工具链与原生硬件边界**：
  - Go 的 `-race` 竞态检测依赖受支持的 CGO 目标平台；在 Go 工具链原生暂不支持 `go test -race` 的本机环境（如 `windows/arm64`）开发时，应在 WSL Linux 环境或跨平台 CI 矩阵中运行竞态检测。
  - 纯 Go 与 `CGO_ENABLED=0` 测试通过 `display_other.go` 在所有操作系统上验证 `mobile` 与 `mobile/androidstyle` 的色阶解析与姿态几何逻辑；而在本地编译 `mobile/androidstyle/kotlin` 下的 Kotlin 库则需要配置 JDK 与 Android SDK（执行 `go tool mygo native check ./mobile/androidstyle`）。
  - 交叉编译、Mach-O 结构校验与无头 `ui.Tester` 能可靠校验二进制架构、布局几何、响应式卫生性与色彩对比度，但当修改涉及操作系统窗口合成器材质（Windows Mica、macOS 侧栏毛玻璃）、Windows 11 原生贴靠布局悬停菜单、AppKit `NSPopover` 关闭事件顺序或真实折叠屏物理铰链开合时，仍需在对应原生桌面或设备上进行实机视觉核验。
