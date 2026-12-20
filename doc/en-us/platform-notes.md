# Platform notes

## v0.1.1

On Windows ARM64, an 880 point column in a 1440 point scroll view previously left 24 points on the left and 536 on the right. `TestCenteredColumn` now measures 280 on each side. The child action stays at the leading edge and the content mounts once through five resizes. `TestPageColumn` checks the settings insets and the default width. The Debian ARM64 race run passed under WSL.

## v0.1.0

Windows ARM64 exercised light and dark rendering with four scripts, modal keyboard handling,
tray click timing, independent flyouts and mobile back gestures. Debian ARM64 under WSL exercised
the race detector. Android API 36 ARM64 emulator runs covered the components in host builds.
The Darwin ARM64 cross-build checks compilation. No physical phone or macOS desktop was used locally.

CI targets Linux, Windows and macOS. Cross-compilation only checks build compatibility. Record device and OS evidence separately.
