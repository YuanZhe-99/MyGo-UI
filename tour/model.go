// Package tour paints reusable isometric objects with marks supplied by the host.
package tour

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"math"
)

const artCamera = 420

// boxModel is a rounded box seen from the front left, above: a computer,
// in the fixed view without perspective (ortho), or a layer of the run-mode
// illustration, through a camera at yaw and pitch. Sizes are in the
// model's units, angles in degrees; the front is at -z, the top at y = 0.
type boxModel struct {
	w, d, h, r float64
	ortho      bool
	yaw, pitch float64
	zoom       float64
	top        [2]style.Color // the top, from its back to its front
	side       style.Color    // the sides, before the light falls on them
	edge       style.Color    // the top's rim
	logo       string         // the system's mark on the top (assets/logos), or ""
	Mark       *ui.SVG
	logoColor  style.Color
	logoSize   float32
	detail     style.Color // the mini PC's grooves
	detailW    float32
	shadow     bool
}

// The view of every computer: a point (x, y, z) shows at
// (viewX·(x, z), viewY·(x, z) − y), the right side rising and the front
// coming down toward the viewer.
var (
	viewX = [2]float64{0.906, -0.423}
	viewY = [2]float64{-0.211, -0.453}
)

// ComputerModel is the computer the illustrations show for a system: a
// Windows Dev Kit, a Mac mini, or a mini PC. The system's mark lies square
// on its top, its top edge toward the back.
func ComputerModel(goos string, mark *ui.SVG) BoxModel {
	var m boxModel
	led := [2]float64{-30, -20} // the light, on the front face: x and height
	switch goos {
	case "windows":
		m = boxModel{w: 150, d: 110, h: 12, r: 10,
			top: [2]style.Color{style.Hex("#6E6E72"), style.Hex("#3A3A3D")}, side: style.RGB(58, 58, 61), edge: style.RGBA(255, 255, 255, 0.18),
			logo: "windows", logoColor: style.RGBA(18, 18, 20, 0.5), logoSize: 20}
		led = [2]float64{55, -6}
	case "darwin":
		m = boxModel{w: 110, d: 110, h: 34, r: 20,
			top: [2]style.Color{style.Hex("#FBFBFC"), style.Hex("#D2D2D6")}, side: style.RGB(230, 230, 234), edge: style.RGBA(0, 0, 0, 0.1),
			logo: "apple", logoColor: style.Hex("#1D1D1F"), logoSize: 30}
		led = [2]float64{38, -19}
	default:
		m = boxModel{w: 84, d: 84, h: 40, r: 6,
			top: [2]style.Color{style.Hex("#55565C"), style.Hex("#2F3035")}, side: style.RGB(54, 55, 60), edge: style.RGBA(255, 255, 255, 0.14),
			logo: "linux", logoColor: style.Hex("#ECECEF"), logoSize: 30, detail: style.Hex("#1C1D20"), detailW: 1.2}
	}
	m.ortho, m.zoom, m.shadow = true, 1.25, true
	m.Mark = mark
	pb := m.project()
	pb.led = pb.at(led[0], led[1], -m.d/2-0.3)
	if m.detailW > 0 {
		// Two grooves around the front and the left side, the faces in view.
		hw, hd := m.w/2, m.d/2
		for _, y := range []float64{-m.h / 3, -m.h * 2 / 3} {
			pb.details = append(pb.details,
				[2][2]float32{pb.at(-hw+m.r, y, -hd-0.3), pb.at(hw-m.r, y, -hd-0.3)},
				[2][2]float32{pb.at(-hw-0.3, y, -hd+m.r), pb.at(-hw-0.3, y, hd-m.r)})
		}
	}
	return pb
}

// LayerModel is a layer of the run-mode illustration, in a color.
func LayerModel(face style.Color) BoxModel {
	side := face.Mix(style.RGB(0, 0, 0), 0.12)
	return boxModel{w: 108, d: 108, h: 9, r: 12, yaw: 45, pitch: 32, zoom: 1,
		top: [2]style.Color{face, face.Mix(style.RGB(0, 0, 0), 0.05)}, side: side, edge: style.RGBA(0, 0, 0, 0.08)}.project()
}

// BoxModel is a boxModel as seen, in the illustration's units around
// the top's centre.
type BoxModel struct {
	m       boxModel
	top     [][2]float32
	bottom  [][2]float32
	quads   [][4][2]float32
	stops   []ui.GradientStop
	details [][2][2]float32
	led     [2]float32
	logoT   ui.Matrix
	at      func(x, y, z float64) [2]float32
}

// Indicator returns the projected light position relative to the computer's top centre.
func (pb BoxModel) Indicator() [2]float32 { return pb.led }

// project sees m: the top's outline, the sides that face the viewer as
// quads with their shading as a gradient from left to right, and the
// transform that lays the logo on the top.
func (m boxModel) project() BoxModel {
	ya, pa := m.yaw*math.Pi/180, m.pitch*math.Pi/180
	ca, sa, cb, sb := math.Cos(ya), math.Sin(ya), math.Cos(pa), math.Sin(pa)
	at := func(x, y, z float64) [2]float32 {
		x1, z1 := x*ca+z*sa, -x*sa+z*ca
		y2, z2 := y*cb+z1*sb, z1*cb-y*sb
		s := artCamera / (artCamera + z2) * m.zoom
		return [2]float32{float32(x1 * s), float32(-y2 * s)}
	}
	// A side faces the viewer when its outward normal points toward the
	// camera, or, in the fixed view, down the picture.
	facing := func(nx, nz float64) bool { return -nx*sa+nz*ca < 0 }
	if m.ortho {
		at = func(x, y, z float64) [2]float32 {
			return [2]float32{float32((viewX[0]*x + viewX[1]*z) * m.zoom), float32((viewY[0]*x + viewY[1]*z - y) * m.zoom)}
		}
		facing = func(nx, nz float64) bool { return viewY[0]*nx+viewY[1]*nz > 0 }
	}
	// The outline, around four quarter circles.
	const n = 6
	hw, hd, r := m.w/2, m.d/2, m.r
	var ring [][2]float64
	for _, k := range [][3]float64{{hw - r, hd - r, 0}, {-(hw - r), hd - r, 90}, {-(hw - r), -(hd - r), 180}, {hw - r, -(hd - r), 270}} {
		for i := 0; i <= n; i++ {
			t := (k[2] + 90*float64(i)/n) * math.Pi / 180
			ring = append(ring, [2]float64{k[0] + r*math.Cos(t), k[1] + r*math.Sin(t)})
		}
	}
	pb := BoxModel{m: m, at: at}
	for _, q := range ring {
		pb.top = append(pb.top, at(q[0], 0, q[1]))
		pb.bottom = append(pb.bottom, at(q[0], -m.h, q[1]))
	}
	// The sides facing the viewer, lit from the front left.
	type lit struct {
		x float32
		c style.Color
	}
	var shades []lit
	lx, lz := -0.35, -0.94
	minX, maxX := float32(math.Inf(1)), float32(math.Inf(-1))
	for i := range ring {
		p, q := ring[i], ring[(i+1)%len(ring)]
		dx, dz := q[0]-p[0], q[1]-p[1]
		l := math.Hypot(dx, dz)
		if l < 0.01 {
			continue
		}
		nx, nz := dz/l, -dx/l
		if nx*(p[0]+q[0])+nz*(p[1]+q[1]) < 0 {
			nx, nz = -nx, -nz
		}
		if !facing(nx, nz) {
			continue
		}
		quad := [4][2]float32{at(p[0], 0, p[1]), at(q[0], 0, q[1]), at(q[0], -m.h, q[1]), at(p[0], -m.h, p[1])}
		pb.quads = append(pb.quads, quad)
		mid := (quad[0][0] + quad[1][0] + quad[2][0] + quad[3][0]) / 4
		k := float32(0.62 + 0.42*max(0, nx*lx+nz*lz))
		shades = append(shades, lit{mid, scaleColor(m.side, k)})
		for _, v := range quad {
			minX, maxX = min(minX, v[0]), max(maxX, v[0])
		}
	}
	for i := range shades {
		for j := i + 1; j < len(shades); j++ {
			if shades[j].x < shades[i].x {
				shades[i], shades[j] = shades[j], shades[i]
			}
		}
	}
	if span := maxX - minX; span > 0 {
		for _, s := range shades {
			pb.stops = append(pb.stops, ui.GradientStop{Color: s.c, At: (s.x - minX) / span})
		}
	}
	// The logo: the top's plane around its centre, as an affine transform
	// (scale, then slant, then turn), which is also what perspective looks
	// like over so small a mark; its top edge toward the back.
	o, ux, dv := at(0, 0, 0), at(10, 0, 0), at(0, 0, -10)
	sx, sy, skew, turn := affineParts(float64(ux[0]-o[0])/10, float64(ux[1]-o[1])/10, float64(dv[0]-o[0])/10, float64(dv[1]-o[1])/10)
	pb.logoT = ui.Scaling(float32(sx), float32(sy)).Then(ui.Skewing(float32(skew), 0)).Then(ui.Rotation(float32(turn)))
	return pb
}

// affineParts splits the linear map x' = a·x + c·y, y' = b·x + d·y into a
// scale (sx, sy), then a horizontal slant of skew degrees, then a clockwise
// turn of turn degrees, the transforms ui offers.
// Notes: the map must keep orientation (a·d − b·c > 0), as a top seen from
// above does.
func affineParts(a, b, c, d float64) (sx, sy, skew, turn float64) {
	sx, theta := math.Hypot(a, b), math.Atan2(b, a)
	slant := math.Cos(theta)*c + math.Sin(theta)*d
	sy = -math.Sin(theta)*c + math.Cos(theta)*d
	return sx, sy, math.Atan(slant/sy) * 180 / math.Pi, theta * 180 / math.Pi
}

// scaleColor darkens or lightens c by k.
func scaleColor(c style.Color, k float32) style.Color {
	f := func(v uint8) uint8 { return uint8(min(255, max(0, float32(v)*k+0.5))) }
	return style.RGBA(f(c.R), f(c.G), f(c.B), float32(c.A)/255)
}

// poly is a closed path through pts, moved by (x, y).
func poly(pts [][2]float32, x, y float32) *ui.Path {
	var p ui.Path
	for i, v := range pts {
		if i == 0 {
			p.MoveTo(x+v[0], y+v[1])
		} else {
			p.LineTo(x+v[0], y+v[1])
		}
	}
	return p.Close()
}

// draw paints the box with its top's centre at (x, y).
func (pb BoxModel) Draw(p *ui.Painter, x, y float32) { pb.DrawAlpha(p, x, y, 1) }

// DrawAlpha paints the box at an opacity: its shadow, its sides, its top,
// the logo on it, then its grooves.
func (pb BoxModel) DrawAlpha(p *ui.Painter, x, y float32, alpha float32) {
	m := pb.m
	if m.shadow {
		x0, x1, y1 := float32(math.Inf(1)), float32(math.Inf(-1)), float32(math.Inf(-1))
		for _, v := range pb.bottom {
			x0, x1, y1 = min(x0, v[0]), max(x1, v[0]), max(y1, v[1])
		}
		// A soft oval on the ground, two of them for a blur.
		cx, cy, rx := x+(x0+x1)/2, y+y1+3, (x1-x0)/2
		p.Transform(ui.Scaling(1, 0.13).Around(cx, cy), func() {
			p.FillPath((&ui.Path{}).Circle(cx, cy, rx*1.02), style.RGBA(0, 0, 0, 0.07*alpha))
			p.FillPath((&ui.Path{}).Circle(cx, cy, rx*0.82), style.RGBA(0, 0, 0, 0.08*alpha))
		})
	}
	var sides ui.Path
	for _, q := range pb.quads {
		sides.MoveTo(x+q[0][0], y+q[0][1]).LineTo(x+q[1][0], y+q[1][1]).LineTo(x+q[2][0], y+q[2][1]).LineTo(x+q[3][0], y+q[3][1]).Close()
	}
	stops := make([]ui.GradientStop, len(pb.stops))
	for i, s := range pb.stops {
		stops[i] = ui.GradientStop{Color: s.Color.Alpha(alpha), At: s.At}
	}
	if len(stops) > 0 {
		g := ui.LinearGradient{From: stops[0].Color, To: stops[len(stops)-1].Color, Angle: 90, Stops: stops}
		p.FillPathGradient(&sides, g)
		p.StrokePathGradient(&sides, 0.6, g)
	}
	top := poly(pb.top, x, y)
	p.FillPathGradient(top, ui.LinearGradient{From: m.top[0].Alpha(alpha), To: m.top[1].Alpha(alpha), Angle: 180})
	p.StrokePath(top, 1, m.edge.Alpha(alpha))
	if m.logo != "" {
		if logo := m.Mark; logo != nil {
			s := m.logoSize
			p.Transform(pb.logoT.Around(x, y), func() {
				p.Icon(logo, ui.Rect{X: x - s/2, Y: y - s/2, W: s, H: s}, m.logoColor.Alpha(alpha))
			})
		}
	}
	if len(pb.details) > 0 {
		var det ui.Path
		for _, l := range pb.details {
			det.MoveTo(x+l[0][0], y+l[0][1]).LineTo(x+l[1][0], y+l[1][1])
		}
		p.StrokePath(&det, m.detailW, m.detail.Alpha(alpha))
	}
}
