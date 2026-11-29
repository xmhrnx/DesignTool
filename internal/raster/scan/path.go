package scan

import (
	"math"

	"designtool/internal/geom"
)

// tolerance is the maximum distance, in pixels, between a curve and the
// polyline that replaces it.
const tolerance = 0.1

// maxSubdiv caps the number of lines one curve is split into.
const maxSubdiv = 256

// AddPath adds path p, transformed by m into device pixels, as fill
// outlines. Every subpath is closed implicitly.
func (r *Rasterizer) AddPath(p geom.Path, m geom.Affine) {
	for _, s := range p {
		switch s.Kind {
		case geom.SegMove:
			r.MoveTo(m.Apply(s.Pts[0]))
		case geom.SegLine:
			r.LineTo(m.Apply(s.Pts[0]))
		case geom.SegQuad:
			r.quadTo(m.Apply(s.Pts[0]), m.Apply(s.Pts[1]))
		case geom.SegCubic:
			r.cubicTo(m.Apply(s.Pts[0]), m.Apply(s.Pts[1]), m.Apply(s.Pts[2]))
		case geom.SegClose:
			r.Close()
		}
	}
	r.Close()
}

// quadTo flattens a quadratic Bézier from the current point.
func (r *Rasterizer) quadTo(c, e geom.Vec) {
	p0 := r.cur
	dd := p0.Sub(c.Mul(2)).Add(e).Len()
	n := segments(math.Sqrt(dd / (4 * tolerance)))
	for i := 1; i <= n; i++ {
		t := float64(i) / float64(n)
		u := 1 - t
		r.LineTo(geom.Vec{
			X: u*u*p0.X + 2*u*t*c.X + t*t*e.X,
			Y: u*u*p0.Y + 2*u*t*c.Y + t*t*e.Y,
		})
	}
}

// cubicTo flattens a cubic Bézier from the current point.
func (r *Rasterizer) cubicTo(c1, c2, e geom.Vec) {
	p0 := r.cur
	d1 := p0.Sub(c1.Mul(2)).Add(c2).Len()
	d2 := c1.Sub(c2.Mul(2)).Add(e).Len()
	n := segments(math.Sqrt(0.75 * math.Max(d1, d2) / tolerance))
	for i := 1; i <= n; i++ {
		t := float64(i) / float64(n)
		u := 1 - t
		a, b, c, d := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
		r.LineTo(geom.Vec{
			X: a*p0.X + b*c1.X + c*c2.X + d*e.X,
			Y: a*p0.Y + b*c1.Y + c*c2.Y + d*e.Y,
		})
	}
}

// segments rounds a subdivision estimate to a usable count.
func segments(f float64) int {
	if math.IsNaN(f) || f < 1 {
		return 1
	}
	return min(maxSubdiv, int(math.Ceil(f)))
}
