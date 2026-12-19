// Package androidstyle reads Android color resources and fold state without requesting device permissions.
package androidstyle

import "io"

// Tones carries Android's four system color families as opaque ARGB values.
// Notes: an unavailable resource leaves the entire snapshot empty.
type Tones struct {
	Accent, Secondary, Neutral, Variant []uint32
}

// Display supplies the styling and display features of the current MyGo activity.
//
//mygo:native
type Display interface {
	// Colors returns the system color resources on Android 12 and newer.
	Colors() Tones
	// WatchHinge reports a vertical half-open hinge while the activity is visible.
	// Side effects: close the subscription when the window is unmounted.
	WatchHinge(changed func(separating bool)) io.Closer
}
