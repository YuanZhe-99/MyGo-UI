# MyGo-UI Documentation

**MyGo-UI** (`github.com/YuanZhe-99/MyGo-UI`) provides shared, domain-neutral native desktop and adaptive mobile UI components for cross-platform applications on **Windows, macOS, Linux, and Android**, built in Go with [MyGo](https://github.com/egoist/mygo).

`doc/en-us/` is the authoritative English reference and `doc/zh-cn/` is its complete Simplified Chinese mirror, verified structurally by `go run ./tools/checkdocs`.

## Reading Map by Audience

| Category | Document | Audience | Covers |
|---|---|---|---|
| Integrators | [user-guide.md](user-guide.md) | Application Developers | Step-by-step wiring for desktop shells, layered caption controls, WCAG themes, protected preferences and forms, live search, adaptive mobile layouts, `reactive` lifetime helpers, first-run tours, system trays, and headless UI tests |
| Architecture & Platforms | [architecture.md](architecture.md) | Application & Library Developers | Package layering, host ownership boundaries, per-window signal/timer/Snap target ownership, multi-surface task demand, adaptive layout rules, WCAG contrast invariants, and predictive back synchronization |
| Architecture & Platforms | [platform-notes.md](platform-notes.md) | Application & Library Developers | Per-OS window materials, caption controls, tray coordination, Android 12+ system tones, Jetpack Window foldable posture, CI/lab verification scope, and hardware/OS boundaries |
| Engineering & CI | [development.md](development.md) | Contributors & Maintainers | Toolchain prerequisites, cache-warm and full standalone verification gates, `mobile/androidstyle` native checks, multi-module `go.work` workflow, UI testing rules, CI/release pipelines, and native macOS vs. Linux-hosted Darwin verification |
| Reference & Governance | [functions/INDEX.md](functions/INDEX.md) | Application & Library Developers | Single-package-per-row directory of every repository package, its responsibility, and its exported types, constants, and entry-point functions |
| Reference & Governance | [third-party.md](third-party.md) | Application Developers & Distributors | Direct Go and Android dependencies, license boundaries, and notice requirements for desktop and Android distributions |
| Reference & Governance | [translation-guide.md](translation-guide.md) | Contributors & Translators | Structural mirror rules between `doc/en-us/` and `doc/zh-cn/`, host message catalog boundaries, prose conventions, and shared MyGo-series English–Chinese glossary |
| Reference & Governance | [version-history.md](version-history.md) | Application Developers & Maintainers | Chronological record of published module tags (`vX.Y.Z`), behavioral changes, and verified Go and MyGo versions |

## Pinned Upstream Versions

| Component | Version | Source of Truth |
|---|---|---|
| Go | `1.27.5` | `go.mod` |
| MyGo (`github.com/egoist/mygo`) | `v1.0.0-beta.18` | `go.mod` |
| AndroidX Window (`androidx.window:window`) | `1.5.1` | `mobile/androidstyle/kotlin/build.gradle.kts` |
