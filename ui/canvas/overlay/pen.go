package overlay

import (
	"gioui.org/f32"
	"gioui.org/op/clip"

	"designtool/internal/geom"
)

// pen draws the path being drawn or edited, its handles and points.
func pen(c *Context) {
	if p := c.Feedback.PenPath; len(p) > 0 {
		strokeFill(c.Ops, screenPath(c, p), 1.5*c.Px, accent)
	}
	for _, a := range c.Feedback.Anchors {
		at := c.toScreen(a.At)
		for _, h := range []struct {
			has bool
			at  geom.Vec
		}{{a.HasIn, a.In}, {a.HasOut, a.Out}} {
			if !h.has || h.at == a.At {
				continue
			}
			hs := c.toScreen(h.at)
			line(c.Ops, at, hs, c.Px, withAlpha(accent, 0xb0))
			circle(c.Ops, hs, 3.5*c.Px, accent)
			circle(c.Ops, hs, 2.2*c.Px, white)
		}
		r := 3.5 * c.Px
		rect(c.Ops, at.X-r-c.Px, at.Y-r-c.Px, at.X+r+c.Px, at.Y+r+c.Px, accent)
		if !a.Selected {
			rect(c.Ops, at.X-r, at.Y-r, at.X+r, at.Y+r, white)
		}
	}
}

// screenPath builds a Gio path of p in screen pixels, unclosed so open
// paths stroke as lines.
func screenPath(c *Context, p geom.Path) clip.PathSpec {
	var cp clip.Path
	cp.Begin(c.Ops)
	pt := func(v geom.Vec) f32.Point { return c.toScreen(v) }
	for _, s := range p {
		switch s.Kind {
		case geom.SegMove:
			cp.MoveTo(pt(s.Pts[0]))
		case geom.SegLine:
			cp.LineTo(pt(s.Pts[0]))
		case geom.SegQuad:
			cp.QuadTo(pt(s.Pts[0]), pt(s.Pts[1]))
		case geom.SegCubic:
			cp.CubeTo(pt(s.Pts[0]), pt(s.Pts[1]), pt(s.Pts[2]))
		case geom.SegClose:
			cp.Close()
		}
	}
	return cp.End()
}
