package tray

import s "github.com/egoist/mygo/style"

// TrayPanelSurface selects the native flyout surface for each desktop.
func TrayPanelSurface(vibrant bool, goos string, trayPanelW, trayPanelPad, trayPanelRadius float32) s.Attr {
	return s.Of(s.Width(trayPanelW), s.Padding(trayPanelPad), s.Gap(10), PanelChrome(vibrant, goos, trayPanelRadius))
}

// PanelChrome selects a native flyout's surface while leaving spacing to the host.
func PanelChrome(vibrant bool, goos string, radius float32) s.Attr {
	switch {
	case vibrant:
		return s.Background(s.Transparent)
	case goos == "windows":
		return s.Background(s.Palette.Surface)
	}
	return s.Of(s.Background(s.Palette.Surface), s.Radius(radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
}
