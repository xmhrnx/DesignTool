package sketch

import (
	"designtool/internal/geom"
	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// boolNames names the boolean operations that are not imported.
var boolNames = map[int]string{
	wire.BoolSubtract: "subtract", wire.BoolIntersect: "intersect", wire.BoolDifference: "difference",
}

// shapeGroup turns a shape group into one vector whose path joins the
// paths of its shapes. The group's style paints the result.
func (c *converter) shapeGroup(n *model.Node, l *wire.Layer) {
	n.PathData = c.compound(l).String()
	if len(l.Layers) > 0 {
		n.Data["sketchShapes"] = "compound"
	}
}

// compound joins the visible child shapes of a shape group, each in
// the group's box, as one compound path. Only union is exact.
func (c *converter) compound(l *wire.Layer) geom.Path {
	var out geom.Path
	first := true
	for _, k := range l.Layers {
		if k == nil || !k.Visible() {
			continue
		}
		if !first {
			if name, ok := boolNames[k.BooleanOperation]; ok {
				c.warnf("shape groups using %s boolean operations were imported as the union of their shapes", name)
			}
		}
		first = false
		p := c.outline(k)
		if len(p) == 0 || k.Frame == nil {
			continue
		}
		box := model.Node{
			X: k.Frame.X, Y: k.Frame.Y, W: k.Frame.Width, H: k.Frame.Height,
			Rotation: clockwise(k.Rotation), FlipX: k.IsFlippedHorizontal, FlipY: k.IsFlippedVertical,
		}
		out = append(out, p.Transform(box.LocalTransform())...)
	}
	return out
}
