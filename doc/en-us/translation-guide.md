# Translation Guide

`doc/en-us/` is the authoritative English documentation tree for `MyGo-UI`, and `doc/zh-cn/` is its complete Simplified Chinese mirror.

## Structural Mirror Rules

Every language directory under `doc/` is validated automatically by `go run ./tools/checkdocs`:

1. **File-for-file parity**: Every `.md` file under `doc/en-us/` must exist at the exact same relative path under `doc/zh-cn/`, with no missing or extra Markdown files.
2. **Identical heading structure**: Each mirrored file must have the exact same number of Markdown headings at the exact same heading levels (`#`, `##`, `###`, `####`) in the same order.
3. **Identical table row counts**: Every table in a mirrored file must contain the exact same number of pipe-prefixed (`|`) rows as `doc/en-us/`.
4. **Byte-identical fenced code blocks**: Every fenced code block (` ``` `) in `doc/zh-cn/` must match `doc/en-us/` byte for byte—including comments, shell commands, and Go snippets.

## Host Application Catalogs

`MyGo-UI` intentionally contains zero hardcoded UI strings or ARB message catalogs. Host applications supply localized labels, descriptions, tooltips, and accessibility strings from their own catalogs (for example `en`, `zh-Hans`, `zh-Hant`, and `ja`) and validate catalog completeness in their own repositories with:

```sh
go tool mygo i18n check -generated
```

## Prose and Formatting Conventions

- Write natural, idiomatic Simplified Chinese technical prose rather than word-for-word calques of English clause order.
- Keep Go package names, exported type/function identifiers, struct fields, file paths, and CLI commands inside backticks verbatim (for example `` `forms.Preferences` ``, `` `BackRouter.FollowStack` ``, `` `reactive.Demand` ``).
- Ensure relative links inside `doc/zh-cn/` resolve to `doc/zh-cn/` files and matching Chinese heading anchors.
- Preserve strict domain neutrality in all languages: never introduce downstream product names or domain-specific vocabulary in translated prose or examples (`go test ./guard/...` scans `doc/zh-cn/` alongside `doc/en-us/`).
- Add new recurring UI or architectural terms to the glossary below in the same commit as the documentation update, keeping terminology aligned across the MyGo project series.

## Glossary

| English | Chinese |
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
