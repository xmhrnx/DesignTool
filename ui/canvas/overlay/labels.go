package overlay

import (
	"image/color"

	"gioui.org/f32"
	"gioui.org/op/paint"

	"designtool/internal/model"
)

// frameLabels names top-level frames, sections and components above
// their top left corner.
func frameLabels(c *Context) {
	page := c.Editor.Page()
	vis := c.View.Visible()
	muted := color.NRGBA{R: 0x77, G: 0x77, B: 0x82, A: 0xff}
	if c.Dark {
		muted = color.NRGBA{R: 0xa0, G: 0xa0, B: 0xaa, A: 0xff}
	}
	size := 11 * c.Px
	for _, n := range page.Children {
		if n.Hidden || !labelled(n) {
			continue
		}
		b := n.WorldBounds()
		if !b.Intersects(vis) {
			continue
		}
		col := muted
		switch {
		case isComponentish(n):
			col = compColor
		case c.Editor.IsSelected(n.ID):
			col = accent
		}
		p := c.toScreen(b.Min())
		width := float32(b.W * c.View.Scale())
		if width < 24*c.Px {
			continue
		}
		name := ellipsize(n.Name, width, size)
		c.Text.Label(c.Ops, name, f32.Pt(p.X, p.Y-size-6*c.Px), size, paint.ColorOp{Color: col}, 500)
	}
}

func labelled(n *model.Node) bool {
	if n.IsSticky() {
		return false
	}
	switch n.Type {
	case model.TypeFrame, model.TypeSection, model.TypeComponent, model.TypeComponentSet, model.TypeInstance:
		return true
	}
	return false
}

// ellipsize shortens s to fit width at size.
func ellipsize(s string, width, size float32) string {
	r := []rune(s)
	max := int(width / (size * 0.58))
	if len(r) <= max || max < 2 {
		return s
	}
	return string(r[:max-1]) + "…"
}
