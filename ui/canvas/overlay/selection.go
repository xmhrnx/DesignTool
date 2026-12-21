package overlay

import (
	"fmt"
	"math"

	"gioui.org/f32"
	"gioui.org/op/paint"

	"designtool/internal/geom"
	"designtool/ui/canvas/tools"
)

// hover outlines the layer under the pointer.
func hover(c *Context) {
	h := c.Feedback.Hover
	if h == nil || c.Editor.IsSelected(h.ID) || c.Editor.Doc.Node(h.ID) != h {
		return
	}
	col := accent
	if isComponentish(h) {
		col = compColor
	}
	c.outline(h, 1.5*c.Px, col)
}

// selection draws the outlines, handles and size badge of the selection.
func selection(c *Context) {
	sel := c.Editor.SelectedNodes()
	if len(sel) == 0 {
		return
	}
	vis := c.View.Visible().Inset(float64(c.Px) / c.View.Scale())
	for _, n := range sel {
		if len(sel) > 1 && !vis.Intersects(n.WorldBounds()) {
			continue
		}
		col := accent
		if isComponentish(n) {
			col = compColor
		}
		c.outline(n, 1*c.Px, col)
	}
	f, ok := tools.SelectionFrame(sel)
	if !ok || c.Editing != nil {
		return
	}
	m := c.View.Transform().Mul(f.M)
	if len(sel) > 1 {
		pts := [4]geom.Vec{{}, {X: f.W}, {X: f.W, Y: f.H}, {Y: f.H}}
		for i := range pts {
			a, b := m.Apply(pts[i]), m.Apply(pts[(i+1)%4])
			line(c.Ops, pt(a), pt(b), 1*c.Px, accent)
		}
	}
	screen := m.BoundsOf(geom.Rect{W: f.W, H: f.H})
	small := screen.W < 24 || screen.H < 24
	locked := false
	for _, n := range sel {
		locked = locked || n.Locked
	}
	if !locked {
		hs := 4 * c.Px
		for _, h := range tools.Handles {
			if !h.Corner() && small {
				continue
			}
			if !h.Corner() {
				continue // edges resize anywhere along their length
			}
			p := pt(m.Apply(h.Local(f.W, f.H)))
			rect(c.Ops, p.X-hs-c.Px, p.Y-hs-c.Px, p.X+hs+c.Px, p.Y+hs+c.Px, accent)
			rect(c.Ops, p.X-hs, p.Y-hs, p.X+hs, p.Y+hs, white)
		}
	}
	sizeBadge(c, f, m)
}

// sizeBadge shows "W × H" below the selection.
func sizeBadge(c *Context, f tools.Frame, m geom.Affine) {
	label := fmt.Sprintf("%s × %s", trim(f.W), trim(f.H))
	b := m.BoundsOf(geom.Rect{W: f.W, H: f.H})
	size := 10.5 * c.Px
	w := estimate(label, size)
	x := float32(b.X+b.W/2) - w/2 - 5*c.Px
	y := float32(b.Y+b.H) + 8*c.Px
	rect(c.Ops, x, y, x+w+10*c.Px, y+size+7*c.Px, accent)
	c.Text.Label(c.Ops, label, f32.Pt(x+5*c.Px, y+2.5*c.Px), size, paint.ColorOp{Color: white}, 500)
}

func estimate(s string, size float32) float32 { return float32(len([]rune(s))) * size * 0.56 }

func trim(v float64) string {
	if math.Abs(v-math.Round(v)) < 0.005 {
		return fmt.Sprintf("%d", int(math.Round(v)))
	}
	return fmt.Sprintf("%.2f", v)
}

func pt(v geom.Vec) f32.Point { return f32.Pt(float32(v.X), float32(v.Y)) }
