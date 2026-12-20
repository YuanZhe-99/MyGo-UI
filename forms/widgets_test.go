package forms

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
)

// TestCenteredColumn checks the column's margins and its children's own alignment on resize.
func TestCenteredColumn(t *testing.T) {
	var mounts int
	tt := ui.NewTester(func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
			CenteredColumn("content", 880).Children(func() {
				mounts++
				ui.Box().Label("row").Style(s.Width(s.Fill), s.Height(32))
				ui.Box().Label("action").Style(s.Width(60), s.Height(32))
			})
		})
	}, 500, 280)
	defer tt.Close()
	for _, w := range []float32{500, 928, 1440, 1800, 460} {
		tt.Resize(w, 280)
		tt.Frame()
		row, ok := tt.Find("row")
		button, found := tt.Find("action")
		if !ok || !found || row.W != min(w-48, 880) || row.X != (w-row.W)/2 || button.X != row.X || button.W != 60 {
			t.Errorf("width %v, row %+v, action %+v", w, row, button)
		}
	}
	if mounts != 1 || len(tt.Untracked()) != 0 || len(tt.StaticEffects()) != 0 {
		t.Fatalf("mounts %d, untracked %v, static %v", mounts, tt.Untracked(), tt.StaticEffects())
	}
}

// TestPageColumn checks the settings page's default width and insets.
func TestPageColumn(t *testing.T) {
	tt := ui.NewTester(func() {
		PageColumn("settings", 0, func() {
			ui.Box().Label("row").Style(s.Width(s.Fill), s.Height(32))
		})
	}, 1080, 280)
	defer tt.Close()
	for _, w := range []float32{1080, 480} {
		tt.Resize(w, 280)
		tt.Frame()
		if r, ok := tt.Find("row"); !ok || r.Y != 4 || r.W != min(w-48, 720) || r.X != (w-r.W)/2 {
			t.Errorf("width %v, settings row %+v", w, r)
		}
	}
}

// TestModalInput checks that backdrop clicks keep a draft and only the front layer handles Escape.
func TestModalInput(t *testing.T) {
	var open *ui.Signal[bool]
	var underneath int
	tt := ui.NewTester(func() {
		open = ui.NewSignal(true)
		ui.Shortcut(0, ui.KeyEscape, func() { underneath++ })
		FormDialog(open, func() { open.Set(false) }, func(_, panel ui.Element) {
			panel.Style(s.Width(120), s.Height(100))
			ui.TextInput(ui.NewSignal("draft")).Key("field")
		})
	}, 420, 320)
	defer tt.Close()
	tt.Frame()
	tt.ClickAt(ui.Point{X: 2, Y: 2})
	tt.Frame()
	if !open.Peek() {
		t.Fatal("lost draft")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() || underneath != 0 {
		t.Fatalf("open=%t unhandled=%d", open.Peek(), underneath)
	}
}

// TestTimerOwnership checks replacement, debouncing and teardown with the window clock.
func TestTimerOwnership(t *testing.T) {
	var text *ui.Signal[string]
	var cleared, applied []string
	tt := ui.NewTester(func() {
		text = ui.NewSignal("one")
		TextSlot(text, 100*time.Millisecond, func(s string) { applied = append(applied, s) })
		ToastManager(text.Get, func(string) time.Duration { return time.Second }, func(s string) { cleared = append(cleared, s) }, func(s string) { ui.Text(s) })
	}, 320, 240)
	defer tt.Close()
	tt.Frame()
	text.Set("two")
	tt.Frame()
	text.Set("three")
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if len(applied) != 1 || applied[0] != "three" {
		t.Fatal(applied)
	}
	tt.Advance(time.Second)
	if len(cleared) != 1 || cleared[0] != "three" {
		t.Fatal(cleared)
	}
}
