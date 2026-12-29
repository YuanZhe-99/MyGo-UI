# MyGo-UI

**MyGo-UI** (`github.com/YuanZhe-99/MyGo-UI`) is a domain-neutral native UI component library for cross-platform desktop and adaptive mobile applications on **Windows, macOS, Linux, and Android**, built in Go with [MyGo](https://github.com/egoist/mygo).

It provides desktop window chrome and layered caption controls, protected preferences modals and responsive settings forms, WCAG-verified desktop and Material 3 color systems, adaptive phone and foldable navigation with predictive back synchronization, multi-surface reactive lifetime helpers, interactive first-run tour primitives, system tray controllers, and deterministic headless UI test utilities. Host applications retain complete ownership of localized copy, message catalogs, brand accents, vector icons, and domain state.

**[English Documentation](doc/en-us/README.md)** · **[中文文档](doc/zh-cn/README.md)** · **[User Guide](doc/en-us/user-guide.md)** · **[用户指南](doc/zh-cn/user-guide.md)** · **[Package Index](doc/en-us/functions/INDEX.md)** · **[Changelog](doc/en-us/version-history.md)**

---

## Design Goals and Applicable Scenarios

- **Host-owned domain and localization**: Zero hardcoded user-facing copy, ARB catalogs, or product branding live in `MyGo-UI`; host applications supply translated labels, tooltips, `*ui.SVG` glyphs, OS marks, and persistence callbacks.
- **Window-scoped reactive lifecycles**: Every window or tray flyout owns its signals, timers, scroll positions, hinge observers, and native caption hit targets, tearing them down deterministically via `ui.OnCleanup`.
- **Single-mount adaptive geometry**: Layouts adapt continuously across wide desktop monitors, narrow split panes, compact phones, tablets, and half-open foldables without remounting stateful input controls on resize.
- **Guaranteed text legibility**: Desktop and Material 3 palettes separate text/label inks from vivid decorative accents, enforcing at least `4.5:1` WCAG relative contrast across every target surface tier.

## Supported Platforms

| Platform | Architectures | Supported Packages | Concrete OS & Native Mechanisms |
|---|---|---|---|
| **Windows** | `amd64`, `arm64` | `chrome`, `forms`, `theme`, `reactive`, `tour`, `tray`, `uitest` (`mobile` via pure-Go preview stubs) | Mica backdrop (`VibrancyMica`), custom `40×30` pt caption buttons with per-window layered Windows 11 Snap Layouts target restoration, modal scrim/panel caption overlays, opaque tray flyout surfaces, template tray icon adaptation |
| **macOS** | `arm64`, `amd64` | `chrome`, `forms`, `theme`, `reactive`, `tour`, `tray`, `uitest` (`mobile` via pure-Go preview stubs) | Sidebar vibrancy (`VibrancySidebar`), hidden-inset traffic-light lower-edge (`tb.Bottom`) alignment, `14` pt pane corners (`0` pt in full screen), `NSPopover` early-close click coordination (`ClickRouter.PanelClosed`), main-thread Dock icon visibility (`SetDockVisible`) |
| **Linux** | `amd64`, `arm64` | `chrome`, `forms`, `theme`, `reactive`, `tour`, `tray`, `uitest` (`mobile` via pure-Go preview stubs) | Compositor-independent contrast-verified surfaces (`VibrancyNone`), custom `40×30` pt caption controls and modal overlays, `4` pt pane corners, `1` pt bordered tray flyouts across X11 and Wayland, StatusNotifier multi-state PNG tray icons |
| **Android** | `arm64` (API 29+; dynamic color on API 31+) | `mobile`, `mobile/androidstyle`, `theme`, `reactive`, `forms`, `uitest` | `//mygo:native` Kotlin/Go bridge reading `android.R.color.system_*` tonal scales without wallpaper permissions, Jetpack Window `1.5.1` vertical `HALF_OPENED` hinge tracking across activity lifecycles, Material 3 controls and sheets, predictive back routing |

## Package Structure and Core Capabilities

| Package | Responsibility | Primary Entry Points |
|---|---|---|
| `chrome` | Desktop window options, platform backdrops, inset title-bar metrics, adaptive `Sidebar`/`Rail`/`TopTabs` shell, keyed navigation lists, appearance mode cycling, and Windows/Linux caption controls with modal Snap restoration | `WindowOptions`, `WindowMaterial`, `DesktopShell`, `Navigation`, `AppearanceButton`, `WindowButtons`, `PanelButtons`, `ScrimWindowButtons`, `TitleBarMetrics`, `PaneTop`, `PaneCorner`, `WatchFullScreen` |
| `forms` | Protected preferences modals, bounded centered columns, responsive settings rows and aligned choice fields, live multi-term search and focus highlights, draft-safe dialogs, dismissible sheets, mode pickers, command palette, debounced inputs, fixed-width text slots, and toasts | `Preferences`, `Panel`, `NavGroup`, `NavItem`, `PageHeading`, `PageColumn`, `CenteredColumn`, `Rows` (`Section`, `Row`, `Content`, `Field`, `Block`), `Choices`, `LanguageSelect`, `Search`, `BindFocus`, `FormDialog`, `SettingsSheet`, `RunModeSection`, `CommandPalette`, `ToastManager`, `TextSlot`, `FixedText` |
| `theme` | WCAG `4.5:1` relative contrast math, OS-tuned desktop light/dark palettes, Material 3 static and adaptive schemes, and Android dynamic color resolution with atomic neutral tonal-ladder fallback | `Desktop`, `Palette.Theme`, `BaseColor`, `Contrast`, `AssertPaletteContrast`, `StaticMaterial`, `AdaptiveMaterial`, `MaterialPalette.Resolve` |
| `mobile` | Foldable posture and dual-pane split rules, keyboard and navigation safe-area clearances, animated floating navigation island with tab badges, Material 3 top bars and morphing ink buttons, native sheet hosts, and predictive back stack synchronization | `ObserveDisplay`, `Posture`, `CanSplit`, `Placement.Rail`, `FloatingIsland`, `NavInset`, `KeyboardVisible`, `TopBar`, `Button`, `IconButton`, `M3Morph`, `SheetHost`, `ActionSheetHost`, `BackRouter.FollowStack` |
| `mobile/androidstyle` | Native MyGo Android module (`//mygo:native`) reading Android 12+ public system color resources and observing separating vertical half-open hinges via Jetpack Window | `NewDisplay`, `Display.Colors`, `Display.WatchHinge`, `Tones.Palette` |
| `reactive` | Editable input signals seeded without outer scope tracking, per-route scroll restoration, multi-surface background task lifetime aggregation, and hidden-window redraw coalescing | `SyncedSignal`, `ScrollRegistry.Track`, `Demand.Attach`, `VisibilityGate` |
| `tour` | Persistent first-run tour shell with live language switcher and optional window-drag header spacer, reduced-motion phase helper, and shaded isometric hardware/layer vector projections | `TourShell`, `Phase`, `ComputerModel`, `LayerModel`, `BoxModel.Draw`, `BoxModel.DrawAlpha` |
| `tray` | Main-thread `250 ms` single/double/secondary click disambiguation, isolated per-flyout signal hosts, native flyout surface chrome, macOS Dock control, and multi-state tray PNG rendering with `64×64` premultiplied custom icon normalization | `NewClickRouter`, `NewScheduledRouter`, `FlyoutHost`, `RenderIcons`, `NormalizeCustomIcon`, `TrayPanelSurface`, `PanelChrome`, `SetDockVisible` |
| `uitest` | Deterministic headless view rendering across light and dark appearances, reactive read/effect/write hygiene assertions, and automated settings search destination checks | `Render`, `AssertReactive`, `AssertAllSettingsHitsShow` |

Repository quality is enforced by `guard` (`TestNoDomainLeak`, scanning every repository path and UTF-8 file for downstream product or domain leakage) and `tools/checkdocs` (verifying structural parity across `doc/en-us/` and `doc/zh-cn/`).

### Capability Highlights

- **Desktop chrome, early window ownership & layered Snap targets (`chrome`)**: `DesktopShell` remounts outer chrome only when switching between `Sidebar`, `Rail`, and `TopTabs`, while `AppearanceButton` cycles `system`, `light`, and `dark` preferences. On Windows and Linux, `WindowButtons` resolves `mygo.CurrentWindow()` safely when mounted before a host stores its window variable, and maintains a per-window stack across base headers, `PanelButtons`, and `ScrimWindowButtons` so Windows 11 Snap Layouts hit-testing always follows the frontmost visible caption and restores cleanly when nested modals close.
- **Protected preferences, aligned fields & draft-safe modals (`forms`)**: `Preferences` combines a `48` pt top window-drag strip, outside-click protection, focus trapping, optional `PanelButtons`, and a searchable directory that collapses into a dedicated compact page below `760` pt. `Rows.Content` wraps wide controls by the row's own width while preserving a `180` pt minimum readable text column; `Rows.Field` aligns adjacent `Choices` (auto-switching between equal segments and a select menu on overflow) and `LanguageSelect` controls into a `224–216` pt column before stacking cleanly on narrow widths. `FormDialog` protects unsaved drafts from backdrop clicks, whereas `SettingsSheet` dismisses on both backdrop clicks and `Escape`.
- **Contrast-safe desktop & Material 3 color resolution (`theme`, `mobile/androidstyle`)**: `Desktop` adjusts semantic label inks (`AccentText`, `Success`, `Warning`, `Danger`) to reach `>= 4.5:1` contrast across base, pane, and `12%`-alpha tinted badge surfaces while keeping status dots vivid. `MaterialPalette.Resolve` overlays Android 12+ system tones onto `StaticMaterial`, repairs missing OEM container foregrounds, and falls back to the static six-tier neutral surface family as a unit if any surface tier fails `4.5:1` legibility.
- **Adaptive mobile chrome & predictive back (`mobile`)**: `ObserveDisplay`, `CanSplit`, and `Placement.Rail` transition between a bottom `FloatingIsland` (with animated active pill selection and optional reactive `Destination.Badge` views) and a left or right side rail while `NavInset` and `KeyboardVisible` manage system bar and IME clearances. `BackRouter.FollowStack` mirrors a reactive path slice (`[]string`) into a window-local predictive router with swipe-back previews, overlay pop guards, and single-pop guarantees under synchronous host state updates.
- **Multi-surface task demand, tours, trays & headless tests (`reactive`, `tour`, `tray`, `uitest`)**: `reactive.Demand` shares a single cancellable `context.Context` across multiple visible surfaces (starting on the first visible attach and cancelling when the last visible surface hides or unmounts). `TourShell` keeps walkthrough navigation and live language controls mounted while step content and reduced-motion isometric art update. `ClickRouter` eliminates tray quick-panel flashes on double-click and right-click, `FlyoutHost` isolates per-flyout signal graphs, and `uitest.Render` validates two-frame offscreen rendering and reactive hygiene without opening OS windows.

## Installation, Import, and Version Compatibility

Add `MyGo-UI` to a Go `1.27.5+` module:

```bash
go get github.com/YuanZhe-99/MyGo-UI@v0.3.1
```

| Requirement | Pinned / Verified Version | Boundary Notes |
|---|---|---|
| Go toolchain | `1.27.5+` | Matches `go.mod`; `mygo` CLI runs via `go tool mygo` |
| `github.com/egoist/mygo` | `v1.0.0-beta.18` | Shared windowing, reactive `ui` runtime, `style` tokens, and native module bridge |
| `androidx.window:window` | `1.5.1` | Compiled and linked **only** on Android builds via `mobile/androidstyle/kotlin`; desktop and `CGO_ENABLED=0` builds remain pure Go |

Consumers import only the public packages they need (for example `chrome`, `forms`, and `theme` on desktop, or `mobile`, `theme`, and `reactive` on Android). `guard` and `tools/checkdocs` are internal repository verification packages and are not imported by host applications.

## Minimal Runnable Example

Mount window-owned components inside a MyGo window view, supplying your application's localized strings, brand accent, and state signals:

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
	density := ui.NewSignal(1)
	notifications := ui.NewSignal(true)

	chrome.DesktopShell(chrome.Shell{
		Layout: layout.Get,
		Margin: 12,
		Sidebar: func() {
			ui.Column().Style(s.Width(220), s.Padding(12)).Children(func() { ui.Text("Workspace") })
		},
		Page: func() {
			forms.PageColumn("settings", 0, func() {
				forms.PageHeading("General", "Configure workspace appearance and alerts.")
				rows := &forms.Rows{Dividers: true}
				rows.Section("general", "Preferences", nil, func(r *forms.Rows) {
					r.Field("density", nil, "Row density", "Adjust spacing across lists and forms.", func() {
						forms.Choices("density-choice", "Row density", density, []string{"Compact", "Default", "Comfortable"}, func(int) {})
					})
					r.Row("notify", nil, "Desktop notifications", "Show status alerts while the window is minimized.", func() {
						ui.Switch(notifications, "Desktop notifications")
					})
				})
			})
		},
	})
}
```

Step-by-step wiring patterns for protected preferences modals, layered caption controls, live search, Android dynamic themes, foldable split views, `reactive.Demand` shared lifetimes, onboarding tours, system trays, and headless tests are documented in the **[User Guide](doc/en-us/user-guide.md)** ([中文用户指南](doc/zh-cn/user-guide.md)).

## Platform Differences, Constraints, and Boundaries

- **Main-thread UI affinity**: Views execute once on mount. Background goroutines must never call `ui.Current()` or mutate UI signals directly; capture `c := ui.Current()` on the UI thread (or use `Window.Update` / `mygo.RunOnMain`) to deliver state updates, `ClickRouter` callbacks, and `reactive.Demand` visibility transitions on the owning UI thread.
- **Per-window isolation**: `ScrollRegistry`, `BindFocus`, `ToastManager`, `TextSlot`, `ObserveDisplay`, `FlyoutHost`, and `chrome` caption Snap stacks are scoped to their mounting window or flyout so closing or resizing one surface never disturbs sibling windows.
- **Platform caption & navigation differences**: `chrome.OwnWindowButtons` is `true` on Windows and Linux (where hosts mount `WindowButtons`, `PanelButtons`, or `ScrimWindowButtons`) and `false` on macOS (where AppKit draws native traffic lights and hosts align headers via `TitleBarMetrics` / `PaneTop`). On mobile views using `BackRouter.FollowStack`, do not register unconditional global `KeyBack` or `KeyEscape` shortcuts (`BackRouter.Bind` is only for views without a predictive router).
- **Zero network, zero telemetry, zero permissions**: `MyGo-UI` performs all layout, WCAG contrast math, vector projection, and PNG resampling in-process with zero network calls, zero telemetry, and zero background daemons. On Android, `mobile/androidstyle` reads public system color resource IDs (`android.R.color.system_*`) and Jetpack Window layout features for the active `Activity` without requesting wallpaper, storage, or network permissions.

## Development, Verification, and Documentation

Run the standalone verification gate from the module root (`GOWORK=off` when working alongside a multi-module workspace):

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

- **Race detector (`-race`)**: Run on a CGO-capable target supported by Go's race detector (Linux `amd64`/`arm64`, macOS `amd64`/`arm64`, or Windows `amd64`; use WSL Linux or CI on `windows/arm64`).
- **Android native bridge check**: When modifying `mobile/androidstyle` on a host with JDK and Android SDK configured, run `go tool mygo native check ./mobile/androidstyle` (also enforced automatically on Linux in CI).

### Documentation Navigation

- **English (`doc/en-us/`)**: [Documentation Home](doc/en-us/README.md) · [User Guide](doc/en-us/user-guide.md) · [Architecture](doc/en-us/architecture.md) · [Package & Function Index](doc/en-us/functions/INDEX.md) · [Platform Notes](doc/en-us/platform-notes.md) · [Development & CI](doc/en-us/development.md) · [Third-Party Dependencies](doc/en-us/third-party.md) · [Translation Guide](doc/en-us/translation-guide.md) · [Version History](doc/en-us/version-history.md)
- **简体中文 (`doc/zh-cn/`)**: [文档首页](doc/zh-cn/README.md) · [用户指南](doc/zh-cn/user-guide.md) · [架构说明](doc/zh-cn/architecture.md) · [包与函数索引](doc/zh-cn/functions/INDEX.md) · [平台说明](doc/zh-cn/platform-notes.md) · [开发与持续集成](doc/zh-cn/development.md) · [第三方依赖](doc/zh-cn/third-party.md) · [翻译指南](doc/zh-cn/translation-guide.md) · [版本历史](doc/zh-cn/version-history.md)

## Third-Party Components and License

- **`MyGo-UI`**: Distributed under the [MIT License](LICENSE).
- **[MyGo](https://github.com/egoist/mygo)**: Native Go UI framework, reactive runtime, and build toolchain (MIT).
- **[AndroidX Window](https://developer.android.com/jetpack/androidx/releases/window)** (`androidx.window:window:1.5.1`): Foldable display feature and hinge posture APIs linked only in Android builds via `mobile/androidstyle` (Apache-2.0).

Full third-party attributions and Android distribution notice requirements are maintained in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) and [doc/en-us/third-party.md](doc/en-us/third-party.md).
