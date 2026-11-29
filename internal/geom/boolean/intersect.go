package boolean

import "math"

// onInterior reports whether grid point p lies within one grid unit of the
// open segment ab (its end points excluded).
func onInterior(p, a, b pt) bool {
	if p == a || p == b {
		return false
	}
	ab, ap := b.sub(a), p.sub(a)
	len2 := dot(ab, ab)
	d := dot(ap, ab)
	if d <= 0 || d >= len2 {
		return false
	}
	c := cross(ab, ap)
	return c*c < len2
}

// crossing returns the grid point nearest to where segments ab and cd
// properly cross, and false when they do not cross at a single interior
// point of both. The orientation tests are exact on grid points.
func crossing(a, b, c, d pt) (pt, bool) {
	ab, cd := b.sub(a), d.sub(c)
	o1, o2 := sign(cross(ab, c.sub(a))), sign(cross(ab, d.sub(a)))
	o3, o4 := sign(cross(cd, a.sub(c))), sign(cross(cd, b.sub(c)))
	if o1*o2 >= 0 || o3*o4 >= 0 {
		return pt{}, false
	}
	t := cross(c.sub(a), cd) / cross(ab, cd)
	p := a.add(ab.scale(t))
	return pt{math.Round(p.x), math.Round(p.y)}, true
}
