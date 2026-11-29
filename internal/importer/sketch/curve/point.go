package curve

import (
	"fmt"
	"strconv"
	"strings"

	"designtool/internal/geom"
)

// ParsePoint reads a Sketch point string such as "{0.5, 1}".
func ParsePoint(s string) (geom.Vec, error) {
	t := strings.TrimSpace(s)
	t = strings.TrimSuffix(strings.TrimPrefix(t, "{"), "}")
	xs, ys, ok := strings.Cut(t, ",")
	if !ok {
		return geom.Vec{}, fmt.Errorf("point %q: want {x, y}", s)
	}
	x, err := strconv.ParseFloat(strings.TrimSpace(xs), 64)
	if err != nil {
		return geom.Vec{}, fmt.Errorf("point %q: %w", s, err)
	}
	y, err := strconv.ParseFloat(strings.TrimSpace(ys), 64)
	if err != nil {
		return geom.Vec{}, fmt.Errorf("point %q: %w", s, err)
	}
	return geom.Vec{X: x, Y: y}, nil
}
