package raster

import (
	"image"

	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/internal/raster/mask"
	"designtool/internal/raster/scan"
)

// strokeMask returns the coverage of n's stroke. Inside and outside
// strokes are drawn at twice the weight and cut by the fill coverage.
// Open shapes are always center-stroked.
func (r *renderer) strokeMask(n *model.Node, sh *shape, m geom.Affine, fill *mask.Mask, limit image.Rectangle) *mask.Mask {
	st := strokeStyle(n.Stroke)
	align := n.Stroke.Align
	if !sh.closed {
		align = model.StrokeCenter
	}
	if align == model.StrokeInside || align == model.StrokeOutside {
		st.Width *= 2
	}
	r.rast.Reset()
	for _, p := range sh.parts {
		r.rast.AddStroke(p.path, m.Mul(p.m), st)
	}
	sm := r.rast.Fill(scan.NonZero, limit)
	switch align {
	case model.StrokeInside:
		return sm.Intersect(fill)
	case model.StrokeOutside:
		sm.Subtract(fill)
	}
	return sm
}

// strokeStyle converts model stroke settings (weight 0 meaning 1).
func strokeStyle(s model.Stroke) scan.StrokeStyle {
	st := scan.StrokeStyle{Width: s.Weight, MiterLimit: 4}
	if st.Width == 0 {
		st.Width = 1
	}
	switch s.Cap {
	case model.CapRound:
		st.Cap = scan.RoundCap
	case model.CapSquare:
		st.Cap = scan.SquareCap
	}
	switch s.Join {
	case model.JoinRound:
		st.Join = scan.RoundJoin
	case model.JoinBevel:
		st.Join = scan.BevelJoin
	}
	if simpleDashes(s.Dashes) {
		st.Dashes = s.Dashes
	}
	return st
}

// simpleDashes reports whether a dash pattern is usable: non-empty, no
// negative lengths and a positive total.
func simpleDashes(d []float64) bool {
	total := 0.0
	for _, v := range d {
		if v < 0 {
			return false
		}
		total += v
	}
	return total > 0
}
