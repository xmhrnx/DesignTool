package boolean

import (
	"cmp"
	"math"
	"slices"
)

// dirEdge is a result edge, directed so the filled area is on its left
// (math orientation).
type dirEdge struct {
	from, to pt
}

// classifier finds the winding numbers on both sides of each arrangement
// edge by casting a ray from its midpoint: down (toward -y) for mostly
// horizontal edges, left (toward -x) for mostly vertical ones. All tests
// use doubled coordinates so midpoints stay on the integer lattice.
type classifier struct {
	arr    *arrangement
	ev     evaluator
	xs, ys *spanIndex
	w, w2  []int32
}

// classify returns the arrangement edges that separate result area from
// non-result area, sorted for deterministic tracing.
func classify(arr *arrangement, ev evaluator) []dirEdge {
	c := newClassifier(arr, ev)
	var out []dirEdge
	for i := range arr.edges {
		if e, ok := c.edge(i); ok {
			out = append(out, e)
		}
	}
	slices.SortFunc(out, func(a, b dirEdge) int {
		return cmp.Or(a.from.compare(b.from), a.to.compare(b.to))
	})
	return out
}

func newClassifier(arr *arrangement, ev evaluator) *classifier {
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, e := range arr.edges {
		minX, maxX = min(minX, e.lo.x), max(maxX, e.hi.x)
		minY = min(minY, e.lo.y, e.hi.y)
		maxY = max(maxY, e.lo.y, e.hi.y)
	}
	n := len(arr.edges)
	c := &classifier{
		arr: arr, ev: ev,
		xs: newSpanIndex(minX, maxX, n), ys: newSpanIndex(minY, maxY, n),
		w: make([]int32, arr.k), w2: make([]int32, arr.k),
	}
	for i, e := range arr.edges {
		if e.lo.x != e.hi.x {
			c.xs.insert(i, e.lo.x, e.hi.x)
		}
		if e.lo.y != e.hi.y {
			c.ys.insert(i, min(e.lo.y, e.hi.y), max(e.lo.y, e.hi.y))
		}
	}
	return c
}

// edge classifies edge i, returning it directed with the result on its
// left, or false when both sides agree.
func (c *classifier) edge(i int) (dirEdge, bool) {
	e := c.arr.edges[i]
	m2 := e.lo.add(e.hi)
	clear(c.w)
	if dx, dy := e.hi.x-e.lo.x, e.hi.y-e.lo.y; dx >= math.Abs(dy) {
		// lo→hi points +x; c.w is just below (−y), c.w2 just above.
		c.castDown(i, m2)
		c.addRow(i, 1)
		return c.decide(e.lo, e.hi, c.w2, c.w)
	}
	// Mostly vertical: orient p→q toward +y; c.w is just left (−x), which
	// is the left of p→q.
	p, q, s := e.lo, e.hi, int32(1)
	if q.y < p.y {
		p, q, s = q, p, -1
	}
	c.castLeft(i, m2)
	c.addRow(i, s)
	return c.decide(p, q, c.w, c.w2)
}

// addRow sets c.w2 to c.w plus s times edge i's contributions.
func (c *classifier) addRow(i int, s int32) {
	for k, v := range c.arr.row(i) {
		c.w2[k] = c.w[k] + s*v
	}
}

// decide returns a→b when only its left side is in the result, b→a when
// only its right side is, and false otherwise.
func (c *classifier) decide(a, b pt, left, right []int32) (dirEdge, bool) {
	l, r := c.ev.inside(left), c.ev.inside(right)
	switch {
	case l && !r:
		return dirEdge{a, b}, true
	case r && !l:
		return dirEdge{b, a}, true
	}
	return dirEdge{}, false
}

// castDown accumulates into c.w the contributions of edges strictly below
// the doubled point m2, crossing a ray toward −y. Spans are half-open,
// which treats the ray as shifted infinitesimally toward +x.
func (c *classifier) castDown(self int, m2 pt) {
	for _, f := range c.xs.at(m2.x / 2) {
		if int(f) == self {
			continue
		}
		e := c.arr.edges[f]
		lo2, hi2 := e.lo.scale(2), e.hi.scale(2)
		if m2.x < lo2.x || m2.x >= hi2.x || cross(hi2.sub(lo2), m2.sub(lo2)) <= 0 {
			continue
		}
		for k, v := range c.arr.row(int(f)) {
			c.w[k] += v
		}
	}
}

// castLeft accumulates into c.w the contributions of edges strictly left
// of the doubled point m2, crossing a ray toward −x, signed by whether the
// edge runs toward +y.
func (c *classifier) castLeft(self int, m2 pt) {
	for _, f := range c.ys.at(m2.y / 2) {
		if int(f) == self {
			continue
		}
		e := c.arr.edges[f]
		p, q, s := e.lo.scale(2), e.hi.scale(2), int32(1)
		if q.y < p.y {
			p, q, s = q, p, -1
		}
		if m2.y < p.y || m2.y >= q.y || cross(q.sub(p), m2.sub(p)) >= 0 {
			continue
		}
		for k, v := range c.arr.row(int(f)) {
			c.w[k] += s * v
		}
	}
}
