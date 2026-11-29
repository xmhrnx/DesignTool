package boolean

import (
	"fmt"
	"math"

	"designtool/internal/geom"
)

// flattenShapes turns every shape into closed rings of document points.
func flattenShapes(shapes []Shape, tol float64) ([][][]geom.Vec, error) {
	out := make([][][]geom.Vec, len(shapes))
	for i, s := range shapes {
		for _, line := range geom.Flatten(s.Path, tol) {
			for _, v := range line {
				if math.IsNaN(v.X) || math.IsNaN(v.Y) || math.IsInf(v.X, 0) || math.IsInf(v.Y, 0) {
					return nil, fmt.Errorf("%w: shape %d has point (%v, %v)", ErrNonFinite, i, v.X, v.Y)
				}
			}
			if line[0] != line[len(line)-1] {
				line = append(line, line[0])
			}
			if len(line) >= 4 {
				out[i] = append(out[i], line)
			}
		}
	}
	return out, nil
}

// buildPieces snaps the rings to the grid and returns their edges,
// skipping edges that collapse to a point.
func buildPieces(rings [][][]geom.Vec, g grid) []piece {
	var out []piece
	for shape, list := range rings {
		for _, ring := range list {
			prev := g.snap(ring[0])
			for _, v := range ring[1:] {
				p := g.snap(v)
				if p != prev {
					out = append(out, piece{a: prev, b: p, shape: int32(shape)})
				}
				prev = p
			}
		}
	}
	return out
}
