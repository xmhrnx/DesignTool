package figma

import (
	"fmt"
	"strings"

	"designtool/internal/geom"
	"designtool/internal/importer/figma/wire"
	"designtool/internal/model"
)

// vector sets the path of a VECTOR or BOOLEAN_OPERATION from its fill
// geometry; with only stroke geometry, the outlined stroke is filled
// with the stroke paints; with neither, the box is used.
func (c *converter) vector(n *model.Node, f *wire.Node) {
	switch {
	case len(f.FillGeometry) > 0:
		n.PathData, n.EvenOdd = c.joinPaths(f.FillGeometry)
	case len(f.StrokeGeometry) > 0:
		n.PathData, n.EvenOdd = c.joinPaths(f.StrokeGeometry)
		n.Fills, n.Strokes, n.Stroke = n.Strokes, nil, model.Stroke{}
	default:
		c.count("%d vectors had no geometry (request the file with geometry=paths) and were drawn as their box")
		n.PathData = fmt.Sprintf("M0 0 L%g 0 L%g %g L0 %g Z", n.W, n.W, n.H, n.H)
	}
	if f.BooleanOperation != "" {
		n.Data["booleanOperation"] = f.BooleanOperation
	}
}

// joinPaths normalizes and concatenates geometry paths; the result is
// even-odd when any path is.
func (c *converter) joinPaths(paths []wire.Path) (string, bool) {
	parts := make([]string, 0, len(paths))
	evenOdd := false
	for _, p := range paths {
		evenOdd = evenOdd || p.WindingRule == "EVENODD"
		parsed, err := geom.ParsePath(p.Path)
		if err != nil {
			c.warnf("vector path: %v; kept the readable part", err)
		}
		if len(parsed) > 0 {
			parts = append(parts, parsed.String())
		}
	}
	return strings.Join(parts, " "), evenOdd
}

// polygon sets the point count of polygons and stars (Figma's REST API
// omits it unless present; defaults are 3 and 5).
func (c *converter) polygon(n *model.Node, f *wire.Node) {
	n.PointCount = f.PointCount
	if n.Type == model.TypeStar {
		n.InnerRadius = 0.382
		if n.PointCount == 0 {
			n.PointCount = 5
		}
	}
	if n.PointCount == 0 {
		n.PointCount = 3
	}
}
