package forms

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
)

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
