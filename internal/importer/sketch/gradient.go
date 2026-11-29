package sketch

import (
	"math"

	"designtool/internal/geom"
	"designtool/internal/importer/sketch/curve"
	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// defaultAngle is top to bottom, Sketch's default gradient direction.
const defaultAngle = 180

// gradient converts a gradient on a w×h box (1×1 when unknown).
func (c *converter) gradient(g wire.Gradient, w, h float64) model.Paint {
	stops := make([]model.ColorStop, 0, len(g.Stops))
	for _, s := range g.Stops {
		stops = append(stops, model.ColorStop{Position: s.Position, Color: toColor(&s.Color)})
	}
	switch g.GradientType {
	case wire.GradientLinear:
		return model.Paint{Type: model.PaintLinear, Stops: stops, Angle: c.gradientAngle(g, w, h)}
	case wire.GradientRadial:
		return model.Paint{Type: model.PaintRadial, Stops: stops}
	default:
		c.count("%d angular gradients were imported as radial gradients")
		return model.Paint{Type: model.PaintRadial, Stops: stops}
	}
}

// gradientAngle turns the from and to points (normalized to the box)
// into a CSS angle on a w×h box: 0 up, 90 right, 180 down.
func (c *converter) gradientAngle(g wire.Gradient, w, h float64) float64 {
	if w <= 0 || h <= 0 {
		w, h = 1, 1
	}
	from, err := curve.ParsePoint(g.From)
	if err != nil {
		c.warnf("gradient start: %v; drawn top to bottom", err)
		return defaultAngle
	}
	to, err := curve.ParsePoint(g.To)
	if err != nil {
		c.warnf("gradient end: %v; drawn top to bottom", err)
		return defaultAngle
	}
	d := geom.Vec{X: (to.X - from.X) * w, Y: (to.Y - from.Y) * h}
	if d.X == 0 && d.Y == 0 {
		return defaultAngle
	}
	a := math.Atan2(d.X, -d.Y) * 180 / math.Pi
	if a < 0 {
		a += 360
	}
	return math.Round(a*1000) / 1000
}
