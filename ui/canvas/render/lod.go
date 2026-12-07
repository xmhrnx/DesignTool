package render

import (
	"gioui.org/op/paint"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// Level of detail. A page can hold tens of thousands of vectors; Gio
// tessellates every path it's given, on or off screen, and again when
// the zoom changes. So a recording leaves out layers outside the area
// it's for and layers too small to see, and draws vectors with only
// the detail the zoom shows.

// Zoomed out, details are too small to make out, so the cutoffs below
// grow from their values at full detail (zoom 50% and up) to the
// coarse ones (10% and down): a page of many screens then draws their
// backgrounds, cards and headings, not every line of small text.
const (
	minPixels         = 0.5 // smallest layer drawn at full detail, in screen pixels
	minPixelsCoarse   = 6
	speckPixels       = 6 // below this a layer is drawn as a box of its color
	speckPixelsCoarse = 16
	fullDetailZoom    = 0.5
	coarseZoom        = 0.1
)

// coarseness is how far zoom is into the coarse range, from 0 to 1.
func coarseness(zoom float64) float64 {
	return min(max((fullDetailZoom-zoom)/(fullDetailZoom-coarseZoom), 0), 1)
}

// cutoffs are the skip and box sizes, in screen pixels, at zoom.
func cutoffs(zoom float64) (skip, box float64) {
	c := coarseness(zoom)
	return minPixels + c*(minPixelsCoarse-minPixels), speckPixels + c*(speckPixelsCoarse-speckPixels)
}

// pathTolerance is how far, in screen pixels, a simplified vector may
// stray from its curves.
const pathTolerance = 0.35

// unseen reports whether n (with page transform world) and everything
// inside it can be left out: outside the recorded region, or smaller
// than a pixel. Frames that don't clip are looked into, since their
// children may stick out.
func (pt *painter) unseen(n *model.Node, world geom.Affine) bool {
	contained := len(n.Children) == 0 || n.ClipContent || n.Type == model.TypeGroup
	if !contained {
		return false
	}
	box := world.BoundsOf(geom.Rect{W: n.W, H: n.H})
	if pt.scale > 0 && max(box.W, box.H)*pt.scale < pt.skipPx && len(n.Effects) == 0 {
		return true
	}
	if pt.region.W <= 0 {
		return false
	}
	grow := n.Stroke.Weight
	for _, e := range n.Effects {
		grow = max(grow, e.Radius+e.Spread+abs(e.OffsetX)+abs(e.OffsetY))
	}
	return !box.Inset(grow).Intersects(pt.region)
}

// outline is n's shape, simplified to what the recording's zoom shows.
// Vectors come from the scene's cache.
func (pt *painter) outline(n *model.Node, d float64) geom.Path {
	if n.Type != model.TypeVector || d != 0 || pt.paths == nil {
		return Outline(n, d)
	}
	tol := 0.0
	if pt.scale > 0 && pt.scale < 1 {
		tol = pathTolerance / pt.scale
	}
	return pt.paths.get(n, tol)
}

// speck draws n as a box of its main color when it's tiny on screen
// (no outline, curve or glyph shows at that size, and a box is drawn
// without a coverage pass),
// and reports whether it did. Text becomes a faint bar.
func (pt *painter) speck(n *model.Node, world geom.Affine) bool {
	if pt.scale <= 0 || len(n.Children) > 0 {
		return false
	}
	box := world.BoundsOf(geom.Rect{W: n.W, H: n.H})
	if max(box.W, box.H)*pt.scale >= pt.boxPx {
		return false
	}
	c, ok := mainColor(n)
	if !ok {
		return true
	}
	r := geom.Rect{W: n.W, H: n.H}
	if n.Type == model.TypeText && n.Text != nil {
		// A line of text reads as a bar half the font's height.
		h := n.Text.Style.EffectiveSize() * 0.5
		r = geom.Rect{Y: (n.H - h) / 2, W: n.W, H: h}
		c = c.WithAlpha(0.45)
	}
	st := pt.pushRect(r)
	paint.ColorOp{Color: nrgba(c, 1)}.Add(pt.ops)
	paint.PaintOp{}.Add(pt.ops)
	st.Pop()
	return true
}

// mainColor is the color a layer mostly shows: its first visible fill,
// else its first stroke, lighter since a stroke covers less.
func mainColor(n *model.Node) (model.Color, bool) {
	pick := func(ps []model.Paint, a float64) (model.Color, bool) {
		for _, p := range ps {
			if !p.Visible() {
				continue
			}
			c := p.Color
			switch {
			case p.Type == model.PaintImage:
				c = model.MustColor("#c8c8cc")
			case p.Type != model.PaintSolid && len(p.Stops) > 0:
				c = p.Stops[len(p.Stops)/2].Color
			}
			return c.WithAlpha(p.EffectiveOpacity() * a), true
		}
		return model.Color{}, false
	}
	if c, ok := pick(n.Fills, 1); ok && !IsOpenPath(n) {
		return c, true
	}
	return pick(n.Strokes, 0.5)
}
