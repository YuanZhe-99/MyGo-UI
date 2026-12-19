// Package mobile implements adaptive layout and independent sheet ownership.
package mobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	m "github.com/egoist/mygo/ui/mobile"
	"time"
)

// Posture describes a separating hinge without importing an Android host.
type Posture struct{ HalfOpened, Vertical bool }

// CanSplit chooses a dual-pane layout for a tablet or vertical half-open hinge.
func CanSplit(w, h float32, p Posture) bool {
	return (p.HalfOpened && p.Vertical && w >= 520 && h > 0) || (w >= 600 && h >= 480 && w/h >= 0.82)
}

// KeyboardVisible recognizes a keyboard-sized bottom inset on a mobile window.
func KeyboardVisible(bottom float32) bool { return bottom >= 120 }

// NavInset reserves space inside a viewport already inset by the system.
func NavInset(side bool, bottom float32) float32 {
	if KeyboardVisible(bottom) {
		return 16
	}
	if side {
		return 20
	}
	return IslandHeight + IslandBottom + 16
}

// M3Morph tightens a rounded control during a press.
func M3Morph(rest float32) s.Attr {
	return s.Of(s.Radius(rest), s.Pressed(s.Radius(min(12, rest))), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Radius: true}))
}

// SheetHost binds a separate sheet signal and synchronizes system dismissals.
// Side effects: mounts a sheet and a watcher in the current view scope.
func SheetHost(open *ui.Signal[bool], closed func(), opts m.SheetOptions, body func()) {
	ui.Watch(open.Get, func(on, was bool) {
		if !on && was && closed != nil {
			closed()
		}
	})
	m.Sheet(open, opts, body)
}

// ActionSheetHost keeps dismissals scoped to one native action sheet.
func ActionSheetHost(open *ui.Signal[bool], closed func(), opts m.ActionSheetOptions, actions ...m.Action) {
	ui.Watch(open.Get, func(on, was bool) {
		if !on && was && closed != nil {
			closed()
		}
	})
	m.ActionSheet(open, opts, actions...)
}

// PredictiveStack enables the framework's native predictive gesture and per-route pop guards.
// Inputs: prevent is reactive and reports whether an overlay should consume the next back action.
func (r BackRouter) PredictiveStack(stack *ui.Router, prevent func() bool, page func(*ui.Route)) ui.Element {
	return stack.View(func(route *ui.Route) {
		if prevent != nil {
			route.PreventPop(prevent)
			route.OnPopAttempt(func() { r.Back() })
		}
		page(route)
	})
}

// Bind routes hardware Back and Escape to the foremost open surface.
func (r BackRouter) Bind() {
	back := func() { r.Back() }
	ui.Shortcut(0, ui.KeyBack, back)
	ui.Shortcut(0, ui.KeyEscape, back)
}

// BackRouter lists active surfaces in dismissal order, frontmost first.
type BackRouter []func() bool

// Back delegates once, stopping at the first surface that accepted the action.
func (r BackRouter) Back() bool {
	for _, close := range r {
		if close != nil && close() {
			return true
		}
	}
	return false
}
