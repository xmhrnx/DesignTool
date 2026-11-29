package paint

import (
	"math"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// Radial is a radial gradient: an ellipse centered in the node box whose
// radii are half the box size, from the center (0) to the edge (1).
type Radial struct {
	// m maps device pixels to unit-circle coordinates around the center.
	m   geom.Affine
	lut *lut
}

// NewRadial builds a radial gradient for a w×h box; toLocal maps device
// pixels to box coordinates.
func NewRadial(p model.Paint, w, h float64, toLocal geom.Affine) *Radial {
	rx, ry := math.Max(w/2, 1e-9), math.Max(h/2, 1e-9)
	unit := geom.Scale(1/rx, 1/ry).Mul(geom.Translate(-w/2, -h/2))
	return &Radial{m: unit.Mul(toLocal), lut: newLUT(p.Stops, p.EffectiveOpacity())}
}

// Shade writes gradient colors for a run of pixels.
func (g *Radial) Shade(x, y int, dst []Color) {
	p := g.m.Apply(geom.Vec{X: float64(x) + 0.5, Y: float64(y) + 0.5})
	for i := range dst {
		dst[i] = g.lut.at(math.Sqrt(p.X*p.X + p.Y*p.Y))
		p.X += g.m.A
		p.Y += g.m.B
	}
}
