package transform

import (
	"math"

	"designtool/internal/geom"
)

// Parts is an affine transform split as Translate(TX, TY) · Rotate(Rotation)
// · Scale(SX, SY): the content is scaled along its own axes first, then
// rotated clockwise by Rotation degrees, then moved.
type Parts struct {
	TX, TY   float64
	Rotation float64
	SX, SY   float64
}

// epsilon is the tolerance for treating a transform as skew-free.
const epsilon = 1e-6

// Decompose splits m into Parts. ok is false when m skews, mirrors or
// collapses the plane, which Parts cannot express.
func Decompose(m geom.Affine) (p Parts, ok bool) {
	sx, sy := math.Hypot(m.A, m.B), math.Hypot(m.C, m.D)
	det := m.A*m.D - m.B*m.C
	if sx < epsilon || sy < epsilon || det <= 0 {
		return Parts{}, false
	}
	if math.Abs(m.A*m.C+m.B*m.D) > epsilon*sx*sy {
		return Parts{}, false
	}
	rot := math.Atan2(m.B, m.A) * 180 / math.Pi
	if math.Abs(rot) < 1e-9 {
		rot = 0
	}
	return Parts{TX: m.E, TY: m.F, Rotation: rot, SX: sx, SY: sy}, true
}

// Uniform reports whether the scale is the same along both axes.
func (p Parts) Uniform() bool {
	return math.Abs(p.SX-p.SY) <= epsilon*math.Max(p.SX, p.SY)
}

// MeanScale is the factor lengths such as stroke widths scale by under m.
func MeanScale(m geom.Affine) float64 {
	return math.Sqrt(math.Abs(m.A*m.D - m.B*m.C))
}

// Linear applies only the linear part of m to a direction.
func Linear(m geom.Affine, v geom.Vec) geom.Vec {
	return geom.Vec{X: m.A*v.X + m.C*v.Y, Y: m.B*v.X + m.D*v.Y}
}
