# 翻译指南

`doc/en-us/` 是 `MyGo-UI` 的权威英文文档目录，`doc/zh-cn/` 是与之完整对应的简体中文镜像目录。

## 结构镜像规则

`doc/` 下的每个语言目录均由 `go run ./tools/checkdocs` 自动执行结构一致性校验：

1. **文件一一对应**：`doc/en-us/` 下的每个 `.md` 文件都必须存在于 `doc/zh-cn/` 的相同相对路径下，不得缺失或多余任何 Markdown 文件。
2. **标题层级完全一致**：每个镜像文件中的 Markdown 标题数量、标题级别（`#`、`##`、`###`、`####`）及先后顺序必须与 `doc/en-us/` 完全一致。
3. **表格行数完全一致**：每个镜像文件中以竖线（`|`）开头的表格总行数必须与 `doc/en-us/` 完全相同。
4. **围栏代码块逐字节一致**：`doc/zh-cn/` 中的每个围栏代码块（` ``` `）必须与 `doc/en-us/` 逐字节完全一致——包括代码注释、Shell 命令与 Go 示例片段。

## 宿主应用语言目录

`MyGo-UI` 本身不内置任何硬编码界面文案或 ARB 语言包。所有面向用户的标题、说明文字、悬浮提示与无障碍标签均由宿主应用从自身的语言目录（如 `en`、`zh-Hans`、`zh-Hant`、`ja`）传入，并在宿主应用仓库中通过以下命令校验完整性：

```sh
go tool mygo i18n check -generated
```

## 行文与排版规范

- 使用自然、地道、准确的现代简体中文技术表达，避免生硬照搬英文从句语序。
- Go 包名、导出的类型与函数标识符、结构体字段、文件路径及命令行指令统一放在反引号内并保持原样（例如 `` `forms.Preferences` ``、`` `BackRouter.FollowStack` ``、`` `reactive.Demand` ``）。
- 确保 `doc/zh-cn/` 内部的相对文档链接均指向 `doc/zh-cn/` 下的对应文件及匹配的中文标题锚点。
- 所有语种均须严格保持领域中立：翻译与示例中不得出现下游具体产品名称或特定业务领域术语（`go test ./guard/...` 会同时扫描 `doc/zh-cn/` 与 `doc/en-us/`）。
- 新增高频界面或架构术语时，须在同一次提交中同步补充至下方术语表，并与 MyGo 系列其他项目保持译名一致。

## 术语表

| 英文 | 中文 |
|---|---|
| Host | 宿主 |
| Run mode | 运行方式 |
| Quick panel | 快捷面板 |
| Flyout | 浮窗 |
| Navigation island | 导航岛 |
| Side rail | 侧边导航栏 |
| Predictive back | 预测式返回 |
| System tones | 系统色阶 |
| Tonal ladder | 表面色阶梯级 |
| First-run tour | 首次启动引导 |
| Protected preferences | 受保护的偏好设置面板 |
| Scrim | 遮罩层 |
| Caption controls | 窗口标题栏按钮 |
| Snap Layouts | 贴靠布局 |
| Half-open hinge | 半开铰链 |
| Centered column | 居中内容列 |
| Command palette | 命令面板 |
| Template icon | 模板图标 |
| Toast | 轻提示 |
| Scroll registry | 滚动位置注册表 |
| Shared task demand | 共享任务需求生命周期 |
| Visibility gate | 可见性重绘门控 |
| Function Explanation Layer | 函数说明层 |
