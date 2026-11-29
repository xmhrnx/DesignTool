package render

import (
	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"designtool/internal/model"
)

// shadowLayers is how many translucent copies approximate a blur.
const shadowLayers = 8

// dropShadows paints a layer's drop shadows behind it: the outline grown
// by the spread, drawn several times grown and faded to fake the blur.
func (pt *painter) dropShadows(n *model.Node) {
	for _, e := range n.Effects {
		if e.Hidden || e.Type != model.EffectDropShadow || e.Color.A == 0 {
			continue
		}
		t := op.Affine(f32.AffineId().Offset(f32.Pt(float32(e.OffsetX), float32(e.OffsetY)))).Push(pt.ops)
		layers := shadowLayers
		if e.Radius <= 0.5 {
			layers = 1
		}
		alpha := e.Color.A / float64(layers) * 1.6
		for i := 0; i < layers; i++ {
			f := 0.0
			if layers > 1 {
				f = float64(i)/float64(layers-1) - 0.5
			}
			grow := e.Spread + f*e.Radius
			shape := Outline(n, grow)
			if len(shape) == 0 {
				continue
			}
			st := clip.Outline{Path: pathSpec(pt.ops, shape)}.Op().Push(pt.ops)
			c := e.Color
			c.A = min(1, alpha)
			paint.ColorOp{Color: nrgba(c, 1)}.Add(pt.ops)
			paint.PaintOp{}.Add(pt.ops)
			st.Pop()
		}
		t.Pop()
	}
}

// innerShadows paints inner shadows as faded strokes inside the shape.
func (pt *painter) innerShadows(n *model.Node) {
	for _, e := range n.Effects {
		if e.Hidden || e.Type != model.EffectInnerShadow || e.Color.A == 0 {
			continue
		}
		shape := Outline(n, 0)
		if len(shape) == 0 {
			continue
		}
		clipSt := clip.Outline{Path: pathSpec(pt.ops, shape)}.Op().Push(pt.ops)
		t := op.Affine(f32.AffineId().Offset(f32.Pt(float32(e.OffsetX), float32(e.OffsetY)))).Push(pt.ops)
		layers := shadowLayers
		for i := 0; i < layers; i++ {
			w := (e.Radius + e.Spread) * float64(i+1) / float64(layers) * 2
			st := clip.Stroke{Path: pathSpec(pt.ops, shape), Width: float32(max(w, 1))}.Op().Push(pt.ops)
			c := e.Color
			c.A = e.Color.A / float64(layers)
			paint.ColorOp{Color: nrgba(c, 1)}.Add(pt.ops)
			paint.PaintOp{}.Add(pt.ops)
			st.Pop()
		}
		t.Pop()
		clipSt.Pop()
	}
}
