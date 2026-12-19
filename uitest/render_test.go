package uitest

import (
	"github.com/YuanZhe-99/MyGo-UI/forms"
	"github.com/YuanZhe-99/MyGo-UI/theme"
	"github.com/YuanZhe-99/MyGo-UI/tray"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"testing"
)

// TestCatalogInjection renders all supported scripts with the available palettes.
func TestCatalogInjection(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, goos := range []string{"darwin", "windows", "linux"} {
			for _, color := range []string{"#0061A4", "#04342C", "#E2466D", "#2563EB"} {
				p := theme.Desktop(goos, dark, theme.AccentSpec{Light: s.Hex(color), Dark: s.Hex(color)})
				theme.AssertPaletteContrast(t, p)
			}
		}
		for _, label := range []string{"Settings", "设置", "設定", "環境設定"} {
			im := Render(t, func() { forms.PageColumn("page", 0, func() { ui.Text(label) }) }, 400, 240, dark)
			if im.Bounds().Empty() {
				t.Fatal("empty frame")
			}
		}
	}
}

// TestIndependentFlyouts checks that closing one panel cannot detach another.
func TestIndependentFlyouts(t *testing.T) {
	var host tray.FlyoutHost[ui.Signal[string]]
	mount := func() *ui.Tester {
		return ui.NewTester(func() { s := host.Mount(func() *ui.Signal[string] { return ui.NewSignal("old") }); ui.Text(s) }, 300, 150)
	}
	a, b := mount(), mount()
	defer b.Close()
	a.Close()
	count := 0
	host.Update(func(s *ui.Signal[string]) { count++; s.Set("fresh") })
	b.Frame()
	if _, ok := b.Find("fresh"); !ok || count != 1 {
		t.Fatal("panel cleanup affected another mount")
	}
}
