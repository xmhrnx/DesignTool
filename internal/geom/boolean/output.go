package boolean

import (
	"slices"

	"designtool/internal/geom"
)

// sliverFraction sets the narrowest kept contour: one whose average width
// (2·area/perimeter) is below this fraction of the tolerance is dropped.
const sliverFraction = 0.01

// buildPath cleans up contours and writes them as closed polygons in
// document coordinates.
func buildPath(cs []contour, g grid, tol float64) geom.Path {
	minWidth := max(2, sliverFraction*tol/g.q)
	var kept []contour
	for _, c := range cs {
		c = c.simplify()
		if c == nil {
			continue
		}
		a := c.area2()
		if a < 0 {
			a = -a
		}
		if a == 0 || a < minWidth*c.perimeter() {
			continue
		}
		kept = append(kept, c.rotateToMin())
	}
	slices.SortStableFunc(kept, func(a, b contour) int { return a[0].compare(b[0]) })
	var p geom.Path
	for _, c := range kept {
		p = append(p, geom.Segment{Kind: geom.SegMove, Pts: [3]geom.Vec{g.unsnap(c[0])}})
		for _, v := range c[1:] {
			p = append(p, geom.Segment{Kind: geom.SegLine, Pts: [3]geom.Vec{g.unsnap(v)}})
		}
		p = append(p, geom.Segment{Kind: geom.SegClose})
	}
	return p
}
