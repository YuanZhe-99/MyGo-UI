# 架构

`MyGo-UI`（`github.com/YuanZhe-99/MyGo-UI`）为基于 [MyGo](https://github.com/egoist/mygo) 构建的桌面与移动应用提供领域无关的共享原生界面组件。宿主应用负责提供所有本地化文案、语言目录、业务操作、品牌强调色、图标、操作系统徽标及平台生命周期集成。各组件将信号挂载在所属窗口内，在卸载时解除自身订阅，并要求后台任务通过主线程投递结果。

## 包拓扑与分层

`MyGo-UI` 内部各包呈无环分层结构，严格隔离基础设计令牌、桌面/移动界面层与仓库校验工具：

| 层级 | 包 | 职责 |
|---|---|---|
| 基础与诊断层 | `theme`、`reactive`、`uitest` | WCAG 相对对比度计算、桌面端与 Material 3 调色板、窗口作用域信号/滚动/可见性重绘门控，以及无头响应式测试工具 |
| 桌面界面层 | `chrome`、`forms`、`tour`、`tray` | 窗口材质、标题栏几何与窗口按钮、`Sidebar`/`Rail`/`TopTabs` 自适应外壳、限宽设置列、对话框、搜索、命令面板、轻提示、轴测新手引导以及系统托盘点击/图标/浮窗控制器 |
| 移动与原生桥接层 | `mobile`、`mobile/androidstyle` | 折叠屏姿态与双栏几何判定、Material 3 控件、悬浮导航岛、底部面板宿主、预测式返回路由栈同步，以及 Android 12+ 系统色阶与 Jetpack Window 铰链原生绑定 |
| 仓库门禁层 | `guard`、`tools/checkdocs` | 全仓文件 SHA-256 领域词泄漏扫描，以及 `doc/` 多语言目录结构镜像一致性校验 |

所有界面包均不引入宿主应用代码、网络客户端或持久化存储库，`guard` 测试亦不依赖任何界面包即可独立运行。

## 窗口与输入归属

每个 MyGo 窗口（主窗口、新手引导窗口或托盘浮窗）均拥有彼此独立的响应式依赖图与事件时钟：

- **桌面外壳与标题栏几何（`chrome`）**：`DesktopShell` 通过 `ui.DynamicOn(o.Layout, ...)` 将外层导航区（`Sidebar`、`Rail` 或 `TopTabs`）与可缩放页面内容分离，仅在导航布局模式切换时重新挂载外层容器。`Navigation` 将静态分组或带稳定键的可拖拽条目置于独立 `ScrollView` 中，并在底部固定渲染互不干扰的功能槽位（`search`、`appearance`、`settings`、`status`）。在 Windows 与 Linux（`OwnWindowButtons`）上，`WindowButtons` 监听窗口尺寸变化以同步最大化/还原状态，并通过 `.MaximizeButton()` 接入系统原生最大化命中测试；`ScrimWindowButtons` 则在模态遮罩层打开时将窗口标题栏按钮透出到顶层浮层。
- **托盘点击状态机与独立浮窗（`tray`）**：`FlyoutHost` 为每次挂载的浮窗单独分配信号结构体（`Mount`），并在 `ui.OnCleanup` 中仅移除当前实例，保证关闭任一浮窗绝不影响其他挂载实例。`ClickRouter` 仅在主线程运行并通过单调递增的计时器代次（`timerGen`）消除竞态：主键单击启动 `250 ms`（`DoubleClickWindow`）延迟计时器准备打开浮窗；`250 ms` 内的第二次主键点击（包括 macOS `NSPopover` 自动收起先触发 `PanelClosed` 后的紧接点击）会取消计时器并直接聚焦主窗口，避免浮窗闪烁；`RightClick` 则在系统原生右键菜单弹出前取消未决计时器并关闭已打开的浮窗。图标字节与操作系统徽标均由宿主传入，`NormalizeCustomIcon` 会在解码像素前先行校验文件大小（`<= 10 MiB`）与图像尺寸（`<= 8192×8192`）。
- **模态关闭策略、搜索聚焦与窗口计时器（`forms`）**：`FormDialog` 挂载模态遮罩并拦截焦点与 `Escape`（`OverlayShortcut`），同时忽略背景点击以防误触丢失正在编辑的表单草稿；显式关闭按钮与 `Escape` 均回调宿主处理。`SettingsSheet` 封装 `ui.DialogBase`，在背景点击或键盘关闭时统一通知 `onClose`。`Search` 对所有空白分隔的查询词执行大小写不敏感匹配，且标题命中优先于附加关键词命中。`BindFocus` 将命中行滚动至可视区域，并通过 `ui.Current().After` 驱动 `2 s` 强调色高亮，在重复选中或组件卸载时自动取消旧计时器。`ToastManager` 与 `TextSlot` 同样将计时器绑定在当前挂载窗口作用域内，并在 `ui.OnCleanup` 中清理。
- **动态行分隔线与引导窗口拖动区（`forms`、`tour`）**：`Rows.Content` 组合可选的前置头像或 `Tile` 图标、保留至少 `180` pt 可读宽度的标题与说明列（支持内联交互帮助或范围标签）以及尾部操作控件；只要当前行自身宽度不足以并排容纳两者，控件区即自动折行至下一行并右对齐，同时避免挤压文字。开启 `Rows.Dividers = true` 后，分隔线交由容器布局规则在当前可见的子项之间自动绘制，从而避免 `ui.Show` 动态显隐兄弟行时出现双线或悬空分隔线。`RunModeSection` 为每个模式选项提供可选的 `Help` 交互控件及尾部提示条。`TourShell` 在步骤切换期间保持步骤指示点与实时语言控件常驻挂载；启用 `DragWindow` 时，仅将两者之间的弹性空白区设为窗口拖动柄，不抢占两侧控件的输入事件。

`Preferences` 在单个窗口的模态层中承载目录、正文和可选的 `PanelButtons`。顶部空白区域用于拖动窗口。点击遮罩只会拦截指针，关闭后焦点回到原控件。窄窗把目录变成单独一页，目录选择回调返回正文。编辑信号由宿主持有。 最大化按钮的原生命中区跟随当前窗口最上层的按钮。遮罩销毁时恢复下层仍挂载的按钮，窗口销毁时清除登记。

## 自适应控件

所有控件可在宽屏桌面显示器、窄窗口、手机、平板与半开折叠屏之间连续自适应：

- **限宽居中内容列（`forms`）**：在已有的纵向 `ScrollView` 或纵列内使用 `forms.CenteredColumn`，内容会填满父容器扣除内边距后的可用宽度，达到 `maxW` 上限后在左右两侧均分多余空间（`AlignSelf(s.Center)`）。宿主完整保留自身的滚动状态、纵向间距及列内子控件的对齐方式，且在窗口连续缩放过程中子视图仅挂载一次。`forms.PageColumn` 在 `CenteredColumn` 外层提供标准设置页滚动容器（`Padding(4, 24, 24, 24)`）。当 `maxW <= 0` 时，两者默认均采用 `720` pt 宽度上限。
- **动态面板边距、浮窗外框与导航岛角标（`chrome`、`tray`、`mobile`）**：`Shell.PaneLeft` 与 `Shell.PaneTop` 接受响应式函数，便于宿主在隐藏侧栏或适配内嵌标题栏时动态调整页面边距。`tray.PanelChrome` 为毛玻璃浮窗选用透明背景、为 Windows 浮窗选用纯色 `Surface` 背景、为其他桌面环境选用带圆角边框的表面样式，同时将内部间距完全留给宿主控制。`mobile.FloatingIsland` 中的每个 `Destination` 均可在宿主提供的图标与文字旁挂载实时更新的 `Badge` 角标视图，并可通过 `IslandColors.Outline` 指定导航岛描边颜色。
- **高对比度桌面配色与 Material 3 色阶解析（`theme`）**：桌面端所有文字颜色角色（`Text`、`Muted`、`AccentText`、`Success`、`Warning`、`Danger`）在窗口底色 `Base`、内容面板 `Pane` 及 `12%` 透明度着色角标上的 WCAG 相对对比度均不低于 `4.5:1`，而状态圆点（`SuccessDot`、`WarningDot`、`DangerDot`）可保留高饱和品牌指示色。在移动端，`MaterialPalette.Resolve` 将设备可用的不透明系统颜色覆盖到 `StaticMaterial` 基准方案之上：当系统提供容器填充色但缺少配套前景色时自动选取高对比度纯黑或纯白前景；将用于链接与小标题的 `PrimaryText` 向 `OnSurface` 混合直至在全部六级 Material 3 表面色阶梯级（`SurfaceLowest` 至 `SurfaceHighest`）上均满足 `4.5:1` 可读性；一旦系统表面色阶中有任一层无法同时满足 `OnSurface` 与 `OnSurfaceVariant` 的 `4.5:1` 对比度，整组中性表面色会统一回退到静态方案。
- **安全区避让、软键盘留白与滚动位置记忆（`mobile`、`reactive`）**：`FloatingIsland` 悬浮在剩余底部安全区上方 `12` dp（`IslandBottom`；若父视口已完成安全区避让则传 `0`）。`Placement.Rail` 在宽屏或折叠展开态（`CanSplit`）下将导航切换至左侧或右侧边栏。`NavInset` 为底部导航岛预留 `92` dp（`IslandHeight + IslandBottom + 16`）、为侧边导航栏预留 `20` dp，并在 `KeyboardVisible` 检测到软键盘高度的底部内边距（`>= 120` dp）时自动收窄为 `16` dp。`reactive.ScrollRegistry` 在单个窗口内按页面键创建独立的 `*ui.ScrollState`，宿主将注册表保存在窗口状态中并为不同详情记录分配独立键值。
- **预测式返回路由同步（`mobile`）**：`BackRouter.FollowStack` 将宿主按层级排列的页面路径切片（`func() []string`）镜像到窗口私有的 `ui.Router`（`HistoryMemory`、`PageSlideFade`）。返回手势可实时预览上一页，取消手势时宿主状态保持不变；当底部面板或对话框处于打开状态（`prevent() == true`）时，返回操作优先关闭浮层而不弹出页面路由；即使宿主在 `Back()` 中同步更新路径信号，提交一次返回手势也严格只回退一页，且前进历史不会重新打开已丢弃的表单；清空路径列表后回到根路径 `"/"`，交由操作系统处理根级返回。使用 `FollowStack` 时切勿同时注册无条件的全局 `KeyBack` 或 `KeyEscape` 快捷键。
- **Android 系统色阶与折叠铰链生命周期（`mobile/androidstyle`）**：`androidstyle.Display`（`//mygo:native`）在 Android 12+（API 31+）上直接读取四组公开系统色阶资源（`system_accent1_*`、`system_accent2_*`、`system_neutral1_*`、`system_neutral2_*`），无需读取壁纸权限；在较早 Android 版本、非 Android 平台（`ObserveDisplay` 桩实现）或取色缺失/含半透明值时返回不可用标记，交由宿主使用静态方案。`WatchHinge` 通过 `Application` 生命周期回调在当前 `Activity` 处于可见恢复态时仅维护单个 Jetpack `WindowInfoTracker` 收集器，将垂直 `HALF_OPENED` 分隔铰链状态通过 `c.Post` 投递回界面线程，并在窗口卸载时同时释放收集器与生命周期监听；无法获取姿态或屏幕平展时保持基于窗口尺寸的分栏规则。

## 跨模块不变量

1. **单次挂载与响应式卫生性**：组件仅在属性绑定、`Show`、`For`、`Dynamic`、`DynamicOn`、`Watch` 或 `Effect` 内部读取信号，绝不在组件函数体中做一次性裸读，也绝不在渲染求值期间写入信号（由 `uitest.AssertReactive` 与 `go tool mygo vet .` 强制校验）。
2. **严格的界面主线程亲和性**：所有计时器、原生回调与后台任务结果必须回到所属窗口的界面主线程（`c.Post`、`Window.Update`、`mygo.RunOnMain`）后方可修改信号。
3. **确定性卸载清理**：每个计时器、路由守卫、浮窗挂载实例与原生铰链监听器均通过 `ui.OnCleanup` 注册清理逻辑，关闭窗口或卸载分支不会残留协程或过期回调。
4. **仓库领域隔离**：`guard/TestNoDomainLeak` 扫描模块内全部已跟踪与未跟踪的文件路径及 UTF-8 文本，杜绝下游产品名称或特定业务领域逻辑渗入通用界面组件库。
