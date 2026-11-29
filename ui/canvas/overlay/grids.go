package overlay

import (
	"image/color"
	"math"

	"gioui.org/f32"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// pixelGrid draws one line per document unit once zoomed in far enough.
func pixelGrid(c *Context) {
	if c.View.Zoom < 8 {
		return
	}
	vis := c.View.Visible()
	col := color.NRGBA{A: 0x14}
	if c.Dark {
		col = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x14}
	}
	h := float32(c.View.Size.Y)
	w := float32(c.View.Size.X)
	for x := math.Floor(vis.X); x <= vis.X+vis.W; x++ {
		s := c.toScreen(geom.Vec{X: x})
		rect(c.Ops, s.X, 0, s.X+1, h, col)
	}
	for y := math.Floor(vis.Y); y <= vis.Y+vis.H; y++ {
		s := c.toScreen(geom.Vec{Y: y})
		rect(c.Ops, 0, s.Y, w, s.Y+1, col)
	}
}

// layoutGrids draws the column, row and square grids of frames.
func layoutGrids(c *Context) {
	vis := c.View.Visible()
	for _, n := range c.Editor.Page().Children {
		if n.Hidden || !n.WorldBounds().Intersects(vis) {
			continue
		}
		model.Walk(n, func(f *model.Node) bool {
			for _, g := range f.LayoutGrids {
				if !g.Hidden {
					drawGrid(c, f, g)
				}
			}
			return f.Type.IsContainer() && f.Type != model.TypeInstance
		})
	}
}

func drawGrid(c *Context, f *model.Node, g model.LayoutGrid) {
	b := f.WorldBounds()
	col := g.Color
	if col.A == 0 {
		col = model.MustColor("#ff00001a")
	}
	r, gg, bb, a := col.Bytes()
	nc := color.NRGBA{R: r, G: gg, B: bb, A: a}
	switch g.Kind {
	case model.GridSquare:
		size := math.Max(g.Size, 2)
		for x := b.X; x <= b.X+b.W; x += size {
			line(c.Ops, c.toScreen(geom.Vec{X: x, Y: b.Y}), c.toScreen(geom.Vec{X: x, Y: b.Y + b.H}), 1, nc)
		}
		for y := b.Y; y <= b.Y+b.H; y += size {
			line(c.Ops, c.toScreen(geom.Vec{X: b.X, Y: y}), c.toScreen(geom.Vec{X: b.X + b.W, Y: y}), 1, nc)
		}
	case model.GridColumns, model.GridRows:
		count := max(g.Count, 1)
		total := b.W
		if g.Kind == model.GridRows {
			total = b.H
		}
		track := (total - 2*g.Margin - float64(count-1)*g.Gutter) / float64(count)
		for i := 0; i < count; i++ {
			start := g.Margin + float64(i)*(track+g.Gutter)
			var a, z f32.Point
			if g.Kind == model.GridColumns {
				a, z = c.toScreen(geom.Vec{X: b.X + start, Y: b.Y}), c.toScreen(geom.Vec{X: b.X + start + track, Y: b.Y + b.H})
			} else {
				a, z = c.toScreen(geom.Vec{X: b.X, Y: b.Y + start}), c.toScreen(geom.Vec{X: b.X + b.W, Y: b.Y + start + track})
			}
			rect(c.Ops, a.X, a.Y, z.X, z.Y, nc)
		}
	}
}
