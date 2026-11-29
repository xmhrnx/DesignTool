package svg

import (
	"designtool/internal/geom"
	"designtool/internal/importer/svg/transform"
	"designtool/internal/importer/svg/units"
	"designtool/internal/model"
)

// applyClip honors clip-path when the clip is one axis-aligned
// rectangle: n is wrapped in a clipping FRAME. Other clips are ignored
// with a warning. ctm is the user space of the clipped element.
func (c *converter) applyClip(n *model.Node, st props, ctm geom.Affine) *model.Node {
	v := st.get("clip-path", "none")
	if v == "none" {
		return n
	}
	id, _ := parseURL(v)
	cp := c.byID[id]
	if cp == nil || cp.Name != "clipPath" {
		c.warnf("clip-path %s is missing or not a <clipPath>; ignored", v)
		return n
	}
	if cp.Attr("clipPathUnits") == "objectBoundingBox" {
		c.warnf("clip-path %s uses objectBoundingBox units, which are not supported; ignored", v)
		return n
	}
	kids := cp.Elements()
	if len(kids) != 1 || kids[0].Name != "rect" {
		c.warnf("clip-path %s is not a single rectangle; ignored", v)
		return n
	}
	r := kids[0]
	m := ctm
	if t := r.Attr("transform"); t != "" {
		tm, err := transform.Parse(t)
		if err != nil {
			c.warnf("%v", err)
		}
		m = ctm.Mul(tm)
	}
	if p, ok := transform.Decompose(m); !ok || p.Rotation != 0 {
		c.warnf("clip-path %s is a rotated or skewed rectangle; ignored", v)
		return n
	}
	box := m.BoundsOf(geom.Rect{
		X: units.LengthOr(r.Attr("x"), c.viewW, 0), Y: units.LengthOr(r.Attr("y"), c.viewH, 0),
		W: units.LengthOr(r.Attr("width"), c.viewW, 0), H: units.LengthOr(r.Attr("height"), c.viewH, 0),
	})
	return &model.Node{
		Type: model.TypeFrame, Name: "Clip " + id,
		X: box.X, Y: box.Y, W: box.W, H: box.H,
		ClipContent: true, Children: []*model.Node{n},
	}
}
