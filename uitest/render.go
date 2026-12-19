// Package uitest renders isolated MyGo views for application test suites.
package uitest

import (
	"github.com/egoist/mygo/ui"
	"image"
	"testing"
)

// Render runs two frames and checks for accidental signal reads and static effects.
// Returns: a rendered image for the caller's content assertions.
func Render(t testing.TB, view func(), w, h float32, dark bool) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(view, w, h)
	defer tt.Close()
	tt.SetDark(dark)
	tt.Frame()
	tt.Frame()
	AssertReactive(t, tt)
	return tt.Image()
}

// AssertReactive catches stale bindings, effects without dependencies and writes during a render.
func AssertReactive(t testing.TB, tt *ui.Tester) {
	t.Helper()
	if len(tt.Untracked())+len(tt.StaticEffects())+len(tt.OwnedWrites()) != 0 {
		t.Errorf("untracked=%v static=%v owned writes=%v", tt.Untracked(), tt.StaticEffects(), tt.OwnedWrites())
	}
}

// AssertAllSettingsHitsShow verifies each localized search hit against its destination page.
// Side effects: closes the tester after each assertion to release the page's subscriptions.
func AssertAllSettingsHitsShow[T any](t testing.TB, hits []T, build func(T) (string, func()), w, h float32) {
	t.Helper()
	for _, hit := range hits {
		label, view := build(hit)
		tt := ui.NewTester(view, w, h)
		tt.Frame()
		AssertReactive(t, tt)
		if !tt.HasText(label) {
			t.Errorf("missing search destination %q", label)
		}
		tt.Close()
	}
}
