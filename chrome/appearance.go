package chrome

import (
	"github.com/YuanZhe-99/MyGo-UI/forms"
	"github.com/egoist/mygo/ui"
)

// Appearance describes the current preference, independent of the system's resolved colors.
// The host supplies three translated names and glyphs in system, light and dark order.
type Appearance struct {
	Current func() string
	Apply   func(string)
	Names   [3]string
	Icons   [3]*ui.SVG
}

// AppearanceButton cycles through all modes and labels the current choice, including system mode.
func AppearanceButton(key string, o Appearance) {
	ui.DynamicOn(o.Current, func(mode string) {
		i := 0
		switch mode {
		case "light":
			i = 1
		case "dark":
			i = 2
		}
		forms.IconButton(key, o.Names[i], o.Icons[i], nil, func() { o.Apply([3]string{"light", "dark", "system"}[i]) })
	})
}
