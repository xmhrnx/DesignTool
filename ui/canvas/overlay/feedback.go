package overlay

import (
	"gioui.org/f32"

	"designtool/internal/geom"
)

// marquee draws the selection rectangle.
func marquee(c *Context) {
	m := c.Feedback.Marquee
	if m == nil {
		return
	}
	a, b := c.toScreen(m.Min()), c.toScreen(m.Max())
	rect(c.Ops, a.X, a.Y, b.X, b.Y, withAlpha(accent, 0x1c))
	for _, s := range [][2]f32.Point{{a, f32.Pt(b.X, a.Y)}, {f32.Pt(b.X, a.Y), b}, {b, f32.Pt(a.X, b.Y)}, {f32.Pt(a.X, b.Y), a}} {
		line(c.Ops, s[0], s[1], c.Px, accent)
	}
}

// guides draws the snapping lines.
func guides(c *Context) {
	for _, g := range c.Feedback.Guides {
		var a, b geom.Vec
		if g.Vertical {
			a, b = geom.Vec{X: g.At, Y: g.From}, geom.Vec{X: g.At, Y: g.To}
		} else {
			a, b = geom.Vec{X: g.From, Y: g.At}, geom.Vec{X: g.To, Y: g.At}
		}
		line(c.Ops, c.toScreen(a), c.toScreen(b), c.Px, guide)
	}
}

// dropTarget outlines the frame a move would drop layers into.
func dropTarget(c *Context) {
	if n := c.Feedback.DropInto; n != nil {
		c.outline(n, 2*c.Px, accent)
	}
}

// insertion draws the auto layout insertion line.
func insertion(c *Context) {
	if l := c.Feedback.Insert; l != nil {
		line(c.Ops, c.toScreen(l[0]), c.toScreen(l[1]), 2.5*c.Px, accent)
	}
}
