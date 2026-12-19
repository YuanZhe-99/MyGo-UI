package tour

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"time"
)

// Shell holds independent host views for a walkthrough and its live language selector.
type Shell struct {
	Art, Dots, Language, Actions, Step, Footer, Overlay func()
	TopHeight, FooterHeight, Padding                    float32
	DragWindow                                          bool
}

// TourShell keeps language and navigation controls mounted when the visible step changes.
func TourShell(o Shell) {
	ui.Row().Key("tour").Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
		if o.Art != nil {
			o.Art()
		}
		ui.Column().Key("tour-main").Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Height(s.Fill)).Children(func() {
			right := o.Padding
			if o.DragWindow {
				right = 12
			}
			ui.Row().Key("tour-top").Style(s.Height(o.TopHeight), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, right, 0, o.Padding), s.Gap(12), s.Align(s.Center)).Children(func() {
				if o.Dots != nil {
					o.Dots()
				}
				space := ui.Box().Style(s.Grow(1))
				if o.DragWindow {
					space.Style(s.Height(s.Fill)).DragWindow()
				}
				o.Language()
				if o.Actions != nil {
					o.Actions()
				}
			})
			ui.ScrollView().Key("tour-scroll").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(8, o.Padding), s.Justify(s.Center), s.Overflow(s.ClipX)).Children(o.Step)
			ui.Row().Key("tour-foot").Style(s.Height(o.FooterHeight), s.NoShrink(true), s.Padding(0, o.Padding), s.Gap(10), s.Align(s.Center)).Children(o.Footer)
			if o.Overlay != nil {
				o.Overlay()
			}
		})
	})
}

// Phase returns a periodic illustration phase or the rest pose with reduced motion.
func Phase(p *ui.Painter, now time.Time, period time.Duration, still bool) float32 {
	if still || period <= 0 || p.ReduceMotion() {
		return 0
	}
	return float32(now.UnixNano()%int64(period)) / float32(period)
}
