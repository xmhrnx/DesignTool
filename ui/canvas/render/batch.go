package render

import (
	"image/color"

	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// Imported designs often hold text as outlines: thousands of small
// vectors of one color. Gio fills each path in a pass of its own and
// gives it a place in a texture atlas, so consecutive vectors of one
// solid color are merged into one path, in device pixels. Shapes that
// overlap aren't merged, so their winding can't cut holes in each other.

// batch is the merged path waiting to be filled.
type batch struct {
	color  color.NRGBA
	path   geom.Path
	boxes  []geom.Rect
	blocks []geom.Rect
}

// maxBatch caps how many shapes one path holds.
const maxBatch = 512

// batched adds n to the pending batch when it's a plain solid shape,
// and reports whether it did.
func (pt *painter) batched(n *model.Node) bool {
	c, ok := plainFill(n)
	if !ok {
		return false
	}
	shape := pt.outline(n, 0)
	if len(shape) == 0 {
		return true
	}
	m := pt.cur()
	box := m.BoundsOf(geom.Rect{W: n.W, H: n.H})
	b := &pt.batch
	if len(b.boxes) > 0 && (b.color != c || len(b.boxes) >= maxBatch || b.overlaps(box)) {
		pt.flush()
	}
	b.color = c
	b.path = shape.AppendTransform(b.path, m)
	b.blocks = addBounds(b.blocks, len(b.boxes), box)
	b.boxes = append(b.boxes, box)
	return true
}

// flush fills the pending batch.
func (pt *painter) flush() {
	b := &pt.batch
	if len(b.boxes) == 0 {
		return
	}
	st := clip.Outline{Path: pathSpec(pt.ops, b.path)}.Op().Push(pt.ops)
	paint.ColorOp{Color: b.color}.Add(pt.ops)
	paint.PaintOp{}.Add(pt.ops)
	st.Pop()
	b.path, b.boxes, b.blocks = b.path[:0], b.boxes[:0], b.blocks[:0]
}

// plainFill is the color of a leaf shape drawn with one solid fill and
// nothing else, which a merged path can stand in for.
func plainFill(n *model.Node) (color.NRGBA, bool) {
	switch n.Type {
	case model.TypeVector, model.TypeEllipse, model.TypePolygon, model.TypeStar:
	default:
		return color.NRGBA{}, false
	}
	if len(n.Children) > 0 || len(n.Effects) > 0 || n.EffectiveOpacity() < 1 || IsOpenPath(n) || n.EvenOdd ||
		(n.BlendMode != "" && n.BlendMode != model.BlendNormal) || len(n.Bindings) > 0 {
		return color.NRGBA{}, false
	}
	for _, s := range n.Strokes {
		if s.Visible() {
			return color.NRGBA{}, false
		}
	}
	var fill *model.Paint
	for i := range n.Fills {
		if n.Fills[i].Visible() {
			if fill != nil {
				return color.NRGBA{}, false
			}
			fill = &n.Fills[i]
		}
	}
	if fill == nil || fill.Type != model.PaintSolid {
		return color.NRGBA{}, false
	}
	return nrgba(fill.Color, fill.EffectiveOpacity()), true
}

func (b *batch) overlaps(r geom.Rect) bool {
	for i, block := range b.blocks {
		if !block.Intersects(r) {
			continue
		}
		start := i * blockSize
		for _, box := range b.boxes[start:min(start+blockSize, len(b.boxes))] {
			if r.Intersects(box) {
				return true
			}
		}
	}
	return false
}

// drawsItself reports whether drawing n paints or clips anything of its
// own, as opposed to a plain group or frame that only holds layers;
// those leave a pending batch open across them.
func drawsItself(n *model.Node) bool {
	if len(n.Children) == 0 || n.ClipContent || len(n.Effects) > 0 || n.EffectiveOpacity() < 1 ||
		(n.BlendMode != "" && n.BlendMode != model.BlendNormal) {
		return true
	}
	for _, f := range n.Fills {
		if f.Visible() {
			return true
		}
	}
	for _, s := range n.Strokes {
		if s.Visible() {
			return true
		}
	}
	return false
}
