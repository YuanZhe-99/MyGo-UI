package forms

import (
	"slices"

	"github.com/YuanZhe-99/MyGo-UI/reactive"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	sheetInset   = 64
	sheetTop     = 48
	sheetBottom  = 32
	sheetHead    = 52
	navWidth     = 240
	compactWidth = 760
	fieldWidth   = 224
	fieldMin     = 216
)

// Panel describes one preferences view. The host owns all strings, icons, data and actions.
// Navigation receives a callback to return from the compact directory after choosing a page.
type Panel struct {
	Title, CloseLabel     string
	CloseIcon, MenuIcon   *ui.SVG
	Dismiss               func()
	Caption, Search, Page func()
	Navigation            func(done func())
}

// Preferences mounts a protected modal for the lifetime of its enclosing Show branch.
// Only the top strip moves the window. The scrim swallows presses without discarding edits.
func Preferences(p Panel) {
	c := ui.Current()
	size := c.Size()
	compact := func() bool { return size.Get().Width < compactWidth }
	menu := ui.NewSignal(false)
	done := func() { menu.Set(false) }
	ui.Watch(compact, func(bool, bool) { done() })
	margin := func() float32 { return min(sheetInset, max(12, (size.Get().Width-720)/2)) }
	ui.Overlay(func() {
		back := ui.Box().Key("settings-backdrop").Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Background(s.RGBA(0, 0, 0, .4))).Modal()
		back.OverlayShortcut(0, ui.KeyEscape, func() {
			if menu.Peek() {
				done()
				return
			}
			p.Dismiss()
		})
		back.Children(func() {
			ui.Box().Key("settings-drag").Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Height(sheetTop)).DragWindow()
			ui.Column().Key("sheet").Role(ui.RoleDialog).Label(p.Title).Style(s.Position(s.Absolute), s.Left(margin), s.Right(margin), s.Top(sheetTop), s.Bottom(func() float32 { return min(sheetBottom, max(8, size.Get().Height-448)) }), s.Background(s.Palette.Background), s.Radius(14), s.Overflow(s.Clip), s.Shadow(s.BoxShadow{Y: 10, Blur: 30, Color: s.RGBA(0, 0, 0, .36)})).Children(func() {
				ui.Row().Key("sheet-head").Style(s.Height(sheetHead), s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 12, 0, 20), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Show(compact, func() {
						ui.ButtonBase().Key("sheet-menu").Label(p.Title).Style(s.Align(s.Center), s.Padding(6), s.Radius(7), s.Hover(s.Background(s.Palette.SurfaceHover))).OnClick(func() { menu.Set(!menu.Peek()) }).Children(func() {
							ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
								if p.MenuIcon != nil {
									ui.Icon(p.MenuIcon).Style(s.Size(16))
								}
								ui.Text(p.Title).Style(s.FontSize(16), s.FontWeight(s.Bold))
							})
						})
					}, func() { ui.Text(p.Title).Level(1).Style(s.FontSize(16), s.FontWeight(s.Bold)) })
					ui.Box().Style(s.Grow(1))
					IconButton("sheet-close", p.CloseLabel, p.CloseIcon, nil, p.Dismiss)
				})
				ui.Divider()
				ui.Row().Key("sheet-body").Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
					ui.Show(func() bool { return !compact() || menu.Get() }, func() {
						ui.Column().Style(s.NoShrink(true), s.Width(navWidth), s.When(compact, s.Width(s.Fill)), s.Padding(14, 12), s.Gap(6), s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
							if p.Search != nil {
								p.Search()
							}
							ui.ScrollView().Key("sheet-nav").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Gap(2)).Children(func() { p.Navigation(done) })
						})
					})
					ui.Show(func() bool { return !compact() || !menu.Get() }, func() {
						ui.Column().Key("sheet-page").Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Align(s.Stretch)).Children(p.Page)
					})
				})
			})
			if p.Caption != nil {
				p.Caption()
			}
		})
	})
}

// IconButton builds a labeled desktop tool with common hover, selection and focus geometry.
func IconButton(key, title string, icon *ui.SVG, active func() bool, click func()) ui.Element {
	b := ui.ButtonBase().Key(key).Group().Label(title).Tooltip(title).Style(s.Size(28), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(7), s.Hover(s.Background(s.Palette.SurfaceHover)))
	if click != nil {
		b.OnClick(click)
	}
	if active != nil {
		b.Style(s.When(active, s.Background(s.Palette.SurfaceHover)))
	}
	b.Children(func() {
		if icon != nil {
			ic := ui.Icon(icon).Style(s.Size(16), s.TextColor(s.Palette.TextMuted), s.GroupHover(s.TextColor(s.Palette.Text)))
			if active != nil {
				ic.Style(s.When(active, s.TextColor(s.Palette.Text)))
			}
		} else {
			ui.Text(title).Style(s.SingleLine(true))
		}
	})
	return b
}

// NavGroup labels related destinations in a preferences directory.
func NavGroup(title string) {
	ui.Text(title).Style(s.FontSize(sizeSmall), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.Padding(14, 10, 6, 10))
}

// NavItem presents one destination with a checked state independent of the accent color.
func NavItem(key, title string, icon *ui.SVG, selected func() bool, click func()) ui.Element {
	b := ui.ButtonBase().Key(key).Label(title).Tooltip(title).Selected(selected).Style(
		s.Width(s.Fill), s.Height(32), s.NoShrink(true), s.Radius(8), s.Padding(0, 10),
		s.Hover(s.Background(s.Palette.SurfaceHover.Alpha(.6))),
		s.Checked(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.When(selected, s.Background(s.Palette.SurfaceHover)),
	).OnClick(click)
	b.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ink := s.Of(s.TextColor(s.Palette.TextMuted), s.When(selected, s.TextColor(s.Palette.Text)))
			if icon != nil {
				ui.Icon(icon).Style(s.Size(navIconSize), s.NoShrink(true), ink)
			}
			ui.Text(title).Style(ink, s.When(selected, s.FontWeight(s.Bold)), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
		})
	})
	return b
}

// PageHeading gives a page a consistent heading and an optional short explanation.
func PageHeading(title, about string) {
	ui.Text(title).Level(2).Style(s.FontSize(20), s.FontWeight(s.Bold), s.MarginTop(14))
	if about != "" {
		ui.Text(about).Style(s.TextColor(s.Palette.TextMuted), s.MarginTop(4))
	}
}

// Field aligns a selection or input with adjacent fields using this row's measured width.
// A narrow column stacks under the text without remounting its editable control.
func (r *Rows) Field(key string, icon *ui.SVG, title, about string, control func()) {
	r.Line()
	el := ui.Row().Key(key).Style(s.Width(s.Fill), s.MinHeight(rowMinH), s.Padding(9, 16), s.Gap(14), s.Align(s.Center))
	r.focusRow(el, title, true)
	el.Children(func() {
		if icon != nil {
			Tile(icon)()
		}
		line := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(14))
		size := line.Size()
		narrow := func() bool { w := size.Get().Width; return w > 0 && w < fieldMin+rowWordsMinW+14 }
		line.Style(s.When(narrow, s.Direction(s.Vertical), s.Align(s.Stretch), s.Gap(8))).Children(func() {
			ui.Column().Style(s.MinWidth(0), s.Gap(2), s.Grow(1), s.When(narrow, s.Grow(0))).Children(func() {
				ui.Text(title).Style(s.FontWeight(500))
				if about != "" {
					ui.Text(about).Style(s.FontSize(sizeSmall), s.TextColor(s.Palette.TextMuted))
				}
			})
			ui.Column().Style(s.NoShrink(true), s.MinWidth(0), s.Width(func() float32 { return max(fieldMin, min(fieldWidth, size.Get().Width-rowWordsMinW-14)) }), s.When(narrow, s.Width(s.Fill))).Children(control)
		})
	})
}

// Choices displays equal segments or a compact select when the measured labels do not fit.
// Both forms edit the same signal, retaining keyboard controls and the selected value.
func Choices(key, title string, selected *ui.Signal[int], labels []string, change func(int)) {
	if len(labels) == 0 {
		return
	}
	box := ui.Column().Key(key).Style(s.Width(s.Fill), s.MinWidth(0))
	size := box.Size()
	box.Children(func() {
		var widths []ui.Reader[ui.Size]
		ui.Column().Style(s.Position(s.Absolute), s.Invisible(true), s.Align(s.Start), s.Left(0), s.Top(0)).Children(func() {
			for _, text := range labels {
				widths = append(widths, ui.Text(text).Style(s.SingleLine(true), s.NoWrap(true)).Size())
			}
		})
		compact := func() bool {
			w := size.Get().Width
			var text float32
			for _, read := range widths {
				text = max(text, read.Get().Width)
			}
			return len(labels) > 3 || w > 0 && text > 0 && float32(len(labels))*(text+14)+4 > w
		}
		ui.Show(compact, func() {
			value := reactive.SyncedSignal(func() string { return labels[min(max(selected.Get(), 0), len(labels)-1)] })
			ui.Select(value, labels).Label(title).Style(s.Width(s.Fill)).OnChange(func() {
				if i := slices.Index(labels, value.Peek()); i >= 0 {
					selected.Set(i)
					change(i)
				}
			})
		}, func() {
			ch := ui.Segmented(selected, labels...).FillEqually()
			ch.Label(title)
			for i := range labels {
				ch.Choice(i).Style(s.Padding(4, 6))
			}
			ch.OnChange(func() { change(selected.Peek()) })
		})
	})
}

// LanguageSelect keeps the system choice separate from the active locale. Tags are supplied in display order.
func LanguageSelect(key, title, system string, tags []string, current func() string, apply func(string)) ui.Element {
	value := reactive.SyncedSignal(current)
	names := func(tag string) string {
		if tag == "" {
			return system
		}
		return i18n.Autonym(tag)
	}
	return ui.SelectNamed(value, append([]string{""}, tags...), names).Key(key).Label(title).Style(s.Width(s.Fill)).OnChange(func() { apply(value.Peek()) })
}
