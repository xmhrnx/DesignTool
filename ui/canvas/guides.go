package canvas

import (
	"math"

	"gioui.org/io/pointer"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// guideDrag is a ruler guide being dragged out or moved.
type guideDrag struct {
	active bool
	index  int
}

// rulerSize is the rulers' thickness in dp.
const rulerSize = 20

// guideGrab is how close (screen pixels) a press must be to a guide to
// move it.
const guideGrab = 4

// guideAt returns the index of the guide under screen point s.
func (c *Canvas) guideAt(s geom.Vec) int {
	for i, g := range c.ed.Page().Guides {
		at := c.vp.ToScreen(geom.Vec{X: g.At, Y: g.At})
		d := math.Abs(s.Y - at.Y)
		if g.Vertical {
			d = math.Abs(s.X - at.X)
		}
		if d <= guideGrab {
			return i
		}
	}
	return -1
}

// inRuler reports which ruler s is on: the top (horizontal guides) or
// the left (vertical guides).
func (c *Canvas) inRuler(s geom.Vec) (top, left bool) {
	if !c.rulers {
		return false, false
	}
	th := rulerSize * c.vp.PxPerDp
	return s.Y < th && s.X >= th, s.X < th && s.Y >= th
}

// startGuide begins dragging a new guide out of a ruler, or an existing
// guide. It reports whether the press was taken.
func (c *Canvas) startGuide(s geom.Vec) bool {
	top, left := c.inRuler(s)
	i := c.guideAt(s)
	if !top && !left && i < 0 {
		return false
	}
	guides := append([]model.Guide(nil), c.ed.Page().Guides...)
	c.ed.Begin("Guide")
	if i < 0 {
		guides = append(guides, model.Guide{Vertical: left})
		i = len(guides) - 1
	}
	c.guide = guideDrag{active: true, index: i}
	c.moveGuide(s, guides)
	return true
}

// moveGuide puts the dragged guide under the pointer.
func (c *Canvas) moveGuide(s geom.Vec, guides []model.Guide) {
	if guides == nil {
		guides = append([]model.Guide(nil), c.ed.Page().Guides...)
	}
	if c.guide.index >= len(guides) {
		return
	}
	g := &guides[c.guide.index]
	d := c.vp.ToDoc(s)
	g.At = math.Round(d.Y)
	if g.Vertical {
		g.At = math.Round(d.X)
	}
	c.ed.GuidesInProgress(guides)
}

// endGuide drops the guide, removing it when released over its ruler.
func (c *Canvas) endGuide(s geom.Vec) {
	guides := append([]model.Guide(nil), c.ed.Page().Guides...)
	if c.guide.index < len(guides) {
		top, left := c.inRuler(s)
		g := guides[c.guide.index]
		th := rulerSize * c.vp.PxPerDp
		if (g.Vertical && (left || s.X < th)) || (!g.Vertical && (top || s.Y < th)) {
			guides = append(guides[:c.guide.index], guides[c.guide.index+1:]...)
			c.ed.GuidesInProgress(guides)
		}
	}
	c.guide = guideDrag{}
	c.ed.Commit()
}

// guideCursor is the cursor over a guide or a ruler.
func (c *Canvas) guideCursor(s geom.Vec) (pointer.Cursor, bool) {
	top, left := c.inRuler(s)
	if i := c.guideAt(s); i >= 0 {
		if c.ed.Page().Guides[i].Vertical {
			return pointer.CursorColResize, true
		}
		return pointer.CursorRowResize, true
	}
	switch {
	case top:
		return pointer.CursorRowResize, true
	case left:
		return pointer.CursorColResize, true
	}
	return pointer.CursorDefault, false
}
