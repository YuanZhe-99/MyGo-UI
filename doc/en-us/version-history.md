# Version history

## v0.3.1

- Resolve the owning native window when the first frame is drawn before the host stores its window handle.
- Restore the Windows Snap target after closing settings or nested dialogs. The foremost panel retains the target when its underlying header is replaced.
- Checked Go `1.27.5` and MyGo `v1.0.0-beta.17`.

## v0.3.0

- Added a protected preferences panel with window dragging, modal focus and a searchable compact directory. Existing dismissible sheets remain available.
- Aligned window controls, appearance cycling, language selection and adaptive choice groups while retaining host translations and icons.
- Checked Go 1.27.5 and updated MyGo to v1.0.0-beta.17.

## v0.2.0

- Added `reactive.Demand` to share a background task across visible surfaces. The first visible surface starts the task and the last one to hide or unmount cancels its context.
- Added regression coverage for repeated visibility changes, offline navigation, subscription cleanup and narrow layouts at increased zoom.
- Checked Go `1.27.5` and MyGo `v1.0.0-beta.16`. Both are unchanged.

## v0.1.3

- Fixed `forms.Rows.Content` collapsing titles and descriptions into single-character vertical columns inside split panes and sheets when whole-window width exceeded `600` pt: row wrapping is now driven by the row's own flex width, the text column keeps a `180` pt minimum readable width and flex basis, and trailing controls wrap cleanly onto a right-aligned second line (and wrap internally on very narrow rows).
- Added responsive split-pane, wide-desktop, and narrow-viewport layout regression coverage in `forms/rows_test.go`, and updated architecture, developer, and user guide documentation across `doc/en-us/` and `doc/zh-cn/`.
- Checked upstream toolchain and framework versions on `2026-12-25`: Go `1.27.5` (unchanged) and MyGo `v1.0.0-beta.16` (unchanged).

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
