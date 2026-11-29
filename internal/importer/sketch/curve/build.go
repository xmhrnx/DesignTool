package curve

import (
	"fmt"

	"designtool/internal/geom"
	"designtool/internal/importer/sketch/wire"
)

// Build turns the points of a shape, normalized to a w×h box, into a
// path in box coordinates. A segment is a cubic when either end has a
// control point (curveFrom on the start, curveTo on the end), a line
// otherwise. Closed outlines get a segment back to the first point and
// a close.
func Build(points []wire.CurvePoint, closed bool, w, h float64) (geom.Path, error) {
	if len(points) == 0 {
		return nil, nil
	}
	vs := make([]vertex, len(points))
	for i, p := range points {
		v, err := decode(p, w, h)
		if err != nil {
			return nil, fmt.Errorf("curve point %d: %w", i, err)
		}
		vs[i] = v
	}
	path := geom.Path{{Kind: geom.SegMove, Pts: [3]geom.Vec{vs[0].at}}}
	last := len(vs) - 1
	if closed {
		last = len(vs)
	}
	for i := 0; i < last; i++ {
		path = append(path, segment(vs[i], vs[(i+1)%len(vs)]))
	}
	if closed {
		path = append(path, geom.Segment{Kind: geom.SegClose})
	}
	return path, nil
}

// decode scales one curve point to the box.
func decode(p wire.CurvePoint, w, h float64) (vertex, error) {
	scale := func(s string) (geom.Vec, error) {
		v, err := ParsePoint(s)
		return geom.Vec{X: v.X * w, Y: v.Y * h}, err
	}
	at, err := scale(p.Point)
	if err != nil {
		return vertex{}, err
	}
	v := vertex{at: at, from: at, to: at}
	curved := p.CurveMode != wire.CurveStraight
	if p.HasCurveFrom && curved {
		if v.from, err = scale(p.CurveFrom); err != nil {
			return vertex{}, err
		}
		v.hasFrom = true
	}
	if p.HasCurveTo && curved {
		if v.to, err = scale(p.CurveTo); err != nil {
			return vertex{}, err
		}
		v.hasTo = true
	}
	return v, nil
}

// segment joins a to b.
func segment(a, b vertex) geom.Segment {
	if !a.hasFrom && !b.hasTo {
		return geom.Segment{Kind: geom.SegLine, Pts: [3]geom.Vec{b.at}}
	}
	return geom.Segment{Kind: geom.SegCubic, Pts: [3]geom.Vec{a.from, b.to, b.at}}
}
