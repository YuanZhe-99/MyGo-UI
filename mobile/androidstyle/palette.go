package androidstyle

import "github.com/YuanZhe-99/MyGo-UI/theme"

// Palette maps Android's system tone indices to the paired Material roles.
// Returns: an unavailable palette if a resource is missing or translucent.
func (t Tones) Palette() theme.MaterialPalette {
	a, b, n, v := t.Accent, t.Secondary, t.Neutral, t.Variant
	if len(a) != 7 || len(b) != 3 || len(n) != 9 || len(v) != 4 {
		return theme.MaterialPalette{}
	}
	for _, scale := range [][]uint32{a, b, n, v} {
		for _, tone := range scale {
			if tone>>24 != 255 {
				return theme.MaterialPalette{}
			}
		}
	}
	// Interpolate intermediate surface tones between the resources Android exposes.
	mix := func(i, j int, percent uint32) uint32 {
		out := uint32(0xff000000)
		for shift := 0; shift < 24; shift += 8 {
			x, y := n[i]>>shift&255, n[j]>>shift&255
			out |= ((x*(100-percent) + y*percent) / 100) << shift
		}
		return out
	}
	return theme.MaterialPalette{
		Available:    true,
		PrimaryLight: a[3], OnPrimaryLight: a[0], PrimaryContainerLight: a[1], OnPrimaryContainerLight: a[6],
		SecondaryContainerLight: b[0], OnSecondaryContainerLight: b[2],
		SurfaceLight: mix(1, 0, 35), SurfaceContainerLowestLight: n[0], SurfaceContainerLowLight: mix(1, 2, 75),
		SurfaceContainerLight: mix(2, 3, 45), SurfaceContainerHighLight: mix(2, 3, 80), SurfaceContainerHighestLight: mix(3, 4, 15),
		OnSurfaceLight: n[7], OnSurfaceVariantLight: v[3], OutlineLight: v[2], OutlineVariantLight: v[0],
		PrimaryDark: a[2], OnPrimaryDark: a[5], PrimaryContainerDark: a[4], OnPrimaryContainerDark: a[1],
		SecondaryContainerDark: b[1], OnSecondaryContainerDark: b[0],
		SurfaceDark: mix(8, 7, 60), SurfaceContainerLowestDark: mix(8, 7, 40), SurfaceContainerLowDark: n[7],
		SurfaceContainerDark: mix(7, 6, 25), SurfaceContainerHighDark: mix(7, 6, 70), SurfaceContainerHighestDark: mix(6, 5, 20),
		OnSurfaceDark: n[3], OnSurfaceVariantDark: v[0], OutlineDark: v[1], OutlineVariantDark: v[3],
	}
}
