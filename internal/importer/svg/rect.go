package svg

import (
	"designtool/internal/geom"
	"designtool/internal/importer/svg/transform"
	"designtool/internal/importer/svg/units"
	"designtool/internal/importer/svg/xmltree"
	"designtool/internal/model"
)

// rect converts <rect>. It stays a RECTANGLE under translate, rotate and
// scale (uniform scale when it has rounded corners); otherwise it
// becomes a VECTOR with the transform baked in.
func (c *converter) rect(el *xmltree.Element, ctm geom.Affine, st props) *model.Node {
	x := units.LengthOr(el.Attr("x"), c.viewW, 0)
	y := units.LengthOr(el.Attr("y"), c.viewH, 0)
	w := units.LengthOr(el.Attr("width"), c.viewW, 0)
	h := units.LengthOr(el.Attr("height"), c.viewH, 0)
	if w <= 0 || h <= 0 {
		return nil
	}
	rx, okX := units.Length(el.Attr("rx"), c.viewW)
	ry, okY := units.Length(el.Attr("ry"), c.viewH)
	switch {
	case okX && !okY:
		ry = rx
	case okY && !okX:
		rx = ry
	}
	rx, ry = min(max(rx, 0), w/2), min(max(ry, 0), h/2)
	if !approxEqual(rx, ry) {
		c.warnf("elliptical rectangle corners (rx ≠ ry) were made circular")
		rx = min(rx, ry)
	}
	userBox := geom.Rect{X: x, Y: y, W: w, H: h}
	parts, ok := transform.Decompose(ctm)
	if ok && (rx == 0 || parts.Uniform()) {
		n := &model.Node{Type: model.TypeRectangle, Name: "Rectangle", CornerRadius: rx * parts.SX}
		placeBox(n, x, y, w, h, parts)
		n.Fills = c.fills(st, userBox, ctm)
		c.applyStroke(n, st, userBox, ctm)
		return n
	}
	path := geom.RoundRectPath(userBox, [4]float64{rx, rx, rx, rx})
	return c.vectorNode("Rectangle", path, ctm, st, true)
}
