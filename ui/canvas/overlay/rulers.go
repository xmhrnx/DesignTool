package overlay

import (
	"fmt"
	"image/color"
	"math"

	"gioui.org/f32"
	"gioui.org/op/paint"

	"designtool/internal/geom"
)

// rulers draws horizontal and vertical rulers along the canvas edges.
func rulers(c *Context) {
	th := 20 * c.Px
	bg := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	fg := color.NRGBA{R: 0x8a, G: 0x8a, B: 0x94, A: 0xff}
	if c.Dark {
		bg = color.NRGBA{R: 0x23, G: 0x23, B: 0x28, A: 0xff}
	}
	w, h := float32(c.View.Size.X), float32(c.View.Size.Y)
	rect(c.Ops, 0, 0, w, th, bg)
	rect(c.Ops, 0, 0, th, h, bg)
	rect(c.Ops, 0, th-c.Px, w, th, withAlpha(fg, 0x60))
	rect(c.Ops, th-c.Px, 0, th, h, withAlpha(fg, 0x60))
	step := niceStep(80 / (c.View.Scale()))
	vis := c.View.Visible()
	size := 9 * c.Px
	for x := math.Floor(vis.X/step) * step; x <= vis.X+vis.W; x += step {
		s := c.toScreen(geom.Vec{X: x})
		rect(c.Ops, s.X, th-6*c.Px, s.X+c.Px, th, fg)
		c.Text.Label(c.Ops, fmt.Sprint(int(x)), f32.Pt(s.X+3*c.Px, 2*c.Px), size, paint.ColorOp{Color: fg}, 400)
	}
	for y := math.Floor(vis.Y/step) * step; y <= vis.Y+vis.H; y += step {
		s := c.toScreen(geom.Vec{Y: y})
		rect(c.Ops, th-6*c.Px, s.Y, th, s.Y+c.Px, fg)
	}
	// Mark the selection's extent on both rulers.
	var sel geom.Rect
	for _, n := range c.Editor.SelectedNodes() {
		sel = sel.Union(n.WorldBounds())
	}
	if sel != (geom.Rect{}) {
		a, b := c.toScreen(sel.Min()), c.toScreen(sel.Max())
		rect(c.Ops, a.X, 0, b.X, th-c.Px, withAlpha(accent, 0x30))
		rect(c.Ops, 0, a.Y, th-c.Px, b.Y, withAlpha(accent, 0x30))
	}
	rect(c.Ops, 0, 0, th, th, bg)
}

// niceStep rounds a ruler step to 1, 2 or 5 times a power of ten.
func niceStep(v float64) float64 {
	p := math.Pow(10, math.Floor(math.Log10(math.Max(v, 1e-9))))
	for _, m := range []float64{1, 2, 5, 10} {
		if m*p >= v {
			return m * p
		}
	}
	return 10 * p
}
