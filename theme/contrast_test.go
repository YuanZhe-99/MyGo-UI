package theme

import (
	"testing"

	s "github.com/egoist/mygo/style"
)

// TestDesktopSurfaces checks every operating system, appearance and supplied accent on both window layers.
func TestDesktopSurfaces(t *testing.T) {
	for _, platform := range []string{"windows", "linux", "darwin"} {
		for _, dark := range []bool{false, true} {
			for _, hex := range []string{"#2563EB", "#E2466D", "#0061A4", "#04342C", "#FFFFFF", "#000000", "#777777"} {
				p := Desktop(platform, dark, AccentSpec{Light: s.Hex(hex), Dark: s.Hex(hex)})
				AssertPaletteContrast(t, p)
				for _, pair := range [][2]s.Color{{p.Success, p.SuccessDot}, {p.Warning, p.WarningDot}, {p.Danger, p.DangerDot}, {p.AccentText, p.Accent}} {
					if v := Contrast(pair[0], pair[1].Alpha(.12).Over(p.Pane)); v < 4.5 {
						t.Errorf("%s dark=%t tinted label %v contrast %.2f", platform, dark, pair, v)
					}
				}
				for _, color := range []s.Color{p.Text, p.Muted, p.AccentText, p.Success, p.Warning, p.Danger} {
					if ratio := Contrast(color, p.Base); ratio < 4.5 {
						t.Errorf("%s dark=%t accent=%s label=%v on base %.2f", platform, dark, hex, color, ratio)
					}
				}
			}
		}
	}
}

// TestPartialSystemPalette checks that missing or unusable wallpaper roles keep readable labels.
func TestPartialSystemPalette(t *testing.T) {
	for _, dark := range []bool{false, true} {
		input := MaterialPalette{Available: true, PrimaryLight: 0xffffffff, PrimaryDark: 0xff000000, OnSurfaceLight: 0xffeeeeee, OnSurfaceDark: 0xff202020, OnPrimaryContainerLight: 0xffd1e4ff, OnPrimaryContainerDark: 0xff00497d}
		c := input.Resolve(StaticMaterial(dark))
		for _, pair := range [][2]s.Color{{c.OnPrimary, c.Primary}, {c.OnPrimaryContainer, c.PrimaryContainer}, {c.OnSurface, c.Surface}, {c.OnSurface, c.SurfaceHighest}} {
			if v := Contrast(pair[0], pair[1]); v < 4.5 {
				t.Errorf("dark=%t pair=%v contrast %.2f", dark, pair, v)
			}
		}
	}
}

// TestMaterialSectionInk checks primary text used for links, icons and section titles.
func TestMaterialSectionInk(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, input := range []MaterialPalette{{}, {Available: true, PrimaryLight: 0xffffffff, PrimaryDark: 0xff000000}} {
			c := input.Resolve(StaticMaterial(dark))
			for _, surface := range []s.Color{c.Surface, c.SurfaceLow, c.SurfaceContainer, c.SurfaceHighest} {
				if ratio := Contrast(c.PrimaryText, surface); ratio < 4.5 {
					t.Errorf("dark=%t primary text %v on %v contrast %.2f", dark, c.PrimaryText, surface, ratio)
				}
			}
		}
	}
}
