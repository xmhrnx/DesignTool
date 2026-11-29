package boolean

import "math"

// contour is a closed polygon in grid units; the last point connects back
// to the first.
type contour []pt

// simplify drops repeated points and points within a grid unit of the line
// through their neighbors (collinear points and zero-width spikes). It
// returns nil when fewer than three points remain.
func (c contour) simplify() contour {
	out := make(contour, 0, len(c))
	for _, p := range c {
		if len(out) > 0 && out[len(out)-1] == p {
			continue
		}
		for len(out) >= 2 && collinear(out[len(out)-2], out[len(out)-1], p) {
			out = out[:len(out)-1]
		}
		out = append(out, p)
	}
	for len(out) >= 3 {
		n := len(out)
		switch {
		case out[n-1] == out[0], collinear(out[n-2], out[n-1], out[0]):
			out = out[:n-1]
		case collinear(out[n-1], out[0], out[1]):
			out = out[1:]
		default:
			return out
		}
	}
	return nil
}

// collinear reports whether b lies within one grid unit of the line
// through a and c.
func collinear(a, b, c pt) bool {
	ac := c.sub(a)
	l2 := dot(ac, ac)
	if l2 == 0 {
		return true
	}
	x := cross(ac, b.sub(a))
	return x*x <= l2
}

// area2 is twice the signed shoelace area: positive for counterclockwise
// in math orientation.
func (c contour) area2() float64 {
	s := 0.0
	for i, p := range c {
		q := c[(i+1)%len(c)]
		s += cross(p, q)
	}
	return s
}

func (c contour) perimeter() float64 {
	s := 0.0
	for i, p := range c {
		d := c[(i+1)%len(c)].sub(p)
		s += math.Hypot(d.x, d.y)
	}
	return s
}

// rotateToMin starts the contour at its smallest point in pt.less order.
func (c contour) rotateToMin() contour {
	k := 0
	for i, p := range c {
		if p.less(c[k]) {
			k = i
		}
	}
	return append(c[k:len(c):len(c)], c[:k]...)
}
