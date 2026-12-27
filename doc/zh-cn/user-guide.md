# 用户指南

本指南面向使用 Go 与 [MyGo](https://github.com/egoist/mygo) 构建跨平台桌面和移动应用的开发者，逐步介绍如何接入 `github.com/YuanZhe-99/MyGo-UI` 的各个组件包。

## 1. 安装与宿主职责模型

在 Go `1.27.5+` 模块中安装 `MyGo-UI`：

```bash
go get github.com/YuanZhe-99/MyGo-UI@v0.3.1
```

`MyGo-UI` 将通用原生窗口外壳、布局、配色系统与交互状态机同宿主应用的业务逻辑严格解耦：

| 职责领域 | 归属方 | 说明 |
|---|---|---|
| 多语言文案、悬浮提示与 ARB 语言目录 | 宿主应用 | 由宿主传入翻译后的文本与无障碍标签；`MyGo-UI` 不内置任何面向用户的文案 |
| 矢量图标、自定义托盘图像与操作系统徽标 | 宿主应用 | 由宿主向窗口标题栏按钮、列表行、导航标签、新手引导与托盘渲染器传入 `*ui.SVG` 或 PNG 字节 |
| 业务状态模型、持久化存储与后台 I/O | 宿主应用 | 后台任务完成后通过 `c.Post` 或 `mygo.RunOnMain` 在界面主线程更新信号 |
| 窗口外壳、对比度修正、弹窗焦点与计时器 | `MyGo-UI` | 每个挂载窗口或浮窗独立持有信号，并在卸载时自动清理计时器与订阅 |

MyGo 的视图函数在窗口挂载时**只执行一次**。请向 `MyGo-UI` 组件传入信号读取器（`sig.Get`）、派生 `Memo` 或响应式闭包，避免在状态变化时重建整棵视图树。

## 2. 构建桌面应用外壳（`chrome`）

### 窗口选项与全屏几何对齐

创建桌面窗口前，先用 `chrome.WindowOptions` 包装 `mygo.WindowOptions`。该函数会启用 `mygo.TitleBarHiddenInset`，在由应用自绘窗口标题栏按钮的 Windows 与 Linux 平台上隐藏系统默认按钮（`chrome.OwnWindowButtons == true`），并按平台选择原生背景材质（Windows 使用 `VibrancyMica`，macOS 使用 `VibrancySidebar`，Linux 使用 `VibrancyNone`）：

```go
fullscreen := ui.NewSignal(false)
opts := chrome.WindowOptions(mygo.WindowOptions{
	Title:  "Workspace",
	Width:  1120,
	Height: 740,
})
// When a *mygo.Window handle `win` is created, track full-screen transitions:
chrome.WatchFullScreen(win, func(on bool) {
	win.Update(func() { fullscreen.Set(on) })
})
```

在窗口视图内部，使用 `chrome.TitleBarMetrics`、`chrome.PaneTop` 与 `chrome.PaneCorner` 将自定义顶栏与 macOS 红黄绿窗口按钮对齐，并在进入全屏时自动切换面板圆角（macOS 为 `14` pt，Windows/Linux 为 `4` pt，全屏时统一为 `0` pt）：

```go
c := ui.Current()
paneTop := func() float32 {
	return chrome.PaneTop(c.TitleBar().Get(), 12, 36)
}
corner := func() float32 {
	return chrome.PaneCorner(runtime.GOOS, fullscreen.Get())
}
```

### 在侧栏、紧凑侧边导航栏与顶部标签间切换

`chrome.DesktopShell` 可在 `chrome.Sidebar`、`chrome.Rail` 与 `chrome.TopTabs` 三种导航布局间响应式切换。仅当 `Layout()` 返回值改变时才会重新挂载外层框架；`chrome.Navigation` 内部的条目增删与拖拽排序均通过带稳定键的 `ui.For` 细粒度更新：

```go
type NavItem struct {
	ID    string
	Title string
}

chrome.DesktopShell(chrome.Shell{
	Layout:   layoutMode.Get, // chrome.Sidebar, chrome.Rail, or chrome.TopTabs
	Margin:   12,
	PaneTop:  paneTop,
	PaneLeft: func() float32 { return 0 },
	Sidebar: func() {
		ui.Column().Style(s.Width(240), s.Height(s.Fill), s.Padding(12)).Children(func() {
			chrome.Navigation("nav", items.Get,
				func(it NavItem) string { return it.ID },
				func(it NavItem) { ui.Text(it.Title) },
				searchButton, appearanceButton, settingsButton, statusFooter,
			)
		})
	},
	Rail:    compactRailView,
	TopTabs: topTabBarView,
	Page:    activePageView,
})
```

### 自绘窗口标题栏按钮与遮罩层按钮透出

在 Windows 与 Linux（`chrome.OwnWindowButtons`）上，将 `chrome.WindowButtons` 挂载在顶栏末端；其最大化/还原按钮会自动标记 `.MaximizeButton()`，从而原生支持 Windows 11 贴靠布局（Snap Layouts）悬停菜单。当模态对话框的深色遮罩层覆盖窗口时，挂载 `chrome.ScrimWindowButtons` 可让遮罩层上方继续保留窗口最小化、最大化与关闭操作： 先设置所属窗口，再读取可见性。平台可能在读取时绘制首帧。如果 `win` 暂时为空，组件使用 `mygo.CurrentWindow()` 获取正在挂载视图的窗口。

```go
drawButtons := func(key string, onScrim bool) {
	chrome.WindowButtons(key, win, onScrim,
		chrome.Caption[string]{Minimize: "Minimize", Maximize: "Maximize", Restore: "Restore", Close: "Close"},
		chrome.Caption[*ui.SVG]{Minimize: iconMin, Maximize: iconMax, Restore: iconRestore, Close: iconClose},
	)
}

// In the main window header:
drawButtons("win-cap", false)

// At the root of the window for a modal `dialogOpen` signal:
chrome.ScrimWindowButtons("scrim-cap", dialogOpen, func() (float32, float32) {
	return 10, 12 // top, right offset in points
}, drawButtons)
```

## 3. 应用无障碍桌面主题与 Material 3 主题（`theme`）

### 桌面端调色板

`theme.Desktop` 根据操作系统与深浅色外观生成 `theme.Palette`，自动修正所有文字前景色（`Text`、`Muted`、`AccentText`、`Success`、`Warning`、`Danger`），确保它们在窗口底色、内容面板以及 `12%` 透明度的着色角标上均达到 WCAG `4.5:1` 及以上对比度，同时保持装饰性状态圆点（`SuccessDot`、`WarningDot`、`DangerDot`）与实心按钮（`Accent` / `OnAccent`）的鲜明色彩：

```go
brand := theme.AccentSpec{
	Light: s.Hex("#2563EB"),
	Dark:  s.Hex("#60A5FA"),
}
c := ui.Current()
c.SetThemes(
	theme.Desktop(runtime.GOOS, false, brand).Theme(false),
	theme.Desktop(runtime.GOOS, true, brand).Theme(true),
)
```

### Android Material 3 动态取色

在移动端视图中，将 `mobile.ObserveDisplay` 与 `theme.StaticMaterial`、`theme.AdaptiveMaterial` 配合使用。在 Android 12+（API 31+）设备上，`ObserveDisplay` 无需申请壁纸权限即可读取系统色阶；在 Android 10–11、桌面端预览或部分厂商定制系统色阶缺失、表面对比度不足的设备上，`Resolve` 会安全回退到静态 Material 3 配色方案：

```go
posture := ui.NewSignal(mobile.Posture{})
sysPalette := mobile.ObserveDisplay(posture)

light := sysPalette.Resolve(theme.StaticMaterial(false))
dark := sysPalette.Resolve(theme.StaticMaterial(true))
mc := theme.AdaptiveMaterial(light, dark)
```

## 4. 构建设置页面、表单与浮层（`forms`）

使用 `ui.Show` 管理 `forms.Preferences` 的生命周期。宿主通过 `forms.Panel` 提供标题、关闭动作、目录、搜索、正文和图标。按 Esc 先返回正文或退出设置，输入法和选单优先处理按键。普通设置使用 `Rows.Field` 配合 `Choices` 或 `LanguageSelect`。选择列随可用空间从 224 收到 216，再移到文字下方。选项文字较长时自动使用下拉框。开关与复合操作仍使用 `Rows.Row` 或 `Rows.Content`。`chrome.AppearanceButton` 按系统、浅色、深色循环，宿主传入相应的图标和提示。

### 限宽居中滚动列与响应式设置行

标准设置页可直接使用 `forms.PageColumn`（外层为内边距 `4, 24, 24, 24` pt 的 `ScrollView`，默认内容最大宽度 `720` pt）；若页面需要自行持有滚动视图或采用自定义宽度上限（如 `880` pt），可在已有 `ScrollView` 内嵌套 `forms.CenteredColumn`。

在内容列中，`forms.Rows` 用于构建分组设置卡片。`Rows.Content` 始终开启容器折行并为标题与说明列保留至少 `180` pt 的可读宽度，因此在分栏设置页或窄视口中，较宽的尾部操作控件会自动换行至下一行并靠右对齐，而不会挤压文字；若列表内相邻行会通过 `ui.Show` 动态显隐，请设置 `Dividers: true` 以由布局层自动在可见行之间绘制分隔线：

```go
forms.PageColumn("prefs", 0, func() {
	rows := &forms.Rows{Dividers: true}
	rows.Section("general", "General", nil, func(r *forms.Rows) {
		r.Row("autosave", iconSave, "Save drafts automatically", "Keep unsaved edits when switching tabs.", func() {
			ui.Switch(autoSave, "Save drafts automatically")
		})
		r.Content("profile", "Active profile", forms.Tile(iconUser), func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text("Active profile").Style(s.FontWeight(500))
				forms.Info("profile-help", "Profiles isolate workspace preferences.", iconInfo)
				forms.ScopeTag("Local", "Stored only on this device", s.Palette.Accent)
			})
		}, func() {
			forms.FixedText([]string{"Connected", "Disconnected"}, statusText.Get, forms.Slot{End: true})
		})
		r.Block("profile-notes", func() {
			ui.TextInput(notesDraft)
		})
	})
})
```

对于每个选项带有独立帮助说明与底部升级提示条的模式选择组，可传入 `[]forms.ModeChoice[T]` 调用 `forms.RunModeSection`。

### 实时设置搜索与目标行高亮定位

将 `forms.Search`（要求命中全部查询词，且标题匹配优先于附加关键词匹配）与 `forms.BindFocus`（自动滚动到匹配行并高亮着色 `2` 秒）结合即可实现设置搜索定位：

```go
selectedKey := ui.NewSignal("")
rows := &forms.Rows{
	Focus: func(el ui.Element, title string, tint bool) {
		forms.BindFocus(el, selectedKey, func(target string) bool {
			return target != "" && target == title
		}, tint)
	},
}

hits := forms.Search(catalogEntries, query.Get(), func(e Entry) (string, string) {
	return e.Title, e.Keywords
})
```

### 表单对话框、设置面板、命令面板、输入防抖与轻提示

- **`forms.FormDialog(open, onClose, fn)`**：适用于含未保存草稿的编辑弹窗。点击背景遮罩层**不会**关闭弹窗或丢失草稿；按下 `Escape` 会调用 `onClose` 交由宿主关闭或二次确认。
- **`forms.SettingsSheet(open, onClose, fn)`**：适用于即时生效的偏好面板，点击背景或按 `Escape` 均会关闭并通知 `onClose`。
- **`forms.CommandPalette(open, enabled, body)`**：绑定全局 `Cmd+K` / `Ctrl+K` 快捷键（受 `enabled` 控制），并在弹窗打开时支持再次按下同一快捷键收起。
- **`forms.TextSlot(text, 250*time.Millisecond, apply)`**：对文本输入信号进行防抖，并在组件卸载时自动取消未触发的回调。
- **`forms.ToastManager(current, remaining, clear, render)`**：为当前通知挂载顶层轻提示浮层，当新消息替换旧消息或窗口卸载时自动取消旧计时器。

## 5. 构建自适应移动端与折叠屏布局（`mobile`）

### 姿态感知分栏、悬浮导航岛与侧边导航栏

结合窗口尺寸与 `mobile.Posture`（由 `mobile.ObserveDisplay` 实时更新），可在手机紧凑单栏与平板/折叠屏双栏布局之间平滑切换：

```go
size := ui.Current().Size().Get()
wide := mobile.CanSplit(size.Width, size.Height, posture.Get())
showRail, rightEdge := navPlacement.Get().Rail(wide, rightHanded.Get())
bottomClearance := mobile.NavInset(showRail, safeInsets.Bottom)
```

在 `!showRail` 且软键盘未弹出（`!mobile.KeyboardVisible(safeInsets.Bottom)`）时，挂载 `mobile.FloatingIsland` 展示底部导航岛（每个 `mobile.Destination` 支持本地化 `Label`、`*ui.SVG` `Icon` 以及可选的实时 `Badge` 角标视图）。配合 `mobile.TopBar`、`mobile.Button`（`mobile.Filled`、`mobile.Tonal`、`mobile.Text`）、`mobile.IconButton`、`mobile.M3Morph`、`mobile.SheetHost` 与 `mobile.ActionSheetHost`，即可获得带按压圆角形变与水波纹反馈的 Material 3 控件及原生底部面板。

### 预测式返回路由栈同步

`mobile.BackRouter` 按从最前层浮层到根路由栈的顺序排列关闭函数。调用 `FollowStack` 可将宿主的有序路径切片（`[]string`，如 `[]string{"/", "/items", "/items/42"}`）同步到窗口独立的 `*ui.Router`，原生支持预测式滑动返回预览：

```go
paths := ui.NewSignalFunc([]string{"/"}, slices.Equal[[]string])
sheetOpen := ui.NewSignal(false)

router := mobile.BackRouter{
	func() bool {
		if !sheetOpen.Peek() {
			return false
		}
		sheetOpen.Set(false)
		return true
	},
	func() bool {
		cur := paths.Peek()
		if len(cur) < 2 {
			return false
		}
		paths.Set(cur[:len(cur)-1])
		return true
	},
}

router.FollowStack(paths.Get, sheetOpen.Get, func(route *ui.Route) {
	renderRoute(route.Path())
})
```

使用 `FollowStack` 时，**不要**同时调用 `router.Bind()` 或注册无条件的全局 `KeyBack`/`KeyEscape` 快捷键；`FollowStack` 已通过路由器直接管理浮层拦截与页面回退优先级。仅在未挂载 `FollowStack` / `PredictiveStack` 的视图中使用 `router.Bind()`。

## 6. 窗口作用域响应式状态工具（`reactive`）

- **`reactive.SyncedSignal(read)`**：以 `ui.Untrack(read)` 初始化可写 `*ui.Signal[T]`，并通过 `ui.Watch` 在上游模型变化时同步新值——非常适合将 `ui.TextInput` 绑定到共享模型字段而不触发外层组件重跑。
- **`reactive.ScrollRegistry`**：每个窗口持有一个 `reactive.ScrollRegistry{}`，用 `scrolls.Track(ui.ScrollView(), pageKey)` 包装滚动页面，使各标签页或详情记录在切换卸载后重新打开时精确恢复原滚动位置。
- **`reactive.Demand`** 聚合多个界面的生产任务生命周期。在 UI 线程传入应用上下文调用 `Attach`。隐藏或最小化时向返回的设置函数传入 false，显示或恢复且实际可见时传入 true。卸载时释放该界面。最后一个界面隐藏时取消活动上下文，下次显示时创建新上下文。
- **`reactive.VisibilityGate`**：在窗口或 Activity 前后台切换时调用 `gate.SetVisible(visible, redraw)`，在后台状态更新时调用 `gate.Invalidate(redraw)`；隐藏期间的多次失效请求会被合并为恢复可见时的至多一次重绘。

## 7. 交互式新手引导外壳与轴测插画（`tour`）

`tour.TourShell` 将静态外框（插画列、步骤圆点、可选的 `DragWindow: true` 顶栏拖动空白区、实时语言切换器与底栏按钮）同可滚动的 `Step` 内容区分离，切换步骤或界面语言时外壳不会重新挂载：

```go
c := ui.Current()
comp := tour.ComputerModel(runtime.GOOS, osMarkSVG)
layer := tour.LayerModel(s.Hex("#3B82F6"))

tour.TourShell(tour.Shell{
	TopHeight:    52,
	FooterHeight: 64,
	Padding:      28,
	DragWindow:   true,
	Art: func() {
		ui.Box().Style(s.Width(280), s.Height(s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
			phase := tour.Phase(p, c.Now(), 3*time.Second, false)
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			comp.Draw(p, cx, cy)
			layer.DrawAlpha(p, cx, cy-24-phase*4, 0.9)
		})
	},
	Dots:     stepDotsView,
	Language: languagePickerView,
	Step:     currentStepView,
	Footer:   backNextButtonsView,
})
```

当操作系统开启“减弱动态效果”（`p.ReduceMotion()`）时，`tour.Phase` 会自动返回静态静止相位 `0`。

## 8. 系统托盘图标、点击分流与独立浮窗（`tray`）

### 区分单击、双击与右键点击

在主线程将 `tray.NewClickRouter`（或使用窗口专属事件队列调度的 `tray.NewScheduledRouter`）接入系统托盘图标回调：

- **主键单击**：若浮窗未打开，等待 `tray.DoubleClickWindow`（`250 ms`）后打开快捷浮窗；若已打开则立即关闭。
- **主键双击**（`250 ms` 内第二次点击，包括 macOS `NSPopover` 先一步自动收起并触发 `router.PanelClosed()` 的场景）：立即取消待执行的打开计时器并聚焦主窗口，全程无浮窗闪烁。
- **次键点击（`router.RightClick()`）**：取消未决计时器并关闭已打开的快捷浮窗，随后再弹出系统原生右键菜单。

### 渲染多状态托盘图标与自定义图标规范化

用户上传的 PNG、JPEG 或 GIF 图标可通过 `tray.NormalizeCustomIcon(rawBytes)` 一次性规范化（在分配像素内存前先校验文件 `<= 10 MiB` 且宽高 `<= 8192×8192`，再用预乘 Alpha 采样居中缩放到 `64×64` 透明画布），随后调用 `tray.RenderIcons` 生成各状态图标：

```go
set := tray.RenderIcons(baseGlyphPNG, tray.TrayIconMonochrome, customPNG, false, barIsDark)
// set.Template indicates template mode; set.Icons[tray.Off], set.Icons[tray.On], set.Icons[tray.Warn] hold PNG bytes.
```

### 独立浮窗信号生命周期与 Dock 图标控制

在应用控制器中持有 `tray.FlyoutHost[FlyoutSignals]`。在浮窗视图内调用 `signals := flyoutHost.Mount(newFlyoutSignals)`，并用 `tray.TrayPanelSurface`（或 `tray.PanelChrome`）设置根容器表面样式。后台状态快照投递到界面线程后调用 `flyoutHost.Update(func(m *FlyoutSignals) { ... })`，即可同步更新所有活跃浮窗，同时保证关闭单个浮窗只清理其自身订阅。在 macOS 上，可在主线程调用 `tray.SetDockVisible(showInDock)` 动态显示或隐藏程序坞图标。

## 9. 编写无头界面测试与无障碍对比度测试（`uitest`、`theme`）

在标准 `go test` 测试套件（包括 `CGO_ENABLED=0` 纯 Go 模式）中即可直接使用 `uitest` 与 `theme`，无需打开真实系统窗口：

```go
func TestSettingsView(t *testing.T) {
	for _, dark := range []bool{false, true} {
		p := theme.Desktop("windows", dark, theme.AccentSpec{Light: s.Hex("#2563EB"), Dark: s.Hex("#60A5FA")})
		theme.AssertPaletteContrast(t, p)

		img := uitest.Render(t, func() {
			forms.PageColumn("settings", 0, func() { ui.Text("General") })
		}, 800, 600, dark)
		if img.Bounds().Empty() {
			t.Fatal("rendered empty frame")
		}
	}
}
```

- `uitest.Render` 在深浅色模式下执行两帧布局与绘制，并自动调用 `uitest.AssertReactive`：一旦存在未追踪的信号读取（`Untracked`）、无信号依赖的静态副作用（`StaticEffects`）或渲染期写入信号（`OwnedWrites`），测试会立即报错。
- `uitest.AssertAllSettingsHitsShow` 在独立的 `ui.Tester` 中逐条挂载搜索结果对应的目标页面，校验响应式卫生性与目标文本可见性后关闭测试器，确保所有页面订阅均可干净释放。
