# AGENTS.md

Operating guide for agents working on **MyGo-UI** (`github.com/YuanZhe-99/MyGo-UI`). This file holds
**only** rules about how agents must work in this repository. Everything describing what the library
*is* or *does* belongs in `doc/en-us/` — see [Reading order and documentation navigation](#3-reading-order-and-documentation-navigation).

## 1. Project Positioning and Working Scope

`MyGo-UI` provides shared, domain-neutral desktop and adaptive mobile UI components built in Go with
MyGo (`chrome`, `forms`, `mobile`, `mobile/androidstyle`, `reactive`, `theme`, `tour`, `tray`, and
`uitest`), enforced by `guard` and `tools/checkdocs`.

Treat the user's message as the modification request: plan, implement, verify, and report.

## 2. Required Workflow

1. **Treat the user's message as the modification request.**
2. **Before any edit, run both pre-flight checks — every time, not only for releases:**
   - `git fetch` every configured remote (`origin` and `github`) and check whether the local branch
     is behind or diverged. Resolve any divergence before starting while preserving uncommitted
     working-tree changes.
   - Check the stable Go release and the latest upstream `github.com/egoist/mygo` tag
     (`GOWORK=off go list -m -u all`), as well as `androidx.window:window` when touching
     `mobile/androidstyle`. Follow [Upstream dependencies and workspace collaboration](#8-upstream-dependencies-and-workspace-collaboration)
     when updating dependencies.
   - Repeat both checks right before a release commit.
3. **Read in order** per [Reading order and documentation navigation](#3-reading-order-and-documentation-navigation),
   follow `.agents/skills/mygo-maintenance/SKILL.md` for all MyGo UI and native module changes, and
   read `mobile/androidstyle/AGENTS.md` before modifying the Android native module. Plan nontrivial
   multi-step work in `PLAN.md` and remove finished items immediately.
4. **Keep changes scoped.** Preserve unrelated work in the working tree.
5. **Write a failing regression test before fixing a bug.** Verify the narrow failing case first,
   then run the full verification gate.
6. **Update documentation in the same change set** per
   [Documentation authoring standards and long-term maintenance rules](#4-documentation-authoring-standards-and-long-term-maintenance-rules).
7. **Verify** per [Build, test, and verification gates](#10-build-test-and-verification-gates),
   including `go test ./guard/...` to confirm zero downstream domain leakage and
   `go run ./tools/checkdocs` for bilingual structural parity.
8. **Report briefly, in English and Chinese:** what changed, concrete verification evidence, any
   verification gaps that could not be run on the current host, the current module/Go/MyGo versions,
   and the configured remotes (masked per [Security, privacy, and sensitive information handling](#9-security-privacy-and-sensitive-information-handling)).
9. **Never release, tag, or push without explicit user confirmation.**

## 3. Reading Order and Documentation Navigation

### Reading order

When you need to understand code, read in this order and stop as soon as you have what you need:

1. **`doc/en-us/`** — start here, always: `README.md` for the documentation map and pinned upstream
   versions, `architecture.md` for window ownership and adaptive invariants, `functions/INDEX.md` to
   locate the owning package and entry declarations, and the relevant guide or topic page.
2. **Comments in the source** — the Function Explanation Layer on every exported and internal type,
   function, and method.
3. **The implementation** — verify actual behavior in source when docs and comments are insufficient
   or before changing behavior. Follow `.agents/skills/mygo-maintenance/SKILL.md` for MyGo signals,
   lifecycle, and threading, and read `mobile/androidstyle/AGENTS.md` before modifying
   `mobile/androidstyle`.

Where docs and code disagree on something you are changing, verify against the code and update the
docs in the same commit.

### Where to read what

| Question | Read |
|---|---|
| Active multi-step implementation plan (only while a plan is open) | `PLAN.md` |
| Documentation map and pinned upstream dependency versions | `doc/en-us/README.md` |
| Practical integration patterns across shells, preferences, forms, themes, mobile, reactive lifecycles, tour, tray, and UI tests | `doc/en-us/user-guide.md` |
| Package layering, window and input ownership, layered Snap restoration, adaptive controls, and cross-cutting invariants | `doc/en-us/architecture.md` |
| Package-by-package directory of responsibilities and primary declarations | `doc/en-us/functions/INDEX.md` |
| Per-platform native surfaces, OS mechanisms, verification coverage, and known limitations | `doc/en-us/platform-notes.md` |
| Build prerequisites, verification commands, native module checks, workspace workflow, and CI / release pipelines | `doc/en-us/development.md` |
| Direct dependencies, licenses, and Android distribution notice rules | `doc/en-us/third-party.md`, `THIRD_PARTY_NOTICES.md` |
| Structural mirror rules (`doc/en-us` → `doc/zh-cn`) and English–Chinese glossary | `doc/en-us/translation-guide.md` |
| Published module releases and historical Go / MyGo version checks | `doc/en-us/version-history.md` |
| MyGo signal, element identity, main-thread posting, and `ui.Tester` rules | `.agents/skills/mygo-maintenance/SKILL.md` |
| `//mygo:native` Kotlin/Go contract and code generation rules for `mobile/androidstyle` | `mobile/androidstyle/AGENTS.md` |

## 4. Documentation Authoring Standards and Long-Term Maintenance Rules

**Docs are a primary artifact. Update them in the same change set, and never let them drift.** Put
library and architecture explanations in `doc/`, never in `AGENTS.md`. Follow all twelve long-term
documentation maintenance rules at all times:

1. **Distinct document responsibilities:**
   - **Root `README.md`**: Public landing page for Go/MyGo evaluators and integrators — module
     positioning and design goals, supported platforms table, package map and grouped capabilities,
     `go get` installation and compatibility matrix, minimal compilable example, platform/thread
     boundaries, standalone verification commands, bilingual documentation links, and license
     notices. Never paste release notes, inline bilingual translations, or patch blurbs into
     `README.md`.
   - **`doc/*/user-guide.md`**: Task-oriented developer integration guide covering desktop shells,
     caption layers, themes, protected preferences and forms, adaptive mobile navigation, reactive
     lifetime helpers, first-run tours, system tray wiring, and headless UI testing with
     source-verified Go snippets.
   - **Topic and concept docs (`architecture.md`, `platform-notes.md`, `third-party.md`, `translation-guide.md`)**:
     Authoritative, timeless specifications of **current** design, platform mechanisms, license
     boundaries, and terminology.
   - **Developer and CI/release docs (`development.md`)**: Accurate prerequisites, standalone
     verification gate, native module checks, multi-module `go.work` workflow, UI testing rules,
     CI/release pipelines, and native macOS vs. Linux-hosted Darwin verification boundaries.
   - **`doc/*/version-history.md`**: Chronological record of published `vX.Y.Z` tags, behavioral
     changes, and checked Go / MyGo versions.
2. **Audience, tone, and strict domain neutrality (`guard`):** Write clear, concise, mature
   open-source prose for general users and external Go/MyGo developers — never maintainer progress
   reports, work summaries, debug diaries, QA transcripts, experiment logs, AI transcripts, or
   references to private workstations, phones, accounts, or infrastructure. `MyGo-UI` is strictly
   domain-neutral: never mention downstream host application names, product brand names, or
   domain-specific product vocabulary anywhere in source, tests, `README.md`, `AGENTS.md`, or
   `doc/`. `go test ./guard/...` (`TestNoDomainLeak`) must always pass.
3. **Platform neutrality and source-verified factual accuracy:** Windows, macOS, Linux, and Android
   are all first-class targets. Never call one OS the "primary development platform" or dismiss
   another as an "experimental backend". Present each platform's native mechanisms, automated vs.
   live device verification scope, SDK-free auxiliary checks, and real hardware/OS boundaries
   objectively, verifying every statement and code signature against actual source code.
4. **No patch accumulation, internal plan IDs, or inline changelogs:** Never prepend or append
   commit summaries, patch notes, or temporary addenda to the top or bottom of a file. Never narrate
   version history inside body or concept docs (avoid `"In v0.3.0..."`, `"Since v0.1.3..."`, or
   per-version sections outside `version-history.md`). Active multi-step plans live **only** in
   `PLAN.md` — never cite `PLAN.md` task or milestone IDs in `README.md` or `doc/`, remove finished
   items from `PLAN.md` immediately, move durable rules into `doc/`, and delete `PLAN.md` once the
   plan is complete.
5. **Single-package-per-row rule in `doc/*/functions/INDEX.md`:** Maintain strictly **one row per
   repository package** (`chrome`, `forms`, `guard`, `mobile`, `mobile/androidstyle`, `reactive`,
   `theme`, `tools/checkdocs`, `tour`, `tray`, `uitest`), naming the package's responsibility and
   source-verified exported declarations. Never add multi-package rows or PR/commit-scoped rows;
   merge new declarations into their owning package's row.
6. **Complete `doc/en-us/` ↔ `doc/zh-cn/` structural mirroring and terminology parity:** Every
   language directory under `doc/` (`en-us` and `zh-cn`) mirrors `doc/en-us/` file-for-file:
   identical relative paths, heading counts and heading level sequences (`#`, `##`, `###`),
   pipe-table row counts, and byte-identical fenced code blocks (` ``` `). `doc/en-us/` is
   authoritative; write `doc/zh-cn/` in natural, idiomatic Simplified Chinese prose aligned with
   shared MyGo-series terminology in `doc/*/translation-guide.md`, adding new recurring terms to its
   glossary in the same commit.
7. **Link, heading anchor, and doc-comment reference compatibility:** Verify all relative `.md`
   links and `#anchor` fragments across `README.md`, `AGENTS.md`, `doc/en-us/**`, `doc/zh-cn/**`,
   and Go doc comments. Ensure `doc/zh-cn/` links point to `doc/zh-cn/` files and matching Chinese
   heading anchors, and update all incoming references across all languages in the same commit when
   renaming headings or files.
8. **Mandatory same-commit documentation synchronization:** Any change that adds features, alters
   behavior, modifies exported types/functions/methods, adjusts layout metrics or theme contrast
   rules, changes platform support or native contracts, upgrades dependencies, or modifies
   build/CI/release workflows must update all affected docs and the owning `functions/INDEX.md` row
   in the **same commit**.
9. **Mandatory navigation index synchronization:** Whenever adding, merging, renaming, or
   reorganizing topic documents under `doc/`, update both `doc/*/README.md` and the
   [Where to read what](#where-to-read-what) table in `AGENTS.md` in the same commit.
10. **Full-section reading before editing:** Always read the target section of a document in full
    before editing so new facts are woven cleanly into existing prose and tables rather than tacked
    onto the beginning or end of a section.
11. **Mandatory documentation verification gates:** `go run ./tools/checkdocs`, relative link and
    `#anchor` validation, and `go test ./guard/...` are mandatory quality gates on every
    documentation edit. Never weaken, skip, or bypass `tools/checkdocs` or `guard`.
12. **No version bumps or releases for documentation-only commits:** Documentation-only commits
    never bump module versions, never add unreleased version headers to `version-history.md`, never
    create Git tags, and never trigger formal releases.

## 5. Code and Comment Conventions

**Function Explanation Layer.** Every exported and internal type, function, and method carries a Go
doc comment whose first sentence states its purpose in godoc style (`"DesktopShell lays out …"`).
Nontrivial declarations add concise structured lines where relevant:

- `Inputs:` important parameters, reactive contract, or nil/zero defaults
- `Returns:` what the caller receives
- `Side effects:` signal watches, timers, window listeners, or cleanup hooks
- `Notes:` thread affinity, edge cases, or invariants

Keep doc comments accurate in the same change as the code: they are the second layer of the reading
order, and stale comments cause wrong edits.

**Constants and generated bindings:**

- Use named layout and palette constants/tokens rather than scattered magic literals.
- Never hand-edit generated native bridge files (`mobile/androidstyle/androidstyle_native.go` or
  `Androidstyle.mygo.kt`); edit `androidstyle.go` / `Androidstyle.kt` and regenerate via MyGo native
  tooling per `mobile/androidstyle/AGENTS.md`.

## 6. Architecture Constraints and Critical Behavior Contract

Obtain explicit confirmation from the user before changing any of these library contracts:

- **Host ownership and domain neutrality.** Host applications supply all copy, localization catalogs,
  actions, brand palette choices, icons, OS marks, and platform lifecycle integration. Consumers
  import only public packages of `github.com/YuanZhe-99/MyGo-UI`. Zero downstream product names or
  domain logic may enter this repository (`guard/TestNoDomainLeak`).
- **Window-scoped signals, timers, Snap targets, and shared demand.** Signals, `ScrollRegistry`
  instances, `BindFocus` highlight timers, `ToastManager` overlays, `TextSlot` debouncers,
  `ObserveDisplay` hinge listeners, `FlyoutHost` mounts, and `chrome` per-window maximize/Snap
  target stacks (`WindowButtons`, `PanelButtons`, `ScrimWindowButtons`, resolving
  `mygo.CurrentWindow()` when `win == nil` at mount rather than global focus) belong strictly to
  their mounting window or flyout and release only their own resources on unmount without disturbing
  sibling windows or panels. `reactive.Demand` aggregates visible surface lifetimes on the UI
  thread, starting a child context on the first visible surface and cancelling it when the last
  visible surface hides or unmounts.
- **Main-thread UI execution.** Background workers never mutate UI signals directly; all state
  transitions and delayed callbacks (`ClickRouter`, `ObserveDisplay`, `VisibilityGate`, `Demand`)
  execute on the owning UI/main thread.
- **Modal and navigation safety.** `Preferences` keeps the window draggable via its top strip while
  absorbing outside clicks without discarding edits, traps focus, restores focus to the opener on
  dismissal, and switches cleanly to a dedicated searchable directory page in compact windows.
  `FormDialog` preserves user drafts on backdrop clicks and traps `Escape` at the frontmost modal
  layer; `SettingsSheet` reports both outside and keyboard dismissals. `BackRouter.FollowStack`
  gives open sheets/dialogs priority over page pops, previews and cancels predictive back gestures
  cleanly, pops at most one screen per committed gesture even under synchronous host updates, and
  must not be paired with unconditional global `Back`/`Escape` shortcuts.
- **Contrast-safe text vs. decorative accents.** `theme.Desktop` and `theme.MaterialPalette.Resolve`
  keep text and label inks (`Text`, `Muted`, `AccentText`, `Success`, `Warning`, `Danger`,
  `OnSurface`, `OnSurfaceVariant`, `PrimaryText`, and container foregrounds) at WCAG `>= 4.5:1`
  contrast across their target surfaces, while preserving vivid fills on decorative status dots and
  buttons. When any layer of an Android device's six-tier surface ladder cannot support readable
  text roles, `MaterialPalette.Resolve` falls back to the static neutral surface family as a unit.
- **MIT licensing and third-party notices.** `MyGo-UI` is licensed under **MIT** (`LICENSE`). Keep
  upstream attributions and license boundaries accurate in `THIRD_PARTY_NOTICES.md` and
  `doc/*/third-party.md` (including Apache-2.0 notices for AndroidX Window `1.5.1` in Android
  builds), and never copy code from repositories with incompatible licenses.

## 7. UI, Interaction, and Internationalization Rules

- Follow `.agents/skills/mygo-maintenance/SKILL.md`: views run once when mounted; dynamic structure
  uses `ui.Show`, `ui.For` (with stable item keys), `ui.Dynamic`, or `ui.DynamicOn`; derived state
  uses `ui.NewMemo`; and `ui.OnCleanup` tears down timers, watchers, and native subscriptions when a
  scope unmounts.
- Never call `ui.Current()` or mutate signals from background goroutines, `init`, or during
  property/memo evaluation. Capture `c := ui.Current()` on the UI thread and deliver worker results
  through `c.Post` (or `Window.Update` / `mygo.RunOnMain`).
- Never embed application copy or hardcoded message catalogs in `MyGo-UI`; accept localized strings,
  accessibility labels, locale tags, and `*ui.SVG` / PNG icons from the host application.
- Ensure responsive controls (`CenteredColumn`, `Rows.Content`, `Rows.Field`, `Choices`,
  `Preferences`) adapt to viewport width changes without remounting stateful child inputs or crushing
  multi-script text (`Settings`, `设置`, `設定`, `環境設定`).

## 8. Upstream Dependencies and Workspace Collaboration

Check the stable Go toolchain version and the latest `github.com/egoist/mygo` release tag before
starting work and before any release:

1. When upgrading `github.com/egoist/mygo`, run `GOWORK=off go get github.com/egoist/mygo@<tag>` and
   `GOWORK=off go mod tidy`, preview/apply `go tool mygo migrate-ui .` if applicable, verify native
   bindings in `mobile/androidstyle`, and run the full [Build, test, and verification gates](#10-build-test-and-verification-gates).
2. Update the pinned version tables in `doc/*/README.md` and `doc/*/third-party.md` (plus
   `THIRD_PARTY_NOTICES.md` when applicable) whenever `go.mod` or
   `mobile/androidstyle/kotlin/build.gradle.kts` changes, and record checked Go and MyGo versions in
   `doc/*/version-history.md` when cutting a release.
3. For joint development alongside a host application, use sibling checkouts with an external,
   untracked `go.work`. Never edit `GOMODCACHE` or commit a `replace` directive in `go.mod`. Always
   re-verify standalone with `GOWORK=off` and `go mod tidy -diff` before finishing.

## 9. Security, Privacy, and Sensitive Information Handling

- **Zero network and zero telemetry:** Keep `MyGo-UI` purely in-process with zero network calls,
  zero telemetry, zero background daemons, and zero Android runtime permission requests.
- **Masking rule:** Determine the repository path dynamically from the runtime workspace; never
  hardcode machine-specific local paths in tracked files. Always write the private `origin` URL
  literally as `<local_gitea_address>` in tracked files, commit messages, and status reports. Never
  write private hostnames, IPs, or ports anywhere in the repository.
- **Never commit:** secrets, signing keys, credentials, user data, machine-specific absolute paths,
  `.mygo/`, `.dev/`, `build/`, `dist/`, `.github/owngoal/`, or fetched binaries.

## 10. Build, Test, and Verification Gates

Use cacheable tests for affected controls and guards, e.g. `go test ./forms ./guard/...`.
Keep Go caches by default. Use `-count=1` only for targeted reruns, never as a routine
whole-tree flag. Store disposable render captures in `t.TempDir()`. Required verification,
CI and release checks still apply.

Run from the repository root with `GOWORK=off`:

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

- Use a supported CGO target (such as Linux `amd64`/`arm64`, macOS, or Windows `amd64`) for
  `go test -race ./...` when the local host OS/architecture does not support Go's race detector.
- Host applications with localization catalogs also run `go tool mygo i18n check -generated`.
- When modifying `mobile/androidstyle`, also run `go tool mygo native check ./mobile/androidstyle`
  on an environment with the Android toolchain configured.
- When modifying `.github/workflows/*` or `.github/scripts/*`, also run
  `python3 -B -m unittest discover -s .github/scripts -p 'test_*.py'`.
- Inspect offscreen rendered output (`uitest.Render`) and verify native window/device behavior on
  affected desktop or Android targets when changing layout geometry or native integrations.
- **Never claim "verified" without running the command;** report exact commands executed and any
  host-specific gaps honestly.

## 11. CI, Release, and Publishing Workflow

`MyGo-UI` is versioned with annotated Git tags (`vX.Y.Z`) following Semantic Versioning:

- **Patch (`0.0.X`)** for bug fixes, layout corrections, and internal improvements preserving the
  public Go API.
- **Minor (`0.X.0` while on `0.y`, or `X.Y.0`)** for new packages, controls, or contract changes
  host applications must adopt.
- **Documentation-only changes** do not bump the version or create a tag.

Never tag, release, or push without explicit user confirmation. Once confirmed:

1. Re-run `git fetch` (`origin` and `github`), check upstream Go and MyGo versions, and pass the
   full standalone `GOWORK=off` [Build, test, and verification gates](#10-build-test-and-verification-gates).
2. Add the release entry to `doc/en-us/version-history.md` and `doc/zh-cn/version-history.md`
   (recording checked Go and MyGo versions) and re-run `go run ./tools/checkdocs` and
   `python3 -B -m unittest discover -s .github/scripts -p 'test_*.py'`.
3. Commit on `main`, push **the commit first** to both `origin` and `github`, and verify that the
   full GitHub Actions CI workflow (`.github/workflows/ci.yml`, including `Full verification` across
   `ubuntu-latest`, `windows-latest`, and `macos-latest` plus the Linux Android style bridge check)
   succeeds on that exact commit.
4. Create an annotated tag `vX.Y.Z` on the verified commit, push the tag to both `origin` and
   `github`, and verify that `.github/workflows/release.yml` publishes and audits the bilingual
   source release cleanly.

## 12. Git, Remotes, and Commit Conventions

### Configured remotes

- `origin` → `<local_gitea_address>` (private Gitea, always masked)
- `github` → `git@github.com:YuanZhe-99/MyGo-UI.git`

Always ask for explicit user confirmation before pushing commits or tags to any remote.

### Agent co-author attribution

An agent that made a real, material contribution to a commit may add its own accurate
`Co-authored-by:` trailer. Attribution is strictly per commit: do not add an agent merely because
it reviewed, observed, or continued another agent's work, and never copy a trailer automatically
from an earlier commit. Use the agent's actual documented identity — never invent a provider,
model, name, or email.
