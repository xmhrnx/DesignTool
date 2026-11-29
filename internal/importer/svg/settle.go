package svg

import (
	"designtool/internal/geom"
	"designtool/internal/model"
)

// settle turns the frame-absolute positions built during conversion
// into parent-relative ones; ox, oy is the absolute origin of the list's
// parent. Groups are first sized to their children.
func settle(nodes []*model.Node, ox, oy float64) {
	for _, n := range nodes {
		fitGroups(n)
	}
	relativize(nodes, ox, oy)
}

// fitGroups sizes every group below and including n to the bounds of
// its children and returns n's absolute bounds.
func fitGroups(n *model.Node) geom.Rect {
	if n.Type != model.TypeGroup {
		for _, k := range n.Children {
			fitGroups(k)
		}
		return n.LocalTransform().BoundsOf(geom.Rect{W: n.W, H: n.H})
	}
	var b geom.Rect
	for i, k := range n.Children {
		kb := fitGroups(k)
		if i == 0 {
			b = kb
			continue
		}
		x0, y0 := min(b.X, kb.X), min(b.Y, kb.Y)
		x1, y1 := max(b.X+b.W, kb.X+kb.W), max(b.Y+b.H, kb.Y+kb.H)
		b = geom.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
	}
	n.X, n.Y, n.W, n.H = b.X, b.Y, b.W, b.H
	return b
}

// relativize subtracts each parent's absolute origin from its children.
func relativize(nodes []*model.Node, ox, oy float64) {
	for _, n := range nodes {
		ax, ay := n.X, n.Y
		n.X, n.Y = n.X-ox, n.Y-oy
		relativize(n.Children, ax, ay)
	}
}
