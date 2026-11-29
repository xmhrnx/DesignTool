package svg

import (
	"math"

	"designtool/internal/geom"
	"designtool/internal/importer/svg/units"
	"designtool/internal/importer/svg/xmltree"
	"designtool/internal/model"
)

// line converts <line> into a stroke-only LINE: a zero-height box as
// long as the segment, rotated to its direction.
func (c *converter) line(el *xmltree.Element, ctm geom.Affine, st props) *model.Node {
	a := geom.Vec{X: units.LengthOr(el.Attr("x1"), c.viewW, 0), Y: units.LengthOr(el.Attr("y1"), c.viewH, 0)}
	b := geom.Vec{X: units.LengthOr(el.Attr("x2"), c.viewW, 0), Y: units.LengthOr(el.Attr("y2"), c.viewH, 0)}
	wa, wb := ctm.Apply(a), ctm.Apply(b)
	length := wa.Dist(wb)
	if length == 0 {
		return nil
	}
	mid := wa.Add(wb).Mul(0.5)
	d := wb.Sub(wa)
	n := &model.Node{
		Type: model.TypeLine, Name: "Line",
		X: mid.X - length/2, Y: mid.Y, W: length,
		Rotation: math.Atan2(d.Y, d.X) * 180 / math.Pi,
	}
	userBox := geom.RectFromPoints(a, b)
	c.applyStroke(n, st, userBox, ctm)
	return n
}
