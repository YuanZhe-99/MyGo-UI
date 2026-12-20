// Package forms provides settings search and form layout independent of catalogs.
package forms

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"strings"
	"time"
)

// Search filters all terms and stably prioritizes title matches.
// Inputs: describe returns a translated title and search terms.
func Search[T any](all []T, q string, describe func(T) (string, string)) []T {
	words := strings.Fields(strings.ToLower(q))
	var exact, other []T
	for _, h := range all {
		a, b := describe(h)
		title, more := strings.ToLower(a), strings.ToLower(b)
		inTitle, inAny := true, true
		for _, w := range words {
			inTitle = inTitle && strings.Contains(title, w)
			inAny = inAny && (strings.Contains(title, w) || strings.Contains(more, w))
		}
		if inTitle {
			exact = append(exact, h)
		} else if inAny {
			other = append(other, h)
		}
	}
	return append(exact, other...)
}

// CenteredColumn fills a vertical parent's available width up to maxW and centers the column.
// Inputs: a nonpositive maxW uses the settings limit of 720 points.
// Returns: the mounted column for the host to style, measure and populate.
func CenteredColumn(key string, maxW float32) ui.Element {
	if maxW <= 0 {
		maxW = 720
	}
	return ui.Column().Key(key).Style(s.Width(s.Fill), s.MaxWidth(maxW), s.AlignSelf(s.Center))
}

// PageColumn centers a bounded, scrollable settings page.
func PageColumn(key string, maxW float32, body func()) {
	ui.ScrollView().Key(key).Style(s.Grow(1), s.Width(s.Fill), s.Padding(4, 24, 24, 24)).Children(func() {
		CenteredColumn(key+"-col", maxW).Children(body)
	})
}

// BindFocus reveals a matching row and highlights it for two seconds.
// Inputs: target changes for each search selection, including a repeat selection.
// Side effects: owns a cancellable timer for this mount only.
func BindFocus[T comparable](el ui.Element, target *ui.Signal[T], matches func(T) bool, tint bool) {
	c := ui.Current()
	active := ui.NewSignal(false)
	var cancel func()
	if tint {
		el.Style(s.When(active.Get, s.Background(s.Palette.Accent.Alpha(0.1))),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut}, Colors: true}))
	}
	mark := func(v T) {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		active.Set(false)
		if !matches(v) {
			return
		}
		el.ScrollIntoView(ui.ScrollIntoViewOptions{})
		if tint {
			active.Set(true)
			cancel = c.After(2*time.Second, func() { active.Set(false) })
		}
	}
	ui.Watch(target.Get, func(v, _ T) { mark(v) })
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
}

// TextSlot debounces edits and cancels the pending callback at unmount.
func TextSlot(text *ui.Signal[string], delay time.Duration, apply func(string)) {
	c := ui.Current()
	var cancel func()
	ui.Watch(text.Get, func(v, _ string) {
		if cancel != nil {
			cancel()
		}
		cancel = c.After(delay, func() { apply(v) })
	})
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
}
