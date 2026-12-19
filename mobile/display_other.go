//go:build !android

package mobile

import (
	"github.com/egoist/mygo/ui"

	"github.com/YuanZhe-99/MyGo-UI/theme"
)

// ObserveDisplay leaves previews and non-Android hosts on their static palette.
func ObserveDisplay(*ui.Signal[Posture]) theme.MaterialPalette { return theme.MaterialPalette{} }
