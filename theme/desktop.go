package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Theme applies a concrete palette to a copy of the matching MyGo defaults.
// Notes: MyGo uses AccentText on filled buttons. Palette.AccentText is ink for a plain surface.
func (p Palette) Theme(dark bool) *ui.Theme {
	base := ui.LightTheme()
	if dark {
		base = ui.DarkTheme()
	}
	t := *base
	t.Background, t.Surface, t.Border = p.Pane, p.Base, p.Border
	t.Text, t.TextMuted = p.Text, p.Muted
	t.Accent, t.AccentText = p.Accent, p.OnAccent
	shade := s.RGB(0, 0, 0)
	if p.OnAccent == shade {
		shade = s.RGB(255, 255, 255)
	}
	t.AccentHover, t.AccentPressed = p.Accent.Mix(shade, .08), p.Accent.Mix(shade, .16)
	t.Selection, t.Focus = p.Accent.Alpha(.25), p.Accent.Alpha(.55)
	t.Success, t.Warning, t.Danger = p.Success, p.Warning, p.Danger
	return &t
}
