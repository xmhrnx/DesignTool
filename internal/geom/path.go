package geom

import (
	"slices"
	"strconv"
	"strings"
)

// SegKind is the kind of one normalized path segment.
type SegKind uint8

// Segment kinds after normalization: every SVG command becomes one of these.
const (
	SegMove SegKind = iota
	SegLine
	SegQuad
	SegCubic
	SegClose
)

// Segment is one absolute path segment. Pts holds the control points
// and the end point: 1 for move/line, 2 for quad, 3 for cubic, 0 for close.
type Segment struct {
	Kind SegKind
	Pts  [3]Vec
}

// Path is a normalized path: absolute moves, lines, quadratic and cubic
// curves and closes.
type Path []Segment

// End returns the end point of the segment.
func (s Segment) End() Vec {
	switch s.Kind {
	case SegQuad:
		return s.Pts[1]
	case SegCubic:
		return s.Pts[2]
	default:
		return s.Pts[0]
	}
}

// Bounds returns the bounds of every point of the path, control points
// included (a cheap, conservative box).
func (p Path) Bounds() Rect {
	first := true
	var minX, minY, maxX, maxY float64
	add := func(v Vec) {
		if first {
			minX, minY, maxX, maxY = v.X, v.Y, v.X, v.Y
			first = false
			return
		}
		minX, maxX = min(minX, v.X), max(maxX, v.X)
		minY, maxY = min(minY, v.Y), max(maxY, v.Y)
	}
	for _, s := range p {
		n := map[SegKind]int{SegMove: 1, SegLine: 1, SegQuad: 2, SegCubic: 3}[s.Kind]
		for i := 0; i < n; i++ {
			add(s.Pts[i])
		}
	}
	return Rect{minX, minY, maxX - minX, maxY - minY}
}

// Transform returns the path with every point transformed.
func (p Path) Transform(m Affine) Path {
	return p.AppendTransform(nil, m)
}

// AppendTransform adds a transformed copy of p directly to a shared buffer.
func (p Path) AppendTransform(dst Path, m Affine) Path {
	start := len(dst)
	dst = slices.Grow(dst, len(p))[:start+len(p)]
	out := dst[start:]
	for i, s := range p {
		out[i] = s
		for j := range s.Pts {
			out[i].Pts[j] = m.Apply(s.Pts[j])
		}
	}
	return dst
}

// String writes the path as SVG path data with absolute commands.
func (p Path) String() string {
	var b strings.Builder
	num := func(f float64) {
		b.WriteString(strconv.FormatFloat(round3(f), 'f', -1, 64))
	}
	pt := func(v Vec) {
		num(v.X)
		b.WriteByte(' ')
		num(v.Y)
	}
	for i, s := range p {
		if i > 0 {
			b.WriteByte(' ')
		}
		switch s.Kind {
		case SegMove:
			b.WriteString("M")
			pt(s.Pts[0])
		case SegLine:
			b.WriteString("L")
			pt(s.Pts[0])
		case SegQuad:
			b.WriteString("Q")
			pt(s.Pts[0])
			b.WriteByte(' ')
			pt(s.Pts[1])
		case SegCubic:
			b.WriteString("C")
			pt(s.Pts[0])
			b.WriteByte(' ')
			pt(s.Pts[1])
			b.WriteByte(' ')
			pt(s.Pts[2])
		case SegClose:
			b.WriteString("Z")
		}
	}
	return b.String()
}

func round3(f float64) float64 {
	return float64(int64(f*1000+copysignHalf(f))) / 1000
}

func copysignHalf(f float64) float64 {
	if f < 0 {
		return -0.5
	}
	return 0.5
}
