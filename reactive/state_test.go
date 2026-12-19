package reactive

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestScrollRoundTrip revisits a page after moving a different page independently.
func TestScrollRoundTrip(t *testing.T) {
	pages := ScrollRegistry{}
	page := ui.NewSignal("first")
	tt := ui.NewTester(func() {
		ui.DynamicOn(page.Get, func(key string) {
			pages.Track(ui.ScrollView().Style(s.Height(160), s.Width(s.Fill)), key).Children(func() {
				ui.Box().Style(s.Height(700), s.NoShrink(true))
			})
		})
	}, 300, 160)
	defer tt.Close()
	tt.Frame()
	pages["first"].ScrollTo(0, 135)
	tt.Frame()
	page.Set("second")
	tt.Frame()
	if y := pages["second"].Y(); y != 0 {
		t.Fatalf("other page starts at %v", y)
	}
	pages["second"].ScrollTo(0, 63)
	tt.Frame()
	page.Set("first")
	tt.Frame()
	if y := pages["first"].Y(); y != 135 {
		t.Errorf("restored %v, want 135", y)
	}
}

// TestVisibilityGate checks that a hidden window flushes only one pending redraw.
func TestVisibilityGate(t *testing.T) {
	var gate VisibilityGate
	calls := 0
	draw := func() { calls++ }
	for range 100 {
		gate.Invalidate(draw)
	}
	if calls != 0 {
		t.Fatalf("drew %d frames while hidden", calls)
	}
	gate.SetVisible(true, draw)
	gate.SetVisible(true, draw)
	gate.Invalidate(draw)
	if calls != 2 {
		t.Fatalf("drew %d frames after resume", calls)
	}
}
