package forms

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestPreferenceBoundary checks modal ownership while the user switches between views.
func TestPreferenceBoundary(t *testing.T) {
	var open *ui.Signal[bool]
	var leaked int
	tt := ui.NewTester(func() {
		open = ui.NewSignal(true)
		ui.Button("behind").OnClick(func() { leaked++ })
		ui.Shortcut(ui.Cmd, ui.KeyK, func() { leaked++ })
		ui.Show(open, func() {
			Preferences(Panel{Title: "title", CloseLabel: "close", Dismiss: func() { open.Set(false) }, Navigation: func(done func()) { ui.Button("section").OnClick(done) }, Page: func() { ui.Button("item") }})
		})
	}, 1100, 740)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	tt.ClickAt(ui.Point{X: 12, Y: 14})
	tt.ClickAt(ui.Point{X: 20, Y: 320})
	tt.Key(ui.Cmd, ui.KeyK)
	start := tt.WindowDrags()
	tt.Drag(ui.Point{X: 450, Y: 20}, ui.Point{X: 500, Y: 40})
	if !open.Peek() || leaked != 0 || tt.WindowDrags()-start != 1 {
		t.Fatal("backdrop did not protect input", open.Peek(), leaked, tt.WindowDrags())
	}
	for i := 0; i < 12; i++ {
		tt.Key(0, ui.KeyTab)
		if tt.Focused("behind") {
			t.Fatal("focus escaped")
		}
	}
	tt.Resize(520, 600)
	tt.Frame()
	if err := tt.Click("title"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("section"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("item"); !ok {
		t.Fatal("compact page missing")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() || len(tt.Untracked())+len(tt.StaticEffects()) > 0 {
		t.Fatal("unexpected modal state", tt.Untracked(), tt.StaticEffects())
	}
}

// TestChoiceOverflow checks that overflow uses a named menu and preserves the selected value.
func TestChoiceOverflow(t *testing.T) {
	var selected *ui.Signal[int]
	tt := ui.NewTester(func() {
		selected = ui.NewSignal(1)
		Choices("modes", "Mode", selected, []string{"Very long translated option", "Other"}, func(int) {})
	}, 224, 400)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopUpButton, "Mode"); !ok {
		t.Fatal("long options were left in a truncated group")
	}
	tt.Resize(720, 400)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, "Mode"); !ok || selected.Peek() != 1 {
		t.Fatal("resize lost the selection or did not restore the group")
	}
}

// TestAlignedFields checks both edges, content widths and focus ownership across reflow.
func TestAlignedFields(t *testing.T) {
	var mounts, chosen int
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			(&Rows{Dividers: true}).List("options", func(r *Rows) {
				for n, labels := range [][]string{{"a", "b"}, {"aa", "bbb", "cccc"}} {
					key := []string{"first", "second"}[n]
					r.Field(key, nil, key, "", func() {
						mounts++
						Choices(key+"-input", key+"-group", ui.NewSignal(0), labels, func(i int) { chosen = i })
					})
				}
			})
		})
	}, 720, 560)
	defer tt.Close()
	for _, w := range []float32{720, 528, 498, 497, 490, 489, 436, 320, 720} {
		tt.Resize(w, 560)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		a, ok := tt.Find("first-group")
		b, ok2 := tt.Find("second-group")
		if !ok || !ok2 || a.X < 0 || a.X+a.W > w || a.W < 210 || a.X != b.X || math.Abs(float64(a.W-b.W)) > .1 {
			t.Fatalf("%g: %+v %+v", w, a, b)
		}
	}
	if err := tt.Click("bbb"); err != nil || chosen != 1 || mounts != 2 {
		t.Fatal(err, chosen, mounts)
	}
}
