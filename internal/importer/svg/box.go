package svg

import (
	"math"

	"designtool/internal/geom"
	"designtool/internal/importer/svg/transform"
	"designtool/internal/model"
)

// placeBox positions a box given in user space (x, y, w, h) under a
// skew-free transform: the box is scaled, then rotated about its center.
// Coordinates are frame-absolute until settle runs.
func placeBox(n *model.Node, x, y, w, h float64, p transform.Parts) {
	sw, sh := w*p.SX, h*p.SY
	center := geom.Vec{X: x*p.SX + sw/2, Y: y*p.SY + sh/2}
	world := geom.Translate(p.TX, p.TY).Mul(geom.Rotate(p.Rotation)).Apply(center)
	n.X, n.Y, n.W, n.H = world.X-sw/2, world.Y-sh/2, sw, sh
	n.Rotation = p.Rotation
}

// vectorNode builds a VECTOR from a path in user space, baking ctm into
// the path and moving its bounds to the layer's origin.
func (c *converter) vectorNode(name string, path geom.Path, ctm geom.Affine, st props, fill bool) *model.Node {
	userBox := path.Bounds()
	world := path.Transform(ctm)
	b := world.Bounds()
	local := world.Transform(geom.Translate(-b.X, -b.Y))
	n := &model.Node{
		Type: model.TypeVector, Name: name,
		X: b.X, Y: b.Y, W: b.W, H: b.H,
		PathData: local.String(),
		EvenOdd:  st.get("fill-rule", "nonzero") == "evenodd",
	}
	if fill {
		n.Fills = c.fills(st, userBox, ctm)
	}
	c.applyStroke(n, st, userBox, ctm)
	return n
}

// approxEqual compares lengths with a small relative tolerance.
func approxEqual(a, b float64) bool {
	return math.Abs(a-b) <= 1e-6*math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
}
