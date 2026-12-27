package chrome

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestMaximizeTarget follows the native hit region across layers, header
// replacements and independent windows, including a modal opened on its own.
func TestMaximizeTarget(t *testing.T) {
	if !OwnWindowButtons {
		t.Skip("the OS draws this window's caption")
	}
	before := len(maximizeTargets)
	t.Cleanup(func() {
		if len(maximizeTargets) != before {
			t.Error("window retained after both scopes were disposed")
		}
	})
	var first, second, swap, base *ui.Signal[bool]
	draw := func(key string, overlay bool, x float32) {
		ui.Row().Style(s.Position(s.Absolute), s.Left(x), s.Top(5)).Children(func() {
			WindowButtons(key, nil, overlay, Caption[string]{Minimize: key + " min", Maximize: key, Close: key + " close"}, Caption[*ui.SVG]{})
		})
	}
	tt := ui.NewTester(func() {
		base, first, second, swap = ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		ui.Show(base, func() {
			ui.Show(swap, func() { draw("tabs", false, 190) }, func() { draw("pane", false, 8) })
		})
		ui.Show(first, func() { ui.Overlay(func() { draw("sheet", true, 380) }) })
		ui.Show(second, func() { ui.Overlay(func() { draw("dialog", true, 560) }) })
	}, 760, 200)
	defer tt.Close()
	check := func(w *ui.Tester, label string) {
		t.Helper()
		w.Frame()
		w.Frame()
		want, found := w.Find(label)
		if !found || want.W != winButtonW || w.MaximizeButton() != want {
			t.Errorf("%s: native maximize target %v, expected %v", label, w.MaximizeButton(), want)
		}
	}
	check(tt, "pane")
	first.Set(true)
	check(tt, "sheet")
	second.Set(true)
	check(tt, "dialog")
	other := ui.NewTester(func() { draw("other", false, 28) }, 220, 60)
	defer other.Close()
	check(other, "other")
	second.Set(false)
	check(tt, "sheet")
	swap.Set(true)
	check(tt, "sheet")
	first.Set(false)
	check(tt, "tabs")
	check(other, "other")
	base.Set(false)
	tt.Frame()
	tt.Frame()
	if tt.MaximizeButton() != (ui.Rect{}) {
		t.Error("a removed target remained active")
	}
	first.Set(true)
	check(tt, "sheet")
}
