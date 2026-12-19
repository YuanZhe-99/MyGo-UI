package mobile

import (
	"github.com/YuanZhe-99/MyGo-UI/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
)

const (
	m3TopBarH   float32 = 64 // a top app bar
	m3BtnRadius float32 = 20 // pill buttons
	m3Pad       float32 = 16 // a screen's content from its sides
)

// TopBar draws a heading between optional leading and trailing actions.
func TopBar[V ui.StringValue](mc theme.MaterialColors, title V, leading, trailing func()) {
	left, right := m3Pad, m3Pad
	if leading != nil {
		left = 4
	}
	if trailing != nil {
		right = 8
	}
	ui.Row().Key("m3-top").Style(s.Width(s.Fill), s.Height(m3TopBarH), s.NoShrink(true), s.Padding(0, right, 0, left), s.Gap(4), s.Background(mc.Surface), s.Align(s.Center)).Children(func() {
		if leading != nil {
			leading()
		}
		ui.Text(title).Style(s.FontSize(22), s.FontWeight(600), s.TextColor(mc.OnSurface), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0), s.Margin(0, 0, 0, 4)).Role(ui.RoleHeading).Level(1)
		if trailing != nil {
			ui.Row().Style(s.Align(s.Center), s.Gap(0)).Children(trailing)
		}
	})
}

// IconButton is a round 48 dp icon button with a ripple.
func IconButton(key string, icon *ui.SVG, label string, fg, bg s.Color, onClick func()) ui.Element {
	b := ui.ButtonBase().Key(key).Style(s.Width(48), s.Height(48), s.Background(bg), s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip), M3Morph(24)).Label(label).Tooltip(label)
	if onClick != nil {
		b.OnClick(onClick)
	}
	mobile.Ink(b)
	b.Children(func() { ui.Icon(icon).Style(s.Width(22), s.Height(22), s.TextColor(fg)) })
	return b
}

// Button is a pill button: filled (the primary action), tonal, or text.
type ButtonKind int

const (
	Filled ButtonKind = iota
	Tonal
	Text
)

// evalBoolValue separates static options from reactive button state.
func evalBoolValue[B ui.BoolValue](v B) (fn func() bool, constant bool, val bool) {
	switch x := any(v).(type) {
	case bool:
		return func() bool { return x }, true, x
	case func() bool:
		return x, false, false
	case *ui.Signal[bool]:
		return x.Get, false, false
	case *ui.Memo[bool]:
		return x.Get, false, false
	default:
		return func() bool { return false }, true, false
	}
}

// evalStringValue separates a fixed label from a live translation.
func evalStringValue[V ui.StringValue](v V) (fn func() string, constant bool, val string) {
	switch x := any(v).(type) {
	case string:
		return func() string { return x }, true, x
	case func() string:
		return x, false, ""
	case *ui.Signal[string]:
		return x.Get, false, ""
	case *ui.Memo[string]:
		return x.Get, false, ""
	default:
		return func() string { return "" }, true, ""
	}
}

// Button draws a pill button of a kind and invokes onClick when tapped.
func Button[V ui.StringValue, B ui.BoolValue](mc theme.MaterialColors, key string, label V, kind ButtonKind, disabled B, onClick func()) {
	baseBg, baseFg := mc.Primary, mc.OnPrimary
	switch kind {
	case Tonal:
		baseBg, baseFg = mc.SecondaryContainer, mc.OnSecondaryContainer
	case Text:
		baseBg, baseFg = s.Transparent, mc.PrimaryText
	}
	disBg, disFg := baseBg, mc.OnSurface.Alpha(0.38)
	if kind != Text {
		disBg = mc.OnSurface.Alpha(0.12)
	}
	pad := float32(24)
	if kind == Text {
		pad = 12
	}

	disFn, isConst, constDis := evalBoolValue(disabled)
	bgAttr := s.Background(baseBg)
	fgAttr := s.TextColor(baseFg)
	if isConst {
		if constDis {
			bgAttr = s.Background(disBg)
			fgAttr = s.TextColor(disFg)
		}
	} else {
		bgAttr = s.Background(func() s.Color {
			if disFn() {
				return disBg
			}
			return baseBg
		})
		fgAttr = s.TextColor(func() s.Color {
			if disFn() {
				return disFg
			}
			return baseFg
		})
	}
	b := ui.ButtonBase().Key(key).Style(s.Height(40), s.Padding(0, pad, 0, pad), bgAttr, s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip), M3Morph(m3BtnRadius)).
		Disabled(disabled).Label(label)
	if onClick != nil {
		b.OnClick(onClick)
	}
	mobile.Ink(b)
	b.Children(func() {
		ui.Text(label).Style(s.FontSize(14), s.FontWeight(500), fgAttr, s.SingleLine(true))
	})
}
