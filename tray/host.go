package tray

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"slices"
	"sync"
)

// FlyoutHost gives every flyout its own signals. Mount and update on the UI thread.
type FlyoutHost[T any] struct {
	mu     sync.Mutex
	panels []*T
}

// Mount registers a new model and unregisters only that model at cleanup.
// Inputs: create allocates fresh signals for the current panel.
func (h *FlyoutHost[T]) Mount(create func() *T) *T {
	p := create()
	h.mu.Lock()
	h.panels = append(h.panels, p)
	h.mu.Unlock()
	ui.OnCleanup(func() {
		h.mu.Lock()
		h.panels = slices.DeleteFunc(h.panels, func(x *T) bool { return x == p })
		h.mu.Unlock()
	})
	return p
}

// Update delivers a main-thread snapshot to the remaining mounts.
func (h *FlyoutHost[T]) Update(update func(*T)) {
	for _, p := range h.Snapshot() {
		update(p)
	}
}

// Snapshot copies the mount list in insertion order, without holding a lock during callbacks.
// Notes: background callers may use immutable contexts to post work. Signals stay on the UI thread.
func (h *FlyoutHost[T]) Snapshot() []*T {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.panels)
}

// SetDockVisible synchronizes the macOS Dock icon with the host's visibility preference.
// Side effects: call on the main thread after initializing the application.
func SetDockVisible(visible bool) {
	if visible {
		mygo.App.Dock.Show()
	} else {
		mygo.App.Dock.Hide()
	}
}
