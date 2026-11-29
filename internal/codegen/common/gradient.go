package common

import (
	"math"

	"designtool/internal/geom"
)

// GradientLine returns the start and end of a CSS linear gradient at
// angle degrees across a w×h box: the line runs through the center so
// that the corners get the first and last stop, as in CSS.
func GradientLine(angle, w, h float64) (geom.Vec, geom.Vec) {
	rad := angle * math.Pi / 180
	dx, dy := math.Sin(rad), -math.Cos(rad)
	half := (math.Abs(w*dx) + math.Abs(h*dy)) / 2
	c := geom.Vec{X: w / 2, Y: h / 2}
	d := geom.Vec{X: dx * half, Y: dy * half}
	return c.Sub(d), c.Add(d)
}
