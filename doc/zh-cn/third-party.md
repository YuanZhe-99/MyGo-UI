# 第三方依赖

`MyGo-UI` 保持极简的依赖范围，便于桌面端与移动端宿主应用清晰审计每一项直接与传递依赖。

## 直接依赖

| 依赖项 | 版本 | 作用范围 | 许可证 | 用途 |
|---|---|---|---|---|
| [Go 标准库](https://go.dev/) | `1.27.5` | 全平台 | BSD-3-Clause | 核心运行时、数学计算、上下文取消机制、图像编解码（`image/png`、`image/jpeg`、`image/gif`）、并发同步与测试框架 |
| [`github.com/egoist/mygo`](https://github.com/egoist/mygo) | `v1.0.0-beta.18` | 全平台（`go.mod` + `tool`） | MIT | 原生桌面与移动窗口系统、响应式信号图、布局引擎、`i18n.Autonym` 语言自称解析、矢量绘制器、原生模块桥接及 `mygo vet` 静态检查器 |
| [`androidx.window:window`](https://developer.android.com/jetpack/androidx/releases/window) | `1.5.1` | 仅 Android（`mobile/androidstyle/kotlin/build.gradle.kts`） | Apache-2.0 | 提供 `WindowInfoTracker` 与 `FoldingFeature` API，用于跨 Activity 生命周期监听分隔型垂直半开折叠屏铰链姿态 |

由 `github.com/egoist/mygo` 引入的传递 Go 依赖（如文本排版与纯 Go FFI 辅助包）均记录在 `go.mod` 与 `go.sum` 中。非 Android 平台构建不会编译或链接 `androidx.window:window`。

## 许可证边界与分发声明

- **模块许可证**：`MyGo-UI` 按 [MIT 许可证](../../LICENSE) 分发。
- **第三方声明文件**：完整的许可证文本与版权署名维护在仓库根目录的 [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md) 中。
- **桌面端宿主应用分发要求**：在应用的开源软件声明中保留 `MyGo-UI` 与 `MyGo` 的 MIT 许可证声明（以及按需保留 Go 标准库的 BSD-3-Clause 声明）。
- **Android 宿主应用分发要求**：当 Android 应用引入 `mobile` 或 `mobile/androidstyle` 时，`mygo build` 会将 `mobile/androidstyle/kotlin` Android 库纳入 Gradle 构建并链接 `androidx.window:window:1.5.1`（版权归 The Android Open Source Project 所有，采用 Apache-2.0 许可证）。分发 Android 应用构建产物时，请在应用的开源软件声明中同时保留 `MyGo-UI` / `MyGo` 的 MIT 声明以及 AndroidX Window 的 Apache-2.0 许可证声明。
