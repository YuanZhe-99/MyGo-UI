package chrome

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"runtime"
)

// OwnWindowButtons indicates that the host draws the caption controls.
const OwnWindowButtons = runtime.GOOS == "windows" || runtime.GOOS == "linux"
const (
	winButtonW = 40
	winButtonH = 30
	winGlyph   = 10
)

var (
	scrimGlyph     = s.RGB(244, 245, 247)
	scrimHover     = s.RGBA(255, 255, 255, .14)
	closeHover     = s.RGB(196, 43, 28)
	closeHoverText = s.RGB(255, 255, 255)
)

// Caption contains the translated labels or vector glyphs of one window.
type Caption[T any] struct{ Minimize, Maximize, Restore, Close T }

// WindowButtons mounts the platform caption controls, including native Snap Layouts.
// Inputs: win may be nil in offscreen renderers. Call from the owning window.
func WindowButtons(key string, win *mygo.Window, onScrim bool, labels Caption[string], icons Caption[*ui.SVG]) {
	if !OwnWindowButtons {
		return
	}
	maximized := ui.NewSignal(win != nil && win.IsMaximized())
	if win != nil {
		c := ui.Current()
		ui.Watch(c.Size().Get, func(_, _ ui.Size) {
			if m := win.IsMaximized(); maximized.Peek() != m {
				maximized.Set(m)
			}
		})
	}
	button := func(name string, glyph *ui.SVG, label string, onClick func()) ui.Element {
		fg, hover, hoverFg := s.Palette.TextMuted, s.Palette.SurfaceHover, s.Palette.Text
		if onScrim {
			fg, hover, hoverFg = scrimGlyph, scrimHover, scrimGlyph
		}
		if name == "close" {
			hover, hoverFg = closeHover, closeHoverText
		}
		b := ui.ButtonBase().Key(key+"-"+name).Group().
			Style(s.Width(winButtonW), s.Height(winButtonH), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
				s.Hover(s.Background(hover))).
			Label(label).Tooltip(label).OnClick(onClick)
		b.Children(func() {
			ui.Icon(glyph).Style(s.Width(winGlyph), s.Height(winGlyph), s.TextColor(fg), s.GroupHover(s.TextColor(hoverFg)))
		})
		return b
	}
	if !onScrim {
		ui.Box().Style(s.Width(1), s.Height(18), s.NoShrink(true), s.Margin(0, 6), s.Background(s.Palette.Border))
	}
	ui.Row().Key(key+"-group").Style(s.Gap(4), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		button("min", icons.Minimize, labels.Minimize, func() {
			if win != nil {
				win.Minimize()
			}
		})
		toggleMax := func() {
			if win == nil {
				return
			}
			if win.IsMaximized() {
				win.Unmaximize()
				maximized.Set(false)
			} else {
				win.Maximize()
				maximized.Set(true)
			}
		}
		ui.Show(maximized, func() {
			button("max", icons.Restore, labels.Restore, toggleMax).MaximizeButton()
		}, func() {
			button("max", icons.Maximize, labels.Maximize, toggleMax).MaximizeButton()
		})
		button("close", icons.Close, labels.Close, func() {
			if win != nil {
				win.Close()
			}
		})
	})
}

// PanelButtons places a single caption group inside the active modal layer, above its drag strip.
func PanelButtons(key string, at func() (float32, float32), buttons func(string, bool)) {
	if !OwnWindowButtons {
		return
	}
	ui.Row().Key(key).Style(s.Position(s.Absolute), s.Top(func() float32 { top, _ := at(); return top }), s.Right(func() float32 { _, right := at(); return right })).Children(func() { buttons(key, true) })
}

// ScrimWindowButtons keeps the caption controls above a visible modal backdrop.
func ScrimWindowButtons(key string, open *ui.Signal[bool], at func() (float32, float32), buttons func(string, bool)) {
	if !OwnWindowButtons {
		return
	}
	ui.Show(open, func() {
		ui.Overlay(func() { PanelButtons(key, at, buttons) })
	})
}
