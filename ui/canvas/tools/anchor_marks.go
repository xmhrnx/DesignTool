package tools

import (
	"designtool/internal/geom"
	"designtool/internal/geom/pathedit"
)

// marks turns contours (in coordinates m maps to the page) into anchor
// marks, flagging the selected one.
func marks(cs []pathedit.Contour, m geom.Affine, sel *pathedit.Ref) []AnchorMark {
	var out []AnchorMark
	for i, c := range cs {
		for j, a := range c.Anchors {
			out = append(out, AnchorMark{
				At: m.Apply(a.At), In: m.Apply(a.In), Out: m.Apply(a.Out),
				HasIn: a.HasIn, HasOut: a.HasOut,
				Selected: sel != nil && sel.Contour == i && sel.Anchor == j,
			})
		}
	}
	return out
}

// vectorNode places a page-coordinate path as a new vector layer in
// parent's coordinates, with its box fitted to the path.
func vectorFrom(path geom.Path) (geom.Path, geom.Rect) {
	b := path.TightBounds()
	return path.Transform(geom.Translate(-b.X, -b.Y)), b
}
