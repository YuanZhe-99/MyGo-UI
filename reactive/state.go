// Package reactive binds host state to window-owned MyGo signals.
package reactive

import "github.com/egoist/mygo/ui"

// SyncedSignal seeds an editable signal without tracking the enclosing scope.
// Inputs: read must observe at least one signal while the view is mounted.
// Side effects: watches the model and only publishes changed values.
func SyncedSignal[T comparable](read func() T) *ui.Signal[T] {
	sig := ui.NewSignal(ui.Untrack(read))
	ui.Watch(read, func(v, _ T) {
		if sig.Peek() != v {
			sig.Set(v)
		}
	})
	return sig
}

// ScrollRegistry preserves scroll positions across page unmounts in a single window.
type ScrollRegistry map[string]*ui.ScrollState

// Track attaches a view to the position of its stable page key.
func (r ScrollRegistry) Track(el ui.Element, key string) ui.Element {
	if r[key] == nil {
		r[key] = ui.NewScrollState()
	}
	return el.TrackScroll(r[key])
}

// VisibilityGate coalesces redraw requests while an activity is suspended.
// Notes: call on the UI thread. A transition to visible flushes at most one redraw.
type VisibilityGate struct{ visible, pending bool }

// SetVisible records a foreground transition and flushes pending work.
func (g *VisibilityGate) SetVisible(on bool, draw func()) {
	g.visible = on
	if on && g.pending {
		g.pending = false
		draw()
	}
}

// Invalidate requests a redraw when visible or defers it until resume.
func (g *VisibilityGate) Invalidate(draw func()) {
	if !g.visible {
		g.pending = true
		return
	}
	draw()
}
