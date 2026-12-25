# Platform notes

`MyGo-UI` targets **Windows**, **macOS**, **Linux**, and **Android** as first-class platforms. Each target uses native windowing, color, and input primitives provided by [MyGo](https://github.com/egoist/mygo) while sharing identical reactive layout and contrast rules in pure Go.

## Platform Matrix

| Platform | Window Backdrop & Corners | Caption & Navigation Chrome | Tray / System Integration | Dynamic Color & Posture |
|---|---|---|---|---|
| **Windows** (`amd64`, `arm64`) | `VibrancyMica`, `#F3F3F5` / `#111113` base, `4` pt pane radius (`0` pt full screen) | Custom `40×30` pt `WindowButtons` (`OwnWindowButtons = true`) with native Snap Layouts hit-testing and `ScrimWindowButtons` modal overlay | `ClickRouter` `250 ms` single/double/right-click routing, solid `Surface` non-vibrant `PanelChrome`, color/template/white/custom PNG icons | OS light/dark mode reactive tracking; WCAG `4.5:1` desktop palette |
| **macOS** (`arm64`, `amd64`) | `VibrancySidebar`, `#ECECEF` / `#1B1B1F` base, `14` pt pane radius (`0` pt full screen) | Native traffic-light controls (`OwnWindowButtons = false`); `TitleBarMetrics` and `PaneTop` align headers with inset traffic lights | Menu-bar `ClickRouter.PanelClosed` coordination for early `NSPopover` dismissal; alpha-only template icons; `SetDockVisible` Dock control | OS light/dark mode reactive tracking; WCAG `4.5:1` desktop palette |
| **Linux** (`amd64`, `arm64`) | `VibrancyNone`, `#F3F3F5` / `#111113` base, `4` pt pane radius (`0` pt full screen) | Custom `40×30` pt `WindowButtons` (`OwnWindowButtons = true`) and `ScrimWindowButtons` modal overlay | StatusNotifier / system tray PNG state icons; rounded `1` pt bordered `PanelChrome` for non-vibrant flyouts | Desktop environment light/dark tracking; WCAG `4.5:1` desktop palette |
| **Android** (`arm64`, API 29+) | Material 3 six-tier tonal surface ladder (`SurfaceLowest` to `SurfaceHighest`) | `FloatingIsland` (`12` dp above safe bottom inset) or left/right side rail (`Placement.Rail`), `TopBar`, native sheets, predictive `BackRouter.FollowStack` | Activity lifecycle foreground/background coalescing via `reactive.VisibilityGate` | Android 12+ (API 31+) `android.R.color.system_*` extraction and Jetpack Window `1.4.0` vertical `HALF_OPENED` hinge tracking |

## Windows

- **Mica and custom caption controls**: `chrome.WindowOptions` configures `TitleBarHiddenInset`, hides the default Win32 caption buttons, and enables `mygo.VibrancyMica`. `chrome.WindowButtons` renders minimize, maximize/restore, and close buttons (`40×30` pt, `10` pt SVG glyphs, `#C42B1C` close hover) and tags the maximize/restore element with `.MaximizeButton()` so hovering or pressing it triggers native Windows 11 Snap Layouts.
- **Modal caption reachability**: When a full-window modal backdrop (`forms.FormDialog`, `forms.SettingsSheet`, or `forms.CommandPalette`) is active, `chrome.ScrimWindowButtons` projects light-on-scrim caption buttons above the overlay so users can still minimize, maximize, or close the window without dismissing their draft.
- **Tray flyouts and template icons**: Non-vibrant tray flyouts (`tray.PanelChrome(false, "windows", radius)`) omit redundant inner borders because the native flyout window supplies its own frame. Template tray icons (`TrayIconMonochrome` or `TrayIconCustom` with `customTemplate = true`) render pure black RGB pixels with alpha masks so Windows displays black icons on light taskbars and MyGo's dark-bar adaptation turns them white automatically.

## macOS

- **Traffic-light alignment and full-screen corners**: macOS retains native window buttons (`OwnWindowButtons == false`). Because recent macOS releases report extra toolbar height inside `ui.TitleBar.Height`, `chrome.TitleBarMetrics` and `chrome.PaneTop` compute vertical alignment from `tb.Bottom` (the lower edge of the traffic lights) rather than total title-bar height. `chrome.PaneCorner("darwin", fullscreen)` uses a `14` pt radius matching macOS window curvature and drops to `0` pt when `chrome.WatchFullScreen` reports full-screen presentation.
- **Menu-bar `NSPopover` click coordination**: Clicking a macOS menu-bar status item while its `NSPopover` is open causes AppKit to close the popover *before* delivering the status-item click callback. Host applications invoke `ClickRouter.PanelClosed()` from the popover's close hook; `ClickRouter` records `closedAt` so a rapid second click within `250 ms` focuses the main window cleanly instead of reopening the popover.
- **Dock icon visibility**: `tray.SetDockVisible` wraps `mygo.App.Dock.Show()` and `mygo.App.Dock.Hide()` on the main thread so menu-bar-capable apps can toggle Dock presence dynamically.

## Linux

- **Solid contrast-verified surfaces**: `chrome.WindowMaterial("linux")` selects `mygo.VibrancyNone` so rendering does not depend on compositor-specific blur extensions. `theme.Desktop("linux", dark, brand)` pairs `#F3F3F5` / `#FFFFFF` (light) and `#111113` / `#18181B` (dark) with subtle borders (`11%` / `9.5%` alpha) and custom `WindowButtons` / `ScrimWindowButtons`.
- **Tray flyout framing**: Non-vibrant Linux flyouts (`tray.PanelChrome(false, "linux", radius)`) draw an explicit `1` pt `Palette.Border` outline and corner radius so floating panels remain crisp across X11 and Wayland window managers that omit client drop shadows.

## Android and Foldable Postures

- **Permissionless dynamic color (Android 12+ / API 31+)**: `mobile/androidstyle` reads 23 public system tonal resource entries (`system_accent1_*`, `system_accent2_*`, `system_neutral1_*`, `system_neutral2_*`) from `Native.context.getColor(...)` and interpolates intermediate Material 3 container tiers (`Tones.Palette`). No storage or wallpaper permissions are requested.
- **Graceful fallback on Android 10–11 and partial OEM themes**: On SDK levels below `31`, non-Android hosts (`mobile/display_other.go`), or devices where a resource is missing or translucent, `Tones.Palette()` marks `MaterialPalette.Available = false`, leaving `theme.StaticMaterial` untouched. When an OEM theme provides valid brand accents but omits a container foreground or breaks `4.5:1` legibility on any of the six neutral surface layers, `MaterialPalette.Resolve` repairs the missing foreground or falls back to the static neutral ladder as a unit.
- **Foldable hinge tracking (`androidx.window:window:1.4.0`)**: `AndroidDisplay.watchHinge` attaches `Application.ActivityLifecycleCallbacks` and collects `WindowInfoTracker.getOrCreate(activity).windowLayoutInfo(activity)` on `Dispatchers.Main.immediate` only while the current `Activity` is resumed—handling both headless background starts and activity recreation cleanly. When a separating vertical `FoldingFeature` enters `HALF_OPENED`, `mobile.ObserveDisplay` posts `Posture{HalfOpened: true, Vertical: true}` to the UI thread, enabling `mobile.CanSplit` on inner foldable displays (`width >= 520` dp) while flat or unavailable hinges fall back to tablet aspect/width rules (`width >= 600` dp, `height >= 480` dp, `width/height >= 0.82`).

## Verification Coverage and Limitations

- **Automated cross-platform CI**: GitHub Actions (`.github/workflows/verify.yml`) runs formatting, `go mod tidy -diff`, `go vet`, unit and headless `ui.Tester` tests, `-race`, `CGO_ENABLED=0 go test`, `tools/checkdocs`, and `go tool mygo vet .` on `ubuntu-latest`, `windows-latest`, and `macos-latest`.
- **Headless UI and contrast verification**: Offscreen `ui.Tester` suites exercise multi-script text rendering (`Settings`, `设置`, `設定`, `環境設定`), light/dark WCAG `4.5:1` contrast across platforms and brand accents, bounded column centering across multi-step resizes, modal `Escape` and backdrop draft preservation, window clock timer teardown, scroll restoration, tray click timing, and predictive back gesture cancellation/pop guards.
- **Host-specific tool and hardware boundaries**:
  - Go's `-race` detector requires a supported CGO target; when developing locally on `windows/arm64` (where `go test -race` is not supported natively by the Go toolchain), run `-race` under WSL Linux or rely on the multi-OS CI matrix.
  - Pure-Go and `CGO_ENABLED=0` tests exercise `mobile` and `mobile/androidstyle` palette/posture logic on every OS via `display_other.go`, whereas compiling the Kotlin implementation in `mobile/androidstyle/kotlin` requires the Android SDK/JDK toolchain (`go tool mygo native check` or an Android host build).
  - Cross-compilation and headless `ui.Tester` runs verify layout math, reactive hygiene, and contrast, but do not substitute for visual inspection of OS compositor vibrancy (Windows Mica, macOS Sidebar vibrancy), native Snap Layouts hover menus, AppKit `NSPopover` dismissal ordering, or physical foldable hinge transitions when modifying native integration code.
