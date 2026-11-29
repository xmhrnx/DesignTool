// Package shape gives every layer kind its outline as a path.
package shape

import (
	"designtool/internal/geom"
	"designtool/internal/model"
)

// Outline returns a layer's shape in its own coordinates, grown by d
// (shrunk for negative d) for stroke alignment. Text and groups have
// none.
func Outline(n *model.Node, d float64) geom.Path {
	r := geom.Rect{W: n.W, H: n.H}.Inset(d)
	switch n.Type {
	case model.TypeEllipse:
		return geom.EllipsePath(r)
	case model.TypePolygon:
		return geom.PolygonPath(r, n.PointCount)
	case model.TypeStar:
		inner := n.InnerRadius
		if inner <= 0 {
			inner = 0.4
		}
		return geom.StarPath(r, n.PointCount, inner)
	case model.TypeLine:
		return geom.Path{{Kind: geom.SegMove, Pts: [3]geom.Vec{{}}}, {Kind: geom.SegLine, Pts: [3]geom.Vec{{X: n.W}}}}
	case model.TypeVector:
		p, err := geom.ParsePath(n.PathData)
		if err != nil {
			return nil
		}
		return p
	case model.TypeText, model.TypeGroup:
		return nil
	}
	radii := n.Radii()
	if d != 0 {
		for i := range radii {
			if radii[i] > 0 {
				radii[i] = max(0, radii[i]+d)
			}
		}
	}
	return geom.RoundRectPath(r, radii)
}

// IsOpenPath reports whether a layer's outline is an open line.
func IsOpenPath(n *model.Node) bool {
	return n.Type == model.TypeLine || (n.Type == model.TypeVector && !closed(n.PathData))
}

func closed(d string) bool {
	for i := len(d) - 1; i >= 0; i-- {
		switch d[i] {
		case ' ', '\t', '\n':
			continue
		case 'z', 'Z':
			return true
		}
		return false
	}
	return false
}
