# MyGo-UI 文档

**MyGo-UI**（`github.com/YuanZhe-99/MyGo-UI`）基于 Go 与 [MyGo](https://github.com/egoist/mygo) 构建，面向 **Windows、macOS、Linux 与 Android** 跨平台应用提供领域中立的可复用原生桌面与自适应移动端界面组件。

`doc/en-us/` 为英文权威文档，`doc/zh-cn/` 为结构完全对齐的简体中文镜像，由 `go run ./tools/checkdocs` 自动校验结构一致性。

## 按读者分类的阅读地图

| 分类 | 文档 | 适用读者 | 内容概览 |
|---|---|---|---|
| 接入指南 | [user-guide.md](user-guide.md) | 应用开发者 | 桌面外壳、分层窗口标题栏按钮、WCAG 无障碍主题、受保护的偏好设置面板与表单、实时搜索、移动端自适应布局、`reactive` 生命周期工具、首次启动引导、系统托盘与无头界面测试的分步接入指南 |
| 架构与平台 | [architecture.md](architecture.md) | 应用与组件库开发者 | 包分层结构、宿主职责边界、窗口级信号/计时器/贴靠目标归属、多界面共享任务需求、自适应布局规则、WCAG 对比度不变量及预测式返回同步机制 |
| 架构与平台 | [platform-notes.md](platform-notes.md) | 应用与组件库开发者 | 各平台原生窗口材质、窗口标题栏按钮、托盘时序协同、Android 12+ 系统色阶、Jetpack Window 折叠姿态、CI 与辅助验证范围及硬件/系统边界 |
| 开发与持续集成 | [development.md](development.md) | 贡献者与维护者 | 工具链要求、热缓存与完整独立验证门禁、`mobile/androidstyle` 原生模块检查、`go.work` 多模块联调流程、界面测试规范、CI/发布流水线以及原生 macOS 与 Linux 托管 Darwin 验证对比 |
| 索引与规范 | [functions/INDEX.md](functions/INDEX.md) | 应用与组件库开发者 | 按每包严格一行组织的职责目录以及导出的全部核心类型、常量与入口函数索引 |
| 索引与规范 | [third-party.md](third-party.md) | 应用开发者与分发方 | 直接 Go 与 Android 依赖清单、许可证边界及桌面端与 Android 构建的分发声明要求 |
| 索引与规范 | [translation-guide.md](translation-guide.md) | 贡献者与译者 | `doc/en-us/` 与 `doc/zh-cn/` 的结构镜像规则、宿主语言目录职责、中文行文规范及 MyGo 系列统一中英术语表 |
| 索引与规范 | [version-history.md](version-history.md) | 应用开发者与维护者 | 已发布模块版本标签（`vX.Y.Z`）、行为变更记录及每次发版核对的 Go 与 MyGo 版本 |

## 锁定的上游依赖版本

| 组件 | 版本 | 版本来源 |
|---|---|---|
| Go | `1.27.5` | `go.mod` |
| MyGo (`github.com/egoist/mygo`) | `v1.0.0-beta.18` | `go.mod` |
| AndroidX Window (`androidx.window:window`) | `1.5.1` | `mobile/androidstyle/kotlin/build.gradle.kts` |
