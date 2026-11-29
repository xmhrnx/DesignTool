package boolean

// pt is a point in grid units. Coordinates hold integers (or, for doubled
// midpoints, integers up to 2^26), so sums, differences and cross products
// of them are exact in float64.
type pt struct {
	x, y float64
}

func (p pt) add(o pt) pt { return pt{p.x + o.x, p.y + o.y} }

func (p pt) sub(o pt) pt { return pt{p.x - o.x, p.y - o.y} }

func (p pt) scale(s float64) pt { return pt{p.x * s, p.y * s} }

// less orders points by x, then y.
func (p pt) less(o pt) bool {
	if p.x != o.x {
		return p.x < o.x
	}
	return p.y < o.y
}

// compare is less as a three-way comparison for sorting.
func (p pt) compare(o pt) int {
	switch {
	case p.less(o):
		return -1
	case o.less(p):
		return 1
	}
	return 0
}

// cross is the z component of a×b: positive when b is counterclockwise of
// a in math orientation (y up).
func cross(a, b pt) float64 { return a.x*b.y - a.y*b.x }

func dot(a, b pt) float64 { return a.x*b.x + a.y*b.y }

func sign(v float64) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}
