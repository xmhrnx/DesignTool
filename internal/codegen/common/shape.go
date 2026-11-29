package common

import (
	"fmt"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// IsShape reports whether n is drawn as a vector path (inline SVG or a
// canvas) rather than as a box.
func IsShape(n *model.Node) bool {
	switch n.Type {
	case model.TypeEllipse, model.TypeLine, model.TypePolygon, model.TypeStar, model.TypeVector:
		return true
	}
	return false
}

// ShapePath returns the outline of n in its own coordinates (origin at
// its top left). Rectangles and frames give their rounded box.
func ShapePath(n *model.Node) (geom.Path, error) {
	box := geom.R(0, 0, n.W, n.H)
	switch n.Type {
	case model.TypeEllipse:
		return geom.EllipsePath(box), nil
	case model.TypeLine:
		return geom.Path{
			{Kind: geom.SegMove, Pts: [3]geom.Vec{{X: 0, Y: n.H / 2}}},
			{Kind: geom.SegLine, Pts: [3]geom.Vec{{X: n.W, Y: n.H / 2}}},
		}, nil
	case model.TypePolygon:
		return geom.PolygonPath(box, n.PointCount), nil
	case model.TypeStar:
		inner := n.InnerRadius
		if inner <= 0 {
			inner = 0.382
		}
		return geom.StarPath(box, max(n.PointCount, 5), inner), nil
	case model.TypeVector:
		p, err := geom.ParsePath(n.PathData)
		if err != nil {
			return nil, fmt.Errorf("vector %q: %w", n.Name, err)
		}
		return p, nil
	default:
		return geom.RoundRectPath(box, n.Radii()), nil
	}
}

// IsOpenPath reports whether a shape has no fill area of its own.
func IsOpenPath(n *model.Node) bool { return n.Type == model.TypeLine }
