// Package chrome shares desktop window geometry across host applications.
package chrome

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"runtime"
)

// WindowOptions applies native materials while retaining the app's size and identity.
func WindowOptions(o mygo.WindowOptions) mygo.WindowOptions {
	o.TitleBarStyle = mygo.TitleBarHiddenInset
	o.HideWindowButtons = runtime.GOOS == "windows" || runtime.GOOS == "linux"
	o.Vibrancy = WindowMaterial(runtime.GOOS)
	return o
}

// WindowMaterial chooses a desktop backdrop for the target platform.
func WindowMaterial(goos string) mygo.Vibrancy {
	switch goos {
	case "windows":
		return mygo.VibrancyMica
	case "darwin":
		return mygo.VibrancySidebar
	}
	return mygo.VibrancyNone
}

// TitleBarMetrics centers controls on the traffic lights using their lower edge.
// Returns: height, top padding, bottom padding in points.
// Notes: recent macOS releases include extra toolbar space in Height.
func TitleBarMetrics(tb ui.TitleBar, base, control float32) (height, top, bottom float32) {
	if tb.Bottom <= 0 {
		pad := max((base-control)/2, 0)
		return base, pad, pad
	}
	top = max(tb.Bottom-7-control/2, 4)
	height = max(base, top+control+4)
	return height, top, height - top - control
}

// PaneTop aligns a pane header with native caption controls.
func PaneTop(tb ui.TitleBar, margin, header float32) float32 {
	if tb.Bottom <= 0 {
		return margin
	}
	return min(max(tb.Bottom-7-header/2, 0), margin)
}

// PaneCorner returns a radius compatible with the enclosing window.
func PaneCorner(goos string, fullscreen bool) float32 {
	if fullscreen {
		return 0
	}
	if goos == "darwin" {
		return 14
	}
	return 4
}

// WatchFullScreen reports native transitions to the owning window's state.
// Side effects: installs listeners for the lifetime of w.
func WatchFullScreen(w *mygo.Window, set func(bool)) {
	w.OnEnterFullScreen(func() { set(true) })
	w.OnLeaveFullScreen(func() { set(false) })
}
