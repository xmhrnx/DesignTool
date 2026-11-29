package pathedit

import "designtool/internal/geom"

// closeEnough is how near the end of a closed subpath must come to its
// start to count as the same anchor.
const closeEnough = 1e-6

// FromPath splits a path into contours of anchors. Quadratic curves
// become cubic ones.
func FromPath(p geom.Path) []Contour {
	var out []Contour
	var cur *Contour
	pos := geom.Vec{}
	finish := func() {
		if cur != nil && len(cur.Anchors) > 0 {
			out = append(out, *cur)
		}
		cur = nil
	}
	for _, s := range p {
		switch s.Kind {
		case geom.SegMove:
			finish()
			cur = &Contour{Anchors: []Anchor{{At: s.Pts[0]}}}
			pos = s.Pts[0]
		case geom.SegLine:
			cur = ensure(cur, pos)
			cur.Anchors = append(cur.Anchors, Anchor{At: s.Pts[0]})
			pos = s.Pts[0]
		case geom.SegQuad:
			c1 := pos.Add(s.Pts[0].Sub(pos).Mul(2.0 / 3))
			c2 := s.Pts[1].Add(s.Pts[0].Sub(s.Pts[1]).Mul(2.0 / 3))
			cur = ensure(cur, pos)
			cubicTo(cur, c1, c2, s.Pts[1])
			pos = s.Pts[1]
		case geom.SegCubic:
			cur = ensure(cur, pos)
			cubicTo(cur, s.Pts[0], s.Pts[1], s.Pts[2])
			pos = s.Pts[2]
		case geom.SegClose:
			if cur == nil {
				continue
			}
			n := len(cur.Anchors)
			if n > 1 && cur.Anchors[n-1].At.Dist(cur.Anchors[0].At) < closeEnough {
				last := cur.Anchors[n-1]
				cur.Anchors[0].In, cur.Anchors[0].HasIn = last.In, last.HasIn
				cur.Anchors = cur.Anchors[:n-1]
			}
			cur.Closed = true
			pos = cur.Anchors[0].At
			finish()
		}
	}
	finish()
	return out
}

func ensure(c *Contour, pos geom.Vec) *Contour {
	if c == nil {
		return &Contour{Anchors: []Anchor{{At: pos}}}
	}
	return c
}

func cubicTo(c *Contour, c1, c2, end geom.Vec) {
	prev := &c.Anchors[len(c.Anchors)-1]
	prev.Out, prev.HasOut = c1, true
	c.Anchors = append(c.Anchors, Anchor{At: end, In: c2, HasIn: true})
}

// ToPath joins contours back into a path: straight lines between
// anchors without handles, cubic curves otherwise.
func ToPath(cs []Contour) geom.Path {
	var p geom.Path
	for _, c := range cs {
		if len(c.Anchors) == 0 {
			continue
		}
		p = append(p, geom.Segment{Kind: geom.SegMove, Pts: [3]geom.Vec{c.Anchors[0].At}})
		for i := 1; i < len(c.Anchors); i++ {
			p = append(p, segment(c.Anchors[i-1], c.Anchors[i]))
		}
		if c.Closed {
			last, first := c.Anchors[len(c.Anchors)-1], c.Anchors[0]
			if last.HasOut || first.HasIn {
				p = append(p, segment(last, first))
			}
			p = append(p, geom.Segment{Kind: geom.SegClose})
		}
	}
	return p
}

func segment(a, b Anchor) geom.Segment {
	if !a.HasOut && !b.HasIn {
		return geom.Segment{Kind: geom.SegLine, Pts: [3]geom.Vec{b.At}}
	}
	c1, c2 := a.At, b.At
	if a.HasOut {
		c1 = a.Out
	}
	if b.HasIn {
		c2 = b.In
	}
	return geom.Segment{Kind: geom.SegCubic, Pts: [3]geom.Vec{c1, c2, b.At}}
}
