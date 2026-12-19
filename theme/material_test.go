package theme

import (
	s "github.com/egoist/mygo/style"
	"testing"
)

// TestMaterialRoles checks the static and system color paths without a native host.
func TestMaterialRoles(t *testing.T) {
	for _, dark := range []bool{false, true} {
		l := StaticMaterial(dark)
		if (MaterialPalette{}).Resolve(l) != l {
			t.Fatal("unavailable colors replaced fallback")
		}
		for _, pair := range [][2]s.Color{{l.OnPrimary, l.Primary}, {l.OnPrimaryContainer, l.PrimaryContainer}, {l.OnSecondaryContainer, l.SecondaryContainer}, {l.OnSurface, l.Surface}, {l.OnSurfaceVariant, l.SurfaceHighest}, {l.OnErrorContainer, l.ErrorContainer}} {
			if Contrast(pair[0], pair[1]) < 4.5 {
				t.Errorf("dark %v: %v", dark, pair)
			}
		}
		p := MaterialPalette{Available: true, PrimaryLight: 0xff010203, PrimaryDark: 0xff040506}
		want := s.RGB(1, 2, 3)
		if dark {
			want = s.RGB(4, 5, 6)
		}
		if got := p.Resolve(l); got.Primary != want || got.OnSurface != l.OnSurface {
			t.Fatal(got)
		}
	}
}
