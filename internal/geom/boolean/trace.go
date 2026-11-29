package boolean

import "math"

// tracer chains directed result edges into closed contours.
type tracer struct {
	edges []dirEdge
	out   map[pt][]int32 // outgoing edges per vertex
}

// traceContours follows each edge to the outgoing edge that turns most
// sharply left, so contours touching at a vertex stay separate.
func traceContours(edges []dirEdge) []contour {
	t := &tracer{edges: edges, out: make(map[pt][]int32, len(edges))}
	for i, e := range edges {
		t.out[e.from] = append(t.out[e.from], int32(i))
	}
	used := make([]bool, len(edges))
	var res []contour
	for i := range edges {
		if used[i] {
			continue
		}
		var c contour
		for j := i; !used[j]; j = t.next(j) {
			used[j] = true
			c = append(c, edges[j].from)
		}
		res = append(res, c)
	}
	return res
}

// next returns the edge leaving edge i's end that comes first clockwise
// from the direction back along edge i.
func (t *tracer) next(i int) int {
	e := t.edges[i]
	cands := t.out[e.to]
	if len(cands) == 1 {
		return int(cands[0])
	}
	back := angle(e.from.sub(e.to))
	best, bestTurn := i, math.Inf(1)
	for _, c := range cands {
		turn := back - angle(t.edges[c].to.sub(t.edges[c].from))
		for turn <= 0 {
			turn += 2 * math.Pi
		}
		if turn < bestTurn {
			best, bestTurn = int(c), turn
		}
	}
	return best
}

func angle(v pt) float64 { return math.Atan2(v.y, v.x) }
