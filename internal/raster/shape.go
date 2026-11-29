package raster

import (
	"fmt"

	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/internal/raster/scan"
)

// defaultStarInner is the inner radius ratio of a star with none set.
const defaultStarInner = 0.4

// shape is a node's geometry: outlines in box coordinates, the fill rule
// and whether the outlines are closed (stroke alignment needs an inside).
type shape struct {
	parts  []part
	rule   scan.FillRule
	closed bool
}

// single wraps one closed path in box coordinates.
func single(p geom.Path) *shape {
	return &shape{parts: []part{{path: p, m: geom.Identity}}, closed: true}
}

// shapeOf returns the geometry of n, or nil for nodes without their own
// geometry (groups, empty vectors).
func (r *renderer) shapeOf(n *model.Node) (*shape, error) {
	box := geom.Rect{W: n.W, H: n.H}
	switch n.Type {
	case model.TypeGroup:
		return nil, nil
	case model.TypeEllipse:
		return single(geom.EllipsePath(box)), nil
	case model.TypePolygon:
		return single(geom.PolygonPath(box, max(3, n.PointCount))), nil
	case model.TypeStar:
		inner := n.InnerRadius
		if inner <= 0 {
			inner = defaultStarInner
		}
		count := n.PointCount
		if count < 3 {
			count = 5
		}
		return single(geom.StarPath(box, count, inner)), nil
	case model.TypeLine:
		p := geom.Path{
			{Kind: geom.SegMove, Pts: [3]geom.Vec{{X: 0, Y: 0}}},
			{Kind: geom.SegLine, Pts: [3]geom.Vec{{X: n.W, Y: 0}}},
		}
		return &shape{parts: []part{{path: p, m: geom.Identity}}}, nil
	case model.TypeVector:
		return vectorShape(n)
	case model.TypeText:
		return textShape(n)
	}
	return single(geom.RoundRectPath(box, n.Radii())), nil
}

// vectorShape parses a vector node's path data.
func vectorShape(n *model.Node) (*shape, error) {
	if n.PathData == "" {
		return nil, nil
	}
	p, err := geom.ParsePath(n.PathData)
	if err != nil {
		return nil, fmt.Errorf("vector path: %w", err)
	}
	sh := &shape{parts: []part{{path: p, m: geom.Identity}}}
	if n.EvenOdd {
		sh.rule = scan.EvenOdd
	}
	for _, s := range p {
		if s.Kind == geom.SegClose {
			sh.closed = true
			break
		}
	}
	return sh, nil
}
