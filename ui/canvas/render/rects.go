package render

import (
	"designtool/internal/geom"
	"designtool/internal/model"
)

// Gio redraws the coverage of every clip path on every frame, into
// atlas textures as large as the path on screen. A rectangle clip under
// an axis-aligned transform needs neither, so plain rectangles, frame
// clips and their straight strokes are drawn as rectangle clips.

// isRectShape reports whether n's outline is its plain box.
func isRectShape(n *model.Node) bool {
	switch n.Type {
	case model.TypeRectangle, model.TypeFrame, model.TypeComponent, model.TypeInstance,
		model.TypeSection, model.TypeComponentSet:
	default:
		return false
	}
	return n.Radii() == [4]float64{}
}

// rectStrokeBands are the four sides of a rectangle's stroke, without
// overlaps, or nil when the stroke isn't a plain rectangle's.
func rectStrokeBands(n *model.Node, w, scale float64) []geom.Rect {
	square := isRectShape(n) || (scale > 0 && boxLike(n) && maxRadius(n)*scale < 1)
	if !square || len(n.Stroke.Dashes) > 0 || w <= 0 {
		return nil
	}
	o := geom.Rect{W: n.W, H: n.H}
	switch n.Stroke.Align {
	case model.StrokeCenter:
		o = o.Inset(w / 2)
	case model.StrokeOutside:
		o = o.Inset(w)
	}
	if o.W < 2*w || o.H < 2*w {
		return []geom.Rect{o}
	}
	return []geom.Rect{
		{X: o.X, Y: o.Y, W: o.W, H: w},
		{X: o.X, Y: o.Y + o.H - w, W: o.W, H: w},
		{X: o.X, Y: o.Y + w, W: w, H: o.H - 2*w},
		{X: o.X + o.W - w, Y: o.Y + w, W: w, H: o.H - 2*w},
	}
}

// boxLike reports whether n's outline is its box with rounded corners.
func boxLike(n *model.Node) bool {
	switch n.Type {
	case model.TypeRectangle, model.TypeFrame, model.TypeComponent, model.TypeInstance,
		model.TypeSection, model.TypeComponentSet:
		return true
	}
	return false
}

// maxRadius is n's largest corner radius.
func maxRadius(n *model.Node) float64 {
	r := n.Radii()
	return max(r[0], r[1], r[2], r[3])
}
