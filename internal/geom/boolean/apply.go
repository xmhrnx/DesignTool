package boolean

import (
	"fmt"
	"math"

	"designtool/internal/geom"
)

// DefaultTolerance is the flattening tolerance, in document units, used
// when Apply is given a tolerance <= 0.
const DefaultTolerance = 0.1

// Apply combines shapes with op. Union, Intersect and Exclude fold over all
// shapes in order; Subtract removes every later shape from the first.
// Curves are flattened so the polygons stay within tolerance of them
// (DefaultTolerance when tolerance <= 0).
//
// The result holds closed polygons only. Outer contours have a positive
// shoelace area (clockwise on a y-down screen) and holes a negative one,
// so the result renders correctly with the nonzero rule. Contours whose
// average width is under 1% of the tolerance are dropped and collinear
// points are merged. An empty result is a nil path and a nil error.
func Apply(op Op, shapes []Shape, tolerance float64) (geom.Path, error) {
	if !op.valid() {
		return nil, fmt.Errorf("%w: %v", ErrUnknownOp, op)
	}
	if math.IsInf(tolerance, 0) {
		return nil, fmt.Errorf("%w: tolerance %v", ErrNonFinite, tolerance)
	}
	if !(tolerance > 0) {
		tolerance = DefaultTolerance
	}
	rules := make([]FillRule, len(shapes))
	for i, s := range shapes {
		if !s.Rule.valid() {
			return nil, fmt.Errorf("%w: shape %d has %v", ErrUnknownFillRule, i, s.Rule)
		}
		rules[i] = s.Rule
	}
	if len(shapes) == 0 {
		return nil, nil
	}
	rings, err := flattenShapes(shapes, tolerance)
	if err != nil {
		return nil, err
	}
	g := newGrid(rings)
	ps := splitPieces(buildPieces(rings, g))
	arr := newArrangement(ps, len(shapes))
	edges := classify(arr, evaluator{op: op, rules: rules})
	return buildPath(traceContours(edges), g, tolerance), nil
}
