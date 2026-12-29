# User Guide

This guide walks application developers through integrating `github.com/YuanZhe-99/MyGo-UI` into a cross-platform desktop and mobile Go application built with [MyGo](https://github.com/egoist/mygo).

## 1. Installation and Host Ownership Model

Install `MyGo-UI` in a Go `1.27.5+` module:

```bash
go get github.com/YuanZhe-99/MyGo-UI@v0.3.1
```

`MyGo-UI` separates reusable native chrome, layout geometry, accessible theming, and interaction state machines from your application's domain logic:

| Concern | Owned By | Notes |
|---|---|---|
| Localized copy, tooltips, and ARB catalogs | Host application | Pass translated strings and accessibility labels into components; `MyGo-UI` embeds no user-facing text |
| Vector glyphs, custom tray artwork, and OS marks | Host application | Pass `*ui.SVG` icons or PNG bytes into caption buttons, rows, navigation tabs, tours, and tray renderers |
| Domain models, persistence, and background I/O | Host application | Mutate signals on the UI thread via `c.Post`, `Window.Update`, or `mygo.RunOnMain` |
| Window chrome, contrast correction, modal focus, Snap targets, and timers | `MyGo-UI` | Each mounted window or flyout owns its signals and cleans up timers, Snap registrations, and subscriptions on unmount |

Views in MyGo run **once** when mounted. Pass signal getters (`sig.Get`), memos, or reactive closures to `MyGo-UI` builders rather than recreating element trees on state updates.

## 2. Building a Desktop Shell (`chrome`)

### Window Options and Full-Screen Geometry

Wrap `mygo.WindowOptions` with `chrome.WindowOptions` before opening a desktop window. It enables `mygo.TitleBarHiddenInset`, hides native caption buttons on Windows and Linux (`chrome.OwnWindowButtons == true`) where the application draws custom controls, and selects the platform backdrop via `chrome.WindowMaterial` (`VibrancyMica` on Windows, `VibrancySidebar` on macOS, `VibrancyNone` on Linux):

```go
fullscreen := ui.NewSignal(false)
opts := chrome.WindowOptions(mygo.WindowOptions{
	Title:  "Workspace",
	Width:  1120,
	Height: 740,
})
// When a *mygo.Window handle `win` is created, track full-screen transitions:
chrome.WatchFullScreen(win, func(on bool) {
	win.Update(func() { fullscreen.Set(on) })
})
```

Inside your window view, use `chrome.TitleBarMetrics`, `chrome.PaneTop`, and `chrome.PaneCorner` to align custom headers with macOS traffic lights (`tb.Bottom`) and square off pane corners (`14` pt on macOS, `4` pt on Windows/Linux, `0` pt in full screen):

```go
c := ui.Current()
paneTop := func() float32 {
	return chrome.PaneTop(c.TitleBar().Get(), 12, 36)
}
corner := func() float32 {
	return chrome.PaneCorner(runtime.GOOS, fullscreen.Get())
}
```

### Switching Layouts and Cycling Appearance Modes

`chrome.DesktopShell` switches reactively between `chrome.Sidebar`, `chrome.Rail`, and `chrome.TopTabs`. Remounting occurs only when `Layout()` changes; item updates inside `chrome.Navigation` run through keyed `ui.For` bindings. Pair `chrome.Navigation` with `chrome.AppearanceButton`, supplying translated names and glyphs in `[system, light, dark]` order so clicking cycles `"system"` → `"light"` → `"dark"` → `"system"`:

```go
type NavEntry struct {
	ID    string
	Title string
}

appearanceButton := func() {
	chrome.AppearanceButton("appearance", chrome.Appearance{
		Current: appearanceMode.Get, // "system", "light", or "dark"
		Apply:   appearanceMode.Set,
		Names:   [3]string{"System appearance", "Light appearance", "Dark appearance"},
		Icons:   [3]*ui.SVG{iconSystem, iconLight, iconDark},
	})
}

chrome.DesktopShell(chrome.Shell{
	Layout:   layoutMode.Get, // chrome.Sidebar, chrome.Rail, or chrome.TopTabs
	Margin:   12,
	PaneTop:  paneTop,
	PaneLeft: func() float32 { return 0 },
	Sidebar: func() {
		ui.Column().Style(s.Width(240), s.Height(s.Fill), s.Padding(12)).Children(func() {
			chrome.Navigation("nav", items.Get,
				func(it NavEntry) string { return it.ID },
				func(it NavEntry) { ui.Text(it.Title) },
				searchButton, appearanceButton, settingsButton, statusFooter,
			)
		})
	},
	Rail:    compactRailView,
	TopTabs: topTabBarView,
	Page:    activePageView,
})
```

### Custom Caption Controls, Early Window Ownership, and Modal Snap Layers

On Windows and Linux (`chrome.OwnWindowButtons`), mount `chrome.WindowButtons` at the trailing end of your header bar—it automatically marks the maximize/restore button with `.MaximizeButton()` so native Windows 11 Snap Layouts hover menus work out of the box.

Assign the host's `*mygo.Window` handle before reading window visibility where possible, because the platform may draw the first frame during that read. If `win` is `nil` at mount, `WindowButtons` safely resolves the mounting view's owning window via `mygo.CurrentWindow()` rather than consulting global window focus.

When a modal layer covers the window, keep caption buttons reachable above the backdrop:
- Use `chrome.PanelButtons` inside an already-mounted modal layer such as `forms.Preferences` (`Panel.Caption`), keeping the underlying header buttons invisible in place (`s.Invisible(true)`) so header layout does not shift.
- Use `chrome.ScrimWindowButtons` at the window root for standalone dialogs (`forms.FormDialog`, `forms.SettingsSheet`, `forms.CommandPalette`) controlled by a `*ui.Signal[bool]`.

`chrome` maintains an ordered per-window stack of live base and overlay caption buttons, automatically restoring the Windows 11 Snap Layouts hit region to the frontmost active button when nested modals close or when an underlying header rebuilds:

```go
drawButtons := func(key string, onScrim bool) {
	chrome.WindowButtons(key, win, onScrim,
		chrome.Caption[string]{Minimize: "Minimize", Maximize: "Maximize", Restore: "Restore", Close: "Close"},
		chrome.Caption[*ui.SVG]{Minimize: iconMin, Maximize: iconMax, Restore: iconRestore, Close: iconClose},
	)
}

// In the main window header:
drawButtons("win-cap", false)

// At the root of the window for a standalone modal `dialogOpen` signal:
chrome.ScrimWindowButtons("scrim-cap", dialogOpen, func() (float32, float32) {
	return 10, 12 // top, right offset in points
}, drawButtons)
```

## 3. Applying Accessible Desktop and Material 3 Themes (`theme`, `mobile/androidstyle`)

### Desktop Palettes

`theme.Desktop` produces an OS-tuned `theme.Palette` for light and dark appearances and guarantees at least `4.5:1` WCAG contrast for every text ink (`Text`, `Muted`, `AccentText`, `Success`, `Warning`, `Danger`) across the window base, the content pane, and `12%`-alpha tinted badges—while keeping decorative dot tokens (`SuccessDot`, `WarningDot`, `DangerDot`) and button fills (`Accent` / `OnAccent`) vivid:

```go
brand := theme.AccentSpec{
	Light: s.Hex("#2563EB"),
	Dark:  s.Hex("#60A5FA"),
}
c := ui.Current()
c.SetThemes(
	theme.Desktop(runtime.GOOS, false, brand).Theme(false),
	theme.Desktop(runtime.GOOS, true, brand).Theme(true),
)
```

### Android Material 3 Dynamic Color

On mobile views, pair `mobile.ObserveDisplay` with `theme.StaticMaterial` and `theme.AdaptiveMaterial`. Under the hood on Android 12+ (API 31+), `mobile/androidstyle` (`androidstyle.NewDisplay`) extracts the four public `android.R.color.system_*` tonal families without requesting wallpaper permissions; on Android 10–11, desktop previews, or devices with incomplete or low-contrast OEM surface ladders, `MaterialPalette.Resolve` repairs missing container foregrounds or falls back to the static neutral surface family as a unit:

```go
posture := ui.NewSignal(mobile.Posture{})
sysPalette := mobile.ObserveDisplay(posture)

light := sysPalette.Resolve(theme.StaticMaterial(false))
dark := sysPalette.Resolve(theme.StaticMaterial(true))
mc := theme.AdaptiveMaterial(light, dark)
```

## 4. Designing Preferences, Forms, and Overlays (`forms`)

### Protected Desktop Preferences Modal

Mount `forms.Preferences` inside `ui.Show` for full multi-page application preferences. `forms.Panel` supplies the localized title, close action, optional `chrome.PanelButtons` caption slot, optional search field, directory builder (`forms.NavGroup` and `forms.NavItem`), and active page view:

- Only the `48` pt empty top strip drags the window; clicking the surrounding backdrop absorbs pointer events without discarding edits, and focus is trapped inside the modal and restored to the opener on close.
- In compact windows (`width < 760` pt), `Preferences` switches the sidebar into a dedicated directory page toggled by the header button (`MenuIcon` + `Title`). Invoke `done()` inside each `NavItem` click handler to return to the selected page. Pressing `Escape` (after active inputs and popup menus handle their own keys) exits the compact directory first or dismisses preferences.
- `forms.IconButton` provides a matching `28×28` pt labeled toolbar icon control with hover and active states.

```go
ui.Show(prefsOpen, func() {
	forms.Preferences(forms.Panel{
		Title:      "Preferences",
		CloseLabel: "Close preferences",
		CloseIcon:  iconClose,
		MenuIcon:   iconMenu,
		Dismiss:    func() { prefsOpen.Set(false) },
		Caption: func() {
			chrome.PanelButtons("prefs-cap", func() (float32, float32) { return 10, 12 }, drawButtons)
		},
		Search: searchBoxView,
		Navigation: func(done func()) {
			forms.NavGroup("Workspace")
			forms.NavItem("nav-general", "General", iconGeneral,
				func() bool { return activeTab.Get() == "general" },
				func() { activeTab.Set("general"); done() },
			)
		},
		Page: activePreferencesPage,
	})
})
```

### Bounded Columns, Responsive Rows, Aligned Fields, and Adaptive Selectors

Use `forms.PageColumn` for standard settings pages (`720` pt default max width inside a `ScrollView` with `4, 24, 24, 24` pt padding), or place `forms.CenteredColumn` inside your own `ScrollView` when a page needs a custom width limit (such as `880` pt) while owning its scroll state. Add `forms.PageHeading` at the top of a page for consistent title and subtitle hierarchy.

Inside a column, `forms.Rows` builds grouped settings sections (`Dividers: true` delegates separators to layout rules so siblings toggled via `ui.Show` never leave double or dangling lines):

- **`Rows.Field` with `forms.Choices` or `forms.LanguageSelect`**: Aligns adjacent selection controls into a `224–216` pt trailing column and stacks full-width beneath the label in narrow panes without remounting the editable control. `Choices` renders equal-width segmented buttons when up to three localized labels fit, switching automatically to a labeled `ui.Select` dropdown menu when more than three options are given or measured labels overflow. `LanguageSelect` pairs a separate `""` system option with locale tags formatted in their native autonyms (`i18n.Autonym`).
- **`Rows.Row`, `Rows.RowIn`, `Rows.Content`, and `Rows.Block`**: Keep switches and compound action bars in `Row` or `Content`. `Rows.Content` wraps by the row's own width while guaranteeing a `180` pt minimum readable width for titles and descriptions so wide trailing controls wrap cleanly onto a trailing-aligned second line.

```go
forms.PageColumn("prefs", 0, func() {
	forms.PageHeading("General", "Configure workspace language, layout density, and drafts.")
	rows := &forms.Rows{Dividers: true}
	rows.Section("general", "General", nil, func(r *forms.Rows) {
		r.Field("lang", iconGlobe, "Language", "Choose the interface display language.", func() {
			forms.LanguageSelect("lang-select", "Language", "Follow system",
				[]string{"en", "zh-Hans", "ja"}, localeTag.Get, localeTag.Set)
		})
		r.Field("density", nil, "Row density", "Adjust control spacing across lists.", func() {
			forms.Choices("density-choice", "Row density", densityIndex,
				[]string{"Compact", "Default", "Comfortable"}, func(int) {})
		})
		r.Row("autosave", iconSave, "Save drafts automatically", "Keep unsaved edits when switching tabs.", func() {
			ui.Switch(autoSave, "Save drafts automatically")
		})
		r.Content("profile", "Active profile", forms.Tile(iconUser), func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text("Active profile").Style(s.FontWeight(500))
				forms.Info("profile-help", "Profiles isolate workspace preferences.", iconInfo)
				forms.ScopeTag("Local", "Stored only on this device", s.Palette.Accent)
			})
		}, func() {
			forms.FixedText([]string{"Connected", "Disconnected"}, statusText.Get, forms.Slot{End: true})
		})
		r.Block("profile-notes", func() {
			ui.TextInput(notesDraft)
		})
	})
})
```

For multi-option run-mode pickers with per-option help triggers and an optional trailing notice strip, call `forms.RunModeSection` with `[]forms.ModeChoice[T]`.

### Live Settings Search and Row Highlighting

Combine `forms.Search` (requiring every query word to match and prioritizing title matches ahead of keyword-only matches) with `forms.BindFocus` (scrolling the matching row into view and applying a cancellable `2` s accent highlight):

```go
selectedKey := ui.NewSignal("")
rows := &forms.Rows{
	Focus: func(el ui.Element, title string, tint bool) {
		forms.BindFocus(el, selectedKey, func(target string) bool {
			return target != "" && target == title
		}, tint)
	},
}

hits := forms.Search(catalogEntries, query.Get(), func(e Entry) (string, string) {
	return e.Title, e.Keywords
})
```

### Dialogs, Sheets, Command Palette, Debounced Inputs, and Toasts

- **`forms.FormDialog(open, onClose, fn)`**: Modal dialog for editors with unsaved state. Clicking the backdrop does **not** close the dialog or discard drafts; pressing `Escape` invokes `onClose` so the host can close or prompt.
- **`forms.SettingsSheet(open, onClose, fn)`**: Modal sheet for self-applying quick options where backdrop clicks and `Escape` both dismiss and notify `onClose`.
- **`forms.CommandPalette(open, enabled, body)`**: Binds `Cmd+K` / `Ctrl+K` globally (gated by `enabled`) and toggles closed when pressed again inside the modal.
- **`forms.TextSlot(text, 250*time.Millisecond, apply)`**: Debounces rapid edits on `text` and cancels any pending timer automatically if the field unmounts.
- **`forms.ToastManager(current, remaining, clear, render)`**: Mounts a top-level overlay for the active notification value and cancels superseded timers cleanly on replacement or unmount.

## 5. Building Adaptive Mobile and Foldable Layouts (`mobile`, `mobile/androidstyle`)

### Posture-Aware Split Views, Floating Island, and Side Rails

Combine window dimensions with `mobile.Posture` (updated on the UI thread by `mobile.ObserveDisplay` via `mobile/androidstyle` Jetpack Window hinge tracking) to switch between compact phone layouts and dual-pane tablet or half-open foldable layouts:

```go
size := ui.Current().Size().Get()
wide := mobile.CanSplit(size.Width, size.Height, posture.Get())
showRail, rightEdge := navPlacement.Get().Rail(wide, rightHanded.Get())
bottomClearance := mobile.NavInset(showRail, safeInsets.Bottom)
```

When `!showRail` and `!mobile.KeyboardVisible(safeInsets.Bottom)`, mount `mobile.FloatingIsland` for primary destinations (each `mobile.Destination` accepts a localized `Label`, an `*ui.SVG` `Icon`, and an optional reactive `Badge` builder). Use `mobile.TopBar`, `mobile.Button` (`mobile.Filled`, `mobile.Tonal`, `mobile.Text`), `mobile.IconButton`, `mobile.M3Morph`, `mobile.SheetHost`, and `mobile.ActionSheetHost` for Material 3 controls and native sheets with press-radius morphing and ink ripples.

### Predictive Back Stack Synchronization

`mobile.BackRouter` lists dismissal handlers from frontmost overlay to root navigation stack. Calling `FollowStack` mirrors your host's ordered screen slice (`[]string`, such as `[]string{"/", "/items", "/items/42"}`) into a window-local `*ui.Router` with interactive predictive back previews:

```go
paths := ui.NewSignalFunc([]string{"/"}, slices.Equal[[]string])
sheetOpen := ui.NewSignal(false)

router := mobile.BackRouter{
	func() bool {
		if !sheetOpen.Peek() {
			return false
		}
		sheetOpen.Set(false)
		return true
	},
	func() bool {
		cur := paths.Peek()
		if len(cur) < 2 {
			return false
		}
		paths.Set(cur[:len(cur)-1])
		return true
	},
}

router.FollowStack(paths.Get, sheetOpen.Get, func(route *ui.Route) {
	renderRoute(route.Path())
})
```

Do **not** call `router.Bind()` or register unconditional `KeyBack`/`KeyEscape` shortcuts alongside `FollowStack`; `FollowStack` manages pop guards and overlay precedence through the router directly. Use `router.Bind()` only in views that do not mount `FollowStack` or `PredictiveStack`.

## 6. Window-Scoped Reactive State and Multi-Surface Task Lifetimes (`reactive`)

- **`reactive.SyncedSignal(read)`**: Creates a writable `*ui.Signal[T]` initialized with `ui.Untrack(read)` and kept in sync via `ui.Watch` whenever the upstream model changes—ideal for binding `ui.TextInput` or `ui.Select` to shared model fields without causing the enclosing component to re-execute.
- **`reactive.ScrollRegistry`**: Keep one `reactive.ScrollRegistry{}` per window and wrap scrollable pages with `scrolls.Track(ui.ScrollView(), pageKey)` so each tab or detail record restores its exact scroll offset across unmounts.
- **`reactive.Demand`**: Shares a single background producer or live-refresh lifetime across multiple UI surfaces (such as a main window, a preferences modal, and a tray flyout). Call `Attach` on the UI thread with the application's base `context.Context`: the first visible surface creates a cancellable child context and invokes `OnChange(ctx, true)`, and hiding, minimizing, or unmounting the final visible surface cancels that context and invokes `OnChange(cancelledCtx, false)`:

```go
demand := &reactive.Demand{
	OnChange: func(ctx context.Context, active bool) {
		if active {
			go pollLiveStatus(ctx) // exits cleanly when ctx is cancelled
		}
	},
}

// Inside each mounted window or flyout view on the UI thread:
setVisible, release := demand.Attach(appCtx, true)
ui.OnCleanup(release)
// Call setVisible(false) when hidden/minimized and setVisible(true) when shown/restored.
```

- **`reactive.VisibilityGate`**: Call `gate.SetVisible(visible, redraw)` on window or Android `Activity` foreground transitions and `gate.Invalidate(redraw)` on background events so repeated invalidations while hidden coalesce into at most one redraw upon resume.

## 7. Interactive First-Run Tours (`tour`)

`tour.TourShell` separates static chrome (artwork column, step dots, optional `DragWindow: true` title-bar drag spacer, live language selector, optional trailing `Actions`, footer buttons, and optional `Overlay`) from the scrollable `Step` body so switching steps or languages never remounts the shell:

```go
c := ui.Current()
comp := tour.ComputerModel(runtime.GOOS, osMarkSVG)
layer := tour.LayerModel(s.Hex("#3B82F6"))

tour.TourShell(tour.Shell{
	TopHeight:    52,
	FooterHeight: 64,
	Padding:      28,
	DragWindow:   true,
	Art: func() {
		ui.Box().Style(s.Width(280), s.Height(s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
			phase := tour.Phase(p, c.Now(), 3*time.Second, false)
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			comp.Draw(p, cx, cy)
			layer.DrawAlpha(p, cx, cy-24-phase*4, 0.9)
		})
	},
	Dots:     stepDotsView,
	Language: languagePickerView,
	Step:     currentStepView,
	Footer:   backNextButtonsView,
})
```

`tour.Phase` automatically returns `0` (the resting pose) when the operating system requests reduced motion (`p.ReduceMotion()`), and `BoxModel.Indicator()` returns the projected status-LED offset relative to the computer model's top center.

## 8. System Tray Icons, Click Routing, and Flyouts (`tray`)

### Disambiguating Single, Double, and Secondary Clicks

Wire `tray.NewClickRouter` (or `tray.NewScheduledRouter` when routing timers through a specific window event queue) to your system tray icon callbacks on the main thread:

- **Single primary click (`router.Click()`)**: Opens the quick panel after `tray.DoubleClickWindow` (`250 ms`), or closes it immediately if already open.
- **Double primary click** (within `250 ms`, including after macOS `NSPopover` closes early and triggers `router.PanelClosed()`): Cancels any pending panel timer and focuses the main window with zero panel flash.
- **Secondary click (`router.RightClick()`)**: Cancels pending timers and closes an open quick panel before the OS context menu appears.

### Rendering Multi-State Tray Icons and Custom Uploads

Normalize user-uploaded PNG, JPEG, or GIF files once with `tray.NormalizeCustomIcon(rawBytes)` (validating `<= 10 MiB` and `<= 8192×8192` dimensions before pixel allocation, then resampling with premultiplied alpha into a `64×64` transparent PNG). Render state icons with `tray.RenderIcons`:

```go
set := tray.RenderIcons(baseGlyphPNG, tray.TrayIconMonochrome, customPNG, false, barIsDark)
// set.Template indicates template mode; set.Icons[tray.Off], set.Icons[tray.On], set.Icons[tray.Warn] hold PNG bytes.
```

### Isolated Flyout Subscriptions and Dock Visibility

Keep a `tray.FlyoutHost[FlyoutSignals]` in your application controller. Inside the flyout window view, call `signals := flyoutHost.Mount(newFlyoutSignals)` and style the root container with `tray.TrayPanelSurface` (or `tray.PanelChrome`). Background snapshots posted to the UI thread call `flyoutHost.Update(func(m *FlyoutSignals) { ... })`, updating all active mounts while ensuring unmounted panels detach cleanly. On macOS, call `tray.SetDockVisible(showInDock)` on the main thread to show or hide the Dock icon.

## 9. Writing Headless UI and Accessibility Tests (`uitest`, `theme`)

Use `uitest` and `theme` in standard `go test` suites (including with `CGO_ENABLED=0`) without opening native OS windows:

```go
func TestSettingsView(t *testing.T) {
	for _, dark := range []bool{false, true} {
		p := theme.Desktop("windows", dark, theme.AccentSpec{Light: s.Hex("#2563EB"), Dark: s.Hex("#60A5FA")})
		theme.AssertPaletteContrast(t, p)

		img := uitest.Render(t, func() {
			forms.PageColumn("settings", 0, func() { ui.Text("General") })
		}, 800, 600, dark)
		if img.Bounds().Empty() {
			t.Fatal("rendered empty frame")
		}
	}
}
```

- `uitest.Render` executes two layout/paint frames in light or dark mode and runs `uitest.AssertReactive`, failing immediately if any signal was read outside a reactive scope (`Untracked`), any `Watch`/`Effect` registered zero dependencies (`StaticEffects`), or any render callback mutated an owned signal (`OwnedWrites`).
- `uitest.AssertAllSettingsHitsShow` mounts every search hit's target page in an isolated `ui.Tester`, verifies reactive hygiene and visible destination text, and closes the tester to verify clean subscription teardown.
