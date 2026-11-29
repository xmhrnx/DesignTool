package editor

import (
	"math"

	"designtool/internal/autolayout"
	"designtool/internal/geom"
	"designtool/internal/model"
)

// MoveBy moves layers by (dx, dy) in page units. Layers placed by an
// auto layout parent don't move.
func (e *Editor) MoveBy(ids []string, dx, dy float64) {
	e.Begin("Move")
	defer e.Commit()
	for _, id := range ids {
		n := e.Doc.Node(id)
		if n == nil || n.Locked || n.InAutoLayout() {
			continue
		}
		// Convert the page-space delta into the parent's space.
		d := geom.Vec{X: dx, Y: dy}
		if p := n.Parent(); p != nil {
			inv := p.WorldTransform().Invert()
			d = inv.Apply(d).Sub(inv.Apply(geom.Vec{}))
		}
		e.touch(n)
		n.X += d.X
		n.Y += d.Y
		n.MarkOverride("x")
		n.MarkOverride("y")
	}
}

// SetBounds sets a layer's box in its parent's coordinates, applying
// constraints to its children.
func (e *Editor) SetBounds(id string, r geom.Rect) {
	n := e.Doc.Node(id)
	if n == nil {
		return
	}
	e.Begin("Resize")
	defer e.Commit()
	e.touch(n)
	oldW, oldH := n.W, n.H
	n.X, n.Y = r.X, r.Y
	n.W, n.H = math.Max(r.W, 0), math.Max(r.H, 0)
	if n.Type == model.TypeText && n.Text != nil && n.W != oldW {
		if n.Text.AutoResize == model.TextAutoWidth || n.Text.AutoResize == "" {
			n.Text.AutoResize = model.TextAutoHeight
		}
		if n.H != oldH {
			n.Text.AutoResize = model.TextFixed
		}
	}
	if n.InAutoLayout() {
		if n.W != oldW && n.LayoutChild.SizingH != model.SizingFixed {
			n.LayoutChild.SizingH = model.SizingFixed
		}
		if n.H != oldH && n.LayoutChild.SizingV != model.SizingFixed {
			n.LayoutChild.SizingV = model.SizingFixed
		}
	} else if n.HasAutoLayout() {
		if n.W != oldW && n.LayoutChild.SizingH == model.SizingHug {
			n.LayoutChild.SizingH = model.SizingFixed
		}
		if n.H != oldH && n.LayoutChild.SizingV == model.SizingHug {
			n.LayoutChild.SizingV = model.SizingFixed
		}
	}
	for _, p := range []string{"x", "y", "width", "height"} {
		n.MarkOverride(p)
	}
	e.constrainChildren(n, oldW, oldH)
}

// constrainChildren applies constraints after n went from oldW × oldH to
// its current size. Groups scale their content.
func (e *Editor) constrainChildren(n *model.Node, oldW, oldH float64) {
	if n.W == oldW && n.H == oldH {
		return
	}
	pass := autolayout.Pass{Measure: e.Measurer, Before: e.touch}
	if n.Type == model.TypeGroup {
		e.scaleChildren(n, oldW, oldH)
		return
	}
	pass.ApplyConstraints(n, oldW, oldH)
}

// scaleChildren scales a group's children with the group.
func (e *Editor) scaleChildren(g *model.Node, oldW, oldH float64) {
	if oldW == 0 || oldH == 0 {
		return
	}
	sx, sy := g.W/oldW, g.H/oldH
	for _, c := range g.Children {
		e.touch(c)
		cw, ch := c.W, c.H
		c.X, c.Y, c.W, c.H = c.X*sx, c.Y*sy, c.W*sx, c.H*sy
		e.constrainChildren(c, cw, ch)
	}
}

// Rotate sets layers' rotation in degrees.
func (e *Editor) Rotate(ids []string, deg float64) {
	e.Do("Rotate", func() {
		for _, id := range ids {
			if n := e.Doc.Node(id); n != nil {
				e.touch(n)
				n.Rotation = normalizeAngle(deg)
				n.MarkOverride("rotation")
			}
		}
	})
}

// Flip mirrors the selection horizontally or vertically.
func (e *Editor) Flip(horizontal bool) {
	e.UpdateSelection("Flip", func(n *model.Node) {
		if horizontal {
			n.FlipX = !n.FlipX
		} else {
			n.FlipY = !n.FlipY
		}
	}, "flipX", "flipY")
}

func normalizeAngle(d float64) float64 {
	d = math.Mod(d, 360)
	if d > 180 {
		d -= 360
	} else if d <= -180 {
		d += 360
	}
	return math.Round(d*100) / 100
}

// PageToLocal converts a page point into parent's coordinates (page
// coordinates for nil).
func PageToLocal(parent *model.Node, p geom.Vec) geom.Vec {
	if parent == nil {
		return p
	}
	return parent.WorldTransform().Invert().Apply(p)
}
