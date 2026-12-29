# Third-Party Dependencies

`MyGo-UI` keeps a minimal dependency footprint so desktop and mobile host applications can audit every direct and transitive package cleanly.

## Direct Dependencies

| Dependency | Version | Scope | License | Purpose |
|---|---|---|---|---|
| [Go standard library](https://go.dev/) | `1.27.5` | All platforms | BSD-3-Clause | Core runtime, math, context cancellation, image decoding/encoding (`image/png`, `image/jpeg`, `image/gif`), synchronization, and test tooling |
| [`github.com/egoist/mygo`](https://github.com/egoist/mygo) | `v1.0.0-beta.18` | All platforms (`go.mod` + `tool`) | MIT | Native desktop/mobile windowing, reactive signal graph, layout engine, `i18n.Autonym` locale naming, vector painter, native module bridge, and `mygo vet` static analyzer |
| [`androidx.window:window`](https://developer.android.com/jetpack/androidx/releases/window) | `1.5.1` | Android only (`mobile/androidstyle/kotlin/build.gradle.kts`) | Apache-2.0 | `WindowInfoTracker` and `FoldingFeature` APIs used to observe separating vertical half-open foldable hinges across activity lifecycles |

Transitive Go dependencies pulled in by `github.com/egoist/mygo` (such as text shaping and pure-Go FFI helpers) are recorded in `go.mod` and `go.sum`. Non-Android builds do not compile or link `androidx.window:window`.

## License Boundaries and Distribution Notices

- **Module license**: `MyGo-UI` is distributed under the [MIT License](../../LICENSE).
- **Third-party notices**: Full license texts and attributions are maintained in [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md).
- **Desktop host builds**: Retain the MIT license notices for `MyGo-UI` and `MyGo` (plus Go's BSD-3-Clause standard library notice where applicable) in your application's open-source attributions.
- **Android host builds**: When an Android application imports `mobile` or `mobile/androidstyle`, `mygo build` includes the `mobile/androidstyle/kotlin` Android library in the Gradle build and links `androidx.window:window:1.5.1` (copyright The Android Open Source Project, licensed under Apache-2.0). Retain both the MIT notices (`MyGo-UI` and `MyGo`) and the Apache-2.0 license notice for AndroidX Window in your distributed Android application's open-source notices.
