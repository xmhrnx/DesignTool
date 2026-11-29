package content

import (
	"designtool/internal/geom"
)

// Path appends p, with every point mapped by m, as path construction
// operators. Quadratic segments become cubics.
func (b *Builder) Path(p geom.Path, m geom.Affine) {
	var cur, start geom.Vec
	for _, s := range p {
		switch s.Kind {
		case geom.SegMove:
			cur, start = s.Pts[0], s.Pts[0]
			q := m.Apply(cur)
			b.nums(q.X, q.Y)
			b.buf.WriteString("m\n")
		case geom.SegLine:
			cur = s.Pts[0]
			q := m.Apply(cur)
			b.nums(q.X, q.Y)
			b.buf.WriteString("l\n")
		case geom.SegQuad:
			c1 := cur.Add(s.Pts[0].Sub(cur).Mul(2.0 / 3))
			c2 := s.Pts[1].Add(s.Pts[0].Sub(s.Pts[1]).Mul(2.0 / 3))
			b.cubic(m, c1, c2, s.Pts[1])
			cur = s.Pts[1]
		case geom.SegCubic:
			b.cubic(m, s.Pts[0], s.Pts[1], s.Pts[2])
			cur = s.Pts[2]
		case geom.SegClose:
			b.buf.WriteString("h\n")
			cur = start
		}
	}
}

// cubic writes one curveto with points mapped by m.
func (b *Builder) cubic(m geom.Affine, c1, c2, end geom.Vec) {
	p1, p2, p3 := m.Apply(c1), m.Apply(c2), m.Apply(end)
	b.nums(p1.X, p1.Y, p2.X, p2.Y, p3.X, p3.Y)
	b.buf.WriteString("c\n")
}

// Rect appends a rectangle subpath (re).
func (b *Builder) Rect(r geom.Rect) {
	b.nums(r.X, r.Y, r.W, r.H)
	b.buf.WriteString("re\n")
}

// Fill fills the current path (f or f*).
func (b *Builder) Fill(evenOdd bool) {
	if evenOdd {
		b.buf.WriteString("f*\n")
		return
	}
	b.buf.WriteString("f\n")
}

// Stroke strokes the current path (S).
func (b *Builder) Stroke() { b.buf.WriteString("S\n") }

// FillStroke fills with the nonzero rule then strokes the current path (B).
func (b *Builder) FillStroke() { b.buf.WriteString("B\n") }

// Clip intersects the clip with the current path and ends it (W n or
// W* n).
func (b *Builder) Clip(evenOdd bool) {
	if evenOdd {
		b.buf.WriteString("W* n\n")
		return
	}
	b.buf.WriteString("W n\n")
}
