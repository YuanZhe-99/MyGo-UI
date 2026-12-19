package mobile

import (
	"github.com/egoist/mygo/ui"

	"github.com/YuanZhe-99/MyGo-UI/mobile/androidstyle"
	"github.com/YuanZhe-99/MyGo-UI/theme"
)

// ObserveDisplay reads system tones and binds the hinge to the current window.
// Side effects: updates posture on the UI thread until the view unmounts.
func ObserveDisplay(posture *ui.Signal[Posture]) theme.MaterialPalette {
	display, err := androidstyle.NewDisplay()
	if err != nil {
		return theme.MaterialPalette{}
	}
	c := ui.Current()
	closed := false
	sub := display.WatchHinge(func(folded bool) {
		c.Post(func() {
			if !closed {
				posture.Set(Posture{HalfOpened: folded, Vertical: folded})
			}
		})
	})
	ui.OnCleanup(func() {
		closed = true
		if sub != nil {
			_ = sub.Close()
		}
	})
	return display.Colors().Palette()
}
