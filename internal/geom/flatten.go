package geom

import "math"

// Flatten turns a path into polylines, one per subpath, approximating
// curves with segments no further than tol from the curve. A closed
// subpath repeats its first point at the end.
func Flatten(p Path, tol float64) [][]Vec {
	var out [][]Vec
	var cur []Vec
	var start, pos Vec
	flush := func() {
		if len(cur) > 1 {
			out = append(out, cur)
		}
		cur = nil
	}
	for _, s := range p {
		switch s.Kind {
		case SegMove:
			flush()
			start, pos = s.Pts[0], s.Pts[0]
			cur = []Vec{pos}
		case SegLine:
			cur = append(cur, s.Pts[0])
			pos = s.Pts[0]
		case SegQuad:
			c1 := pos.Add(s.Pts[0].Sub(pos).Mul(2.0 / 3))
			c2 := s.Pts[1].Add(s.Pts[0].Sub(s.Pts[1]).Mul(2.0 / 3))
			cur = appendCubic(cur, pos, c1, c2, s.Pts[1], tol)
			pos = s.Pts[1]
		case SegCubic:
			cur = appendCubic(cur, pos, s.Pts[0], s.Pts[1], s.Pts[2], tol)
			pos = s.Pts[2]
		case SegClose:
			cur = append(cur, start)
			flush()
			pos = start
			cur = []Vec{pos}
		}
	}
	flush()
	return out
}

func appendCubic(dst []Vec, p0, p1, p2, p3 Vec, tol float64) []Vec {
	l := p0.Dist(p1) + p1.Dist(p2) + p2.Dist(p3)
	n := int(math.Ceil(math.Sqrt(l / math.Max(tol, 0.01))))
	n = max(1, min(n, 256))
	for i := 1; i <= n; i++ {
		t := float64(i) / float64(n)
		u := 1 - t
		dst = append(dst, p0.Mul(u*u*u).Add(p1.Mul(3*u*u*t)).Add(p2.Mul(3*u*t*t)).Add(p3.Mul(t*t*t)))
	}
	return dst
}

// Dash cuts polylines into dashes following pattern (on, off, on, ...).
func Dash(lines [][]Vec, pattern []float64) Path {
	total := 0.0
	for _, d := range pattern {
		total += d
	}
	if len(pattern) == 0 || total <= 0 {
		var p Path
		for _, l := range lines {
			p = append(p, polyline(l)...)
		}
		return p
	}
	var out Path
	for _, l := range lines {
		idx, left, on := 0, pattern[0], true
		pen := false
		for i := 1; i < len(l); i++ {
			a, b := l[i-1], l[i]
			seg := a.Dist(b)
			pos := 0.0
			for seg-pos > 1e-9 {
				step := math.Min(left, seg-pos)
				p0 := a.Add(b.Sub(a).Mul(pos / seg))
				p1 := a.Add(b.Sub(a).Mul((pos + step) / seg))
				if on {
					if !pen {
						out = append(out, Segment{Kind: SegMove, Pts: [3]Vec{p0}})
						pen = true
					}
					out = append(out, Segment{Kind: SegLine, Pts: [3]Vec{p1}})
				}
				pos += step
				left -= step
				if left <= 1e-9 {
					idx = (idx + 1) % len(pattern)
					left, on, pen = pattern[idx], !on, false
				}
			}
		}
	}
	return out
}

func polyline(l []Vec) Path {
	p := Path{{Kind: SegMove, Pts: [3]Vec{l[0]}}}
	for _, v := range l[1:] {
		p = append(p, Segment{Kind: SegLine, Pts: [3]Vec{v}})
	}
	return p
}

// TightBounds is the box of the drawn path itself, not of its control
// points, measured on a fine flattening.
func (p Path) TightBounds() Rect {
	var b Rect
	first := true
	for _, line := range Flatten(p, 0.05) {
		for _, v := range line {
			r := Rect{X: v.X, Y: v.Y}
			if first {
				b, first = r, false
				continue
			}
			x0, y0 := math.Min(b.X, r.X), math.Min(b.Y, r.Y)
			x1, y1 := math.Max(b.X+b.W, r.X), math.Max(b.Y+b.H, r.Y)
			b = Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
		}
	}
	return b
}
