package boolean

import "strconv"

// Op selects a boolean operation.
type Op int

// The supported operations. Union, Intersect and Exclude fold over every
// shape; Subtract removes every later shape from the first.
const (
	// Union keeps the area covered by any shape.
	Union Op = iota
	// Subtract keeps the area of the first shape not covered by any other.
	Subtract
	// Intersect keeps the area covered by every shape.
	Intersect
	// Exclude keeps the area covered by an odd number of shapes (XOR).
	Exclude
)

// String returns the operation's name.
func (o Op) String() string {
	switch o {
	case Union:
		return "union"
	case Subtract:
		return "subtract"
	case Intersect:
		return "intersect"
	case Exclude:
		return "exclude"
	}
	return "Op(" + strconv.Itoa(int(o)) + ")"
}

func (o Op) valid() bool { return o >= Union && o <= Exclude }
