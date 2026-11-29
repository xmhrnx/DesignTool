package boolean

import (
	"cmp"
	"slices"
)

// pairMargin widens boxes so that pieces passing within one grid unit of
// each other's end points are still compared.
const pairMargin = 1

// forEachCandidatePair calls fn for every pair of pieces whose bounds,
// widened by pairMargin, overlap. It sweeps the pieces sorted by min x.
func forEachCandidatePair(ps []piece, fn func(i, j int)) {
	type span struct {
		minX, minY, maxX, maxY float64
		i                      int
	}
	spans := make([]span, len(ps))
	for i, p := range ps {
		x0, y0, x1, y1 := p.box()
		spans[i] = span{x0, y0, x1, y1, i}
	}
	slices.SortFunc(spans, func(a, b span) int { return cmp.Compare(a.minX, b.minX) })
	for k, s := range spans {
		for _, o := range spans[k+1:] {
			if o.minX > s.maxX+pairMargin {
				break
			}
			if o.minY > s.maxY+pairMargin || o.maxY < s.minY-pairMargin {
				continue
			}
			fn(s.i, o.i)
		}
	}
}
