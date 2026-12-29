# Development

This document covers local prerequisites, iterative and full standalone verification gates, `mobile/androidstyle` native module checks, joint multi-module workspace development, UI testing conventions, and CI/release verification pipelines for `github.com/YuanZhe-99/MyGo-UI`.

## Prerequisites

- **Go 1.27.5 or newer**: Matches the `go` directive in `go.mod`. The `mygo` CLI is pinned via `tool github.com/egoist/mygo/cmd/mygo` in `go.mod` and runs automatically through `go tool mygo`.
- **CGO toolchain for `-race`**: Required only for `go test -race ./...` on platforms supported by Go's race detector (Linux `amd64`/`arm64`, macOS `amd64`/`arm64`, Windows `amd64`). On hosts without native race detector support (such as `windows/arm64`), run `go test -race ./...` inside WSL Linux or verify via GitHub Actions CI.
- **Android SDK & JDK (optional)**: Required locally only when validating Kotlin compilation under `mobile/androidstyle/kotlin` (`go tool mygo native check ./mobile/androidstyle` or building an Android host APK). All Go unit and headless UI tests run everywhere without Android tooling.
- **Python 3.11+ (optional)**: Used to run the offline CI and release delivery contract tests under `.github/scripts/`.

## Verification Gate

During iterative development, start with targeted, cacheable package checks covering your edit (for example `go test ./forms ./guard/...`). Keep Go build and test caches warm by default, reserve `-count=1` strictly for targeted reruns rather than routine whole-tree sweeps, and write any temporary test or render files inside `t.TempDir()`.

Before completing a change or cutting a release, run the full standalone gate from the repository root with `GOWORK=off`:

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
| `go test -race ./...` | Checks concurrent access safety (such as `tray.FlyoutHost` snapshot locking) |
| `CGO_ENABLED=0 go test ./...` | Confirms pure-Go portability across every package and non-Android stub |
| `go run ./tools/checkdocs` | Verifies file-for-file structural parity between `doc/en-us/` and `doc/zh-cn/` |
| `go tool mygo vet .` | Detects MyGo reactive mistakes such as untracked signal reads or elements built outside view scopes |

When editing `.github/workflows/*` or `.github/scripts/*`, also run the offline pipeline and verifier contract suite:

```sh
python3 -B -m unittest discover -s .github/scripts -p 'test_*.py'
```

Host applications with ARB localization catalogs additionally run `go tool mygo i18n check -generated` inside their own repositories.

## Native Module Checks (`mobile/androidstyle`)

`mobile/androidstyle` is a MyGo native module (`//mygo:native`):

- `mobile/androidstyle/androidstyle.go` defines the Go contract (`Display` and `Tones`).
- `mobile/androidstyle/kotlin/src/main/kotlin/.../Androidstyle.kt` implements `makeDisplay()` against Android 12+ color resources and Jetpack Window `1.5.1` (`mobile/androidstyle/kotlin/build.gradle.kts`).
- `androidstyle_native.go` and `Androidstyle.mygo.kt` are **generated files** — never edit them by hand.

When modifying `androidstyle.go`, `Androidstyle.kt`, or `kotlin/build.gradle.kts` on a machine with JDK and Android SDK configured, validate binding generation and Kotlin compilation from the repository root:

```sh
go tool mygo native check ./mobile/androidstyle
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
- **Single-mount resize stability**: When testing responsive layouts (`forms.CenteredColumn`, `forms.Rows.Content`, `forms.Rows.Field`, `forms.Choices`, or `forms.Preferences`), resize a single `ui.Tester` across multiple widths and verify that stateful child controls mount once rather than remounting on resize.
- **Contrast regression coverage**: Verify any theme or surface modification against `theme.AssertPaletteContrast` across `windows`, `darwin`, and `linux` in both light and dark modes, and test partial or extreme Android system palettes through `MaterialPalette.Resolve`.

## CI and Release Verification

Dependabot (`.github/dependabot.yml`) checks GitHub Actions (minor and patch updates) and Go module dependencies weekly. When reviewing a `github.com/egoist/mygo` upgrade, preview potential API migrations with `go tool mygo migrate-ui .` and verify affected UI and native bridge behavior before merging.

### Module CI and Change Classification (`ci.yml`)

`.github/workflows/ci.yml` runs on pushes to `main`, pull requests, `workflow_dispatch`, and `workflow_call` with `GOWORK=off`:

- **`Changes` job**: Classifies modified paths (`.github/scripts/ci.py changes`), executes offline delivery and release-selection unit tests (`python3 -B -m unittest discover -s .github/scripts -p 'test_*.py'`), and lints `.github/workflows/*.yml` with a SHA-256-verified `actionlint` binary. Commits touching only `README.md` or `doc/**.md` (excluding `version-history.md`) run `go run ./tools/checkdocs` directly without spinning up platform runners; unknown diff bases, `version-history.md` edits, tag builds, and manual dispatches always run the full code matrix.
- **`Test` matrix (`ubuntu-latest`, `windows-latest`, `macos-latest`)**: Checks `gofmt -l .`, `go mod tidy -diff`, `go mod verify`, `go vet ./...`, JSON-summarized `go test ./...` (failing empty suites), `go test -race ./...`, `CGO_ENABLED=0 go test ./...`, `go run ./tools/checkdocs`, and `go tool mygo vet .`. On Linux runners, CI also runs `go tool mygo native check ./mobile/androidstyle` to verify the Android native bridge.
- **`Result` gate**: Confirms every expected job succeeded (`ci.py result`) and records `Full verification passed.` only when the complete code and native verification matrix ran and passed.

### Verified Source Releases (`release.yml`)

`MyGo-UI` publishes verified Go module source releases consumed via `go get github.com/YuanZhe-99/MyGo-UI@vX.Y.Z`:

- **Release sequence and preflight (`release.py preflight`)**: Always push the release commit to `main` first and allow the full `main` push CI run (`Full verification`) to complete before pushing an annotated `vX.Y.Z` tag. Preflight validates exact SemVer syntax, annotated tag identity and ancestry on `main`, a passing full `main` push CI run for that exact commit SHA (a pull-request or documentation-only CI run cannot certify publication), monotonically increasing stable version ordering, and matching `## vX.Y.Z` sections in both `doc/zh-cn/version-history.md` and `doc/en-us/version-history.md`.
- **Bilingual preview vs. non-destructive publication (`release.py preview` / `publish`)**: Manual dispatches of `Release` and pull requests touching delivery scripts invoke `ci.yml` (`Verify module`) and upload a `release-preview` Markdown artifact without signing keys or public changes. Only pushing an annotated `v*` tag triggers `publish`, which stages or resumes a commit-matched draft containing bilingual release notes and the versioned `go get` snippet, audits remote release metadata, and refuses to overwrite any existing public release or move `Latest` backwards.

### Runner Routing and Role Isolation

- **Hosted defaults and fallback**: GitHub-hosted runners are used by default, and all pull requests run exclusively on GitHub-hosted runners. On trusted `main` or tag runs, repository variables (`MYGO_MACOS_ARM64_RUNNER`, `MYGO_MACOS_X64_RUNNER`, `MYGO_LINUX_ARM64_RUNNER`, and `MYGO_MACOS_RELEASE_RUNNER`) may select `github` or `self-hosted`, using a read-only `MYGO_RUNNER_READ_TOKEN` to query idle capacity before dispatch. `MYGO_RUNNER_FALLBACK=github` (the default) falls back to the matching hosted runner when no idle self-hosted machine is available, whereas `stop` fails fast.
- **Single-role ephemeral workers**: Self-hosted workers must be isolated, ephemeral, and access-controlled prior to registration. Routing enforces strict role separation across labels—`mygo-native` for CI tests, `mygo-release` for release signing, and `mygo-apple-lab` for isolated Linux ARM64 lab checks—rejecting any machine labelled for multiple roles simultaneously.

### Native macOS Builds vs. Linux-Hosted Darwin Verification (`macos-under-linux.yml`)

`MyGo-UI` separates authoritative native macOS verification from SDK-free Linux-hosted Darwin binary checks:

- **What native macOS runners provide**: `macos-latest` in `ci.yml` compiles with Apple's native toolchain and frameworks, executes live macOS unit, race-detector, and `ui.Tester` suites, and serves as a mandatory release gate (alongside Apple code signing and `.app`/`.dmg` packaging in downstream host applications).
- **What Linux-hosted Darwin verification provides and its limits**: `.github/workflows/macos-under-linux.yml` runs on Linux (`hosted-arm64` on `ubuntu-24.04-arm`, `hosted-x64` on `ubuntu-24.04`, or `configured`). It cross-compiles all packages with `GOOS=darwin CGO_ENABLED=0` (`go build -mod=readonly ./...`) and links `./forms` test binaries (`go test -c -mod=readonly`) for both `arm64` and `amd64`, then validates Mach-O headers and target architectures (`arm64` and `x86_64`) via [`owngoal-dev/xcodebuild-linux-action-arm64`](https://github.com/owngoal-dev/xcodebuild-linux-action-arm64/releases). Hosted runs can be dispatched manually on `main` even when the lab variable is `off`; they use no Apple SDK, start no guest OS, access no signing keys, upload no release artifacts, and never replace native macOS CI gates.
- **Automatic stable verifier resolution (`.github/scripts/owngoal.py`)**: Each Linux run queries upstream GitHub releases and automatically selects the highest published stable `vX.Y.Z` release across patch, minor, and major versions—excluding drafts, pre-releases/previews, unpublished tags, and `toolchain-*` archives. It fetches that tag once with `fetch.fsckObjects=true`, records the resolved tag and commit SHA in the job summary, captures the SHA-256 digest of `scripts/run-xcodebuild-linux.sh`, and deletes temporary binaries and `.github/owngoal` during cleanup.
- **Optional isolated Linux ARM64 guest execution**: The `configured` target follows `MYGO_MACOS_UNDER_LINUX` (`off` by default; `manual` enables manual dispatch; `shadow` also runs alongside `main` pushes). Guest execution runs **only** on a separately authorized, disposable self-hosted Linux `aarch64` worker (`mygo-apple-lab`) with `MYGO_APPLE_LAB_APPROVED=true`. Operators must verify applicable Apple authorization before provisioning and discard the worker after the job: `MYGO_APPLE_LAB_DRIVER=adapter` (default) invokes `/opt/mygo-lab/bin/macos-under-linux --source --output --commit`, while `MYGO_APPLE_LAB_DRIVER=idroid` (`.github/scripts/idroid-smoke.sh`) verifies the launcher against its checkout SHA-256 digest, acquires `/opt/mygo-lab/guest/launch.lock`, boots the provisioned `/opt/mygo-lab/guest/root` and matching `ikernel`, and requires `TestPreferenceBoundary` to pass.
