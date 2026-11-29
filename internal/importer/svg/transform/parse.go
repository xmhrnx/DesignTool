// Package transform parses SVG transform lists and splits affine
// transforms into translation, rotation and scale.
package transform

import (
	"fmt"
	"math"
	"strings"

	"designtool/internal/geom"
	"designtool/internal/importer/svg/units"
)

// argCounts lists the argument counts each transform function accepts.
var argCounts = map[string][]int{
	"matrix": {6}, "translate": {1, 2}, "scale": {1, 2},
	"rotate": {1, 3}, "skewx": {1}, "skewy": {1},
}

// Parse reads an SVG transform list such as
// "translate(10 20) rotate(45) scale(2)". The functions compose left to
// right, as in SVG: the rightmost applies to the content first.
func Parse(s string) (geom.Affine, error) {
	m := geom.Identity
	rest := strings.TrimSpace(s)
	for rest != "" {
		rest = strings.TrimLeft(rest, " \t\r\n,")
		if rest == "" {
			break
		}
		open := strings.IndexByte(rest, '(')
		close := strings.IndexByte(rest, ')')
		if open <= 0 || close < open {
			return m, fmt.Errorf("transform %q: malformed", s)
		}
		name := strings.ToLower(strings.TrimSpace(rest[:open]))
		args := units.Numbers(rest[open+1 : close])
		t, err := function(name, args)
		if err != nil {
			return m, fmt.Errorf("transform %q: %w", s, err)
		}
		m = m.Mul(t)
		rest = rest[close+1:]
	}
	return m, nil
}

// function builds the matrix of one transform function.
func function(name string, a []float64) (geom.Affine, error) {
	counts, known := argCounts[name]
	if !known {
		return geom.Identity, fmt.Errorf("unknown function %q", name)
	}
	valid := false
	for _, c := range counts {
		valid = valid || len(a) == c
	}
	if !valid {
		return geom.Identity, fmt.Errorf("%s takes %v arguments, got %d", name, counts, len(a))
	}
	switch name {
	case "matrix":
		return geom.Affine{A: a[0], B: a[1], C: a[2], D: a[3], E: a[4], F: a[5]}, nil
	case "translate":
		if len(a) == 1 {
			return geom.Translate(a[0], 0), nil
		}
		return geom.Translate(a[0], a[1]), nil
	case "scale":
		if len(a) == 1 {
			return geom.Scale(a[0], a[0]), nil
		}
		return geom.Scale(a[0], a[1]), nil
	case "rotate":
		if len(a) == 3 {
			return geom.RotateAround(a[0], geom.Vec{X: a[1], Y: a[2]}), nil
		}
		return geom.Rotate(a[0]), nil
	case "skewx":
		return geom.Affine{A: 1, C: math.Tan(a[0] * math.Pi / 180), D: 1}, nil
	default: // skewy
		return geom.Affine{A: 1, B: math.Tan(a[0] * math.Pi / 180), D: 1}, nil
	}
}
