package scan

// FillRule decides which regions of a self-overlapping path are inside.
type FillRule uint8

const (
	// NonZero fills regions with a non-zero winding number.
	NonZero FillRule = iota
	// EvenOdd fills regions crossed an odd number of times.
	EvenOdd
)

// inside reports whether winding number w is inside under the rule.
func (r FillRule) inside(w int) bool {
	if r == EvenOdd {
		return w&1 != 0
	}
	return w != 0
}
