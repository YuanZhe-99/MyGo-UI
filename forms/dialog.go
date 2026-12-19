package forms

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FormDialog traps focus and Escape without losing input to backdrop clicks.
// Side effects: calls onClose on Escape. The host owns the open signal and explicit actions.
func FormDialog(open *ui.Signal[bool], onClose func(), fn func(back, panel ui.Element)) {
	ui.Show(open, func() {
		ui.Overlay(func() {
			back := ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				s.Align(s.Center), s.Justify(s.Center),
			).Modal()
			back.OverlayShortcut(0, ui.KeyEscape, func() {
				if onClose != nil {
					onClose()
				}
			})
			back.Children(func() {
				panel := ui.Box().Role(ui.RoleDialog)
				panel.Children(func() { fn(back, panel) })
			})
		})
	})
}

// SettingsSheet reports outside and keyboard dismissals to the owning settings model.
func SettingsSheet(open *ui.Signal[bool], onClose func(), fn func(backdrop, panel ui.Element)) {
	ui.Watch(open.Get, func(v, prev bool) {
		if prev && !v && onClose != nil {
			onClose()
		}
	})
	ui.DialogBase(open, fn)
}
