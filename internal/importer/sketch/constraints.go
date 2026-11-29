package sketch

import "designtool/internal/model"

// Bits of Sketch's resizingConstraint. A cleared bit pins the edge or
// fixes the size; 63 (all set) means no constraint, which scales.
const (
	flexRight  = 1 << 0
	flexWidth  = 1 << 1
	flexLeft   = 1 << 2
	flexBottom = 1 << 3
	flexHeight = 1 << 4
	flexTop    = 1 << 5
)

// constraints decodes a resizingConstraint bitmask; nil is unset.
func constraints(v *int) model.Constraints {
	if v == nil {
		return model.Constraints{}
	}
	return model.Constraints{
		H: axis(*v, flexLeft, flexRight, flexWidth),
		V: axis(*v, flexTop, flexBottom, flexHeight),
	}
}

// axis decodes the constraint of one axis.
func axis(v, start, end, size int) model.Constraint {
	pinStart, pinEnd, fixed := v&start == 0, v&end == 0, v&size == 0
	switch {
	case pinStart && pinEnd:
		return model.ConstraintBoth
	case pinStart:
		return model.ConstraintStart
	case pinEnd:
		return model.ConstraintEnd
	case fixed:
		return model.ConstraintCenter
	default:
		return model.ConstraintScale
	}
}
