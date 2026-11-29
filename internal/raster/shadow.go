package raster

import (
	"math"

	"designtool/internal/model"
	"designtool/internal/raster/canvas"
	"designtool/internal/raster/mask"
	"designtool/internal/raster/paint"
)

// dropShadows draws the shadows cast by a rendered layer onto dst: the
// layer's alpha is grown by the spread, blurred and offset.
func (r *renderer) dropShadows(list []model.Effect, layer, dst *canvas.Canvas, clip *mask.Mask, opacity float32) {
	if len(list) == 0 {
		return
	}
	alpha := layer.Alpha()
	for _, e := range list {
		sm := alpha.Morph(int(math.Round(e.Spread * r.scale)))
		sm = sm.Blur(sigma(e.Radius, r.scale))
		if sm == alpha {
			sm = sm.Clone()
		}
		sm.Translate(int(math.Round(e.OffsetX*r.scale)), int(math.Round(e.OffsetY*r.scale)))
		dst.FillMask(sm.Intersect(clip), paint.Solid{C: paint.Premul(e.Color, 1)}, opacity)
	}
}

// innerShadows draws inner shadows inside a shape's fill coverage: the
// outside of the shape, grown by the spread, blurred and offset, then
// cut back to the shape.
func (r *renderer) innerShadows(list []model.Effect, fill *mask.Mask, dst *canvas.Canvas, clip *mask.Mask) {
	if fill.Empty() {
		return
	}
	for _, e := range list {
		reach := int(math.Ceil((math.Abs(e.OffsetX)+math.Abs(e.OffsetY)+math.Abs(e.Spread))*r.scale)) + 2
		outside := mask.Full(fill.Rect.Inset(-reach))
		outside.Subtract(fill)
		sm := outside.Morph(int(math.Round(e.Spread * r.scale)))
		sm = sm.Blur(sigma(e.Radius, r.scale))
		if sm == outside {
			sm = sm.Clone()
		}
		sm.Translate(int(math.Round(e.OffsetX*r.scale)), int(math.Round(e.OffsetY*r.scale)))
		dst.FillMask(sm.Intersect(fill).Intersect(clip), paint.Solid{C: paint.Premul(e.Color, 1)}, 1)
	}
}
