package boolean

// evaluator decides whether a point is in the result from the winding
// number of every shape at that point.
type evaluator struct {
	op    Op
	rules []FillRule
}

// inside reports whether winding numbers w (one per shape) are in the
// result.
func (e evaluator) inside(w []int32) bool {
	switch e.op {
	case Union:
		for i, r := range e.rules {
			if r.filled(w[i]) {
				return true
			}
		}
		return false
	case Intersect:
		for i, r := range e.rules {
			if !r.filled(w[i]) {
				return false
			}
		}
		return len(e.rules) > 0
	case Subtract:
		if len(e.rules) == 0 || !e.rules[0].filled(w[0]) {
			return false
		}
		for i := 1; i < len(e.rules); i++ {
			if e.rules[i].filled(w[i]) {
				return false
			}
		}
		return true
	case Exclude:
		odd := false
		for i, r := range e.rules {
			if r.filled(w[i]) {
				odd = !odd
			}
		}
		return odd
	}
	return false
}
