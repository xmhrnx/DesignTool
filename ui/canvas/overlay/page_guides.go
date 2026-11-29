package overlay

import (
	"image/color"

	"gioui.org/f32"

	"designtool/internal/geom"
)

// guideColor is the color of ruler guides.
var guideColor = color.NRGBA{R: 0xe5, G: 0x3e, B: 0xb4, A: 0xff}

// pageGuides draws the page's ruler guides across the canvas.
func pageGuides(c *Context) {
	w, h := float32(c.View.Size.X), float32(c.View.Size.Y)
	for _, g := range c.Editor.Page().Guides {
		if g.Vertical {
			x := c.toScreen(geom.Vec{X: g.At}).X
			line(c.Ops, f32.Pt(x, 0), f32.Pt(x, h), c.Px, guideColor)
		} else {
			y := c.toScreen(geom.Vec{Y: g.At}).Y
			line(c.Ops, f32.Pt(0, y), f32.Pt(w, y), c.Px, guideColor)
		}
	}
}
