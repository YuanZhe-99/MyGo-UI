package forms

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	listRadius   = 12
	rowMinH      = 54
	tileSize     = 32
	rowWordsMinW = 150
	narrowW      = 600
	blockIndent  = 62
	gap          = 12
	sizeSmall    = 12
	navIconSize  = 16
)

// Rows inserts dividers between controls and forwards each hit to the host's focus binding.
type Rows struct {
	Count int
	Focus func(ui.Element, string, bool)
	// Dividers lets the layout separate dynamic siblings, including custom blocks.
	Dividers bool
}

// focusRow marks the mounted row or heading as a search destination.
func (r *Rows) focusRow(el ui.Element, title string, tint bool) {
	if r.Focus != nil {
		r.Focus(el, title, tint)
	}
}

// tileBackground selects the neutral fill behind a row icon.
func tileBackground() s.Color { return s.LightDark(s.RGBA(9, 9, 11, .045), s.RGBA(255, 255, 255, .06)) }

// Section draws a heading, an optional trailing control and a rounded list.
func (r *Rows) Section(key, title string, aside func(), body func(r *Rows)) {
	r.Heading(key, title, aside)
	r.List(key, body)
}

// Heading draws a search target above a custom panel or group of rows.
func (r *Rows) Heading(key, title string, aside func()) {
	head := ui.Row().Key(key+"-head").Style(s.Width(s.Fill), s.MinHeight(28), s.Align(s.Center), s.Padding(18, 4, 8, 4), s.Gap(gap))
	r.focusRow(head, title, false)
	head.Children(func() {
		ui.Text(title).Style(s.FontSize(sizeSmall), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.Grow(1))
		if aside != nil {
			aside()
		}
	})
}

// List is a section's rounded list of rows without its head (a dialog
// whose title already says what the rows are).
func (r *Rows) List(key string, body func(r *Rows)) {
	bg := s.LightDark(s.Palette.Background, s.Palette.Surface)
	list := ui.Column().Key(key).Style(s.Width(s.Fill), s.Radius(listRadius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(bg), s.Overflow(s.Clip))
	if r.Dividers {
		list.Style(s.Gap(1)).Dividers(s.Rule{Width: 1, Color: s.Palette.Border})
	}
	list.Children(func() {
		body(&Rows{Focus: r.Focus, Dividers: r.Dividers})
	})
}

// Line draws the divider above every row but the first.
func (r *Rows) Line() {
	if r.Dividers {
		return
	}
	if r.Count > 0 {
		ui.Box().Style(s.Height(1), s.Width(s.Fill), s.NoShrink(true), s.Background(s.Palette.Border))
	}
	r.Count++
}

// Row shows one setting with its optional icon, its title, one
// sentence (muted unless col is set), and its control on the right (nil
// for none).
func (r *Rows) Row(key string, icon *ui.SVG, title, about string, control func()) {
	r.RowIn(key, icon, title, about, s.Color{}, control)
}

// RowIn is row with its sentence in col. In a narrow window (a phone) a
// control that does not fit beside the words wraps onto a line of its own
// (a field), while a small one (a switch) stays at the end.
func (r *Rows) RowIn(key string, icon *ui.SVG, title, about string, col s.Color, control func()) {
	r.Content(key, title, Tile(icon), func() {
		ui.Text(title).Style(s.FontWeight(500))
		if about != "" {
			if !col.IsSet() {
				col = s.Palette.TextMuted
			}
			ui.Text(about).Style(s.FontSize(sizeSmall), s.TextColor(col))
		}
	}, control)
}

// Tile returns an optional leading glyph in the standard rounded tile.
func Tile(icon *ui.SVG) func() {
	if icon == nil {
		return nil
	}
	return func() {
		ui.Box().Style(s.Width(tileSize), s.Height(tileSize), s.NoShrink(true), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.Background(tileBackground())).Children(func() {
			ui.Icon(icon).Style(s.Width(navIconSize), s.Height(navIconSize), s.TextColor(s.Palette.TextMuted))
		})
	}
}

// Content preserves responsive wrapping and focus for custom avatars and popovers.
// Inputs: words renders the title and description. Leading and control are optional.
func (r *Rows) Content(key, title string, leading, words, control func()) {
	c := ui.Current()
	r.Line()
	narrow := func() bool { return c.Size().Get().Width < narrowW }
	e := ui.Row().Key(key).Style(s.Width(s.Fill), s.MinHeight(rowMinH), s.Padding(9, 16), s.Gap(14), s.Align(s.Center), s.Wrap(narrow))
	r.focusRow(e, title, true)
	e.Children(func() {
		if leading != nil {
			leading()
		}
		ui.Column().Style(s.Dynamic(func() s.Attr {
			if narrow() {
				return s.Of(s.Grow(1), s.MinWidth(rowWordsMinW), s.Basis(0), s.Gap(2))
			}
			return s.Of(s.Grow(1), s.MinWidth(0), s.Gap(2))
		})).Children(words)
		if control == nil {
			return
		}
		ui.Row().Style(s.Dynamic(func() s.Attr {
			if narrow() {
				return s.Of(s.Grow(1), s.Justify(s.End), s.Align(s.Center), s.Gap(8))
			}
			return s.Of(s.Align(s.Center), s.Gap(8), s.NoShrink(true))
		})).Children(control)
	})
}

// Block is free content under the row before it, lined up with its words:
// a text area, a list or a form.
func (r *Rows) Block(key string, body func()) {
	ui.Column().Key(key).Style(s.Width(s.Fill), s.Padding(0, 16, 14, blockIndent), s.Gap(8)).Children(body)
}
