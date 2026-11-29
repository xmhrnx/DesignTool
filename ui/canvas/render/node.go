package render

import (
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"designtool/internal/model"
)

// drawNode records a layer and its children in its parent's coordinates.
// skip is a layer not to draw (the text being edited).
func (pt *painter) drawNode(n *model.Node, text *TextEngine, skip *model.Node) {
	if n.Hidden || n == skip {
		return
	}
	t := op.Affine(affine(n.LocalTransform())).Push(pt.ops)
	defer t.Pop()
	if o := n.EffectiveOpacity(); o < 1 {
		defer paint.PushOpacity(pt.ops, float32(o)).Pop()
	}
	pt.dropShadows(n)
	if n.Type == model.TypeText {
		pt.drawText(n, text)
		pt.strokes(n)
		return
	}
	shape := Outline(n, 0)
	if len(shape) > 0 && !IsOpenPath(n) && len(n.Fills) > 0 {
		st := clip.Outline{Path: pathSpec(pt.ops, shape)}.Op().Push(pt.ops)
		for _, f := range n.Fills {
			if f.Visible() {
				pt.fill(f, n.W, n.H)
			}
		}
		st.Pop()
	}
	pt.innerShadows(n)
	if len(n.Children) > 0 {
		var cl clip.Stack
		if n.ClipContent && len(shape) > 0 {
			cl = clip.Outline{Path: pathSpec(pt.ops, shape)}.Op().Push(pt.ops)
		}
		for _, c := range n.Children {
			pt.drawNode(c, text, skip)
		}
		if n.ClipContent && len(shape) > 0 {
			cl.Pop()
		}
	}
	pt.strokes(n)
}

// drawText paints a text layer with its first visible fill.
func (pt *painter) drawText(n *model.Node, text *TextEngine) {
	for _, f := range n.Fills {
		if f.Visible() {
			c := f.Color
			if f.Type != model.PaintSolid && len(f.Stops) > 0 {
				c = f.Stops[0].Color
			}
			text.paint(pt.ops, n, paint.ColorOp{Color: nrgba(c, f.EffectiveOpacity())}, nil)
			return
		}
	}
}
