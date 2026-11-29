package geom

import (
	"fmt"
	"math"
	"strconv"
)

// pathParser walks SVG path data and emits normalized segments.
type pathParser struct {
	src        string
	pos        int
	out        Path
	cur, start Vec
	lastCtrl   Vec
	lastCmd    byte
}

// ParsePath parses SVG path data ("M0 0 L10 10 Z", relative commands,
// arcs, shorthand curves) into a normalized absolute Path.
func ParsePath(d string) (Path, error) {
	p := &pathParser{src: d}
	var cmd byte
	for {
		p.skipSpace()
		if p.pos >= len(p.src) {
			return p.out, nil
		}
		c := p.src[p.pos]
		if isCommand(c) {
			cmd = c
			p.pos++
		} else if cmd == 0 {
			return p.out, fmt.Errorf("path: expected a command at %d", p.pos)
		}
		if err := p.command(cmd); err != nil {
			return p.out, err
		}
		// After a moveto, repeated coordinates are implicit linetos.
		switch cmd {
		case 'M':
			cmd = 'L'
		case 'm':
			cmd = 'l'
		}
		if cmd == 'Z' || cmd == 'z' {
			cmd = 0
		}
	}
}

// MustParsePath parses d and returns an empty path on error.
func MustParsePath(d string) Path {
	p, _ := ParsePath(d)
	return p
}

func (p *pathParser) command(cmd byte) error {
	rel := cmd >= 'a'
	base := Vec{}
	if rel {
		base = p.cur
	}
	nums := map[byte]int{'m': 2, 'l': 2, 'h': 1, 'v': 1, 'c': 6, 's': 4, 'q': 4, 't': 2, 'a': 7, 'z': 0}
	n := nums[cmd|0x20]
	args := make([]float64, n)
	for i := 0; i < n; i++ {
		var err error
		if args[i], err = p.number(cmd|0x20 == 'a' && (i == 3 || i == 4)); err != nil {
			return err
		}
	}
	pt := func(i int) Vec { return Vec{args[i], args[i+1]}.Add(base) }
	switch cmd | 0x20 {
	case 'm':
		p.cur, p.start = pt(0), pt(0)
		p.emit(Segment{Kind: SegMove, Pts: [3]Vec{p.cur}})
	case 'l':
		p.lineTo(pt(0))
	case 'h':
		x := args[0]
		if rel {
			x += p.cur.X
		}
		p.lineTo(Vec{x, p.cur.Y})
	case 'v':
		y := args[0]
		if rel {
			y += p.cur.Y
		}
		p.lineTo(Vec{p.cur.X, y})
	case 'c':
		p.cubic(pt(0), pt(2), pt(4))
	case 's':
		c1 := p.cur
		if l := p.lastCmd | 0x20; l == 'c' || l == 's' {
			c1 = p.cur.Mul(2).Sub(p.lastCtrl)
		}
		p.cubic(c1, pt(0), pt(2))
	case 'q':
		p.quad(pt(0), pt(2))
	case 't':
		c := p.cur
		if l := p.lastCmd | 0x20; l == 'q' || l == 't' {
			c = p.cur.Mul(2).Sub(p.lastCtrl)
		}
		p.quad(c, pt(0))
	case 'a':
		end := pt(5)
		for _, s := range arcToCubics(p.cur, args[0], args[1], args[2], args[3] != 0, args[4] != 0, end) {
			p.emit(s)
		}
		p.cur = end
	case 'z':
		p.emit(Segment{Kind: SegClose})
		p.cur = p.start
	}
	p.lastCmd = cmd
	return nil
}

func (p *pathParser) emit(s Segment) { p.out = append(p.out, s) }

func (p *pathParser) lineTo(v Vec) {
	p.emit(Segment{Kind: SegLine, Pts: [3]Vec{v}})
	p.cur = v
}

func (p *pathParser) cubic(c1, c2, end Vec) {
	p.emit(Segment{Kind: SegCubic, Pts: [3]Vec{c1, c2, end}})
	p.lastCtrl, p.cur = c2, end
}

func (p *pathParser) quad(c, end Vec) {
	p.emit(Segment{Kind: SegQuad, Pts: [3]Vec{c, end}})
	p.lastCtrl, p.cur = c, end
}

func (p *pathParser) skipSpace() {
	for p.pos < len(p.src) {
		switch p.src[p.pos] {
		case ' ', '\t', '\n', '\r', ',':
			p.pos++
		default:
			return
		}
	}
}

// number reads one number; flag reads a single 0/1 arc flag, which SVG
// allows without separators ("a1 1 0 011 1").
func (p *pathParser) number(flag bool) (float64, error) {
	p.skipSpace()
	if flag && p.pos < len(p.src) && (p.src[p.pos] == '0' || p.src[p.pos] == '1') {
		p.pos++
		return float64(p.src[p.pos-1] - '0'), nil
	}
	start := p.pos
	if p.pos < len(p.src) && (p.src[p.pos] == '-' || p.src[p.pos] == '+') {
		p.pos++
	}
	dot, exp := false, false
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		switch {
		case c >= '0' && c <= '9':
		case c == '.' && !dot && !exp:
			dot = true
		case (c == 'e' || c == 'E') && !exp:
			exp = true
			if p.pos+1 < len(p.src) && (p.src[p.pos+1] == '-' || p.src[p.pos+1] == '+') {
				p.pos++
			}
		default:
			goto done
		}
		p.pos++
	}
done:
	if start == p.pos {
		return 0, fmt.Errorf("path: expected a number at %d", start)
	}
	return strconv.ParseFloat(p.src[start:p.pos], 64)
}

func isCommand(c byte) bool {
	switch c | 0x20 {
	case 'm', 'l', 'h', 'v', 'c', 's', 'q', 't', 'a', 'z':
		return true
	}
	return false
}

// arcToCubics converts an SVG elliptical arc to cubic segments
// (SVG spec, appendix F.6).
func arcToCubics(from Vec, rx, ry, phiDeg float64, large, sweep bool, to Vec) []Segment {
	if rx == 0 || ry == 0 || from == to {
		return []Segment{{Kind: SegLine, Pts: [3]Vec{to}}}
	}
	rx, ry = math.Abs(rx), math.Abs(ry)
	phi := phiDeg * math.Pi / 180
	sinPhi, cosPhi := math.Sincos(phi)
	dx, dy := (from.X-to.X)/2, (from.Y-to.Y)/2
	x1 := cosPhi*dx + sinPhi*dy
	y1 := -sinPhi*dx + cosPhi*dy
	if l := x1*x1/(rx*rx) + y1*y1/(ry*ry); l > 1 {
		s := math.Sqrt(l)
		rx, ry = rx*s, ry*s
	}
	num := rx*rx*ry*ry - rx*rx*y1*y1 - ry*ry*x1*x1
	den := rx*rx*y1*y1 + ry*ry*x1*x1
	co := math.Sqrt(math.Max(0, num/den))
	if large == sweep {
		co = -co
	}
	cx1, cy1 := co*rx*y1/ry, -co*ry*x1/rx
	cx := cosPhi*cx1 - sinPhi*cy1 + (from.X+to.X)/2
	cy := sinPhi*cx1 + cosPhi*cy1 + (from.Y+to.Y)/2
	angle := func(ux, uy, vx, vy float64) float64 {
		a := math.Atan2(ux*vy-uy*vx, ux*vx+uy*vy)
		return a
	}
	th1 := angle(1, 0, (x1-cx1)/rx, (y1-cy1)/ry)
	dth := angle((x1-cx1)/rx, (y1-cy1)/ry, (-x1-cx1)/rx, (-y1-cy1)/ry)
	if !sweep && dth > 0 {
		dth -= 2 * math.Pi
	} else if sweep && dth < 0 {
		dth += 2 * math.Pi
	}
	n := int(math.Ceil(math.Abs(dth) / (math.Pi / 2)))
	segs := make([]Segment, 0, n)
	step := dth / float64(n)
	k := 4.0 / 3 * math.Tan(step/4)
	pointAt := func(t float64) (Vec, Vec) {
		s, c := math.Sincos(t)
		p := Vec{cx + rx*c*cosPhi - ry*s*sinPhi, cy + rx*c*sinPhi + ry*s*cosPhi}
		d := Vec{-rx*s*cosPhi - ry*c*sinPhi, -rx*s*sinPhi + ry*c*cosPhi}
		return p, d
	}
	t := th1
	p0, d0 := pointAt(t)
	for i := 0; i < n; i++ {
		t2 := t + step
		p1, d1 := pointAt(t2)
		if i == n-1 {
			p1 = to
		}
		segs = append(segs, Segment{Kind: SegCubic, Pts: [3]Vec{p0.Add(d0.Mul(k)), p1.Sub(d1.Mul(k)), p1}})
		t, p0, d0 = t2, p1, d1
	}
	return segs
}
