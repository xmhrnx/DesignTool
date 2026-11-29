package editor

import (
	"designtool/internal/model"
	"designtool/internal/shape"
)

// Flatten turns shapes (rectangles, ellipses, polygons, stars, lines)
// into vector layers with the same outline, so their points can be
// edited.
func (e *Editor) Flatten(ids ...string) {
	e.Do("Flatten", func() {
		for _, id := range ids {
			n := e.Doc.Node(id)
			if n == nil {
				continue
			}
			switch n.Type {
			case model.TypeRectangle, model.TypeEllipse, model.TypePolygon, model.TypeStar, model.TypeLine:
			default:
				continue
			}
			p := shape.Outline(n, 0)
			e.Update(id, func(n *model.Node) {
				n.Type = model.TypeVector
				n.PathData = p.String()
				n.CornerRadius, n.CornerRadii = 0, nil
			}, "type", "pathData")
		}
	})
}
