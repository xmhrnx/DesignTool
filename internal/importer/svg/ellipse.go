package svg

import (
	"designtool/internal/geom"
	"designtool/internal/importer/svg/transform"
	"designtool/internal/importer/svg/units"
	"designtool/internal/importer/svg/xmltree"
	"designtool/internal/model"
)

// circle converts <circle>.
func (c *converter) circle(el *xmltree.Element, ctm geom.Affine, st props) *model.Node {
	cx := units.LengthOr(el.Attr("cx"), c.viewW, 0)
	cy := units.LengthOr(el.Attr("cy"), c.viewH, 0)
	r := units.LengthOr(el.Attr("r"), c.viewW, 0)
	return c.ellipseNode(cx, cy, r, r, ctm, st)
}

// ellipse converts <ellipse>.
func (c *converter) ellipse(el *xmltree.Element, ctm geom.Affine, st props) *model.Node {
	cx := units.LengthOr(el.Attr("cx"), c.viewW, 0)
	cy := units.LengthOr(el.Attr("cy"), c.viewH, 0)
	rx, okX := units.Length(el.Attr("rx"), c.viewW)
	ry, okY := units.Length(el.Attr("ry"), c.viewH)
	switch {
	case okX && !okY:
		ry = rx
	case okY && !okX:
		rx = ry
	}
	return c.ellipseNode(cx, cy, rx, ry, ctm, st)
}

// ellipseNode builds an ELLIPSE, or a VECTOR when ctm skews or mirrors.
func (c *converter) ellipseNode(cx, cy, rx, ry float64, ctm geom.Affine, st props) *model.Node {
	if rx <= 0 || ry <= 0 {
		return nil
	}
	box := geom.Rect{X: cx - rx, Y: cy - ry, W: 2 * rx, H: 2 * ry}
	if parts, ok := transform.Decompose(ctm); ok {
		n := &model.Node{Type: model.TypeEllipse, Name: "Ellipse"}
		placeBox(n, box.X, box.Y, box.W, box.H, parts)
		n.Fills = c.fills(st, box, ctm)
		c.applyStroke(n, st, box, ctm)
		return n
	}
	return c.vectorNode("Ellipse", geom.EllipsePath(box), ctm, st, true)
}
