package geom

import "math"

// kappa places cubic control points that approximate a quarter circle.
const kappa = 0.5522847498

// EllipsePath returns a closed ellipse inscribed in r.
func EllipsePath(r Rect) Path {
	cx, cy, rx, ry := r.X+r.W/2, r.Y+r.H/2, r.W/2, r.H/2
	kx, ky := rx*kappa, ry*kappa
	return Path{
		{Kind: SegMove, Pts: [3]Vec{{cx + rx, cy}}},
		{Kind: SegCubic, Pts: [3]Vec{{cx + rx, cy + ky}, {cx + kx, cy + ry}, {cx, cy + ry}}},
		{Kind: SegCubic, Pts: [3]Vec{{cx - kx, cy + ry}, {cx - rx, cy + ky}, {cx - rx, cy}}},
		{Kind: SegCubic, Pts: [3]Vec{{cx - rx, cy - ky}, {cx - kx, cy - ry}, {cx, cy - ry}}},
		{Kind: SegCubic, Pts: [3]Vec{{cx + kx, cy - ry}, {cx + rx, cy - ky}, {cx + rx, cy}}},
		{Kind: SegClose},
	}
}

// RoundRectPath returns a closed rectangle with corner radii given
// clockwise from the top left; radii are clamped to half the shorter side.
func RoundRectPath(r Rect, radii [4]float64) Path {
	lim := math.Min(r.W, r.H) / 2
	for i := range radii {
		radii[i] = math.Max(0, math.Min(radii[i], lim))
	}
	tl, tr, br, bl := radii[0], radii[1], radii[2], radii[3]
	x0, y0, x1, y1 := r.X, r.Y, r.X+r.W, r.Y+r.H
	p := Path{{Kind: SegMove, Pts: [3]Vec{{x0 + tl, y0}}}}
	line := func(x, y float64) { p = append(p, Segment{Kind: SegLine, Pts: [3]Vec{{x, y}}}) }
	corner := func(c1, c2, end Vec) { p = append(p, Segment{Kind: SegCubic, Pts: [3]Vec{c1, c2, end}}) }
	line(x1-tr, y0)
	if tr > 0 {
		corner(Vec{x1 - tr + tr*kappa, y0}, Vec{x1, y0 + tr - tr*kappa}, Vec{x1, y0 + tr})
	}
	line(x1, y1-br)
	if br > 0 {
		corner(Vec{x1, y1 - br + br*kappa}, Vec{x1 - br + br*kappa, y1}, Vec{x1 - br, y1})
	}
	line(x0+bl, y1)
	if bl > 0 {
		corner(Vec{x0 + bl - bl*kappa, y1}, Vec{x0, y1 - bl + bl*kappa}, Vec{x0, y1 - bl})
	}
	line(x0, y0+tl)
	if tl > 0 {
		corner(Vec{x0, y0 + tl - tl*kappa}, Vec{x0 + tl - tl*kappa, y0}, Vec{x0 + tl, y0})
	}
	return append(p, Segment{Kind: SegClose})
}

// PolygonPath returns a regular polygon with n corners inscribed in r,
// the first corner at the top.
func PolygonPath(r Rect, n int) Path {
	return starPath(r, max(3, n), 1)
}

// StarPath returns a star with n points inscribed in r; inner is the
// inner radius as a fraction of the outer one.
func StarPath(r Rect, n int, inner float64) Path {
	return starPath(r, max(3, n), inner)
}

func starPath(r Rect, n int, inner float64) Path {
	cx, cy, rx, ry := r.X+r.W/2, r.Y+r.H/2, r.W/2, r.H/2
	steps := n
	if inner != 1 {
		steps = n * 2
	}
	p := make(Path, 0, steps+1)
	for i := 0; i < steps; i++ {
		a := -math.Pi/2 + float64(i)*2*math.Pi/float64(steps)
		f := 1.0
		if inner != 1 && i%2 == 1 {
			f = inner
		}
		v := Vec{cx + math.Cos(a)*rx*f, cy + math.Sin(a)*ry*f}
		kind := SegLine
		if i == 0 {
			kind = SegMove
		}
		p = append(p, Segment{Kind: kind, Pts: [3]Vec{v}})
	}
	return append(p, Segment{Kind: SegClose})
}
