# Version history

## v0.1.2

- Upgraded `github.com/egoist/mygo` from `v1.0.0-beta.14` to `v1.0.0-beta.16`.
- Overhauled the public `README.md`, added a developer integration guide (`user-guide.md`), expanded architecture, platform, development, dependency, translation, and package index references across `doc/en-us/` and `doc/zh-cn/`, and reorganized `AGENTS.md`.
- Checked upstream toolchain and framework versions on `2026-12-25`: Go `1.27.5` (unchanged) and MyGo `v1.0.0-beta.16` (updated).

## v0.1.1

- Added `forms.CenteredColumn` so scrollable pages fill available width on narrow viewports and center bounded content columns on wide panes without remounting child views across resizes.
- Updated `forms.PageColumn` to compose `forms.CenteredColumn` while preserving existing settings page padding (`4, 24, 24, 24` pt) and the `720` pt default maximum width.
- Checked upstream toolchain and framework versions on `2026-12-19`: Go `1.27.5` and MyGo `v1.0.0-beta.14` (unchanged).

## v0.1.0

- Initial public Go module release (`github.com/YuanZhe-99/MyGo-UI`) providing shared desktop window chrome (`chrome`), structured settings forms and overlays (`forms`), WCAG contrast-verified desktop and Material 3 themes (`theme`), adaptive phone and foldable navigation (`mobile`, `mobile/androidstyle`), interactive onboarding tour shells and isometric projections (`tour`), system tray click routing, icon rendering, and isolated flyout hosts (`tray`), window-scoped reactive helpers (`reactive`), headless UI test harnesses (`uitest`), domain-neutrality boundary checks (`guard`), and bilingual documentation mirror verification (`tools/checkdocs`).
- Established host-supplied localization, icon, and action contracts with per-window signal and timer ownership.
- Checked upstream toolchain and framework versions on `2026-12-19`: Go `1.27.5` and MyGo `v1.0.0-beta.14`.
