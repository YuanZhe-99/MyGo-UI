# Development

This document covers local prerequisites, the standalone verification gate, Android native module checks, joint multi-module development, and UI testing conventions for `github.com/YuanZhe-99/MyGo-UI`.

## Prerequisites

- **Go 1.27.5 or newer**: Matches the `go` directive in `go.mod`. The `mygo` CLI is pinned via `tool github.com/egoist/mygo/cmd/mygo` in `go.mod` and runs automatically through `go tool mygo`.
- **CGO toolchain for `-race`**: Required only for `go test -race ./...` on platforms supported by Go's race detector (Linux `amd64`/`arm64`, macOS `amd64`/`arm64`, Windows `amd64`). On hosts without native race detector support (such as `windows/arm64`), run `go test -race ./...` inside WSL Linux or verify via GitHub Actions CI.
- **Android SDK & JDK (optional)**: Required only when compiling the Kotlin library under `mobile/androidstyle/kotlin` (`go tool mygo native check` or building an Android host APK). All Go unit and headless UI tests run without Android tooling.

## Verification Gate

Run the full standalone gate from the repository root with `GOWORK=off`:

```sh
gofmt -l .
go mod tidy -diff
go vet ./...
go test ./...
go test -race ./...
CGO_ENABLED=0 go test ./...
go run ./tools/checkdocs
go tool mygo vet .
```

What each step enforces:

| Command | Purpose |
|---|---|
| `gofmt -l .` | Ensures all Go files match standard formatting (must print nothing) |
| `go mod tidy -diff` | Confirms `go.mod` and `go.sum` are clean and self-contained with `GOWORK=off` |
| `go vet ./...` | Runs standard Go static analysis across all packages |
| `go test ./...` | Runs all unit tests, headless `ui.Tester` suites, WCAG contrast checks, and `guard/TestNoDomainLeak` |
| `go test -race ./...` | Checks concurrent access safety (for example `tray.FlyoutHost` snapshot locking) |
| `CGO_ENABLED=0 go test ./...` | Confirms pure-Go portability across every package and non-Android stub |
| `go run ./tools/checkdocs` | Verifies file-for-file structural parity between `doc/en-us/` and `doc/zh-cn/` |
| `go tool mygo vet .` | Detects MyGo reactive mistakes such as untracked signal reads or elements built outside view scopes |

Host applications with ARB localization catalogs additionally run `go tool mygo i18n check -generated` inside their own repositories.

## Native Module Checks (`mobile/androidstyle`)

`mobile/androidstyle` is a MyGo native module (`//mygo:native`):

- `mobile/androidstyle/androidstyle.go` defines the Go contract (`Display` and `Tones`).
- `mobile/androidstyle/kotlin/src/main/kotlin/.../Androidstyle.kt` implements `makeDisplay()` against Android 12+ color resources and Jetpack Window `1.4.0`.
- `androidstyle_native.go` and `Androidstyle.mygo.kt` are **generated files** — never edit them by hand.

When modifying `androidstyle.go` or `Androidstyle.kt` on a machine with the Android toolchain configured, validate code generation and Kotlin compilation from `mobile/androidstyle`:

```sh
cd mobile/androidstyle
go tool mygo native check
```

See `mobile/androidstyle/AGENTS.md` for full native module conventions.

## Joint Workspace Development

When developing a change alongside a downstream MyGo host application:

1. Use sibling repository checkouts with an untracked `go.work` file outside `MyGo-UI`.
2. Never commit a `replace` directive in `go.mod` and never edit files inside `GOMODCACHE`.
3. Implement and test the shared UI primitive in `MyGo-UI` first, confirming `go test ./guard/...` passes with zero downstream domain terms.
4. Before committing, re-run the full [Verification Gate](#verification-gate) with `GOWORK=off` so `go.mod` and `go.sum` are verified completely standalone.

## UI and Contrast Testing Guidelines

- **Deterministic virtual clock**: Use `ui.NewTester` (or `uitest.Render`) and advance timers with `tt.Advance(d)` rather than `time.Sleep`. `ui.Tester` starts at a fixed timestamp and steps `16 ms` per frame.
- **Reactive hygiene**: Call `uitest.AssertReactive(t, tt)` after mounting and interacting with components to ensure `tt.Untracked()`, `tt.StaticEffects()`, and `tt.OwnedWrites()` are all empty.
- **Single-mount resize stability**: When testing responsive layouts (such as `forms.CenteredColumn` or `forms.Rows` wrapping controls when row width narrows), resize a single `ui.Tester` across multiple widths and verify that child content mounts once rather than remounting on resize.
- **Contrast regression coverage**: Verify any theme or surface modification against `theme.AssertPaletteContrast` across `windows`, `darwin`, and `linux` in both light and dark modes, and test partial or extreme Android system palettes through `MaterialPalette.Resolve`.
