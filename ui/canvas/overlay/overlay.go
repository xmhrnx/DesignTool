// Package overlay draws the canvas chrome over the design, in screen
// pixels: selection boxes and handles, hover outlines, frame names,
// marquees, snapping guides, the pen preview, grids and rulers.
package overlay

import (
	"image/color"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"designtool/internal/editor"
	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/internal/team"
	"designtool/ui/canvas/render"
	"designtool/ui/canvas/tools"
	"designtool/ui/canvas/viewport"
)

// Context is what the overlays draw from.
type Context struct {
	Ops      *op.Ops
	Editor   *editor.Editor
	View     *viewport.Viewport
	Feedback *tools.Feedback
	Text     *render.TextEngine
	Visible  []*model.Node // top-level layers intersecting the viewport
	Scope    *model.Node
	Editing  *model.Node
	Dark     bool
	Px       float32 // pixels per dp
	Rulers   bool
	Grids    bool

	ShowComments bool
	ActiveThread string
	Draft        *geom.Vec
	CommentAt    func(*model.Thread) geom.Vec
	People       People
}

// People are the session's participants and which one is this window.
type People struct {
	List []team.Participant
	Me   string
}

// Colors used by the overlays.
var (
	accent    = color.NRGBA{R: 0x55, G: 0x46, B: 0xff, A: 0xff}
	compColor = color.NRGBA{R: 0x97, G: 0x47, B: 0xff, A: 0xff}
	guide     = color.NRGBA{R: 0xff, G: 0x3d, B: 0x71, A: 0xff}
	white     = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

// Draw paints every overlay.
func Draw(c *Context) {
	if c.Grids {
		layoutGrids(c)
	}
	pixelGrid(c)
	pageGuides(c)
	frameLabels(c)
	hover(c)
	dropTarget(c)
	selection(c)
	marquee(c)
	guides(c)
	insertion(c)
	pen(c)
	remoteSelections(c)
	commentPins(c)
	remoteCursors(c)
	if c.Rulers {
		rulers(c)
	}
}

// toScreen maps a document point to screen pixels.
func (c *Context) toScreen(v geom.Vec) f32.Point {
	s := c.View.ToScreen(v)
	return f32.Pt(float32(s.X), float32(s.Y))
}

// quad strokes the four corners of a layer's (rotated) box on screen.
func (c *Context) outline(n *model.Node, width float32, col color.NRGBA) {
	m := n.WorldTransform()
	pts := [4]geom.Vec{{}, {X: n.W}, {X: n.W, Y: n.H}, {Y: n.H}}
	var p clip.Path
	p.Begin(c.Ops)
	for i, v := range pts {
		s := c.toScreen(m.Apply(v))
		if i == 0 {
			p.MoveTo(s)
		} else {
			p.LineTo(s)
		}
	}
	p.Close()
	strokeFill(c.Ops, p.End(), width, col)
}

func strokeFill(ops *op.Ops, spec clip.PathSpec, width float32, col color.NRGBA) {
	st := clip.Stroke{Path: spec, Width: width}.Op().Push(ops)
	paint.ColorOp{Color: col}.Add(ops)
	paint.PaintOp{}.Add(ops)
	st.Pop()
}

// rect fills a screen rectangle.
func rect(ops *op.Ops, x0, y0, x1, y1 float32, col color.NRGBA) {
	var p clip.Path
	p.Begin(ops)
	p.MoveTo(f32.Pt(x0, y0))
	p.LineTo(f32.Pt(x1, y0))
	p.LineTo(f32.Pt(x1, y1))
	p.LineTo(f32.Pt(x0, y1))
	p.Close()
	st := clip.Outline{Path: p.End()}.Op().Push(ops)
	paint.ColorOp{Color: col}.Add(ops)
	paint.PaintOp{}.Add(ops)
	st.Pop()
}

// line strokes a screen segment.
func line(ops *op.Ops, a, b f32.Point, width float32, col color.NRGBA) {
	var p clip.Path
	p.Begin(ops)
	p.MoveTo(a)
	p.LineTo(b)
	strokeFill(ops, p.End(), width, col)
}

// circle fills a screen circle.
func circle(ops *op.Ops, c f32.Point, r float32, col color.NRGBA) {
	st := clip.Ellipse{Min: c.Sub(f32.Pt(r, r)).Round(), Max: c.Add(f32.Pt(r, r)).Round()}.Op(ops).Push(ops)
	paint.ColorOp{Color: col}.Add(ops)
	paint.PaintOp{}.Add(ops)
	st.Pop()
}

func withAlpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}

// isComponentish reports whether a layer is drawn in the component color.
func isComponentish(n *model.Node) bool {
	switch n.Type {
	case model.TypeComponent, model.TypeInstance, model.TypeComponentSet:
		return true
	}
	return false
}
