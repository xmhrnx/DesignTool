package shape

import (
	"fmt"

	"designtool/internal/codegen/pdf/textlayout"
	"designtool/internal/geom"
	"designtool/internal/model"
)

// defaultStarInner is the inner radius ratio of a star with none set.
const defaultStarInner = 0.4

// Shape is a layer's geometry in box coordinates.
type Shape struct {
	// Path is the outline.
	Path geom.Path
	// EvenOdd selects the even-odd fill rule instead of nonzero.
	EvenOdd bool
	// Closed reports whether the outline has an inside; open shapes are
	// always center-stroked.
	Closed bool
	// Text is the laid out text of a text layer, nil otherwise.
	Text *textlayout.Block
}

// Of returns the geometry of n, or nil for layers without their own
// geometry (groups, empty vectors and empty text).
func Of(n *model.Node) (*Shape, error) {
	box := geom.Rect{W: n.W, H: n.H}
	switch n.Type {
	case model.TypeGroup:
		return nil, nil
	case model.TypeEllipse:
		return closed(geom.EllipsePath(box)), nil
	case model.TypePolygon:
		return closed(geom.PolygonPath(box, max(3, n.PointCount))), nil
	case model.TypeStar:
		inner := n.InnerRadius
		if inner <= 0 {
			inner = defaultStarInner
		}
		count := n.PointCount
		if count < 3 {
			count = 5
		}
		return closed(geom.StarPath(box, count, inner)), nil
	case model.TypeLine:
		return &Shape{Path: geom.Path{
			{Kind: geom.SegMove, Pts: [3]geom.Vec{{X: 0, Y: 0}}},
			{Kind: geom.SegLine, Pts: [3]geom.Vec{{X: n.W, Y: 0}}},
		}}, nil
	case model.TypeVector:
		return vector(n)
	case model.TypeText:
		return textShape(n)
	}
	return closed(geom.RoundRectPath(box, n.Radii())), nil
}

// FrameClip returns the outline a clipping frame cuts its children to.
func FrameClip(n *model.Node) geom.Path {
	return geom.RoundRectPath(geom.Rect{W: n.W, H: n.H}, n.Radii())
}

// closed wraps a closed outline.
func closed(p geom.Path) *Shape { return &Shape{Path: p, Closed: true} }

// vector parses a vector layer's path data.
func vector(n *model.Node) (*Shape, error) {
	if n.PathData == "" {
		return nil, nil
	}
	p, err := geom.ParsePath(n.PathData)
	if err != nil {
		return nil, fmt.Errorf("vector path: %w", err)
	}
	s := &Shape{Path: p, EvenOdd: n.EvenOdd}
	for _, seg := range p {
		if seg.Kind == geom.SegClose {
			s.Closed = true
			break
		}
	}
	return s, nil
}

// textShape lays out a text layer; its outline is the glyph outlines.
func textShape(n *model.Node) (*Shape, error) {
	b, err := textlayout.New(n)
	if err != nil || b == nil {
		return nil, err
	}
	p, err := b.Outlines()
	if err != nil {
		return nil, err
	}
	return &Shape{Path: p, Closed: true, Text: b}, nil
}
