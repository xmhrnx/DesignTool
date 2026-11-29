package boolean

import "strconv"

// FillRule decides which points a shape's outline encloses.
type FillRule int

// The supported fill rules, as in SVG.
const (
	// NonZero fills points whose winding number is not zero.
	NonZero FillRule = iota
	// EvenOdd fills points whose winding number is odd.
	EvenOdd
)

// String returns the rule's SVG name.
func (r FillRule) String() string {
	switch r {
	case NonZero:
		return "nonzero"
	case EvenOdd:
		return "evenodd"
	}
	return "FillRule(" + strconv.Itoa(int(r)) + ")"
}

func (r FillRule) valid() bool { return r == NonZero || r == EvenOdd }

// filled reports whether winding number w is inside under the rule.
func (r FillRule) filled(w int32) bool {
	if r == EvenOdd {
		return w&1 != 0
	}
	return w != 0
}
