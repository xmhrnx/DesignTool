package canvas

import (
	"math"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"

	"github.com/xmhrnx/giode/v2"

	"designtool/internal/geom"
	"designtool/internal/hittest"
	"designtool/ui/canvas/tools"
)

// handlePointer routes this frame's pointer events.
func (c *Canvas) handlePointer(gtx giode.Context) {
	const big = 1 << 20
	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target:  c,
			Kinds:   pointer.Press | pointer.Drag | pointer.Release | pointer.Move | pointer.Scroll | pointer.Cancel | pointer.Leave,
			ScrollX: pointer.ScrollRange{Min: -big, Max: big},
			ScrollY: pointer.ScrollRange{Min: -big, Max: big},
		})
		if !ok {
			return
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		c.pointer(gtx, e)
	}
}

func (c *Canvas) pointer(gtx giode.Context, e pointer.Event) {
	s := geom.Vec{X: float64(e.Position.X), Y: float64(e.Position.Y)}
	p := tools.Pointer{
		Screen: s, Doc: c.vp.ToDoc(s),
		Shift: e.Modifiers.Contain(key.ModShift), Alt: e.Modifiers.Contain(key.ModAlt),
		Mod: e.Modifiers.Contain(key.ModShortcut),
	}
	switch e.Kind {
	case pointer.Scroll:
		c.scroll(e, s)
	case pointer.Press:
		gtx.Execute(key.FocusCmd{Tag: nil})
		if c.text.editing != nil {
			c.text.finish()
		}
		if e.Buttons.Contain(pointer.ButtonTertiary) || (c.space && e.Buttons.Contain(pointer.ButtonPrimary)) {
			c.pan = panState{active: true, last: s}
			c.cursor = pointer.CursorGrabbing
			return
		}
		if e.Buttons.Contain(pointer.ButtonSecondary) {
			c.contextMenu(p, e.Position)
			return
		}
		if !e.Buttons.Contain(pointer.ButtonPrimary) {
			return
		}
		p.Clicks = c.countClick(s)
		if c.miniPress(s) || c.startGuide(s) {
			return
		}
		if id := c.pinAt(s); id != "" {
			c.OpenThread(id)
			if c.comments.OnOpen != nil {
				c.comments.OnOpen()
			}
			return
		}
		c.tool.Press(p)
	case pointer.Drag:
		if c.guide.active {
			c.moveGuide(s, nil)
			return
		}
		if c.mini.dragging {
			c.miniMove(s)
			return
		}
		if c.pan.active {
			c.vp.Pan = c.vp.Pan.Add(s.Sub(c.pan.last))
			c.pan.last = s
			return
		}
		c.tool.Drag(p)
	case pointer.Release:
		if c.guide.active {
			c.endGuide(s)
			return
		}
		if c.mini.dragging {
			c.mini.dragging = false
			return
		}
		if c.pan.active {
			c.pan.active = false
			return
		}
		c.tool.Release(p)
	case pointer.Cancel:
		c.pan.active = false
		c.tool.Cancel()
	case pointer.Move:
		c.tool.Move(p)
		if c.onPointer != nil {
			at := p.Doc
			c.onPointer(&at)
		}
	case pointer.Leave:
		c.feedback.Hover = nil
		if c.onPointer != nil {
			c.onPointer(nil)
		}
	}
	c.updateCursor(p)
}

func (c *Canvas) updateCursor(p tools.Pointer) {
	switch {
	case c.pan.active:
		c.cursor = pointer.CursorGrabbing
	case c.space:
		c.cursor = pointer.CursorGrab
	case c.guide.active:
		c.cursor, _ = c.guideCursor(p.Screen)
	case c.pinAt(p.Screen) != "":
		c.cursor = pointer.CursorPointer
	default:
		c.cursor = c.tool.Cursor(p)
		if cur, ok := c.guideCursor(p.Screen); ok && c.kind == tools.Select {
			c.cursor = cur
		}
	}
}

// scroll pans with the wheel or trackpad, and zooms with the modifier
// held (pinch gestures arrive that way too).
func (c *Canvas) scroll(e pointer.Event, at geom.Vec) {
	dx, dy := float64(e.Scroll.X), float64(e.Scroll.Y)
	if e.Modifiers.Contain(key.ModShortcut) || e.Modifiers.Contain(key.ModCtrl) {
		c.vp.ZoomAt(c.vp.Zoom*math.Exp(-dy*0.0025), at)
		return
	}
	if e.Modifiers.Contain(key.ModShift) && dx == 0 {
		dx, dy = dy, 0
	}
	c.vp.Pan = c.vp.Pan.Sub(geom.Vec{X: dx, Y: dy})
}

// countClick returns 1, 2, 3... for presses in quick succession.
func (c *Canvas) countClick(s geom.Vec) int {
	now := time.Now()
	if now.Sub(c.click.at) < 400*time.Millisecond && s.Dist(c.click.pos) < 5 {
		c.click.count++
	} else {
		c.click.count = 1
	}
	c.click.at, c.click.pos = now, s
	return c.click.count
}

// contextMenu selects what was right-clicked (keeping a selection that
// contains it) and asks the app to open its menu.
func (c *Canvas) contextMenu(p tools.Pointer, at f32.Point) {
	hit := hittest.At(c.ed.Page(), p.Doc, hittest.Options{Scope: c.scope, Tolerance: 3 / c.vp.Scale()})
	switch {
	case hit == nil:
		c.ed.Select()
	case !c.ed.IsSelected(hit.ID):
		c.ed.Select(hit.ID)
	}
	if c.onMenu != nil {
		c.onMenu(layout.FPt(c.origin).Add(at))
	}
}
