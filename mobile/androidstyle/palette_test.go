package androidstyle

import "testing"

// TestTones checks index ordering, interpolation and missing resource fallback.
func TestTones(t *testing.T) {
	tones := Tones{
		Accent:    []uint32{0xffffffff, 0xffceeaff, 0xffa1cdff, 0xff135a91, 0xff16456a, 0xff122c57, 0xff021b35},
		Secondary: []uint32{0xffdae8fb, 0xff354556, 0xff101920},
		Neutral:   []uint32{0xffffffff, 0xfffafafa, 0xfff0f0f0, 0xffe5e5e5, 0xffcccccc, 0xff484848, 0xff303030, 0xff1e1e1e, 0xff000000},
		Variant:   []uint32{0xffcccccc, 0xff999999, 0xff808080, 0xff424242},
	}
	p := tones.Palette()
	if !p.Available || p.SurfaceDark != 0xff121212 || p.PrimaryLight != 0xff135a91 || p.PrimaryDark != 0xffa1cdff || p.OnSecondaryContainerDark != 0xffdae8fb {
		t.Fatal(p)
	}
	tones.Neutral[4] = 0
	if tones.Palette().Available {
		t.Fatal("missing color accepted")
	}
	tones.Neutral = nil
	if tones.Palette().Available {
		t.Fatal("missing scale accepted")
	}
}
