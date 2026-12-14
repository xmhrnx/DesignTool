package present

import (
	"image"
	"math"
	"time"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/xmhrnx/giode/v2"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// frameBox is where the current frame sits on screen.
type frameBox struct {
	origin geom.Vec // screen position of the frame's top left
	scale  float64  // screen pixels per document unit
	size   geom.Vec // the stage size
}

// margin around the frame, in dp.
const margin = 32

// layoutStage draws the frame (and overlay, and transition) fitted to
// the stage and handles the pointer.
func (p *Player) layoutStage(gtx giode.Context) giode.Dimensions {
	size := gtx.Constraints.Max
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	p.handle(gtx)
	p.fire(gtx)
	cur := p.frame(p.current)
	if cur == nil {
		return giode.Dimensions{Size: size}
	}
	p.viewport = fit(cur, size, float64(gtx.Metric.PxPerDp))
	t := 1.0
	if a := p.anim; a != nil {
		t = math.Min(1, float64(time.Since(a.start))/float64(a.duration))
		if t >= 1 {
			p.anim = nil
		} else {
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	if a := p.anim; a != nil {
		if from := p.frame(a.from); from != nil {
			p.drawTransition(gtx, from, cur, a.kind, ease(t), size)
		}
	} else {
		p.draw(gtx, cur, p.viewport, 1, 0)
	}
	if ov := p.frame(p.overlay); ov != nil {
		paint.FillShape(gtx.Ops, scrim, clip.Rect{Max: size}.Op())
		box := fit(ov, size, float64(gtx.Metric.PxPerDp))
		box.scale = p.viewport.scale
		w, h := ov.W*box.scale, ov.H*box.scale
		box.origin = geom.Vec{X: (float64(size.X) - w) / 2, Y: (float64(size.Y) - h) / 2}
		p.draw(gtx, ov, box, 1, 0)
	}
	event.Op(gtx.Ops, p)
	pointer.CursorPointer.Add(gtx.Ops)
	return giode.Dimensions{Size: size}
}

// fit centers a frame in the stage at the largest scale up to 1:1.
func fit(n *model.Node, size image.Point, pxPerDp float64) frameBox {
	availW := float64(size.X) - 2*margin*pxPerDp
	availH := float64(size.Y) - 2*margin*pxPerDp
	s := math.Min(pxPerDp, math.Min(availW/math.Max(n.W, 1), availH/math.Max(n.H, 1)))
	s = math.Max(s, 0.05)
	return frameBox{
		origin: geom.Vec{X: (float64(size.X) - n.W*s) / 2, Y: (float64(size.Y) - n.H*s) / 2},
		scale:  s, size: geom.Vec{X: float64(size.X), Y: float64(size.Y)},
	}
}

// draw paints a frame at a box, faded and shifted horizontally.
func (p *Player) draw(gtx giode.Context, n *model.Node, box frameBox, opacity float32, dx float64) {
	b := n.WorldBounds()
	view := geom.Translate(box.origin.X+dx, box.origin.Y).Mul(geom.Scale(box.scale, box.scale)).Mul(geom.Translate(-b.X, -b.Y))
	area := clip.Rect{Min: image.Pt(int(box.origin.X+dx), int(box.origin.Y)),
		Max: image.Pt(int(box.origin.X+dx+n.W*box.scale+0.5), int(box.origin.Y+n.H*box.scale+0.5))}.Push(gtx.Ops)
	defer area.Pop()
	if opacity < 1 {
		defer paint.PushOpacity(gtx.Ops, opacity).Pop()
	}
	p.scene.DrawNode(gtx.Ops, p.s.Editor.Doc, n, view)
}

// toFrame maps a stage point into page coordinates of the shown frame.
func (p *Player) toFrame(n *model.Node, box frameBox, s geom.Vec) geom.Vec {
	b := n.WorldBounds()
	return geom.Vec{X: b.X + (s.X-box.origin.X)/box.scale, Y: b.Y + (s.Y-box.origin.Y)/box.scale}
}
