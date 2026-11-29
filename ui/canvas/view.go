package canvas

import (
	"designtool/internal/geom"
	"designtool/ui/canvas/render"
	"designtool/ui/canvas/viewport"
)

// Zoom returns the zoom level (1 is 100%).
func (c *Canvas) Zoom() float64 { return c.vp.Zoom }

// SetZoom zooms around the canvas center.
func (c *Canvas) SetZoom(z float64) { c.later(func() { c.vp.ZoomAt(z, c.center()) }) }

// ZoomIn steps the zoom up.
func (c *Canvas) ZoomIn() { c.later(func() { c.vp.ZoomAt(viewport.StepIn(c.vp.Zoom), c.center()) }) }

// ZoomOut steps the zoom down.
func (c *Canvas) ZoomOut() { c.later(func() { c.vp.ZoomAt(viewport.StepOut(c.vp.Zoom), c.center()) }) }

// ZoomToFit frames everything on the page.
func (c *Canvas) ZoomToFit() { c.later(c.fitContent) }

// ZoomToSelection frames the selected layers.
func (c *Canvas) ZoomToSelection() { c.ZoomToNodes(c.ed.Selection()) }

// ZoomToNodes frames the given layers.
func (c *Canvas) ZoomToNodes(ids []string) {
	c.later(func() {
		var b geom.Rect
		for _, id := range ids {
			if n := c.ed.Node(id); n != nil {
				b = b.Union(n.WorldBounds())
			}
		}
		if b != (geom.Rect{}) {
			c.vp.Fit(b, 64*c.vp.PxPerDp, 8)
		}
	})
}

// fitContent frames the page's layers, or shows the origin at 100%.
func (c *Canvas) fitContent() {
	var b geom.Rect
	for _, n := range c.ed.Page().Children {
		if !n.Hidden {
			b = b.Union(n.WorldBounds())
		}
	}
	if b == (geom.Rect{}) {
		c.vp.Zoom = 1
		c.vp.Pan = c.center().Sub(geom.Vec{X: 200, Y: 150}.Mul(c.vp.PxPerDp))
		return
	}
	c.vp.Fit(b, 72*c.vp.PxPerDp, 1)
}

// later runs fn at the start of the next layout, when the canvas size
// is known; calls from tools and agents can arrive before the first.
func (c *Canvas) later(fn func()) { c.pending = append(c.pending, fn) }

// DocCenter is the document point at the middle of the canvas, where
// inserted content goes.
func (c *Canvas) DocCenter() geom.Vec { return c.vp.ToDoc(c.center()) }

// ToggleOutline switches outline mode.
func (c *Canvas) ToggleOutline() { c.scene.Outline = !c.scene.Outline }

// Outline reports whether outline mode is on.
func (c *Canvas) Outline() bool { return c.scene.Outline }

// Scene is the renderer, shared with the prototype player.
func (c *Canvas) Scene() *render.Scene { return c.scene }
