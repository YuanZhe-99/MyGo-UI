package chrome

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Layout selects the outer navigation surface.
type Layout string

const (
	Sidebar Layout = "sidebar"
	Rail    Layout = "rail"
	TopTabs Layout = "top"
)

// Shell supplies window-owned content and navigation builders.
// Notes: keep item identity, drag sessions and search state in the host model.
type Shell struct {
	Layout                       func() Layout
	Sidebar, Rail, TopTabs, Page func()
	Margin                       float32
	PaneTop                      func() float32
	PaneLeft                     func() float32
}

// DesktopShell lays out a fixed navigation surface and a resizable page.
// Side effects: remounts the layout on mode changes, leaving ordinary item updates to bindings.
func DesktopShell(o Shell) {
	ui.DynamicOn(o.Layout, func(layout Layout) {
		inset := o.Margin
		if layout == TopTabs {
			ui.Column().Key("shell-top").Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
				o.TopTabs()
				ui.Column().Key("main").Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Padding(0, inset, inset, inset)).Children(o.Page)
			})
			return
		}
		ui.Row().Key("shell").Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
			if layout == Rail && o.Rail != nil {
				o.Rail()
			} else {
				o.Sidebar()
			}
			main := ui.Column().Key("main").Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Padding(inset, inset, inset, 0))
			if o.PaneTop != nil {
				main.Style(s.PaddingTop(o.PaneTop))
			}
			if o.PaneLeft != nil {
				main.Style(s.PaddingLeft(o.PaneLeft))
			}
			main.Children(o.Page)
		})
	})
}

// Navigation renders static groups or keyed, reorderable items with independent footer controls.
// Inputs: row may attach a drag source and drop targets keyed by the supplied identity.
func Navigation[T any, K comparable](key string, items func() []T, id func(T) K, row func(T), search, appearance, settings, status func()) {
	ui.ScrollView().Key(key+"-items").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() { ui.For(items, id, row) })
	for _, view := range []func(){search, appearance, settings, status} {
		if view != nil {
			view()
		}
	}
}
