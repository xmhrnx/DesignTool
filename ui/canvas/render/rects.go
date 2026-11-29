package render

import (
	"image"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"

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

// pushRect pushes a clip of r (in the current coordinates).
func pushRect(ops *op.Ops, r geom.Rect) clip.Stack {
	t := op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(float32(r.W), float32(r.H))).
		Offset(f32.Pt(float32(r.X), float32(r.Y)))).Push(ops)
	st := clip.Rect{Max: image.Pt(1, 1)}.Push(ops)
	t.Pop()
	return st
}

// pushShape clips to n's outline, as a rectangle when it is one.
func pushShape(ops *op.Ops, n *model.Node, shape geom.Path) clip.Stack {
	if isRectShape(n) {
		return pushRect(ops, geom.Rect{W: n.W, H: n.H})
	}
	return clip.Outline{Path: pathSpec(ops, shape)}.Op().Push(ops)
}

// rectStrokeBands are the four sides of a rectangle's stroke, without
// overlaps, or nil when the stroke isn't a plain rectangle's.
func rectStrokeBands(n *model.Node, w float64) []geom.Rect {
	if !isRectShape(n) || len(n.Stroke.Dashes) > 0 || w <= 0 {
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
