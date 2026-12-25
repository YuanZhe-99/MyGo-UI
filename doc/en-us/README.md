# MyGo-UI Documentation

**MyGo-UI** (`github.com/YuanZhe-99/MyGo-UI`) provides shared native desktop and adaptive mobile UI components for cross-platform applications on **Windows, macOS, Linux, and Android**, built in Go with [MyGo](https://github.com/egoist/mygo).

`doc/en-us/` is the authoritative English reference and `doc/zh-cn/` is its full Simplified Chinese mirror, verified structurally by `go run ./tools/checkdocs`.

## Guides and Reference

| Document | Audience | Covers |
|---|---|---|
| [user-guide.md](user-guide.md) | Application Developers | Step-by-step integration guide for desktop shells, accessible themes, settings forms, live search, adaptive mobile layouts, reactive helpers, onboarding tours, system trays, and UI tests |
| [architecture.md](architecture.md) | Application & Library Developers | Package layering, host ownership boundary, window and input ownership, adaptive layout rules, WCAG contrast invariants, and predictive back synchronization |
| [functions/INDEX.md](functions/INDEX.md) | Application & Library Developers | Package-by-package directory of responsibilities and exported types, constants, and entry-point functions |
| [platform-notes.md](platform-notes.md) | Application & Library Developers | Native window materials, caption controls, tray behaviors, Android 12+ dynamic tones, Jetpack Window foldable posture, verification scope, and platform limitations |
| [development.md](development.md) | Contributors | Toolchain prerequisites, standalone verification gate, `mobile/androidstyle` native module checks, joint `go.work` workflow, and deterministic UI testing conventions |
| [third-party.md](third-party.md) | Application Developers & Distributors | Direct Go and Android dependencies, license terms, and notice requirements for desktop and Android builds |
| [translation-guide.md](translation-guide.md) | Contributors & Translators | Structural mirror rules between `doc/en-us/` and `doc/zh-cn/`, host catalog responsibilities, prose style, and English–Chinese glossary |
| [version-history.md](version-history.md) | Application Developers & Maintainers | Published module releases, behavioral changes, and verified upstream Go and MyGo versions |

## Pinned Upstream Versions

| Component | Version | Source of Truth |
|---|---|---|
| Go | 1.27.5 | `go.mod` |
| MyGo (`github.com/egoist/mygo`) | v1.0.0-beta.16 | `go.mod` |
| AndroidX Window (`androidx.window:window`) | 1.4.0 | `mobile/androidstyle/kotlin/build.gradle.kts` |
