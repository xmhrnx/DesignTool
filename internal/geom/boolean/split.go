package boolean

import (
	"cmp"
	"slices"
)

// maxSplitRounds bounds the splitting passes. Snapping a crossing point to
// the grid moves an edge by under a grid unit, which can rarely create a
// new crossing, so passes repeat until none is found.
const maxSplitRounds = 32

// splitter collects the points at which pieces must be split in one pass.
type splitter struct {
	ps     []piece
	splits [][]pt
	found  bool
}

// splitPieces splits pieces until no two of them cross, overlap or touch
// except at shared end points.
func splitPieces(ps []piece) []piece {
	for range maxSplitRounds {
		s := &splitter{ps: ps, splits: make([][]pt, len(ps))}
		forEachCandidatePair(ps, s.testPair)
		if !s.found {
			return ps
		}
		ps = s.apply()
	}
	return ps
}

func (s *splitter) add(i int, p pt) {
	s.splits[i] = append(s.splits[i], p)
	s.found = true
}

// testPair records the split points of pieces i and j: end points of one
// lying on the other (T-junctions and collinear overlaps), else a proper
// crossing.
func (s *splitter) testPair(i, j int) {
	a, b, c, d := s.ps[i].a, s.ps[i].b, s.ps[j].a, s.ps[j].b
	touched := false
	for _, t := range [...]struct {
		p     pt
		on    int
		s0, e pt
	}{{c, i, a, b}, {d, i, a, b}, {a, j, c, d}, {b, j, c, d}} {
		if onInterior(t.p, t.s0, t.e) {
			s.add(t.on, t.p)
			touched = true
		}
	}
	if touched {
		return
	}
	p, ok := crossing(a, b, c, d)
	if !ok {
		return
	}
	if p != a && p != b {
		s.add(i, p)
	}
	if p != c && p != d {
		s.add(j, p)
	}
}

// apply returns the pieces cut at their recorded split points.
func (s *splitter) apply() []piece {
	out := make([]piece, 0, len(s.ps)+len(s.ps)/4)
	for i, p := range s.ps {
		sp := s.splits[i]
		if len(sp) == 0 {
			out = append(out, p)
			continue
		}
		dir := p.b.sub(p.a)
		slices.SortFunc(sp, func(u, v pt) int {
			return cmp.Compare(dot(u.sub(p.a), dir), dot(v.sub(p.a), dir))
		})
		prev := p.a
		for _, q := range sp {
			if q == prev || q == p.b {
				continue
			}
			out = append(out, piece{a: prev, b: q, shape: p.shape})
			prev = q
		}
		out = append(out, piece{a: prev, b: p.b, shape: p.shape})
	}
	return out
}
