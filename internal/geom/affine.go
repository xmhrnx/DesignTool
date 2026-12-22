package geom

import "math"

// Affine is a 2D affine transform [A C E; B D F; 0 0 1], mapping
// (x, y) to (A*x + C*y + E, B*x + D*y + F).
type Affine struct {
	A, B, C, D, E, F float64
}

// Identity is the transform that changes nothing.
var Identity = Affine{A: 1, D: 1}

// Translate returns a translation by (x, y).
func Translate(x, y float64) Affine { return Affine{A: 1, D: 1, E: x, F: y} }

// Scale returns a scale by (sx, sy) around the origin.
func Scale(sx, sy float64) Affine { return Affine{A: sx, D: sy} }

// Rotate returns a clockwise rotation by deg degrees around the origin
// (y points down, as on screen).
func Rotate(deg float64) Affine {
	s, c := math.Sincos(deg * math.Pi / 180)
	return Affine{A: c, B: s, C: -s, D: c}
}

// RotateAround rotates by deg degrees around p.
func RotateAround(deg float64, p Vec) Affine {
	return Translate(p.X, p.Y).Mul(Rotate(deg)).Mul(Translate(-p.X, -p.Y))
}

// Mul returns m·o: o is applied first, then m.
func (m Affine) Mul(o Affine) Affine {
	return Affine{
		A: m.A*o.A + m.C*o.B,
		B: m.B*o.A + m.D*o.B,
		C: m.A*o.C + m.C*o.D,
		D: m.B*o.C + m.D*o.D,
		E: m.A*o.E + m.C*o.F + m.E,
		F: m.B*o.E + m.D*o.F + m.F,
	}
}

// Apply transforms p.
func (m Affine) Apply(p Vec) Vec {
	return Vec{m.A*p.X + m.C*p.Y + m.E, m.B*p.X + m.D*p.Y + m.F}
}

// Invert returns the inverse transform; a degenerate transform inverts
// to the identity.
func (m Affine) Invert() Affine {
	det := m.A*m.D - m.B*m.C
	if det == 0 {
		return Identity
	}
	id := 1 / det
	return Affine{
		A: m.D * id, B: -m.B * id, C: -m.C * id, D: m.A * id,
		E: (m.C*m.F - m.D*m.E) * id,
		F: (m.B*m.E - m.A*m.F) * id,
	}
}

// BoundsOf returns the axis-aligned bounds of r after the transform.
func (m Affine) BoundsOf(r Rect) Rect {
	// Translation and axis-aligned scaling dominate canvas layout.
	if m.B == 0 && m.C == 0 {
		return RectFromPoints(m.Apply(r.Min()), m.Apply(r.Max()))
	}
	pts := [4]Vec{
		m.Apply(Vec{r.X, r.Y}), m.Apply(Vec{r.X + r.W, r.Y}),
		m.Apply(Vec{r.X, r.Y + r.H}), m.Apply(Vec{r.X + r.W, r.Y + r.H}),
	}
	minX, minY, maxX, maxY := pts[0].X, pts[0].Y, pts[0].X, pts[0].Y
	for _, p := range pts[1:] {
		minX, maxX = math.Min(minX, p.X), math.Max(maxX, p.X)
		minY, maxY = math.Min(minY, p.Y), math.Max(maxY, p.Y)
	}
	return Rect{minX, minY, maxX - minX, maxY - minY}
}
