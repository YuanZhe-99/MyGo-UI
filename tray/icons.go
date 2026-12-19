package tray

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"math"
)

// The style names are stable preferences supplied by the host.
const (
	TrayIconColor      = "color"
	TrayIconMonochrome = "monochrome"
	TrayIconWhite      = "white"
	TrayIconCustom     = "custom"
)

// decodeCustom validates cached image dimensions before allocating pixel memory.
func decodeCustom(b []byte) (image.Image, string, error) {
	if len(b) > MaxCustomIconFile {
		return nil, "", errors.New("image too large")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return nil, "", err
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > MaxCustomIconDim || cfg.Height > MaxCustomIconDim {
		return nil, "", errors.New("unsupported image dimensions")
	}
	return image.Decode(bytes.NewReader(b))
}

const (
	CustomIconSize    = 64       // normalized canvas size (32pt @2x Retina)
	MaxCustomIconFile = 10 << 20 // 10 MiB upload limit
	MaxCustomIconDim  = 8192     // reject oversized images before pixel allocation
)

// State is the aggregate shown by the tray icon.
type State int

const (
	Off State = iota
	On
	Warn
)

// IconSet holds the rendered tray PNGs for every state and whether the
// host should treat them as a template image.
type IconSet struct {
	Icons    map[State][]byte
	Template bool
}

// RenderIcons renders the tray icon set for the chosen style.
// Inputs: style is one of TrayIconColor (or ""), TrayIconMonochrome,
// TrayIconWhite, or TrayIconCustom; customPNG is the normalized custom
// PNG when style is TrayIconCustom; customTemplate enables template
// tinting on custom icons; dark reports whether the desktop bar is dark.
// Returns: the PNGs for Off, On, and Warn, plus whether the
// host should treat them as template icons.
// Notes: template icons use pure black RGB so Windows and Linux show them
// black on light bars and MyGo's whiten() turns them white on dark bars,
// while macOS NSImage template mode uses alpha alone. If customPNG is
// empty or unreadable, rendering falls back to TrayIconColor.
func RenderIcons(trayGlyph []byte, style string, customPNG []byte, customTemplate, dark bool) IconSet {
	if style == TrayIconCustom && len(customPNG) > 0 {
		if src, _, err := decodeCustom(customPNG); err == nil {
			if customTemplate {
				black := color.NRGBA{0, 0, 0, 0xff}
				return IconSet{
					Template: true,
					Icons: map[State][]byte{
						Off:  tintTrayImage(src, black, 45, badgeNone),
						On:   tintTrayImage(src, black, 100, badgeNone),
						Warn: tintTrayImage(src, black, 100, badgeCutoutDot),
					},
				}
			}
			return IconSet{
				Template: false,
				Icons: map[State][]byte{
					Off:  preserveTrayImage(src, 55, badgeNone),
					On:   preserveTrayImage(src, 100, badgeNone),
					Warn: preserveTrayImage(src, 100, badgeCutoutRed),
				},
			}
		}
	}

	src, err := png.Decode(bytes.NewReader(trayGlyph))
	if err != nil {
		return IconSet{}
	}
	switch style {
	case TrayIconMonochrome:
		black := color.NRGBA{0, 0, 0, 0xff}
		return IconSet{
			Template: true,
			Icons: map[State][]byte{
				Off:  tintTrayImage(src, black, 45, badgeNone),
				On:   tintTrayImage(src, black, 100, badgeNone),
				Warn: tintTrayImage(src, black, 100, badgeCutoutDot),
			},
		}
	case TrayIconWhite:
		white := color.NRGBA{0xff, 0xff, 0xff, 0xff}
		return IconSet{
			Template: false,
			Icons: map[State][]byte{
				Off:  tintTrayImage(src, white, 45, badgeNone),
				On:   tintTrayImage(src, white, 100, badgeNone),
				Warn: tintTrayImage(src, white, 100, badgeCutoutDot),
			},
		}
	default:
		off, on := color.NRGBA{0x6b, 0x70, 0x79, 0xff}, color.NRGBA{0x2f, 0x7b, 0xf5, 0xff}
		if dark {
			off, on = color.NRGBA{0xb4, 0xb9, 0xc1, 0xff}, color.NRGBA{0x5b, 0x9b, 0xff, 0xff}
		}
		return IconSet{
			Template: false,
			Icons: map[State][]byte{
				Off:  tintTrayImage(src, off, 100, badgeNone),
				On:   tintTrayImage(src, on, 100, badgeNone),
				Warn: tintTrayImage(src, on, 100, badgeRed),
			},
		}
	}
}

type trayBadge int

const (
	badgeNone trayBadge = iota
	badgeRed
	badgeCutoutDot
	badgeCutoutRed
)

// tintTrayImage tints every pixel of src to c with alpha scaled by alphaPct
// and optionally draws a warning dot in the bottom-right corner.
func tintTrayImage(src image.Image, c color.NRGBA, alphaPct int, badge trayBadge) []byte {
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := src.At(x, y).RGBA()
			a8 := uint8((int(a>>8) * alphaPct) / 100)
			dst.SetNRGBA(x-b.Min.X, y-b.Min.Y, color.NRGBA{c.R, c.G, c.B, a8})
		}
	}
	drawTrayBadge(dst, c, badge)
	return encodePNG(dst)
}

// preserveTrayImage keeps src's colors with alpha scaled by alphaPct and
// optionally draws a warning dot in the bottom-right corner.
func preserveTrayImage(src image.Image, alphaPct int, badge trayBadge) []byte {
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.NRGBAModel.Convert(src.At(x, y)).(color.NRGBA)
			c.A = uint8((int(c.A) * alphaPct) / 100)
			dst.SetNRGBA(x-b.Min.X, y-b.Min.Y, c)
		}
	}
	drawTrayBadge(dst, color.NRGBA{0xe5, 0x3e, 0x3e, 0xff}, badge)
	return encodePNG(dst)
}

func drawTrayBadge(dst *image.NRGBA, dotColor color.NRGBA, badge trayBadge) {
	b := dst.Bounds()
	switch badge {
	case badgeRed:
		r := b.Dx() / 3
		cx, cy := b.Max.X-r, b.Max.Y-r
		for y := cy - r; y < cy+r; y++ {
			for x := cx - r; x < cx+r; x++ {
				if (x-cx)*(x-cx)+(y-cy)*(y-cy) <= r*r {
					dst.SetNRGBA(x, y, color.NRGBA{0xe5, 0x3e, 0x3e, 0xff})
				}
			}
		}
	case badgeCutoutDot, badgeCutoutRed:
		r := max(b.Dx()/4, 3)
		halo := r + max(b.Dx()/18, 2)
		cx, cy := b.Max.X-r-1, b.Max.Y-r-1
		for y := max(b.Min.Y, cy-halo); y <= min(b.Max.Y-1, cy+halo); y++ {
			for x := max(b.Min.X, cx-halo); x <= min(b.Max.X-1, cx+halo); x++ {
				if (x-cx)*(x-cx)+(y-cy)*(y-cy) <= halo*halo {
					dst.SetNRGBA(x, y, color.NRGBA{})
				}
			}
		}
		fill := dotColor
		if badge == badgeCutoutRed {
			fill = color.NRGBA{0xe5, 0x3e, 0x3e, 0xff}
		}
		fill.A = 0xff
		for y := max(b.Min.Y, cy-r); y <= min(b.Max.Y-1, cy+r); y++ {
			for x := max(b.Min.X, cx-r); x <= min(b.Max.X-1, cx+r); x++ {
				if (x-cx)*(x-cx)+(y-cy)*(y-cy) <= r*r {
					dst.SetNRGBA(x, y, fill)
				}
			}
		}
	}
}

func encodePNG(img image.Image) []byte {
	var out bytes.Buffer
	_ = png.Encode(&out, img)
	return out.Bytes()
}

// NormalizeCustomIcon decodes a PNG, JPEG or GIF image and centers it
// aspect-preserving inside a 64×64 transparent PNG.
// Inputs: data is the raw image bytes.
// Returns: normalized 64×64 RGBA PNG bytes, or an error if empty,
// malformed, or larger than MaxCustomIconDim.
func NormalizeCustomIcon(data []byte) ([]byte, error) {
	if len(data) > MaxCustomIconFile {
		return nil, errors.New("image too large")
	}
	if len(data) == 0 {
		return nil, errors.New("empty image")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > MaxCustomIconDim || cfg.Height > MaxCustomIconDim {
		return nil, errors.New("unsupported image dimensions")
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 {
		return nil, errors.New("empty image bounds")
	}
	var tw, th int
	if sw >= sh {
		tw = CustomIconSize
		th = max(1, (sh*CustomIconSize+sw/2)/sw)
	} else {
		th = CustomIconSize
		tw = max(1, (sw*CustomIconSize+sh/2)/sh)
	}
	ox := (CustomIconSize - tw) / 2
	oy := (CustomIconSize - th) / 2
	dst := image.NewNRGBA(image.Rect(0, 0, CustomIconSize, CustomIconSize))
	resampleNRGBA(dst, ox, oy, tw, th, src)
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// resampleNRGBA scales src into dst at (ox, oy, tw, th) using premultiplied
// area averaging when shrinking and premultiplied bilinear interpolation
// when enlarging so transparent edges stay clean.
func resampleNRGBA(dst *image.NRGBA, ox, oy, tw, th int, src image.Image) {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	premul := func(ix, iy int) (r, g, b, a float64) {
		cx := min(max(ix, 0), sw-1) + sb.Min.X
		cy := min(max(iy, 0), sh-1) + sb.Min.Y
		pr, pg, pb, pa := src.At(cx, cy).RGBA()
		return float64(pr) / 65535.0, float64(pg) / 65535.0, float64(pb) / 65535.0, float64(pa) / 65535.0
	}
	unpremul := func(r, g, b, a float64) color.NRGBA {
		if a <= 0 {
			return color.NRGBA{}
		}
		if a > 1 {
			a = 1
		}
		clamp8 := func(v float64) uint8 {
			if v <= 0 {
				return 0
			}
			if v >= 1 {
				return 255
			}
			return uint8(math.Round(v * 255.0))
		}
		return color.NRGBA{R: clamp8(r / a), G: clamp8(g / a), B: clamp8(b / a), A: clamp8(a)}
	}
	if sw > tw || sh > th {
		for dy := 0; dy < th; dy++ {
			sy0 := float64(dy) * float64(sh) / float64(th)
			sy1 := float64(dy+1) * float64(sh) / float64(th)
			iy0 := int(math.Floor(sy0))
			iy1 := min(sh-1, int(math.Floor(math.Nextafter(sy1, sy0))))
			for dx := 0; dx < tw; dx++ {
				sx0 := float64(dx) * float64(sw) / float64(tw)
				sx1 := float64(dx+1) * float64(sw) / float64(tw)
				ix0 := int(math.Floor(sx0))
				ix1 := min(sw-1, int(math.Floor(math.Nextafter(sx1, sx0))))
				var sr, sg, sbSum, sa, area float64
				for iy := iy0; iy <= iy1; iy++ {
					wy := min(sy1, float64(iy+1)) - max(sy0, float64(iy))
					if wy <= 0 {
						continue
					}
					for ix := ix0; ix <= ix1; ix++ {
						wx := min(sx1, float64(ix+1)) - max(sx0, float64(ix))
						if wx <= 0 {
							continue
						}
						w := wx * wy
						r, g, b, a := premul(ix, iy)
						sr += r * w
						sg += g * w
						sbSum += b * w
						sa += a * w
						area += w
					}
				}
				if area > 0 {
					dst.SetNRGBA(ox+dx, oy+dy, unpremul(sr/area, sg/area, sbSum/area, sa/area))
				}
			}
		}
		return
	}
	for dy := 0; dy < th; dy++ {
		fy := (float64(dy)+0.5)*float64(sh)/float64(th) - 0.5
		y0 := int(math.Floor(fy))
		wy := fy - float64(y0)
		y1 := y0 + 1
		for dx := 0; dx < tw; dx++ {
			fx := (float64(dx)+0.5)*float64(sw)/float64(tw) - 0.5
			x0 := int(math.Floor(fx))
			wx := fx - float64(x0)
			x1 := x0 + 1
			r00, g00, b00, a00 := premul(x0, y0)
			r10, g10, b10, a10 := premul(x1, y0)
			r01, g01, b01, a01 := premul(x0, y1)
			r11, g11, b11, a11 := premul(x1, y1)
			w00 := (1 - wx) * (1 - wy)
			w10 := wx * (1 - wy)
			w01 := (1 - wx) * wy
			w11 := wx * wy
			dst.SetNRGBA(ox+dx, oy+dy, unpremul(
				r00*w00+r10*w10+r01*w01+r11*w11,
				g00*w00+g10*w10+g01*w01+g11*w11,
				b00*w00+b10*w10+b01*w01+b11*w11,
				a00*w00+a10*w10+a01*w01+a11*w11,
			))
		}
	}
}
