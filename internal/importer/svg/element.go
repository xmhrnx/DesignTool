package svg

import (
	"designtool/internal/geom"
	"designtool/internal/importer/svg/transform"
	"designtool/internal/importer/svg/xmltree"
	"designtool/internal/model"
)

// shapeFunc converts one drawable element whose transform and style are
// already resolved.
type shapeFunc func(c *converter, el *xmltree.Element, ctm geom.Affine, st props) *model.Node

// shapes maps element names to their converters.
var shapes map[string]shapeFunc

// nonRendering lists elements that draw nothing where they appear.
var nonRendering = map[string]bool{
	"defs": true, "clipPath": true, "mask": true, "linearGradient": true,
	"radialGradient": true, "pattern": true, "filter": true, "style": true,
	"title": true, "desc": true, "metadata": true, "symbol": true,
	"marker": true, "script": true, "font": true, "font-face": true,
}

func init() {
	shapes = map[string]shapeFunc{
		"g": (*converter).group, "a": (*converter).group, "switch": (*converter).group,
		"svg":  (*converter).nestedSVG,
		"rect": (*converter).rect, "circle": (*converter).circle, "ellipse": (*converter).ellipse,
		"line": (*converter).line, "polyline": (*converter).polyline, "polygon": (*converter).polygon,
		"path": (*converter).path, "text": (*converter).text, "image": (*converter).image,
		"use": (*converter).use,
	}
}

// convert turns one element into a layer, nil when it draws nothing.
// ctm maps the element's parent user space to frame coordinates.
func (c *converter) convert(el *xmltree.Element, ctm geom.Affine, parent props) *model.Node {
	if nonRendering[el.Name] {
		return nil
	}
	fn, ok := shapes[el.Name]
	if !ok {
		c.warnf("<%s> is not supported and was skipped", el.Name)
		return nil
	}
	st := c.computeStyle(el, parent)
	if st.get("display", "") == "none" {
		return nil
	}
	m := ctm
	if t := el.Attr("transform"); t != "" {
		tm, err := transform.Parse(t)
		if err != nil {
			c.warnf("%v", err)
		}
		m = ctm.Mul(tm)
	}
	n := fn(c, el, m, st)
	if n == nil {
		return nil
	}
	c.finish(n, el, st)
	return c.applyClip(n, st, m)
}

// finish applies what every layer shares: name, opacity, visibility and
// warnings for effects that are not imported.
func (c *converter) finish(n *model.Node, el *xmltree.Element, st props) {
	if id := el.Attr("id"); id != "" && !c.named[n] {
		n.Name = id
		c.named[n] = true
	}
	if op := st.opacity("opacity"); op < 1 {
		n.SetOpacity(n.EffectiveOpacity() * op)
	}
	if v := st.get("visibility", "visible"); v == "hidden" || v == "collapse" {
		n.Hidden = true
	}
	if f := st.get("filter", "none"); f != "none" {
		c.warnf("filter %s is not supported and was ignored", f)
	}
	if m := st.get("mask", "none"); m != "none" {
		c.warnf("mask %s is not supported and was ignored", m)
	}
}
