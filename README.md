# MyGo-UI

**MyGo-UI** (`github.com/YuanZhe-99/MyGo-UI`) is a shared native UI component library for cross-platform desktop and adaptive mobile applications on **Windows, macOS, Linux, and Android**, built in Go with [MyGo](https://github.com/egoist/mygo).

It provides desktop window chrome, structured settings pages and modal forms, WCAG-verified desktop and Material 3 color systems, adaptive phone and foldable navigation, system tray controllers, interactive onboarding tour primitives, window-scoped reactive helpers, and headless UI testing utilities—while keeping application copy, localization catalogs, icons, and domain state cleanly owned by the host application.

**[English Documentation](doc/en-us/README.md)** · **[中文文档](doc/zh-cn/README.md)** · **[User Guide](doc/en-us/user-guide.md)** · **[用户指南](doc/zh-cn/user-guide.md)** · **[Package Index](doc/en-us/functions/INDEX.md)** · **[Changelog](doc/en-us/version-history.md)**

---

## Supported Platforms

| Platform | Architectures | Native Surface & Integration | Notes |
|---|---|---|---|
| **Windows** | `amd64`, `arm64` | Mica window backdrop (`VibrancyMica`), custom caption buttons (`40×30` pt) with native Snap Layouts maximize hit-testing, scrim caption overlays, system tray flyouts | Opaque surface fallback for non-vibrant flyouts; black/white template tray icon adaptation |
| **macOS** | Apple silicon (`arm64`), Intel (`amd64`) | Sidebar vibrancy (`VibrancySidebar`), hidden-inset traffic-light alignment, `14` pt pane corners (`0` pt in full screen), `NSPopover` tray coordination, Dock visibility control | Alpha-only template menu-bar icons; `ClickRouter.PanelClosed` handles early popover dismissal |
| **Linux** | `amd64`, `arm64` | Contrast-verified light and dark surfaces (`VibrancyNone`), custom caption buttons and modal scrim overlays, `4` pt pane corners, bordered tray flyout chrome | StatusNotifier / system tray state icon rendering with premultiplied custom icon normalization |
| **Android** | `arm64` (Android 10+; dynamic color on Android 12+) | Native `mobile/androidstyle` Kotlin/Go module reading `android.R.color.system_*` tones and Jetpack Window (`1.4.0`) vertical half-open hinge posture | Static Material 3 fallback on Android 10–11 or partial OEM tone tables; predictive back gesture routing |

## Key Capabilities

### Desktop Window Chrome & System Tray (`chrome`, `tray`)
- **Adaptive desktop shell**: `chrome.DesktopShell` switches cleanly between `Sidebar`, compact `Rail`, and `TopTabs` navigation surfaces while keeping page content, item identities, drag-and-drop sessions, and search state in the host model.
- **Native caption geometry**: `chrome.WindowOptions`, `chrome.TitleBarMetrics`, `chrome.PaneTop`, `chrome.PaneCorner`, and `chrome.WatchFullScreen` align custom headers with macOS traffic lights and full-screen transitions, while `chrome.WindowButtons` and `chrome.ScrimWindowButtons` draw accessible caption controls on Windows and Linux—including above modal backdrops.
- **Flicker-free tray interaction**: `tray.ClickRouter` disambiguates single primary clicks (toggle quick panel after a `250 ms` grace window), double clicks (focus main window without flashing the panel), secondary clicks (cancel pending timers and close the panel before opening the context menu), and macOS `NSPopover` auto-dismissal.
- **Isolated flyouts & multi-style icons**: `tray.FlyoutHost` allocates independent signal graphs per mounted flyout so closing one surface never detaches another. `tray.RenderIcons` and `tray.NormalizeCustomIcon` generate `Off`, `On`, and `Warn` PNG sets across color, monochrome template, white, and user-supplied custom icons (up to `10 MiB` / `8192×8192`, resampled with premultiplied alpha to `64×64`).

### Structured Settings, Forms & Overlays (`forms`)
- **Bounded, responsive settings layouts**: `forms.CenteredColumn` and `forms.PageColumn` fill narrow viewports and center content up to a configurable width limit (`720` pt default) inside wide scrollable panes without remounting child views across window resizes.
- **Desktop preferences**. `forms.Preferences` keeps a window draggable without dismissing it on an outside click. `Rows.Field` aligns adjacent selections and moves them under their labels in narrow panes.
- **Composable row groups & live search**: `forms.Rows` builds titled sections, rounded lists, leading icon tiles, container-width-aware control wrapping (preserving at least `180` pt for titles and descriptions), indented detail blocks, and dynamic sibling dividers (`Dividers: true`). `forms.Search` filters multi-term queries with title-match priority, and `forms.BindFocus` scrolls to the target row with a cancellable `2 s` accent highlight.
- **Draft-safe modals & transient overlays**: `forms.FormDialog` traps focus and `Escape` while preserving user drafts across accidental backdrop clicks, whereas `forms.SettingsSheet` reports both backdrop and keyboard dismissals. `forms.CommandPalette` binds `Cmd/Ctrl+K`, `forms.ToastManager` sequences timed overlay notifications, `forms.TextSlot` debounces text edits, and `forms.FixedText` reserves stable label widths so adjacent controls never shift.

### Accessible Desktop & Material 3 Theming (`theme`, `mobile/androidstyle`)
- **WCAG 4.5:1 contrast enforcement**: `theme.Desktop` resolves OS-appropriate light and dark palettes (`#ECECEF` / `#1B1B1F` base on macOS; `#F3F3F5` / `#111113` on Windows and Linux) and automatically adjusts semantic label inks (`AccentText`, `Success`, `Warning`, `Danger`) to reach at least `4.5:1` contrast on the base layer, content pane, and translucent badges while keeping decorative status dots vivid.
- **Android dynamic color with safe fallback**: `mobile/androidstyle` reads Android 12+ tonal palettes (`Accent`, `Secondary`, `Neutral`, `Variant`) without requesting wallpaper permissions. `theme.MaterialPalette.Resolve` overlays valid device colors onto `theme.StaticMaterial`, repairs missing container foregrounds, and restores the static neutral ladder as a unit if any of the six Material 3 surface tiers fails `4.5:1` text legibility.

### Adaptive Mobile Layouts & Predictive Navigation (`mobile`)
- **Phone, tablet & foldable posture**: `mobile.ObserveDisplay` tracks vertical `HALF_OPENED` separating hinges via Jetpack Window; `mobile.CanSplit` and `mobile.Placement.Rail` switch between a bottom `mobile.FloatingIsland` (with animated active pill selection and optional live `Destination.Badge` content) and a left or right navigation rail, while `mobile.NavInset` and `mobile.KeyboardVisible` reserve scroll clearance around system bars and soft keyboards.
- **Predictive back & layered dismissal**: `mobile.BackRouter` orders active sheets, dialogs, and navigation stacks frontmost-first. `FollowStack` synchronizes a host's reactive path slice (`[]string`) with a window-local MyGo predictive router—supporting interactive swipe-back previews, cancelled gestures, modal pop guards, and synchronous host state updates without installing conflicting global `Escape` or `Back` handlers.

### Onboarding Tours, Reactive State & Headless UI Testing (`tour`, `reactive`, `uitest`)
- **Walkthrough shell & isometric art**: `tour.TourShell` keeps step indicators, optional window-drag spacing, and live language switchers mounted while step content changes. `tour.ComputerModel`, `tour.LayerModel`, and `tour.Phase` project shaded isometric hardware and layer illustrations with host-supplied SVG marks and reduced-motion support.
- **Window-owned reactive helpers**: `reactive.SyncedSignal` seeds editable input signals from host state without subscribing the enclosing view scope, `reactive.ScrollRegistry` preserves per-key scroll offsets across page transitions within a window, and `reactive.VisibilityGate` coalesces background invalidations into at most one redraw when a hidden window or activity resumes.
- **Deterministic headless UI verification**: `uitest.Render`, `uitest.AssertReactive`, and `uitest.AssertAllSettingsHitsShow` render views offscreen in light and dark modes while asserting zero untracked signal reads, zero dependency-free static effects, and zero signal writes during render.

## Installation & Quick Start

Add `MyGo-UI` to a Go `1.27.5+` module using [MyGo](https://github.com/egoist/mygo):

```bash
go get github.com/YuanZhe-99/MyGo-UI@v0.3.0
```

Mount window-owned components inside your MyGo window view, supplying your application's own localized strings, icons, brand accent, and state signals:

```go
package main

import (
	"log"
	"runtime"

	"github.com/YuanZhe-99/MyGo-UI/chrome"
	"github.com/YuanZhe-99/MyGo-UI/forms"
	"github.com/YuanZhe-99/MyGo-UI/theme"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func main() {
	mygo.App.WhenReady(func() {
		opts := chrome.WindowOptions(mygo.WindowOptions{
			Title:   "Workspace",
			Width:   1040,
			Height:  700,
			Content: ui.View(workspaceView),
		})
		mygo.NewWindow(opts)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func workspaceView() {
	c := ui.Current()
	brand := theme.AccentSpec{Light: s.Hex("#2563EB"), Dark: s.Hex("#60A5FA")}
	c.SetThemes(
		theme.Desktop(runtime.GOOS, false, brand).Theme(false),
		theme.Desktop(runtime.GOOS, true, brand).Theme(true),
	)

	layout := ui.NewSignal(chrome.Sidebar)
	notifications := ui.NewSignal(true)

	chrome.DesktopShell(chrome.Shell{
		Layout: layout.Get,
		Margin: 12,
		Sidebar: func() {
			ui.Column().Style(s.Width(220), s.Padding(12)).Children(func() { ui.Text("Workspace") })
		},
		Page: func() {
			forms.PageColumn("settings", 0, func() {
				rows := &forms.Rows{}
				rows.Section("general", "General", nil, func(r *forms.Rows) {
					r.Row("notify", nil, "Desktop notifications", "Show status alerts while the window is minimized.", func() {
						ui.Switch(notifications, "Desktop notifications")
					})
				})
			})
		},
	})
}
```

For end-to-end walkthroughs covering desktop shells, forms, search, themes, mobile navigation, onboarding tours, system trays, and headless tests, see the **[User Guide](doc/en-us/user-guide.md)** ([中文用户指南](doc/zh-cn/user-guide.md)).

## Component & Reactive Quick Reference

| Area | Package | Primary Entry Points |
|---|---|---|
| Desktop window options, shell & caption controls | `chrome` | `WindowOptions`, `DesktopShell`, `Navigation`, `WindowButtons`, `ScrimWindowButtons`, `PanelButtons`, `AppearanceButton`, `TitleBarMetrics`, `PaneCorner`, `WatchFullScreen` |
| Settings rows, search, dialogs, command palette & toasts | `forms` | `Preferences`, `PageColumn`, `CenteredColumn`, `Rows`, `Choices`, `LanguageSelect`, `Search`, `BindFocus`, `FormDialog`, `SettingsSheet`, `RunModeSection`, `CommandPalette`, `ToastManager`, `TextSlot`, `FixedText` |
| Contrast-safe desktop & Material 3 color schemes | `theme` | `Desktop`, `Palette.Theme`, `Contrast`, `AssertPaletteContrast`, `StaticMaterial`, `AdaptiveMaterial`, `MaterialPalette.Resolve` |
| Adaptive phone/foldable chrome, sheets & predictive back | `mobile` | `ObserveDisplay`, `CanSplit`, `Placement.Rail`, `FloatingIsland`, `NavInset`, `TopBar`, `Button`, `IconButton`, `SheetHost`, `ActionSheetHost`, `BackRouter.FollowStack` |
| Android 12+ system tones & Jetpack hinge observer | `mobile/androidstyle` | `NewDisplay`, `Display.Colors`, `Display.WatchHinge`, `Tones.Palette` |
| Window-scoped input signals, scroll state & redraw gating | `reactive` | `SyncedSignal`, `ScrollRegistry.Track`, `VisibilityGate` |
| Onboarding walkthrough shell & isometric projections | `tour` | `TourShell`, `Phase`, `ComputerModel`, `LayerModel`, `BoxModel.Draw` |
| System tray click timing, icon rendering & isolated flyouts | `tray` | `NewClickRouter`, `NewScheduledRouter`, `FlyoutHost`, `RenderIcons`, `NormalizeCustomIcon`, `TrayPanelSurface`, `PanelChrome`, `SetDockVisible` |
| Offscreen view rendering & reactive hygiene assertions | `uitest` | `Render`, `AssertReactive`, `AssertAllSettingsHitsShow` |

## Build & Verification from Source

### Prerequisites

- **Go 1.27.5+** (`mygo` is declared as a Go tool dependency in `go.mod` and invoked via `go tool mygo`).
- **Race detector (`-race`)**: A CGO-capable target supporting Go's race detector (such as Linux `amd64`/`arm64`, macOS, or Windows `amd64`). On hosts where `-race` is unsupported natively (such as `windows/arm64`), run `-race` under WSL Linux or CI.
- **Android native checks (optional)**: JDK and Android SDK when running `go tool mygo native check` inside `mobile/androidstyle` or building an Android host APK; pure-Go and `CGO_ENABLED=0` tests run everywhere without Android tooling.

### Verification Commands

Run from the module root (`GOWORK=off` when developing inside a multi-module workspace):

```bash
gofmt -l .
go mod tidy -diff
go vet ./...
go test ./...
go test -race ./...
CGO_ENABLED=0 go test ./...
go run ./tools/checkdocs
go tool mygo vet .
```

See [doc/en-us/development.md](doc/en-us/development.md) for joint workspace workflows, native module regeneration rules, and UI testing guidelines.

## Privacy & Offline Guarantee

`MyGo-UI` is a pure in-process UI library with **zero network activity, zero telemetry, and zero background services**:

- All layout calculations, WCAG relative luminance checks, isometric vector projections, and tray PNG resampling run locally in memory.
- On Android, `mobile/androidstyle` reads public system color resource IDs (`android.R.color.system_*` on API 31+) and Jetpack Window folding features for the active `Activity` without requesting storage, wallpaper, camera, or network permissions.
- `MyGo-UI` embeds no product branding, domain vocabulary, or user-data persistence; repository boundary tests in `guard` scan every source and documentation file to guarantee domain neutrality.

## Documentation

- **For Application Developers**: [User Guide](doc/en-us/user-guide.md) · [Package & Function Index](doc/en-us/functions/INDEX.md) · [Platform Notes](doc/en-us/platform-notes.md) · [Dependencies & Notices](doc/en-us/third-party.md)
- **Architecture & Maintenance**: [Architecture](doc/en-us/architecture.md) · [Development](doc/en-us/development.md) · [Translation Guide](doc/en-us/translation-guide.md) · [Version History](doc/en-us/version-history.md)
- **中文文档**: [文档首页](doc/zh-cn/README.md) · [用户指南](doc/zh-cn/user-guide.md) · [架构说明](doc/zh-cn/architecture.md) · [包与函数索引](doc/zh-cn/functions/INDEX.md) · [平台说明](doc/zh-cn/platform-notes.md) · [开发指南](doc/zh-cn/development.md)

## Acknowledgements

- **[MyGo](https://github.com/egoist/mygo)** — Native Go UI framework, reactive signal runtime, and multi-platform build toolchain (MIT).
- **[AndroidX Window](https://developer.android.com/jetpack/androidx/releases/window)** — Foldable display feature and hinge posture APIs linked by `mobile/androidstyle` on Android (Apache-2.0).

## License

MyGo-UI is licensed under the [MIT License](LICENSE). Third-party dependency licenses and Android distribution notice requirements are documented in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) and [doc/en-us/third-party.md](doc/en-us/third-party.md).
