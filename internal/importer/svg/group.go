package svg

import (
	"designtool/internal/geom"
	"designtool/internal/importer/svg/units"
	"designtool/internal/importer/svg/xmltree"
	"designtool/internal/model"
)

// group converts <g> (and <a>, <switch>, referenced <symbol>s). A group
// with one drawable child is replaced by that child; an empty group is
// dropped.
func (c *converter) group(el *xmltree.Element, ctm geom.Affine, st props) *model.Node {
	return c.groupOf(c.children(el, ctm, st))
}

// groupOf wraps kids in a group, flattening the trivial cases.
func (c *converter) groupOf(kids []*model.Node) *model.Node {
	switch len(kids) {
	case 0:
		return nil
	case 1:
		return kids[0]
	}
	return &model.Node{Type: model.TypeGroup, Name: "Group", Children: kids}
}

// nestedSVG converts an <svg> inside the document as a group placed at
// its x, y and scaled from its own viewBox.
func (c *converter) nestedSVG(el *xmltree.Element, ctm geom.Affine, st props) *model.Node {
	x := units.LengthOr(el.Attr("x"), c.viewW, 0)
	y := units.LengthOr(el.Attr("y"), c.viewH, 0)
	_, _, vm := c.viewport(el, c.viewW, c.viewH)
	m := ctm.Mul(geom.Translate(x, y)).Mul(vm)
	return c.groupOf(c.children(el, m, st))
}
