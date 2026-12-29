# 包索引

下表按每包严格一行的规则列出 `github.com/YuanZhe-99/MyGo-UI` 中全部包的职责与导出的核心声明。

| 包 | 职责 | 核心声明 |
|---|---|---|
| `chrome` | 桌面窗口选项、原生背景材质、内嵌标题栏几何计算、自适应外层外壳（`Sidebar`、`Rail`、`TopTabs`）、带键导航列表、外观模式循环按钮，以及支持按窗口恢复模态层原生贴靠区域的 Windows/Linux 自绘窗口标题栏按钮 | `Layout`（`Sidebar`、`Rail`、`TopTabs`）、`Shell`、`DesktopShell`、`Navigation`、`Appearance`、`AppearanceButton`、`WindowOptions`、`WindowMaterial`、`TitleBarMetrics`、`PaneTop`、`PaneCorner`、`WatchFullScreen`、`OwnWindowButtons`、`Caption`、`WindowButtons`、`PanelButtons`、`ScrimWindowButtons` |
| `forms` | 受保护的偏好设置面板、限宽居中内容列、响应式设置行与对齐选择字段、多词实时搜索与聚焦高亮计时器、保留草稿的表单对话框、可点击背景关闭的设置面板、运行方式选择组、命令面板、防抖文本槽、定宽文本占位及轻提示浮层 | `Panel`、`Preferences`、`NavGroup`、`NavItem`、`PageHeading`、`IconButton`、`CenteredColumn`、`PageColumn`、`Rows`（`Section`、`Heading`、`List`、`Line`、`Row`、`RowIn`、`Content`、`Field`、`Block`）、`Tile`、`Choices`、`LanguageSelect`、`Search`、`BindFocus`、`FormDialog`、`SettingsSheet`、`ModeChoice`、`RunModeSection`、`ScopeTag`、`Info`、`CommandPalette`、`ToastManager`、`TextSlot`、`Slot`、`FixedText` |
| `guard` | 全仓边界测试，基于 SHA-256 指纹扫描已跟踪与未跟踪的文件路径及 UTF-8 文本，拦截下游产品名称、领域词泄漏与非预期符号链接 | `TestNoDomainLeak` |
| `mobile` | 折叠屏铰链姿态与双栏分屏规则、软键盘与导航安全区留白、Material 3 顶栏与按压形变水波纹按钮、带实时标签角标的动画悬浮导航岛、原生底部面板宿主及预测式返回路由栈同步 | `Posture`、`CanSplit`、`KeyboardVisible`、`NavInset`、`M3Morph`、`ObserveDisplay`、`Placement`（`Bottom`、`SideOnWide`、`Side`、`Rail`）、`Destination`、`IslandColors`、`IslandHeight`、`IslandBottom`、`FloatingIsland`、`TopBar`、`IconButton`、`ButtonKind`（`Filled`、`Tonal`、`Text`）、`Button`、`SheetHost`、`ActionSheetHost`、`BackRouter`（`Back`、`Bind`、`PredictiveStack`、`FollowStack`） |
| `mobile/androidstyle` | MyGo Android 原生模块（`//mygo:native`），无需壁纸权限读取 Android 12+ 公开系统色阶，并通过 Jetpack Window 跨 Activity 生命周期监听分隔型垂直半开铰链姿态 | `Display`（`NewDisplay`、`Colors`、`WatchHinge`）、`Tones`（`Palette`） |
| `reactive` | 窗口作用域响应式辅助工具：不污染外层订阅作用域的可编辑输入同步信号、跨卸载保持页面滚动位置的滚动位置注册表、跨可见界面聚合后台任务上下文的共享任务需求生命周期，以及隐藏窗口合并重绘的可见性重绘门控 | `SyncedSignal`、`ScrollRegistry`（`Track`）、`Demand`（`Attach`）、`VisibilityGate`（`SetVisible`、`Invalidate`） |
| `theme` | WCAG `4.5:1` 相对对比度计算、将文字色与装饰状态圆点分离的桌面深浅色调色板、Material 3 静态与自适应配色方案，以及支持整组中性表面色阶梯级原子回退的 Android 动态取色解析 | `AccentSpec`、`Palette`（`Theme`）、`BaseColor`、`Contrast`、`Desktop`、`AssertPaletteContrast`、`MaterialPalette`（`Resolve`）、`MaterialColors`、`StaticMaterial`、`AdaptiveMaterial` |
| `tools/checkdocs` | 文档镜像校验命令行工具，检查 `doc/` 下所有语言目录与 `doc/en-us/` 在文件集合、标题层级序列、表格行数及围栏代码块内容上完全一致 | `main`（`go run ./tools/checkdocs`） |
| `tour` | 常驻挂载语言切换器与可选窗口拖动空白区的首次启动引导外壳、兼容减弱动态效果的动画相位函数，以及由宿主提供 SVG 徽标的着色轴测电脑与分层模型投影 | `Shell`、`TourShell`、`Phase`、`BoxModel`（`Indicator`、`Draw`、`DrawAlpha`）、`ComputerModel`、`LayerModel` |
| `tray` | 主线程 `250 ms` 单击/双击/右键托盘点击状态机、按浮窗隔离的信号生命周期宿主、原生浮窗表面外框、macOS 程序坞图标显隐控制，以及支持预乘 Alpha `64×64` 自定义图标规范化的多状态托盘 PNG 渲染 | `DoubleClickWindow`、`ClickRouter`（`Click`、`PanelClosed`、`RightClick`、`Cancel`）、`NewClickRouter`、`NewScheduledRouter`、`FlyoutHost`（`Mount`、`Update`、`Snapshot`）、`SetDockVisible`、`State`（`Off`、`On`、`Warn`）、`TrayIconColor`、`TrayIconMonochrome`、`TrayIconWhite`、`TrayIconCustom`、`CustomIconSize`、`MaxCustomIconFile`、`MaxCustomIconDim`、`IconSet`、`RenderIcons`、`NormalizeCustomIcon`、`TrayPanelSurface`、`PanelChrome` |
| `uitest` | 支持深浅色外观的无头确定性 MyGo 视图渲染、响应式依赖与写入卫生性断言，以及设置搜索目标页面自动校验工具 | `Render`、`AssertReactive`、`AssertAllSettingsHitsShow` |
