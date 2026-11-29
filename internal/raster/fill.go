package raster

import (
	"image"

	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/internal/raster/canvas"
	"designtool/internal/raster/mask"
	"designtool/internal/raster/paint"
)

// fillMask rasterizes the interior of a shape under transform m.
func (r *renderer) fillMask(sh *shape, m geom.Affine, limit image.Rectangle) *mask.Mask {
	r.rast.Reset()
	for _, p := range sh.parts {
		r.rast.AddPath(p.path, m.Mul(p.m))
	}
	return r.rast.Fill(sh.rule, limit)
}

// paintAll composites each visible paint through coverage cov, in order.
func (r *renderer) paintAll(n *model.Node, paints []model.Paint, cov *mask.Mask, m geom.Affine, dst *canvas.Canvas) error {
	if cov.Empty() {
		return nil
	}
	toLocal := m.Invert()
	for _, p := range paints {
		sh, err := paint.New(p, n.W, n.H, toLocal, r.images(), paint.DefaultCache)
		if err != nil {
			return err
		}
		dst.FillMask(cov, sh, 1)
	}
	return nil
}
