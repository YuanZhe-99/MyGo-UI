// Package theme provides accessible text roles separate from decorative colors.
package theme

import (
	"math"

	s "github.com/egoist/mygo/style"
)

// AccentSpec supplies the host's light and dark brand colors.
type AccentSpec struct{ Light, Dark s.Color }

// Palette describes one concrete appearance for drawing and validation.
type Palette struct{ Base, Pane, Border, Text, Muted, Accent, OnAccent, AccentText, Success, SuccessDot, Warning, WarningDot, Danger, DangerDot s.Color }

// BaseColor returns the themed OS-specific backdrop token.
func BaseColor(goos string) s.Color {
	if goos == "darwin" {
		return s.LightDark(s.Hex("#ECECEF"), s.Hex("#1B1B1F"))
	}
	return s.LightDark(s.Hex("#F3F3F5"), s.Hex("#111113"))
}

// Contrast computes WCAG relative contrast after compositing text over a solid surface.
func Contrast(fg, bg s.Color) float64 {
	linear := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= .04045 {
			return x / 12.92
		}
		return math.Pow((x+.055)/1.055, 2.4)
	}
	lum := func(c s.Color) float64 { return .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B) }
	a, b := lum(fg.Over(bg)), lum(bg)
	return (max(a, b) + .05) / (min(a, b) + .05)
}

// Desktop resolves one platform and appearance, correcting low contrast label colors.
func Desktop(goos string, dark bool, brand AccentSpec) Palette {
	light, night, _ := BaseColor(goos).Pair()
	p := Palette{Base: light, Pane: s.Hex("#FFFFFF"), Text: s.Hex("#18181B"), Muted: s.Hex("#52525B"), Border: s.RGBA(24, 24, 27, .11), Accent: brand.Light, SuccessDot: s.Hex("#16A34A"), WarningDot: s.Hex("#D97706"), DangerDot: s.Hex("#E02424")}
	if dark {
		p.Base = night
		p.Pane = s.Hex("#18181B")
		p.Text = s.Hex("#FAFAFA")
		p.Muted = s.Hex("#A1A1AA")
		p.Accent = brand.Dark
		p.Border = s.RGBA(255, 255, 255, .095)
	}
	if !p.Accent.IsSet() {
		p.Accent = s.Hex("#2563EB")
	}
	p.Accent = p.Accent.Over(p.Pane)
	p.OnAccent = s.Hex("#FFFFFF")
	if Contrast(p.OnAccent, p.Accent) < 4.5 {
		p.OnAccent = s.Hex("#000000")
	}
	label := func(c s.Color) s.Color {
		badge := c.Alpha(.12).Over(p.Pane)
		for i := 0; i < 20 && (Contrast(c, p.Pane) < 4.5 || Contrast(c, p.Base) < 4.5 || Contrast(c, badge) < 4.5); i++ {
			c = c.Mix(p.Text, .15)
		}
		return c
	}
	p.AccentText = label(p.Accent)
	p.Success = label(p.SuccessDot)
	p.Warning = label(p.WarningDot)
	p.Danger = label(p.DangerDot)
	return p
}

// AssertPaletteContrast reports inaccessible foreground/surface combinations.
func AssertPaletteContrast(t interface {
	Helper()
	Errorf(string, ...any)
}, p Palette) {
	t.Helper()
	for name, c := range map[string]s.Color{"text": p.Text, "muted": p.Muted, "accent": p.AccentText, "success": p.Success, "warning": p.Warning, "danger": p.Danger} {
		for _, surface := range []s.Color{p.Base, p.Pane} {
			if v := Contrast(c, surface); v < 4.5 {
				t.Errorf("%s contrast %.2f on %v", name, v, surface)
			}
		}
	}
	if v := Contrast(p.OnAccent, p.Accent); v < 4.5 {
		t.Errorf("on-accent contrast %.2f", v)
	}
}
