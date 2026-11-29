package raster

import (
	"fmt"

	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/internal/raster/blur"
	"designtool/internal/raster/canvas"
	"designtool/internal/raster/mask"
)

// backgroundBlur blurs what is already drawn on dst beneath n's shape.
func (r *renderer) backgroundBlur(n *model.Node, m geom.Affine, dst *canvas.Canvas, clip *mask.Mask) error {
	fx := effectsOf(n)
	if fx.backgroundBlur <= 0 {
		return nil
	}
	sh, err := r.shapeOf(n)
	if err != nil {
		return fmt.Errorf("raster: node %s: %w", n.ID, err)
	}
	if sh == nil {
		return nil
	}
	fm := r.fillMask(sh, m, dst.Rect).Intersect(clip)
	if fm.Empty() {
		return nil
	}
	s := sigma(fx.backgroundBlur, r.scale)
	src := dst.Crop(fm.Rect.Inset(-blur.Extent(s))).Blur(s)
	dst.Paste(src, fm)
	return nil
}
