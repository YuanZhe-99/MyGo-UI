# Version History

## v0.3.1

- Resolved the owning native window via `mygo.CurrentWindow()` when the first frame renders before the host stores its `*mygo.Window` handle, avoiding cross-window focus ambiguity.
- Restored the Windows 11 Snap Layouts maximize target across closing preferences or nested modal layers, preserving hit-testing on the frontmost live caption even when an underlying header rebuilds.
- Checked Go `1.27.5` and MyGo `v1.0.0-beta.17`.

## v0.3.0

- Added a protected preferences modal (`forms.Preferences`, `forms.Panel`, `NavGroup`, `NavItem`, `PageHeading`, `IconButton`) with a top window-drag strip, modal focus trapping, outside-click draft protection, and a searchable compact directory while keeping dismissible `SettingsSheet` overlays available.
- Added `chrome.PanelButtons`, `chrome.Appearance` / `chrome.AppearanceButton`, `forms.Rows.Field`, `forms.Choices` (auto-switching between equal segments and select menus on overflow), and `forms.LanguageSelect` while keeping all translations and icons host-owned.
- Checked Go `1.27.5` and updated MyGo to `v1.0.0-beta.17`.

## v0.2.0

- Added `reactive.Demand` to share a single background producer lifetime across multiple visible UI surfaces, starting a child context on the first visible surface and cancelling it when the last visible surface hides or unmounts.
- Added regression coverage for repeated visibility transitions, offline navigation, subscription cleanup, and narrow layouts under increased zoom.
- Checked Go `1.27.5` and MyGo `v1.0.0-beta.16` (unchanged).

## v0.1.3

- Fixed `forms.Rows.Content` collapsing titles and descriptions into single-character vertical columns inside split panes and sheets when whole-window width exceeded `600` pt: row wrapping is driven by the row's own flex width, the text column preserves a `180` pt minimum readable width and flex basis, and trailing controls wrap cleanly onto a trailing-aligned second line.
- Added responsive split-pane, wide-desktop, and narrow-viewport layout regression coverage in `forms/rows_test.go`, and updated architecture, developer, and user guide documentation across `doc/en-us/` and `doc/zh-cn/`.
- Checked Go `1.27.5` and MyGo `v1.0.0-beta.16` on `2026-12-25` (unchanged).

## v0.1.2

- Upgraded `github.com/egoist/mygo` from `v1.0.0-beta.14` to `v1.0.0-beta.16`.
- Overhauled root `README.md`, added a developer integration guide (`user-guide.md`), expanded architecture, platform, development, dependency, translation, and package index references across `doc/en-us/` and `doc/zh-cn/`, and reorganized `AGENTS.md`.
- Checked Go `1.27.5` and MyGo `v1.0.0-beta.16` on `2026-12-25`.

## v0.1.1

- Added `forms.CenteredColumn` so scrollable pages fill available width on narrow viewports and center bounded content columns on wide panes without remounting child views across resizes.
- Updated `forms.PageColumn` to compose `forms.CenteredColumn` while preserving standard settings page padding (`4, 24, 24, 24` pt) and the `720` pt default maximum width.
- Checked Go `1.27.5` and MyGo `v1.0.0-beta.14` on `2026-12-19` (unchanged).

## v0.1.0

- Initial public Go module release (`github.com/YuanZhe-99/MyGo-UI`) providing shared desktop window chrome (`chrome`), structured settings forms and overlays (`forms`), WCAG contrast-verified desktop and Material 3 themes (`theme`), adaptive phone and foldable navigation (`mobile`, `mobile/androidstyle`), interactive first-run tour shells and isometric projections (`tour`), system tray click routing, icon rendering, and isolated flyout hosts (`tray`), window-scoped reactive helpers (`reactive`), headless UI test harnesses (`uitest`), domain-neutrality boundary checks (`guard`), and bilingual documentation mirror verification (`tools/checkdocs`).
- Established host-supplied localization, icon, and action contracts with per-window signal and timer ownership.
- Checked Go `1.27.5` and MyGo `v1.0.0-beta.14` on `2026-12-19`.
