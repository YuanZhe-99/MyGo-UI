# AGENTS.md

Operating guide for agents working on **MyGo-UI** (`github.com/YuanZhe-99/MyGo-UI`). This file holds
**only** rules about how to work in this repository. Everything describing what the library *is* or
*does* belongs in `doc/en-us/` — see [Where to read what](#where-to-read-what).

MyGo-UI provides shared, domain-neutral desktop and adaptive mobile UI components built in Go with
MyGo (`chrome`, `forms`, `mobile`, `mobile/androidstyle`, `reactive`, `theme`, `tour`, `tray`, and
`uitest`), enforced by `guard` and `tools/checkdocs`. Treat the user's message as the change
request: plan, implement, verify, report.

## Required workflow

1. **Treat the user's message as the modification request.**
2. **Before any edit, run both pre-flight checks — every time, not only for releases:**
   - `git fetch` every remote (`origin` and `github`) and check whether the local branch is behind
     or diverged. Resolve any divergence before starting.
   - Check the stable Go release and the latest upstream `github.com/egoist/mygo` tag
     (`GOWORK=off go list -m -u all`). Follow [Upstream versions and workspace development](#upstream-versions-and-workspace-development)
     when updating dependencies.
   - Repeat both checks right before a release commit.
3. **Read in order** per [Reading order](#reading-order), and follow `.agents/skills/mygo-maintenance`
   for all MyGo UI and native module changes. Plan nontrivial multi-step work in `PLAN.md` and
   remove finished items immediately.
4. **Keep changes scoped.** Preserve unrelated work in the working tree.
5. **Write a failing regression test before fixing a bug.** Verify the narrow failing case first,
   then run the full verification gate.
6. **Update documentation in the same change set** per
   [Documentation standards and maintenance](#documentation-standards-and-maintenance).
7. **Verify** per [Verification](#verification), including `go test ./guard/...` to confirm zero
   downstream domain leakage.
8. **Report briefly, in English and Chinese:** what changed, concrete verification evidence, any
   verification gaps that could not be run on the current host, the current module/Go/MyGo versions,
   and the configured remotes (masked per [Remotes, secrets, and licensing](#remotes-secrets-and-licensing)).
9. **Never release, tag, or push without explicit user confirmation.**

## Reading order

When you need to understand code, read in this order and stop as soon as you have what you need:

1. **`doc/en-us/`** — start here, always: `README.md` for the documentation map, `architecture.md`
   for window ownership and adaptive invariants, `functions/INDEX.md` to locate the owning package
   and entry declarations, and the relevant guide or topic page.
2. **Comments in the source** — the Function Explanation Layer on every exported and internal type,
   function, and method.
3. **The implementation** — verify actual behavior in source when docs and comments are insufficient
   or before changing behavior. Follow `.agents/skills/mygo-maintenance/SKILL.md` for MyGo signals,
   lifecycle, and threading, and read `mobile/androidstyle/AGENTS.md` before modifying the Android
   native module.

Where docs and code disagree on something you are changing, verify against the code and update the
docs in the same commit.

## Where to read what

| Question | Read |
|---|---|
| Active multi-step implementation plan (only while a plan is open) | `PLAN.md` |
| Documentation map and pinned upstream dependency versions | `doc/en-us/README.md` |
| Practical integration patterns across shells, forms, themes, mobile, tour, tray, and UI tests | `doc/en-us/user-guide.md` |
| Package layering, window and input ownership, adaptive controls, and cross-cutting invariants | `doc/en-us/architecture.md` |
| Package-by-package directory of responsibilities and primary declarations | `doc/en-us/functions/INDEX.md` |
| Per-platform native surfaces, OS mechanisms, verification coverage, and known limitations | `doc/en-us/platform-notes.md` |
| Build prerequisites, verification commands, native module checks, and workspace workflow | `doc/en-us/development.md` |
| Direct dependencies, licenses, and Android distribution notice rules | `doc/en-us/third-party.md`, `THIRD_PARTY_NOTICES.md` |
| Structural mirror rules (`doc/en-us` → `doc/zh-cn`) and English–Chinese glossary | `doc/en-us/translation-guide.md` |
| Published module releases and historical Go / MyGo version checks | `doc/en-us/version-history.md` |
| MyGo signal, element identity, main-thread posting, and `ui.Tester` rules | `.agents/skills/mygo-maintenance/SKILL.md` |
| `//mygo:native` Kotlin/Go contract and code generation rules for `mobile/androidstyle` | `mobile/androidstyle/AGENTS.md` |

## Documentation standards and maintenance

**Docs are a primary artifact. Update them in the same change set, and never let them drift.** Put
library and architecture explanations in `doc/`, never in `AGENTS.md`.

### Audience, tone, domain neutrality, and platform neutrality

- **Write strictly for general users and external Go/MyGo developers — never as progress reports or
  maintainer notes.** Avoid status-report banners, debug diaries, QA transcripts, or references to
  private workstations, phones, or environments in `README.md` or `doc/`.
- **Preserve strict domain neutrality (`guard`).** `MyGo-UI` is a general-purpose UI library. Never
  mention specific downstream host applications, product brand names, or domain-specific product
  vocabulary anywhere in source, tests, `README.md`, `AGENTS.md`, or `doc/`. `go test ./guard/...`
  (`TestNoDomainLeak`) must always pass.
- **All platforms are first-class.** Windows, macOS, Linux, and Android are supported targets. Never
  describe one OS as the "primary platform" or call another an "experimental backend". Document each
  platform's concrete native mechanisms, test scope, and limitations objectively in
  `platform-notes.md`.

### Document roles and hygiene

- **Root `README.md`**: Public landing page for developers and contributors — clear library overview,
  supported platforms table, grouped component capabilities, installation & quick-start example,
  component quick-reference table, source build & verification commands, offline/privacy guarantee,
  and links into `doc/`. Do not paste release notes, bilingual inline translations, or patch blurbs
  into `README.md`.
- **`doc/*/user-guide.md`**: Task-oriented developer integration guide walking through desktop
  shells, themes, forms, adaptive mobile navigation, reactive helpers, onboarding tours, system tray
  wiring, and headless UI testing. Update it whenever public APIs or recommended integration patterns
  change.
- **Concept, architecture, and developer docs**: Authoritative, timeless specifications of
  **current** design and behavior.
  - **Integrate edits into their proper sections.** Never prepend or append commit summaries or
    patch notes to the top or bottom of a document.
  - **No inline changelog accumulation.** Do not narrate version history inside concept docs (avoid
    `"In v0.1.1..."` or per-version sections outside `version-history.md`); historical progression
    belongs exclusively in `version-history.md`.
  - **`platform-notes.md`** documents current per-platform integration architecture, automated vs.
    live device verification scope, and real platform limitations — not dated release test logs.
- **`doc/*/functions/INDEX.md`**: Strictly **one row per package** (`chrome`, `forms`, `guard`,
  `mobile`, `mobile/androidstyle`, `reactive`, `theme`, `tools/checkdocs`, `tour`, `tray`, `uitest`),
  naming the package's responsibility and verified exported entry declarations. Never add
  multi-package rows or PR/commit-scoped rows; merge new symbols into their owning package's row.
- **`PLAN.md`**: Active multi-step plans live **only** in `PLAN.md` — never in `doc/` or
  `README.md`, and `doc/` must never cite `PLAN.md` section or milestone IDs. Remove finished items
  from `PLAN.md` immediately, move durable design rules into `doc/`, and delete `PLAN.md` once the
  plan is complete.
- **`doc/*/version-history.md`**: Add an entry for each published tag recording behavioral changes
  and checked Go / MyGo versions. Documentation-only commits do not bump versions or create tags.

### Synchronization, anchors, and bilingual parity

- Any change to an exported type, function, method, layout metric, theme rule, or native contract
  updates the affected docs and the `functions/INDEX.md` package row in the **same commit**.
- Preserve existing Markdown heading anchors referenced by sibling docs, `version-history.md`, or Go
  doc comments (or update all incoming links in the same commit).
- Every language directory under `doc/` (currently `en-us` and `zh-cn`) mirrors `doc/en-us/`
  file-for-file: identical relative file paths, heading level sequences, table row counts, and
  byte-identical fenced code blocks. `doc/en-us/` is authoritative; translate updates into natural,
  idiomatic prose in `doc/zh-cn/` in the same commit per `doc/en-us/translation-guide.md`, adding
  new domain terms to its glossary. `go run ./tools/checkdocs` must pass.

## Code and UI authoring rules

**Function Explanation Layer.** Every type, function, and method carries a Go doc comment whose
first sentence states its purpose in godoc style (`"DesktopShell lays out …"`). Nontrivial
declarations add concise structured lines where relevant:

- `Inputs:` important parameters, reactive contract, or nil/zero defaults
- `Returns:` what the caller receives
- `Side effects:` signal watches, timers, window listeners, or cleanup hooks
- `Notes:` thread affinity, edge cases, or invariants

Keep doc comments accurate in the same change as the code: they are the second layer of the reading
order, and stale comments cause wrong edits.

**MyGo reactive UI and native module conventions:**

- Follow `.agents/skills/mygo-maintenance/SKILL.md`: views run once when mounted; dynamic structure
  uses `ui.Show`, `ui.For` (with stable item keys), `ui.Dynamic`, or `ui.DynamicOn`; derived state
  uses `ui.NewMemo`; and `ui.OnCleanup` tears down timers, watchers, and native subscriptions when a
  scope unmounts.
- Never call `ui.Current()` or mutate signals from background goroutines, `init`, or during
  property/memo evaluation. Capture `c := ui.Current()` on the UI thread and deliver worker results
  through `c.Post` (or `Window.Update` / `mygo.RunOnMain`).
- Never embed application copy or hardcoded catalogs in `MyGo-UI`; accept localized strings,
  accessibility labels, and `*ui.SVG` icons from the host application.
- Use named layout and palette constants/tokens rather than scattered magic literals.
- Never hand-edit generated native bridge files (`mobile/androidstyle/androidstyle_native.go` or
  `Androidstyle.mygo.kt`); edit `androidstyle.go` / `Androidstyle.kt` and regenerate via MyGo native
  tooling per `mobile/androidstyle/AGENTS.md`.

## Behavior contract

Obtain explicit confirmation from the user before changing any of these library contracts:

- **Host ownership and domain neutrality.** Host applications supply all copy, localization catalogs,
  actions, brand palette choices, icons, OS marks, and platform lifecycle integration. Consumers
  import only public packages of `github.com/YuanZhe-99/MyGo-UI`. Zero downstream product names or
  domain logic may enter this repository (`guard/TestNoDomainLeak`).
- **Window-scoped signals, timers, and subscriptions.** Signals, `ScrollRegistry` instances,
  `BindFocus` highlight timers, `ToastManager` overlays, `TextSlot` debouncers, `ObserveDisplay`
  hinge listeners, and `FlyoutHost` mounts belong strictly to their mounting window or flyout and
  release only their own resources on unmount without disturbing sibling windows or panels.
- **Main-thread UI execution.** Background workers never mutate UI signals directly; all state
  transitions and delayed callbacks (`ClickRouter`, `ObserveDisplay`, `VisibilityGate`) execute on
  the owning UI/main thread.
- **Modal and navigation safety.** `FormDialog` preserves user drafts on backdrop clicks and traps
  `Escape` at the frontmost modal layer; `SettingsSheet` reports both outside and keyboard
  dismissals. `BackRouter.FollowStack` gives open sheets/dialogs priority over page pops, previews
  and cancels predictive back gestures cleanly, pops at most one screen per committed gesture even
  under synchronous host updates, and must not be paired with unconditional global `Back`/`Escape`
  shortcuts.
- **Contrast-safe text vs. decorative accents.** `theme.Desktop` and `theme.MaterialPalette.Resolve`
  keep text and label inks (`Text`, `Muted`, `AccentText`, `Success`, `Warning`, `Danger`,
  `OnSurface`, `OnSurfaceVariant`, `PrimaryText`, and container foregrounds) at WCAG `>= 4.5:1`
  contrast across their target surfaces, while preserving vivid fills on decorative status dots and
  buttons. When any layer of an Android device's six-tier surface ladder cannot support readable
  text roles, `MaterialPalette.Resolve` falls back to the static neutral surface family as a unit.
- **MIT licensing and third-party notices.** `MyGo-UI` is licensed under **MIT** (`LICENSE`). Keep
  upstream attributions and license boundaries accurate in `THIRD_PARTY_NOTICES.md` and
  `doc/*/third-party.md` (including Apache-2.0 notices for AndroidX Window `1.4.0` in Android builds),
  and never copy code from repositories with incompatible licenses.

## Upstream versions and workspace development

Check the stable Go toolchain version and the latest `github.com/egoist/mygo` release tag before
starting work and before any release:

1. When upgrading `github.com/egoist/mygo`, run `GOWORK=off go get github.com/egoist/mygo@<tag>` and
   `GOWORK=off go mod tidy`, preview/apply `go tool mygo migrate-ui .` if applicable, verify native
   bindings in `mobile/androidstyle`, and run the full [Verification](#verification) gate.
2. Update the pinned version table in `doc/*/README.md` when `go.mod` or
   `mobile/androidstyle/kotlin/build.gradle.kts` changes, and record checked Go and MyGo versions in
   `doc/*/version-history.md` when cutting a release.
3. For joint development alongside a host application, use sibling checkouts with an external,
   untracked `go.work`. Never edit the Go module cache or commit a `replace` directive in `go.mod`.
   Always re-verify standalone with `GOWORK=off` and `go mod tidy -diff` before finishing.

## Verification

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
- When modifying `mobile/androidstyle`, also run `go tool mygo native check` on an environment with
  the Android toolchain configured.
- Inspect offscreen rendered output (`uitest.Render`) and verify native window/device behavior on
  affected desktop or Android targets when changing layout geometry or native integrations.
- **Never claim "verified" without running the command;** report exact commands executed and any
  host-specific gaps honestly.

## Release, versioning, and git policy

### Version bumps and release sequence

`MyGo-UI` is versioned with annotated Git tags (`vX.Y.Z`) following Semantic Versioning:

- **Patch (`0.0.X`)** for bug fixes, layout corrections, and internal improvements preserving the
  public Go API.
- **Minor (`0.X.0` while on `0.y`, or `X.Y.0`)** for new packages, controls, or contract changes
  host applications must adopt.
- **Documentation-only changes** do not bump the version or create a tag.

Never tag, release, or push without explicit user confirmation. Once confirmed:

1. Re-run `git fetch` (`origin` and `github`), check upstream Go and MyGo versions, and pass the
   full standalone `GOWORK=off` [Verification](#verification) gate.
2. Add the release entry to `doc/en-us/version-history.md` and `doc/zh-cn/version-history.md`
   (recording checked Go and MyGo versions) and re-run `go run ./tools/checkdocs`.
3. Commit on `main` and create an annotated tag `vX.Y.Z`.
4. Push **the commit first**, then the tag, to both `origin` and `github`, and verify that GitHub
   Actions CI (`.github/workflows/verify.yml`) passes across `ubuntu-latest`, `windows-latest`, and
   `macos-latest`.

### Agent co-author attribution

An agent that made a real, material contribution to a commit may add its own accurate
`Co-authored-by:` trailer. Attribution is strictly per commit: do not add an agent merely because
it reviewed, observed, or continued another agent's work, and never copy a trailer automatically
from an earlier commit. Use the agent's actual documented identity — never invent a provider,
model, name, or email.

### Remotes, secrets, and licensing

- `origin` → `<local_gitea_address>` (private Gitea)
- `github` → `git@github.com:YuanZhe-99/MyGo-UI.git`

Determine the repository path dynamically from the runtime workspace; never hardcode machine-specific
local paths in tracked files.

- **Masking rule:** Always write the private `origin` URL literally as `<local_gitea_address>` in
  tracked files, commit messages, and status reports. Never write private hostnames, IPs, or ports
  anywhere in the repository.
- **Never commit:** secrets, signing keys, credentials, user data, machine-specific absolute paths,
  `.mygo/`, `.dev/`, `build/`, `dist/`, or fetched binaries.
- **Licensing:** `MyGo-UI` is licensed under **MIT** (`LICENSE`). Preserve upstream notices in
  `THIRD_PARTY_NOTICES.md` and maintain clean license boundaries across all packages.
