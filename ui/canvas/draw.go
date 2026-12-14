package canvas

import (
	"time"

	"gioui.org/io/event"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/elements"

	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/ui/canvas/overlay"
	"designtool/ui/theme"
)

// Layout draws the canvas and handles its input.
func (c *Canvas) Layout(gtx giode.Context) giode.Dimensions {
	start := time.Now()
	size := gtx.Constraints.Max
	c.vp.Size = geom.Vec{X: float64(size.X), Y: float64(size.Y)}
	c.vp.PxPerDp = float64(gtx.Metric.PxPerDp)
	c.switchPage()
	if !c.placed && size.X > 0 {
		c.placed = true
		c.fitContent()
	}
	for _, fn := range c.pending {
		fn()
	}
	c.pending = nil
	elements.TrackPosition(&c.origin)
	area := clip.Rect{Max: size}.Push(gtx.Ops)
	defer area.Pop()
	c.handlePointer(gtx)

	page := c.ed.Page()
	bg := page.Background
	if theme.Dark() && bg == model.DefaultCanvas {
		bg = darkCanvas
	}
	paint.ColorOp{Color: toNRGBA(bg)}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	c.scene.Density = c.vp.PxPerDp
	drawn, again := c.scene.Draw(gtx.Ops, c.ed.Doc, page, c.vp.Transform(), c.vp.Visible(), c.text.editing)
	c.stats.Drawn = drawn
	if !again.IsZero() {
		gtx.Execute(op.InvalidateCmd{At: again})
	}
	overlay.Draw(&overlay.Context{
		Ops: gtx.Ops, Editor: c.ed, View: c.vp, Feedback: &c.feedback, Text: c.scene.Text,
		Scope: c.scope, Editing: c.text.editing, Dark: theme.Dark(), Px: gtx.Metric.PxPerDp,
		Rulers: c.rulers, Grids: c.grids,
		ShowComments: c.comments.Show, ActiveThread: c.comments.Active, Draft: c.draftPoint(),
		CommentAt: c.ed.CommentPosition, People: c.participants(),
	})
	c.drawMinimap(gtx)
	c.scheduleMarkExpiry(gtx)
	event.Op(gtx.Ops, c)
	c.cursor.Add(gtx.Ops)
	c.text.layout(gtx)
	c.stats.FrameTime = time.Since(start)
	return giode.Dimensions{Size: size}
}
