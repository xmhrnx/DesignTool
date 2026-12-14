package canvas

import (
	"image/color"
	"math"

	"gioui.org/f32"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/xmhrnx/giode/v2"

	"designtool/internal/geom"
	"designtool/ui/theme"
)

// Minimap size and margin, in dp.
const (
	miniW      = 200
	miniH      = 130
	miniMargin = 12
)

// minimap is the overview in the canvas corner.
type minimap struct {
	show     bool
	dragging bool
	box      geom.Rect // screen pixels
	world    geom.Rect // document area it shows
	scale    float64   // screen pixels per document unit
}

// ToggleMinimap shows or hides the minimap.
func (c *Canvas) ToggleMinimap() { c.mini.show = !c.mini.show }

// Minimap reports whether the minimap shows.
func (c *Canvas) Minimap() bool { return c.mini.show }

// placeMinimap works out the minimap's box and what it covers.
func (c *Canvas) placeMinimap() {
	m := &c.mini
	px := c.vp.PxPerDp
	w, h := miniW*px, miniH*px
	m.box = geom.Rect{X: c.vp.Size.X - w - miniMargin*px, Y: c.vp.Size.Y - h - miniMargin*px, W: w, H: h}
	var world geom.Rect
	for _, n := range c.ed.Page().Children {
		if !n.Hidden {
			world = world.Union(n.WorldBounds())
		}
	}
	world = world.Union(c.vp.Visible())
	world = world.Inset(math.Max(world.W, world.H) * 0.05)
	m.world = world
	m.scale = math.Min(w/math.Max(world.W, 1), h/math.Max(world.H, 1))
}

// miniToDoc maps a screen point in the minimap to the document.
func (c *Canvas) miniToDoc(s geom.Vec) geom.Vec {
	m := c.mini
	ox := m.box.X + (m.box.W-m.world.W*m.scale)/2
	oy := m.box.Y + (m.box.H-m.world.H*m.scale)/2
	return geom.Vec{X: m.world.X + (s.X-ox)/m.scale, Y: m.world.Y + (s.Y-oy)/m.scale}
}

// miniPress pans to a point picked on the minimap.
func (c *Canvas) miniPress(s geom.Vec) bool {
	if !c.mini.show || !c.mini.box.Contains(s) {
		return false
	}
	c.mini.dragging = true
	c.miniMove(s)
	return true
}

func (c *Canvas) miniMove(s geom.Vec) {
	d := c.miniToDoc(s)
	c.vp.Pan = c.center().Sub(d.Mul(c.vp.Scale()))
}

// drawMinimap paints the overview: the page's frames and the visible
// area.
func (c *Canvas) drawMinimap(gtx giode.Context) {
	if !c.mini.show {
		return
	}
	c.placeMinimap()
	m := c.mini
	bg, ink, frame := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xf0}, color.NRGBA{R: 0xd0, G: 0xd0, B: 0xd8, A: 0xff}, color.NRGBA{R: 0xe4, G: 0xe4, B: 0xea, A: 0xff}
	if theme.Dark() {
		bg, ink, frame = color.NRGBA{R: 0x26, G: 0x26, B: 0x2c, A: 0xf0}, color.NRGBA{R: 0x55, G: 0x55, B: 0x60, A: 0xff}, color.NRGBA{R: 0x3a, G: 0x3a, B: 0x42, A: 0xff}
	}
	rr := func(r geom.Rect, radius float32, col color.NRGBA) {
		st := clip.UniformRRect(rectPx(r), int(radius)).Push(gtx.Ops)
		paint.ColorOp{Color: col}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		st.Pop()
	}
	rr(m.box.Inset(1), 8*gtx.Metric.PxPerDp, ink)
	rr(m.box, 8*gtx.Metric.PxPerDp, bg)
	clipBox := clip.UniformRRect(rectPx(m.box), int(8*gtx.Metric.PxPerDp)).Push(gtx.Ops)
	toMini := func(r geom.Rect) geom.Rect {
		a := c.miniPoint(r.Min())
		return geom.Rect{X: a.X, Y: a.Y, W: math.Max(r.W*m.scale, 1), H: math.Max(r.H*m.scale, 1)}
	}
	for _, n := range c.ed.Page().Children {
		if !n.Hidden {
			rr(toMini(n.WorldBounds()), 1, frame)
		}
	}
	v := toMini(c.vp.Visible())
	accent := color.NRGBA{R: 0x55, G: 0x46, B: 0xff, A: 0xff}
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(float32(v.X), float32(v.Y)))
	p.LineTo(f32.Pt(float32(v.X+v.W), float32(v.Y)))
	p.LineTo(f32.Pt(float32(v.X+v.W), float32(v.Y+v.H)))
	p.LineTo(f32.Pt(float32(v.X), float32(v.Y+v.H)))
	p.Close()
	st := clip.Stroke{Path: p.End(), Width: 1.5 * gtx.Metric.PxPerDp}.Op().Push(gtx.Ops)
	paint.ColorOp{Color: accent}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	st.Pop()
	clipBox.Pop()
}

// miniPoint maps a document point into the minimap.
func (c *Canvas) miniPoint(d geom.Vec) geom.Vec {
	m := c.mini
	ox := m.box.X + (m.box.W-m.world.W*m.scale)/2
	oy := m.box.Y + (m.box.H-m.world.H*m.scale)/2
	return geom.Vec{X: ox + (d.X-m.world.X)*m.scale, Y: oy + (d.Y-m.world.Y)*m.scale}
}
