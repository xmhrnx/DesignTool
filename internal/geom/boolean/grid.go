package boolean

import (
	"math"

	"designtool/internal/geom"
)

// gridSteps is the most grid units spanning the larger side of the
// inputs' bounds. 2^24 keeps every cross product of grid differences below 2^53,
// so orientation tests on grid points are exact.
const gridSteps = 1 << 24

// grid maps document coordinates to integer grid units and back.
type grid struct {
	origin geom.Vec
	q      float64 // document units per grid unit
}

// newGrid fits a grid over every point of rings.
func newGrid(rings [][][]geom.Vec) grid {
	first := true
	var minX, minY, maxX, maxY float64
	for _, shape := range rings {
		for _, ring := range shape {
			for _, v := range ring {
				if first {
					minX, minY, maxX, maxY = v.X, v.Y, v.X, v.Y
					first = false
					continue
				}
				minX, maxX = math.Min(minX, v.X), math.Max(maxX, v.X)
				minY, maxY = math.Min(minY, v.Y), math.Max(maxY, v.Y)
			}
		}
	}
	extent := math.Max(maxX-minX, maxY-minY)
	if extent <= 0 {
		extent = 1
	}
	// A power-of-two quantum and an origin on the grid keep coordinates that
	// are short binary fractions (integers, halves, ...) exact.
	q := math.Exp2(math.Ceil(math.Log2(extent / gridSteps)))
	origin := geom.Vec{X: math.Floor(minX/q) * q, Y: math.Floor(minY/q) * q}
	return grid{origin: origin, q: q}
}

// snap rounds a document point to the nearest grid point.
func (g grid) snap(v geom.Vec) pt {
	return pt{math.Round((v.X - g.origin.X) / g.q), math.Round((v.Y - g.origin.Y) / g.q)}
}

// unsnap returns the document position of a grid point.
func (g grid) unsnap(p pt) geom.Vec {
	return geom.Vec{X: g.origin.X + p.x*g.q, Y: g.origin.Y + p.y*g.q}
}
