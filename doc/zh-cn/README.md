# MyGo-UI 文档

**MyGo-UI**（`github.com/YuanZhe-99/MyGo-UI`）基于 Go 与 [MyGo](https://github.com/egoist/mygo) 构建，面向 **Windows、macOS、Linux 与 Android** 跨平台应用提供可复用的原生桌面与自适应移动端界面组件。

`doc/en-us/` 为英文权威文档，`doc/zh-cn/` 为结构完全对齐的简体中文镜像，由 `go run ./tools/checkdocs` 自动校验结构一致性。

## 指南与参考文档

| 文档 | 适用读者 | 内容概览 |
|---|---|---|
| [user-guide.md](user-guide.md) | 应用开发者 | 桌面外壳、无障碍主题、设置表单、实时搜索、移动端自适应布局、响应式状态工具、新手引导、系统托盘与无头界面测试的分步接入指南 |
| [architecture.md](architecture.md) | 应用与组件库开发者 | 包分层结构、宿主职责边界、窗口与输入归属、自适应布局规则、WCAG 对比度不变量及预测式返回同步机制 |
| [functions/INDEX.md](functions/INDEX.md) | 应用与组件库开发者 | 按包组织的职责目录以及导出的核心类型、常量与入口函数索引 |
| [platform-notes.md](platform-notes.md) | 应用与组件库开发者 | 各平台原生窗口材质、窗口标题栏按钮、托盘交互细节、Android 12+ 系统色阶、Jetpack Window 折叠姿态、测试覆盖范围与平台限制 |
| [development.md](development.md) | 贡献者 | 工具链要求、独立验证门禁、`mobile/androidstyle` 原生模块检查、`go.work` 多模块联调流程与确定性界面测试规范 |
| [third-party.md](third-party.md) | 应用开发者与分发方 | 直接 Go 与 Android 依赖清单、许可证条款及桌面端与 Android 构建的分发署名要求 |
| [translation-guide.md](translation-guide.md) | 贡献者与译者 | `doc/en-us/` 与 `doc/zh-cn/` 的结构镜像规则、宿主语言目录职责、行文规范与中英术语表 |
| [version-history.md](version-history.md) | 应用开发者与维护者 | 已发布模块版本记录、行为变更及每次发版核对的 Go 与 MyGo 版本 |

## 锁定的上游依赖版本

| 组件 | 版本 | 版本来源 |
|---|---|---|
| Go | 1.27.5 | `go.mod` |
| MyGo (`github.com/egoist/mygo`) | v1.0.0-beta.16 | `go.mod` |
| AndroidX Window (`androidx.window:window`) | 1.4.0 | `mobile/androidstyle/kotlin/build.gradle.kts` |
