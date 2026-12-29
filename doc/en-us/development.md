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
- `mobile/androidstyle/kotlin/src/main/kotlin/.../Androidstyle.kt` implements `makeDisplay()` against Android 12+ color resources and Jetpack Window `1.5.1`.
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

## CI and release verification

Dependabot checks GitHub Actions and Go modules weekly. For MyGo updates, preview the migration with `go tool mygo migrate-ui .` and test the affected UI behavior before merging.

`CI` runs on pull requests, pushes to `main` and manual dispatch. The `Result` job checks the expected jobs against the change classification. Ordinary documentation edits can omit platform jobs. An unknown base, a change to the version history or a manual check runs the full matrix. `GOWORK=off` isolates the module. CI runs `python3 -B -m unittest discover -s .github/scripts` and validates the workflow syntax with a checksum-pinned actionlint binary.

Run `Release` manually for a preview without production signing keys or publication. Pull requests that change delivery scripts also get a preview. Only a pushed annotated `vX.Y.Z` tag can publish. Push the commit first, let the full `main` CI pass, then push the tag. Preflight checks the exact commit, the version and both histories. Publication verifies the remote draft and the published files. A conflicting draft or a public release is never overwritten. The `release-preview` artifact contains the bilingual page.

The tag workflow calls `ci.yml` for the module matrix and creates a source release with a versioned `go get` command.

### Runner selection

Hosted runners are the default. `MYGO_MACOS_ARM64_RUNNER`, `MYGO_MACOS_X64_RUNNER` and `MYGO_LINUX_ARM64_RUNNER` select `github` or `self-hosted` for existing targets. `MYGO_MACOS_RELEASE_RUNNER` selects a separate signing Mac where applicable. Provide a read-only `MYGO_RUNNER_READ_TOKEN` for the repository runner inventory. Before dispatch, `MYGO_RUNNER_FALLBACK=github` chooses the matching hosted platform if no eligible runner is available. Set `stop` to fail instead. After dispatch, GitHub queues the selected job. Cancel and rerun it if the machine goes offline.

Use isolated ephemeral workers restricted to trusted workflows. Standard self-hosted labels must include OS, architecture and `mygo-native` for tests, `mygo-release` for signing or `mygo-apple-lab` for the isolated Linux ARM64 job. Labels alone cannot restrict access. Keep untrusted pull requests on hosted runners. Configure access controls before registering a worker.

Run **macOS under Linux** manually on `main` with `hosted-arm64` or `hosted-x64` for a single GitHub-hosted check, even when the lab is off. It builds Darwin ARM64 / x86_64 with `CGO_ENABLED=0`, links `./forms` and verifies the Mach-O architecture with the [owngoal verifier](https://github.com/owngoal-dev/xcodebuild-linux-action-arm64/releases). Each run selects the highest published stable `vX.Y.Z`, including new major versions. Drafts, previews and toolchain releases are excluded. The job records the tag and commit in its summary. These runs use no Apple SDK, guest, signing keys or release uploads.

`configured` follows `MYGO_MACOS_UNDER_LINUX`. The default `off` disables this route. `manual` enables manual runs and `shadow` also runs on pushes to `main`. Only a separately authorized, disposable Linux ARM64 worker with `MYGO_APPLE_LAB_APPROVED=true` may run a guest. The default `adapter` driver calls `/opt/mygo-lab/bin/macos-under-linux` with `--source`, `--output` and `--commit`. For `MYGO_APPLE_LAB_DRIVER=idroid`, provision an isolated guest at `/opt/mygo-lab/guest/root` and the matching `/opt/mygo-lab/guest/build-ikernel/ikernel`. The launcher comes from the same checkout as the verifier. The probe checks it against the digest captured at checkout, locks the guest and requires `TestPreferenceBoundary` to pass. The operator must verify applicable Apple authorization before provisioning. Discard the worker after the job. Native macOS checks and release signing stay separate.
