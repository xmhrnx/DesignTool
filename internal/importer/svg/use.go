package svg

import (
	"designtool/internal/geom"
	"designtool/internal/importer/svg/units"
	"designtool/internal/importer/svg/xmltree"
	"designtool/internal/model"
)

// use converts <use href="#id">: the referenced element is drawn as if
// it were a child of the use element, moved by x and y.
func (c *converter) use(el *xmltree.Element, ctm geom.Affine, st props) *model.Node {
	id := trimHash(el.Attr("href"))
	target := c.byID[id]
	if target == nil {
		c.warnf("<use> references missing element %q", el.Attr("href"))
		return nil
	}
	if c.useDepth >= maxUseDepth {
		c.warnf("<use> nesting deeper than %d (a cycle?) was cut", maxUseDepth)
		return nil
	}
	c.useDepth++
	defer func() { c.useDepth-- }()
	x := units.LengthOr(el.Attr("x"), c.viewW, 0)
	y := units.LengthOr(el.Attr("y"), c.viewH, 0)
	m := ctm.Mul(geom.Translate(x, y))
	if target.Name == "symbol" {
		return c.symbol(target, el, m, st)
	}
	return c.convert(target, m, st)
}

// symbol draws a <symbol> referenced by use, fitting its viewBox into
// the use element's width and height when both are given.
func (c *converter) symbol(sym, use *xmltree.Element, ctm geom.Affine, parent props) *model.Node {
	st := c.computeStyle(sym, parent)
	if vb := viewBox(sym); vb != nil {
		w, okW := units.Length(use.Attr("width"), c.viewW)
		h, okH := units.Length(use.Attr("height"), c.viewH)
		if !okW {
			w = vb[2]
		}
		if !okH {
			h = vb[3]
		}
		ctm = ctm.Mul(fitViewBox(vb, w, h, sym.Attr("preserveAspectRatio")))
	}
	n := c.groupOf(c.children(sym, ctm, st))
	if n != nil {
		c.finish(n, sym, st)
	}
	return n
}
