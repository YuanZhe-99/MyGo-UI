package forms

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestRowsNarrowZoom checks reflow and hit testing as the same page changes density and zoom.
func TestRowsNarrowZoom(t *testing.T) {
	var mounts, clicks int
	tt := ui.NewTester(func() {
		PageColumn("settings", 0, func() {
			rows := &Rows{}
			rows.List("options", func(r *Rows) {
				r.Content("display", "Display", nil, func() {
					mounts++
					ui.Text("Display preferences").Label("title")
				}, func() {
					ui.Button("Edit").Style(s.Width(144)).OnClick(func() { clicks++ })
				})
			})
		})
	}, 640, 480)
	defer tt.Close()
	for i, tc := range []struct {
		width, scale, zoom float32
		wrapped            bool
	}{{320, 1, 1, true}, {640, 2, 1, false}, {640, 2, 2, true}, {640, 1, 1, false}} {
		tt.Resize(tc.width, 480)
		tt.SetScale(tc.scale)
		tt.SetZoom(tc.zoom)
		title, found := tt.Find("title")
		button, ok := tt.Find("Edit")
		if !found || !ok || title.W < rowWordsMinW*tc.zoom || title.X < 0 || title.X+title.W > tc.width ||
			button.X < 0 || button.X+button.W > tc.width || button.Y+button.H > 480 {
			t.Fatalf("%+v: title=%+v button=%+v", tc, title, button)
		}
		if (button.Y >= title.Y+title.H) != tc.wrapped || (!tc.wrapped && button.X < title.X+title.W) {
			t.Fatalf("unexpected reflow at %+v: title=%+v button=%+v", tc, title, button)
		}
		if err := tt.Click("Edit"); err != nil || clicks != i+1 {
			t.Fatalf("%+v: clicks=%d err=%v", tc, clicks, err)
		}
	}
	if mounts != 1 || len(tt.Untracked()) != 0 || len(tt.StaticEffects()) != 0 {
		t.Fatalf("mounts=%d untracked=%v static=%v", mounts, tt.Untracked(), tt.StaticEffects())
	}
}

// TestRowsContentWrapPreservesWords checks that narrow panes inside wide windows
// wrap trailing controls onto a second line instead of crushing the title column.
func TestRowsContentWrapPreservesWords(t *testing.T) {
	var mounts int
	tt := ui.NewTester(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			// Simulate a split settings sheet with a 220 pt side navigation rail
			// inside a desktop window wider than 600 pt.
			ui.Box().Style(s.Width(220), s.NoShrink(true), s.Height(s.Fill))
			PageColumn("split-settings", 0, func() {
				rows := &Rows{}
				rows.List("network", func(r *Rows) {
					r.Content("wide-ctrl", "Network assistant", func() {
						ui.Box().Label("wide-tile").Style(s.Width(tileSize), s.Height(tileSize), s.NoShrink(true))
					}, func() {
						mounts++
						ui.Text("Connect via local network assistant").Label("wide-title").Style(s.FontWeight(500))
						ui.Text("Automatically discover and route local services.").Label("wide-about").Style(s.FontSize(sizeSmall))
					}, func() {
						ui.Box().Label("wide-badge").Style(s.Width(260), s.Height(24), s.NoShrink(true))
						ui.Box().Label("wide-switch").Style(s.Width(44), s.Height(24), s.NoShrink(true))
					})
					r.Content("compact-ctrl", "Auto start", func() {
						ui.Box().Label("compact-tile").Style(s.Width(tileSize), s.Height(tileSize), s.NoShrink(true))
					}, func() {
						ui.Text("Launch on sign in").Label("compact-title").Style(s.FontWeight(500))
					}, func() {
						ui.Box().Label("compact-switch").Style(s.Width(44), s.Height(24), s.NoShrink(true))
					})
					r.Content("no-leading", "Compact field", nil, func() {
						ui.Text("No leading icon").Label("nolead-title").Style(s.FontWeight(500))
					}, nil)
				})
			})
		})
	}, 760, 480)
	defer tt.Close()

	// At 760 pt and 680 pt total width (window > 600 pt, split pane ~540/460 pt),
	// leading(32) + gap(14) + words(180) + gap(14) + control(312) exceeds inner row width.
	// Control wraps below words while words fills the rest of line 1 (>= 180 pt).
	for _, winW := range []float32{760, 680} {
		tt.Resize(winW, 480)
		tt.Frame()
		wideTile, ok0 := tt.Find("wide-tile")
		wideTitle, ok1 := tt.Find("wide-title")
		wideAbout, ok1b := tt.Find("wide-about")
		wideBadge, ok2 := tt.Find("wide-badge")
		wideSwitch, ok3 := tt.Find("wide-switch")
		compactTitle, ok4 := tt.Find("compact-title")
		compactSwitch, ok5 := tt.Find("compact-switch")
		if !ok0 || !ok1 || !ok1b || !ok2 || !ok3 || !ok4 || !ok5 {
			t.Fatalf("width %v: missing elements", winW)
		}
		if wideTitle.W < rowWordsMinW {
			t.Errorf("width %v: split pane crushed wide-title width to %.1f (want >= %d)", winW, wideTitle.W, rowWordsMinW)
		}
		// Words should grow to use the full space next to the leading tile on line 1.
		wantLine1Words := compactSwitch.X + compactSwitch.W - (wideTile.X + wideTile.W + 14)
		if wideTitle.W < wantLine1Words-2 {
			t.Errorf("width %v: wide-title did not expand on line 1: got %.1f want ~%.1f", winW, wideTitle.W, wantLine1Words)
		}
		if wideBadge.Y < wideAbout.Y+wideAbout.H {
			t.Errorf("width %v: wide control did not wrap below words: about=%+v badge=%+v", winW, wideAbout, wideBadge)
		}
		// Wrapped control aligns flush with the trailing edge of single-line controls.
		if got, want := wideSwitch.X+wideSwitch.W, compactSwitch.X+compactSwitch.W; got < want-1 || got > want+1 {
			t.Errorf("width %v: wrapped control trailing edge %.1f != single-line trailing edge %.1f", winW, got, want)
		}
		// Compact switch stays on one line beside words.
		if compactTitle.W < rowWordsMinW {
			t.Errorf("width %v: compact-title width %.1f < %d", winW, compactTitle.W, rowWordsMinW)
		}
		if compactSwitch.Y >= compactTitle.Y+compactTitle.H {
			t.Errorf("width %v: compact control unexpectedly wrapped: title=%+v switch=%+v", winW, compactTitle, compactSwitch)
		}
	}

	// At a wide desktop window (1120 pt -> 720 pt bounded column, ~686 pt inner row),
	// leading(32) + gap(14) + words(180) + gap(14) + control(312) = 552 <= 686 fits on one row.
	tt.Resize(1120, 480)
	tt.Frame()
	wideTitle, _ := tt.Find("wide-title")
	wideAbout, _ := tt.Find("wide-about")
	wideBadge, _ := tt.Find("wide-badge")
	wideSwitch, _ := tt.Find("wide-switch")
	if wideTitle.W < rowWordsMinW {
		t.Errorf("wide desktop wide-title width %.1f < %d", wideTitle.W, rowWordsMinW)
	}
	if wideBadge.Y >= wideAbout.Y+wideAbout.H {
		t.Errorf("wide control wrapped despite ample row width: about=%+v badge=%+v", wideAbout, wideBadge)
	}
	if wideBadge.X < wideTitle.X+wideTitle.W {
		t.Errorf("wide control overlapped title column: title=%+v badge=%+v", wideTitle, wideBadge)
	}
	if wideSwitch.Y != wideBadge.Y {
		t.Errorf("control children unexpectedly split on wide desktop: badge=%+v switch=%+v", wideBadge, wideSwitch)
	}

	// On a narrow split pane (560 pt window -> 340 pt pane -> ~258 pt inner row),
	// the control group itself wraps internally (badge 260 + switch 44 > 258) rather
	// than crushing words or overflowing horizontally.
	tt.Resize(560, 520)
	tt.Frame()
	wideTitle, _ = tt.Find("wide-title")
	wideBadge, _ = tt.Find("wide-badge")
	wideSwitch, _ = tt.Find("wide-switch")
	if wideTitle.W < rowWordsMinW {
		t.Errorf("narrow pane crushed wide-title width to %.1f (want >= %d)", wideTitle.W, rowWordsMinW)
	}
	if wideSwitch.Y < wideBadge.Y+wideBadge.H {
		t.Errorf("control children did not wrap internally on narrow pane: badge=%+v switch=%+v", wideBadge, wideSwitch)
	}

	if mounts != 1 || len(tt.Untracked()) != 0 || len(tt.StaticEffects()) != 0 || len(tt.OwnedWrites()) != 0 {
		t.Fatalf("mounts=%d untracked=%v static=%v writes=%v", mounts, tt.Untracked(), tt.StaticEffects(), tt.OwnedWrites())
	}
}
