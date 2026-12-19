# 平台说明

## v0.1.0

Windows ARM64 验证了四种文字的深浅色渲染、弹窗键盘操作、托盘点击计时、独立浮窗和移动端返回手势。
WSL 中的 Debian ARM64 运行了竞态检测。Android API 36 ARM64 模拟器运行了接入组件的宿主应用。
Darwin ARM64 交叉构建只验证编译。本地未使用实体手机或 macOS 桌面。

持续集成覆盖 Linux、Windows 和 macOS。交叉编译只检查构建兼容性。设备与系统实测单独记录。
