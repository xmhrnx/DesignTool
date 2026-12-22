package render

import (
	"image/color"

	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// drawNode records a layer and its children in its parent's coordinates.
// skip is a layer not to draw (the text being edited).
func (pt *painter) drawNode(n *model.Node, text *TextEngine, skip *model.Node) {
	if n.Hidden || n == skip {
		return
	}
	local := n.LocalTransform()
	world := pt.m.Mul(local)
	if pt.unseen(n, world) {
		return
	}
	parent := pt.m
	pt.m = world
	defer func() { pt.m = parent }()
	if pt.hairline == 0 && pt.batched(n) {
		return
	}
	if pt.hairline > 0 || drawsItself(n) {
		pt.flush()
	}
	if pt.hairline > 0 {
		pt.drawOutline(n, text, skip)
		return
	}
	if o := n.EffectiveOpacity(); o < 1 {
		defer paint.PushOpacity(pt.ops, float32(o)).Pop()
	}
	if pt.speck(n, world) {
		return
	}
	if len(n.Effects) > 0 {
		pt.inLayer(func() { pt.dropShadows(n) })
	}
	if n.Type == model.TypeText {
		pt.inLayer(func() { pt.drawText(n, text) })
		pt.strokes(n)
		return
	}
	// Rectangular clips go directly to Gio without constructing a path.
	var shape geom.Path
	rect := squareBox(n, pt.scale)
	fill := len(n.Fills) > 0 && !IsOpenPath(n)
	if !rect && (fill || (n.ClipContent && len(n.Children) > 0)) {
		shape = pt.outline(n, 0)
	}
	hasShape := rect || len(shape) > 0
	if fill && hasShape {
		st := pt.pushShape(n, shape)
		for _, f := range n.Fills {
			if f.Visible() {
				pt.fill(f, n.W, n.H)
			}
		}
		st.Pop()
	}
	if len(n.Effects) > 0 {
		pt.inLayer(func() { pt.innerShadows(n) })
	}
	if len(n.Children) > 0 {
		var cl clip.Stack
		if n.ClipContent && hasShape {
			cl = pt.pushShape(n, shape)
		}
		for _, c := range n.Children {
			pt.drawNode(c, text, skip)
		}
		pt.flush()
		if n.ClipContent && hasShape {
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

// outlineInk is the color of outline mode.
var outlineInk = color.NRGBA{R: 0x55, G: 0x55, B: 0x60, A: 0xff}

// drawOutline draws a layer as a hairline (text as glyphs) and its
// children, in its own coordinates already pushed.
func (pt *painter) drawOutline(n *model.Node, text *TextEngine, skip *model.Node) {
	if n.Type == model.TypeText {
		pt.inLayer(func() { text.paint(pt.ops, n, paint.ColorOp{Color: outlineInk}, nil) })
	} else if shape := Outline(n, 0); len(shape) > 0 && n.Type != model.TypeGroup {
		st := pt.pushStroke(func() clip.PathSpec { return openPathSpec(pt.ops, shape) }, pt.hairline)
		paint.ColorOp{Color: outlineInk}.Add(pt.ops)
		paint.PaintOp{}.Add(pt.ops)
		st.Pop()
	}
	for _, c := range n.Children {
		pt.drawNode(c, text, skip)
	}
}
