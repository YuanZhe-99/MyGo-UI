package forms

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"time"
)

// ModeChoice describes one host-defined mode and its visible explanation.
type ModeChoice[T comparable] struct {
	Value                   T
	Key, Title, Description string
	Icon                    *ui.SVG
	Help                    func()
}

// RunModeSection renders the three modes with an optional upgrade strip and additional controls.
// Inputs: choose and active render the host's current or switch controls for each mode.
func RunModeSection[T comparable](rows *Rows, key, title string, modes []ModeChoice[T], current T, active, choose func(T), extra func(*Rows), upgrade func()) {
	rows.Section(key, title, nil, func(r *Rows) {
		for _, m := range modes {
			r.Content(m.Key, m.Title, Tile(m.Icon), func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
					ui.Text(m.Title).Style(s.FontWeight(500), s.MinWidth(0))
					if m.Help != nil {
						m.Help()
					}
				})
				if m.Description != "" {
					ui.Text(m.Description).Style(s.FontSize(sizeSmall), s.TextColor(s.Palette.TextMuted))
				}
			}, func() {
				if m.Value == current {
					active(m.Value)
				} else {
					choose(m.Value)
				}
			})
		}
		if extra != nil {
			extra(r)
		}
	})
	if upgrade != nil {
		upgrade()
	}
}

// ScopeTag displays a localized scope and an optional explanation.
func ScopeTag(label, help string, ink s.Color) {
	el := ui.Row().Style(s.Radius(8), s.Padding(2, 6), s.Background(ink.Alpha(.10)), s.Align(s.Center))
	if help != "" {
		el.Tooltip(help)
	}
	el.Children(func() { ui.Text(label).Style(s.TextColor(ink), s.FontSize(sizeSmall), s.SingleLine(true)) })
}

// Info attaches an accessible help tooltip to a focusable information glyph.
func Info(key, explanation string, icon *ui.SVG) {
	ui.ButtonBase().Key(key).Tooltip(explanation).Label(explanation).Children(func() {
		ui.Icon(icon).Style(s.Width(navIconSize), s.Height(navIconSize), s.TextColor(s.Palette.TextMuted))
	})
}

// CommandPalette binds the platform command shortcut and scopes its input to the modal.
// Inputs: enabled lets a host with other modal layers suppress activation.
func CommandPalette(open *ui.Signal[bool], enabled func() bool, body func(back, panel ui.Element)) {
	ui.Shortcut(ui.Cmd, ui.KeyK, func() {
		if open.Peek() || enabled == nil || enabled() {
			open.Set(!open.Peek())
		}
	})
	ui.DialogBase(open, func(back, panel ui.Element) {
		back.OverlayShortcut(ui.Cmd, ui.KeyK, func() { open.Set(false) })
		body(back, panel)
	})
}

// ToastManager mounts one top-level overlay for every distinct notification.
// Inputs: remaining returns zero to skip an expired or empty notification.
// Side effects: replacement or unmount cancels the old timer before it can clear another message.
func ToastManager[T comparable](current func() T, remaining func(T) time.Duration, clear func(T), render func(T)) {
	c := ui.Current()
	ui.DynamicOn(current, func(v T) {
		d := remaining(v)
		if d <= 0 {
			return
		}
		cancel := c.After(d, func() {
			if ui.Untrack(current) == v {
				clear(v)
			}
		})
		ui.OnCleanup(cancel)
		ui.Overlay(func() { render(v) })
	})
}

// Slot sets the alignment and leading of a stable-width text cell.
type Slot struct {
	End, Shrink bool
	Leading     float32
}

// FixedText reserves the largest of the supplied labels to avoid moving adjacent controls.
func FixedText(room []string, text func() string, o Slot, st ...s.Attr) {
	box := ui.Box().Style(s.NoShrink(true))
	if o.Shrink {
		box.Style(s.Shrink(1), s.MinWidth(0), s.Overflow(s.ClipX))
	}
	box.Children(func() {
		align := s.Start
		if o.End {
			align = s.End
		}
		size := ui.Text(text).Style(st...).Style(s.SingleLine(true), s.Ellipsis("."), s.TextAlign(align), s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(-o.Leading/2)).Size()
		ui.Column().Style(s.Height(func() float32 { return max(size.Get().Height-o.Leading, 0) }), s.Overflow(s.Clip), s.Invisible(true)).Children(func() {
			for _, label := range room {
				ui.Text(label).Style(st...).Style(s.SingleLine(true))
			}
		})
	})
}
