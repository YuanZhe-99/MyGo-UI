package theme

import s "github.com/egoist/mygo/style"

// MaterialPalette carries Android system ARGB colors independent of native bindings.
type MaterialPalette struct {
	Available                    bool
	PrimaryLight                 uint32
	OnPrimaryLight               uint32
	PrimaryContainerLight        uint32
	OnPrimaryContainerLight      uint32
	SecondaryContainerLight      uint32
	OnSecondaryContainerLight    uint32
	SurfaceLight                 uint32
	SurfaceContainerLowestLight  uint32
	SurfaceContainerLowLight     uint32
	SurfaceContainerLight        uint32
	SurfaceContainerHighLight    uint32
	SurfaceContainerHighestLight uint32
	OnSurfaceLight               uint32
	OnSurfaceVariantLight        uint32
	OutlineLight                 uint32
	OutlineVariantLight          uint32
	PrimaryDark                  uint32
	OnPrimaryDark                uint32
	PrimaryContainerDark         uint32
	OnPrimaryContainerDark       uint32
	SecondaryContainerDark       uint32
	OnSecondaryContainerDark     uint32
	SurfaceDark                  uint32
	SurfaceContainerLowestDark   uint32
	SurfaceContainerLowDark      uint32
	SurfaceContainerDark         uint32
	SurfaceContainerHighDark     uint32
	SurfaceContainerHighestDark  uint32
	OnSurfaceDark                uint32
	OnSurfaceVariantDark         uint32
	OutlineDark                  uint32
	OutlineVariantDark           uint32
}

// MaterialColors is the Material 3 colour scheme of the phone layout.
type MaterialColors struct {
	Dark bool

	Primary, OnPrimary, PrimaryText          s.Color
	PrimaryContainer, OnPrimaryContainer     s.Color
	SecondaryContainer, OnSecondaryContainer s.Color
	TertiaryContainer, OnTertiaryContainer   s.Color

	Surface                                     s.Color
	SurfaceLowest, SurfaceLow, SurfaceContainer s.Color
	SurfaceHigh, SurfaceHighest                 s.Color
	OnSurface, OnSurfaceVariant                 s.Color
	Outline, OutlineVariant                     s.Color

	Error, ErrorContainer, OnErrorContainer s.Color
	Success, Warning                        s.Color

	// Adaptive foregrounds for m3Chip paired via AdaptiveMaterial.
	ChipSuccess, ChipWarning, ChipError, ChipPrimary s.Color
}

// StaticMaterial is the colour scheme for the light or the dark appearance.
func StaticMaterial(dark bool) MaterialColors {
	if dark {
		return MaterialColors{
			Dark:    true,
			Primary: s.Hex("#9ECAFF"), OnPrimary: s.Hex("#003258"), PrimaryText: s.Hex("#9ECAFF"),
			PrimaryContainer: s.Hex("#00497D"), OnPrimaryContainer: s.Hex("#D1E4FF"),
			SecondaryContainer: s.Hex("#3B4858"), OnSecondaryContainer: s.Hex("#D7E3F7"),
			TertiaryContainer: s.Hex("#54456E"), OnTertiaryContainer: s.Hex("#F0DBFF"),
			Surface:       s.Hex("#111418"),
			SurfaceLowest: s.Hex("#0C0E13"), SurfaceLow: s.Hex("#191C20"), SurfaceContainer: s.Hex("#1D2024"),
			SurfaceHigh: s.Hex("#282A2F"), SurfaceHighest: s.Hex("#33353A"),
			OnSurface: s.Hex("#E1E2E8"), OnSurfaceVariant: s.Hex("#C3C7CF"),
			Outline: s.Hex("#8D9199"), OutlineVariant: s.Hex("#43474E"),
			Error: s.Hex("#FFB4AB"), ErrorContainer: s.Hex("#93000A"), OnErrorContainer: s.Hex("#FFDAD6"),
			Success: s.Hex("#6DD58C"), Warning: s.Hex("#FFB74D"),
		}
	}
	return MaterialColors{
		Primary: s.Hex("#0061A4"), OnPrimary: s.Hex("#FFFFFF"), PrimaryText: s.Hex("#0061A4"),
		PrimaryContainer: s.Hex("#D1E4FF"), OnPrimaryContainer: s.Hex("#001D36"),
		SecondaryContainer: s.Hex("#D7E3F7"), OnSecondaryContainer: s.Hex("#101C2B"),
		TertiaryContainer: s.Hex("#F0DBFF"), OnTertiaryContainer: s.Hex("#251431"),
		Surface:       s.Hex("#F8F9FF"),
		SurfaceLowest: s.Hex("#FFFFFF"), SurfaceLow: s.Hex("#F2F3FA"), SurfaceContainer: s.Hex("#ECEEF4"),
		SurfaceHigh: s.Hex("#E6E8EE"), SurfaceHighest: s.Hex("#E1E2E8"),
		OnSurface: s.Hex("#191C20"), OnSurfaceVariant: s.Hex("#43474E"),
		Outline: s.Hex("#73777F"), OutlineVariant: s.Hex("#C3C7CF"),
		Error: s.Hex("#BA1A1A"), ErrorContainer: s.Hex("#FFDAD6"), OnErrorContainer: s.Hex("#410002"),
		Success: s.Hex("#146C2E"), Warning: s.Hex("#8C5000"),
	}
}

// AdaptiveMaterial creates appearance-aware tokens once for both schemes.
func AdaptiveMaterial(l, d MaterialColors) MaterialColors {
	ld := s.LightDark
	mixChip := func(lc, dc s.Color) s.Color {
		return ld(lc.Mix(s.Hex("#000000"), 0.3), dc.Mix(s.Hex("#FFFFFF"), 0.3))
	}
	return MaterialColors{
		Primary: ld(l.Primary, d.Primary), OnPrimary: ld(l.OnPrimary, d.OnPrimary), PrimaryText: ld(l.PrimaryText, d.PrimaryText),
		PrimaryContainer: ld(l.PrimaryContainer, d.PrimaryContainer), OnPrimaryContainer: ld(l.OnPrimaryContainer, d.OnPrimaryContainer),
		SecondaryContainer: ld(l.SecondaryContainer, d.SecondaryContainer), OnSecondaryContainer: ld(l.OnSecondaryContainer, d.OnSecondaryContainer),
		TertiaryContainer: ld(l.TertiaryContainer, d.TertiaryContainer), OnTertiaryContainer: ld(l.OnTertiaryContainer, d.OnTertiaryContainer),
		Surface:       ld(l.Surface, d.Surface),
		SurfaceLowest: ld(l.SurfaceLowest, d.SurfaceLowest), SurfaceLow: ld(l.SurfaceLow, d.SurfaceLow), SurfaceContainer: ld(l.SurfaceContainer, d.SurfaceContainer),
		SurfaceHigh: ld(l.SurfaceHigh, d.SurfaceHigh), SurfaceHighest: ld(l.SurfaceHighest, d.SurfaceHighest),
		OnSurface: ld(l.OnSurface, d.OnSurface), OnSurfaceVariant: ld(l.OnSurfaceVariant, d.OnSurfaceVariant),
		Outline: ld(l.Outline, d.Outline), OutlineVariant: ld(l.OutlineVariant, d.OutlineVariant),
		Error: ld(l.Error, d.Error), ErrorContainer: ld(l.ErrorContainer, d.ErrorContainer), OnErrorContainer: ld(l.OnErrorContainer, d.OnErrorContainer),
		Success: ld(l.Success, d.Success), Warning: ld(l.Warning, d.Warning),
		ChipSuccess: mixChip(l.Success, d.Success),
		ChipWarning: mixChip(l.Warning, d.Warning),
		ChipError:   mixChip(l.Error, d.Error),
		ChipPrimary: mixChip(l.Primary, d.Primary),
	}
}

// Resolve overlays the available Android 12 system colors on a static scheme.
// Inputs: fallback supplies semantic colors and roles absent on the device.
func (p MaterialPalette) Resolve(fallback MaterialColors) MaterialColors {
	if !p.Available {
		return fallback
	}
	static := fallback
	apply := func(dst *s.Color, light, dark uint32) {
		v := light
		if fallback.Dark {
			v = dark
		}
		if v>>24 == 255 {
			*dst = s.RGB(uint8(v>>16), uint8(v>>8), uint8(v))
		}
	}
	apply(&fallback.Primary, p.PrimaryLight, p.PrimaryDark)
	apply(&fallback.OnPrimary, p.OnPrimaryLight, p.OnPrimaryDark)
	apply(&fallback.PrimaryContainer, p.PrimaryContainerLight, p.PrimaryContainerDark)
	apply(&fallback.OnPrimaryContainer, p.OnPrimaryContainerLight, p.OnPrimaryContainerDark)
	apply(&fallback.SecondaryContainer, p.SecondaryContainerLight, p.SecondaryContainerDark)
	apply(&fallback.OnSecondaryContainer, p.OnSecondaryContainerLight, p.OnSecondaryContainerDark)
	apply(&fallback.Surface, p.SurfaceLight, p.SurfaceDark)
	apply(&fallback.SurfaceLowest, p.SurfaceContainerLowestLight, p.SurfaceContainerLowestDark)
	apply(&fallback.SurfaceLow, p.SurfaceContainerLowLight, p.SurfaceContainerLowDark)
	apply(&fallback.SurfaceContainer, p.SurfaceContainerLight, p.SurfaceContainerDark)
	apply(&fallback.SurfaceHigh, p.SurfaceContainerHighLight, p.SurfaceContainerHighDark)
	apply(&fallback.SurfaceHighest, p.SurfaceContainerHighestLight, p.SurfaceContainerHighestDark)
	apply(&fallback.OnSurface, p.OnSurfaceLight, p.OnSurfaceDark)
	apply(&fallback.OnSurfaceVariant, p.OnSurfaceVariantLight, p.OnSurfaceVariantDark)
	apply(&fallback.Outline, p.OutlineLight, p.OutlineDark)
	apply(&fallback.OutlineVariant, p.OutlineVariantLight, p.OutlineVariantDark)
	// Some devices only supply a subset of the system tones. Keep an
	// otherwise valid brand fill when its foreground was omitted.
	readable := func(fg, bg s.Color) s.Color {
		if Contrast(fg, bg) >= 4.5 {
			return fg
		}
		black := s.RGB(0, 0, 0)
		if Contrast(black, bg) >= 4.5 {
			return black
		}
		return s.RGB(255, 255, 255)
	}
	fallback.OnPrimaryContainer = readable(fallback.OnPrimaryContainer, fallback.PrimaryContainer)
	fallback.OnSecondaryContainer = readable(fallback.OnSecondaryContainer, fallback.SecondaryContainer)
	// Surface labels must work across the entire tonal ladder. Restore
	// the neutral family together if even one of its layers is unusable.
	for _, bg := range fallback.surfaces() {
		if Contrast(fallback.OnSurface, bg) < 4.5 || Contrast(fallback.OnSurfaceVariant, bg) < 4.5 {
			fallback.OnSurface, fallback.OnSurfaceVariant = static.OnSurface, static.OnSurfaceVariant
			fallback.Surface, fallback.SurfaceLowest, fallback.SurfaceLow = static.Surface, static.SurfaceLowest, static.SurfaceLow
			fallback.SurfaceContainer, fallback.SurfaceHigh, fallback.SurfaceHighest = static.SurfaceContainer, static.SurfaceHigh, static.SurfaceHighest
			break
		}
	}
	// Preserve the wallpaper's button fill and adjust only links and headings.
	fallback.PrimaryText = fallback.Primary
	for _, bg := range fallback.surfaces() {
		for i := 0; i < 20 && Contrast(fallback.PrimaryText, bg) < 4.5; i++ {
			fallback.PrimaryText = fallback.PrimaryText.Mix(fallback.OnSurface, .15)
		}
		if Contrast(fallback.PrimaryText, bg) < 4.5 {
			fallback.PrimaryText = fallback.OnSurface
		}
	}
	fallback.OnPrimary = readable(fallback.OnPrimary, fallback.Primary)
	return fallback
}

// surfaces lists every layer carrying section labels, including raised sheets.
func (c MaterialColors) surfaces() [6]s.Color {
	return [6]s.Color{c.SurfaceLowest, c.SurfaceLow, c.Surface, c.SurfaceContainer, c.SurfaceHigh, c.SurfaceHighest}
}
