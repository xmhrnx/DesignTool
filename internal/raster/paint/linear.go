package paint

import (
	"math"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// Linear is a linear gradient across a node box, with the angle following
// the CSS convention (0 runs bottom to top, 90 left to right).
type Linear struct {
	// t = a*x + b*y + c for device pixel center (x, y).
	a, b, c float64
	lut     *lut
}

// NewLinear builds a linear gradient for a w×h box; toLocal maps device
// pixels to box coordinates.
func NewLinear(p model.Paint, w, h float64, toLocal geom.Affine) *Linear {
	s, c := math.Sincos(p.Angle * math.Pi / 180)
	dir := geom.Vec{X: s, Y: -c}
	length := math.Abs(w*s) + math.Abs(h*c)
	if length == 0 {
		length = 1
	}
	// t(local) = dot(local - center, dir)/length + 0.5, composed with
	// local = toLocal(device).
	m := toLocal
	ka, kb := dir.X/length, dir.Y/length
	kc := 0.5 - (w/2*dir.X+h/2*dir.Y)/length
	return &Linear{
		a:   ka*m.A + kb*m.B,
		b:   ka*m.C + kb*m.D,
		c:   ka*m.E + kb*m.F + kc,
		lut: newLUT(p.Stops, p.EffectiveOpacity()),
	}
}

// Shade writes gradient colors for a run of pixels.
func (g *Linear) Shade(x, y int, dst []Color) {
	t := g.a*(float64(x)+0.5) + g.b*(float64(y)+0.5) + g.c
	for i := range dst {
		dst[i] = g.lut.at(t)
		t += g.a
	}
}
