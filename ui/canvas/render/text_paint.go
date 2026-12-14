package render

import (
	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// paint draws a text layer's glyphs in its own coordinates.
func (t *TextEngine) paint(ops *op.Ops, n *model.Node, fill paint.ColorOp, under func()) {
	if n.Text == nil || n.Text.Characters == "" {
		return
	}
	st := n.Text.Style
	maxW := n.W
	if n.Text.AutoResize == model.TextAutoWidth || n.Text.AutoResize == "" {
		maxW = 0
	}
	l := t.layout(n.Text.Characters, st, maxW)
	dy := float32(0)
	switch st.VAlign {
	case model.TextMiddle:
		dy = float32((n.H - l.height) / 2)
	case model.TextBottom:
		dy = float32(n.H - l.height)
	}
	size := float32(st.EffectiveSize())
	for _, line := range l.lines {
		off := line.origin.Add(f32.Pt(0, dy))
		tr := op.Affine(f32.AffineId().Offset(off)).Push(ops)
		path := t.shaper.Shape(line.glyphs)
		outline := clip.Outline{Path: path}.Op().Push(ops)
		fill.Add(ops)
		paint.PaintOp{}.Add(ops)
		outline.Pop()
		if call := t.shaper.Bitmaps(line.glyphs); call != (op.CallOp{}) {
			call.Add(ops)
		}
		tr.Pop()
		decorate(ops, st, line, off, size, fill)
	}
	_ = under
}

// decorate draws underlines and strike-throughs.
func decorate(ops *op.Ops, st model.TextStyle, line textLine, off f32.Point, size float32, fill paint.ColorOp) {
	var y float32
	switch st.Decoration {
	case model.DecorationUnderline:
		y = off.Y + size*0.12
	case model.DecorationStrike:
		y = off.Y - size*0.3
	default:
		return
	}
	th := max(1, size/16)
	r := geom.Rect{X: float64(off.X), Y: float64(y), W: float64(line.width), H: float64(th)}
	st2 := clip.Outline{Path: pathSpec(ops, geom.RoundRectPath(r, [4]float64{}))}.Op().Push(ops)
	fill.Add(ops)
	paint.PaintOp{}.Add(ops)
	st2.Pop()
}

// Label paints s at screen position p (top left) in pixels, size px
// high, and returns its width. For canvas overlays.
func (t *TextEngine) Label(ops *op.Ops, s string, p f32.Point, size float32, c paint.ColorOp, weight int) float32 {
	st := model.TextStyle{FontSize: float64(size), FontWeight: weight}
	l := t.layout(s, st, 0)
	for _, line := range l.lines {
		tr := op.Affine(f32.AffineId().Offset(p.Add(line.origin))).Push(ops)
		outline := clip.Outline{Path: t.shaper.Shape(line.glyphs)}.Op().Push(ops)
		c.Add(ops)
		paint.PaintOp{}.Add(ops)
		outline.Pop()
		tr.Pop()
	}
	return float32(l.width)
}
