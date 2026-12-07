package geom

// Simplify approximates p with straight segments at most tol away from
// it, dropping points closer than tol to the last one kept, for drawing
// a path small on screen. Subpaths that shrink to a point are left out.
func Simplify(p Path, tol float64) Path {
	var out Path
	for _, poly := range Flatten(p, tol) {
		kept := 0
		for i, v := range poly {
			if i == 0 {
				out = append(out, Segment{Kind: SegMove, Pts: [3]Vec{v}})
				continue
			}
			prev := out[len(out)-1].Pts[0]
			if v.Dist(prev) < tol {
				continue
			}
			out = append(out, Segment{Kind: SegLine, Pts: [3]Vec{v}})
			kept++
		}
		if kept == 0 {
			out = out[:len(out)-1]
		}
	}
	return out
}
