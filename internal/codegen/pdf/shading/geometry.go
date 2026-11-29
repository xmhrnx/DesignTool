package shading

import (
	"math"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// minRadius keeps radial gradient matrices invertible for flat boxes.
const minRadius = 1e-3

// Geometry places a gradient in a node box: the shading's coordinates
// and the transform from shading space to box coordinates.
type Geometry struct {
	// Radial selects a radial shading; otherwise it is axial.
	Radial bool
	// Coords are the shading's Coords entry.
	Coords []float64
	// Matrix maps shading space to box coordinates.
	Matrix geom.Affine
}

// Place returns the geometry of a gradient paint over a w×h box,
// matching the rasterizer: linear gradients run along the CSS angle
// across the box's projected length, radial ones fill the ellipse
// inscribed in the box.
func Place(p model.Paint, w, h float64) Geometry {
	if p.Type == model.PaintRadial {
		rx, ry := math.Max(w/2, minRadius), math.Max(h/2, minRadius)
		return Geometry{
			Radial: true,
			Coords: []float64{0, 0, 0, 0, 0, 1},
			Matrix: geom.Translate(w/2, h/2).Mul(geom.Scale(rx, ry)),
		}
	}
	s, c := math.Sincos(p.Angle * math.Pi / 180)
	dir := geom.Vec{X: s, Y: -c}
	length := math.Abs(w*s) + math.Abs(h*c)
	if length == 0 {
		length = 1
	}
	center := geom.Vec{X: w / 2, Y: h / 2}
	p0, p1 := center.Sub(dir.Mul(length/2)), center.Add(dir.Mul(length/2))
	return Geometry{Coords: []float64{p0.X, p0.Y, p1.X, p1.Y}, Matrix: geom.Identity}
}
