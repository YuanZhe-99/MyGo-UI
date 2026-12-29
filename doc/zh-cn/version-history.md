# 版本历史

## v0.3.1

- 当首帧渲染早于宿主保存 `*mygo.Window` 引用时，窗口标题栏按钮通过 `mygo.CurrentWindow()` 绑定当前视图所属的原生窗口，避免跨窗口焦点歧义。
- 在关闭偏好设置面板或嵌套模态层后按窗口恢复最大化按钮的 Windows 11 贴靠布局命中区域；即使底层顶栏在遮盖期间发生重建，仍由当前最上层可见按钮持有贴靠目标。
- 已核对 Go `1.27.5` 与 MyGo `v1.0.0-beta.17`。

## v0.3.0

- 新增受保护的偏好设置面板（`forms.Preferences`、`forms.Panel`、`NavGroup`、`NavItem`、`PageHeading`、`IconButton`），支持顶部拖动窗口、模态焦点锁定、外侧误触保护以及窄窗口可搜索目录页，同时继续保留可点击背景关闭的 `SettingsSheet`。
- 新增 `chrome.PanelButtons`、`chrome.Appearance` / `chrome.AppearanceButton`、`forms.Rows.Field`、`forms.Choices`（空间不足时自动从等宽分段控件切换为下拉选单）及 `forms.LanguageSelect`，所有译文与图标仍由宿主持有。
- 已核对 Go `1.27.5`，并将 MyGo 升级至 `v1.0.0-beta.17`。

## v0.2.0

- 新增 `reactive.Demand`，在多个可见界面之间共享同一后台生产任务生命周期：首个界面可见时创建子上下文，最后一个可见界面隐藏或卸载时取消该上下文。
- 新增重复显隐切换、离线导航、订阅清理及窄屏放大布局下的回归测试覆盖。
- 已核对 Go `1.27.5` 与 MyGo `v1.0.0-beta.16`（版本未变）。

## v0.1.3

- 修复 `forms.Rows.Content` 在整窗宽度超过 `600` pt 的分栏或设置抽屉内将标题与说明文字挤压成单字竖排的问题：行折行完全依据行容器自身弹性宽度触发，文字区保留 `180` pt 最小可读宽度与弹性基准，较宽的尾部操作控件自动换行至靠右对齐的第二行。
- 在 `forms/rows_test.go` 新增覆盖分栏设置页、宽屏桌面与窄视口的布局回归测试，并同步更新 `doc/en-us/` 与 `doc/zh-cn/` 中的架构、开发指南与用户指南文档。
- `2026-12-25` 核对上游工具链与框架版本：Go `1.27.5` 与 MyGo `v1.0.0-beta.16`（版本未变）。

## v0.1.2

- 将 `github.com/egoist/mygo` 从 `v1.0.0-beta.14` 升级至 `v1.0.0-beta.16`。
- 全面升级根目录 `README.md`，新增开发者接入指南（`user-guide.md`），扩充并规范化 `doc/en-us/` 与 `doc/zh-cn/` 下的架构、平台说明、开发流程、第三方依赖、翻译指南及包索引文档，并重构 `AGENTS.md`。
- `2026-12-25` 核对上游工具链与框架版本：Go `1.27.5` 与 MyGo `v1.0.0-beta.16`。

## v0.1.1

- 新增 `forms.CenteredColumn`，使可滚动页面在窄视口中填满可用宽度、在宽窗格中将限宽内容列整体居中，并在窗口缩放过程中保持子视图单次挂载而不重建。
- 更新 `forms.PageColumn` 以组合复用 `forms.CenteredColumn`，同时保持标准设置页内边距（`4, 24, 24, 24` pt）与 `720` pt 默认最大宽度不变。
- `2026-12-19` 核对上游工具链与框架版本：Go `1.27.5` 与 MyGo `v1.0.0-beta.14`（版本未变）。

## v0.1.0

- `github.com/YuanZhe-99/MyGo-UI` 首个公开 Go 模块版本发布，提供共享桌面窗口外壳（`chrome`）、结构化设置表单与浮层（`forms`）、经 WCAG 对比度校验的桌面端与 Material 3 主题（`theme`）、自适应手机与折叠屏导航（`mobile`、`mobile/androidstyle`）、交互式首次启动引导外壳与轴测插画投影（`tour`）、系统托盘点击分流、图标渲染与独立浮窗宿主（`tray`）、窗口作用域响应式工具（`reactive`）、无头界面测试工具（`uitest`）、领域中立边界检查（`guard`）以及双语文档结构镜像校验工具（`tools/checkdocs`）。
- 确立由宿主应用提供本地化文案、图标与操作回调，各窗口独立持有信号与计时器生命周期的核心契约。
- `2026-12-19` 核对上游工具链与框架版本：Go `1.27.5` 与 MyGo `v1.0.0-beta.14`。
