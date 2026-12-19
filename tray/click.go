// Package tray coordinates a desktop status icon and its panel.
package tray

import (
	"github.com/egoist/mygo"
	"time"
)

// DoubleClickWindow is the grace period before a single click opens the panel.
const DoubleClickWindow = 250 * time.Millisecond

// ClickRouter is a main-thread-only state machine that disambiguates
// single left-clicks (toggle quick panel), double left-clicks (focus main
// window with zero panel flash), and right-clicks (cancel timer, close panel,
// open native menu).
type ClickRouter struct {
	now         func() time.Time
	after       func(time.Duration, func())
	stop        func()
	openPanel   func()
	closePanel  func()
	focusWindow func()
	panelOpen   func() bool

	timerGen  uint64
	pending   bool
	clickedAt time.Time
	closedAt  time.Time
}

// NewClickRouter wires a ClickRouter onto the main thread using
// mygo.RunOnMain for delayed single-click callbacks.
func NewClickRouter(openPanel, closePanel, focusWindow func(), panelOpen func() bool) *ClickRouter {
	return NewScheduledRouter(openPanel, closePanel, focusWindow, panelOpen, time.Now, func(d time.Duration, fn func()) func() {
		timer := time.AfterFunc(d, func() { mygo.RunOnMain(fn) })
		return func() { timer.Stop() }
	})
}

// NewScheduledRouter schedules delayed clicks through the owning window's event queue.
// Inputs: after returns an optional timer cancellation function. A queued callback can still arrive.
func NewScheduledRouter(openPanel, closePanel, focusWindow func(), panelOpen func() bool, now func() time.Time, after func(time.Duration, func()) func()) *ClickRouter {
	r := &ClickRouter{
		now:         now,
		openPanel:   openPanel,
		closePanel:  closePanel,
		focusWindow: focusWindow,
		panelOpen:   panelOpen,
	}
	r.after = func(d time.Duration, fn func()) { r.stop = after(d, fn) }
	return r
}

// Click handles one left click on the tray icon (main thread only).
func (r *ClickRouter) Click() {
	if r == nil {
		return
	}
	now := r.now()
	// A busy host may still have the first timer queued after the grace period.
	if r.pending && now.Sub(r.clickedAt) > DoubleClickWindow {
		r.Cancel()
		if !r.panelOpen() {
			r.openPanel()
		}
	}
	if r.panelOpen() {
		r.Cancel()
		r.closedAt = now
		r.closePanel()
		return
	}
	if r.pending {
		r.Cancel()
		r.closedAt = time.Time{}
		r.focusWindow()
		return
	}
	if !r.closedAt.IsZero() && now.Sub(r.closedAt) <= DoubleClickWindow {
		r.closedAt = time.Time{}
		r.focusWindow()
		return
	}
	r.pending = true
	r.clickedAt = now
	r.timerGen++
	gen := r.timerGen
	r.after(DoubleClickWindow, func() { r.fire(gen) })
}

// fire runs when the single-click timer expires on the main thread. A stale
// timer generation (already cancelled or superseded) is ignored.
func (r *ClickRouter) fire(gen uint64) {
	if !r.pending || gen != r.timerGen {
		return
	}
	r.pending = false
	r.stop = nil
	if !r.panelOpen() {
		r.openPanel()
	}
}

// PanelClosed records that the quick panel closed (including macOS NSPopover
// dismissing before OnClick fires when clicking the menu bar icon).
func (r *ClickRouter) PanelClosed() {
	if r == nil {
		return
	}
	r.closedAt = r.now()
}

// RightClick cancels any pending single-click timer and closes an open quick
// panel before the native context menu pops up.
func (r *ClickRouter) RightClick() {
	if r == nil {
		return
	}
	r.Cancel()
	r.closedAt = time.Time{}
	if r.panelOpen() {
		r.closePanel()
	}
}

// Cancel invalidates any pending single-click timer without changing closedAt.
func (r *ClickRouter) Cancel() {
	if r == nil || !r.pending {
		return
	}
	r.pending = false
	r.timerGen++
	if r.stop != nil {
		r.stop()
		r.stop = nil
	}
}
