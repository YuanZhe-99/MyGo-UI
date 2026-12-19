# Platform notes

## v0.1.0

Windows ARM64 exercised light and dark rendering with four scripts, modal keyboard handling,
tray click timing, independent flyouts and mobile back gestures. Debian ARM64 under WSL exercised
the race detector. Android API 36 ARM64 emulator runs covered the components in host builds.
The Darwin ARM64 cross-build checks compilation. No physical phone or macOS desktop was used locally.

CI targets Linux, Windows and macOS. Cross-compilation only checks build compatibility. Record device and OS evidence separately.
