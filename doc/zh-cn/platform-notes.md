# 平台说明

## v0.1.1

Windows ARM64 下，1440 点宽的滚动视图中放置 880 点宽的内容列，修复前左侧留白 24 点，右侧 536 点。`TestCenteredColumn` 现测得两侧各 280 点。列内操作控件仍靠左，连续调整五次宽度，内容只挂载一次。`TestPageColumn` 核对设置页边距和默认宽度。WSL 中的 Debian ARM64 竞态检测通过。

## v0.1.0

Windows ARM64 验证了四种文字的深浅色渲染、弹窗键盘操作、托盘点击计时、独立浮窗和移动端返回手势。
WSL 中的 Debian ARM64 运行了竞态检测。Android API 36 ARM64 模拟器运行了接入组件的宿主应用。
Darwin ARM64 交叉构建只验证编译。本地未使用实体手机或 macOS 桌面。

持续集成覆盖 Linux、Windows 和 macOS。交叉编译只检查构建兼容性。设备与系统实测单独记录。
