package raster

import (
	"fmt"
	"image"

	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/internal/raster/blur"
	"designtool/internal/raster/canvas"
	"designtool/internal/raster/mask"
	"designtool/internal/raster/scan"
)

// renderer walks a node tree and draws it; one is used per render.
type renderer struct {
	doc      *model.Document
	scale    float64
	rast     scan.Rasterizer
	sampling bool
}

// newRenderer prepares a renderer for a document at a device scale.
func newRenderer(doc *model.Document, scale float64) *renderer {
	return &renderer{doc: doc, scale: scale}
}

// images returns the document's encoded images by reference.
func (r *renderer) images() map[string][]byte {
	if r.doc == nil {
		return nil
	}
	return r.doc.Images
}

// drawNode draws n, whose local-to-device transform is m, onto dst
// limited by clip (nil for none). Nodes with opacity, a blend mode, drop
// shadows or a layer blur are drawn into an offscreen layer first.
func (r *renderer) drawNode(n *model.Node, m geom.Affine, dst *canvas.Canvas, clip *mask.Mask) error {
	if n.Hidden || n.EffectiveOpacity() <= 0 {
		return nil
	}
	if r.sampling && !touchesSample(n, m, dst.Rect, r.scale) {
		return nil
	}
	if err := r.backgroundBlur(n, m, dst, clip); err != nil {
		return err
	}
	fx := effectsOf(n)
	opacity := float32(n.EffectiveOpacity())
	blend := canvas.BlendOf(n.BlendMode)
	if opacity >= 1 && blend == canvas.Normal && len(fx.drop) == 0 && fx.layerBlur == 0 {
		return r.drawContent(n, m, dst, clip)
	}
	blurExt := fx.layerBlurExtent(r.scale)
	area := r.contentBounds(n, m).Inset(-blurExt)
	area = area.Intersect(dst.Rect.Inset(-(fx.shadowMargin(r.scale) + blurExt)))
	if area.Empty() {
		return nil
	}
	layer := canvas.New(area)
	if err := r.drawContent(n, m, layer, nil); err != nil {
		return err
	}
	if fx.layerBlur > 0 {
		layer = layer.Blur(blur.SigmaForRadius(fx.layerBlur * r.scale))
	}
	r.dropShadows(fx.drop, layer, dst, clip, opacity)
	if clip != nil {
		layer.MaskBy(clip)
	}
	dst.Composite(layer, opacity, blend)
	return nil
}

// drawContent draws n's own fills, inner shadows and strokes, then its
// children, without layer effects.
func (r *renderer) drawContent(n *model.Node, m geom.Affine, dst *canvas.Canvas, clip *mask.Mask) error {
	if err := r.drawShape(n, m, dst, clip); err != nil {
		return fmt.Errorf("raster: node %s: %w", n.ID, err)
	}
	if len(n.Children) == 0 {
		return nil
	}
	childClip := clip
	if n.ClipContent && n.Type.IsFrameLike() {
		childClip = r.frameClip(n, m, dst.Rect).Intersect(clip)
		if childClip.Empty() {
			return nil
		}
	}
	for _, c := range n.Children {
		if err := r.drawNode(c, m.Mul(c.LocalTransform()), dst, childClip); err != nil {
			return err
		}
	}
	return nil
}

// drawShape paints a node's fills, inner shadows and strokes.
func (r *renderer) drawShape(n *model.Node, m geom.Affine, dst *canvas.Canvas, clip *mask.Mask) error {
	hasFills := anyVisible(n.Fills)
	hasStrokes := anyVisible(n.Strokes) && n.Stroke.Weight >= 0
	fx := effectsOf(n)
	if !hasFills && !hasStrokes && len(fx.inner) == 0 {
		return nil
	}
	sh, err := r.shapeOf(n)
	if err != nil || sh == nil {
		return err
	}
	limit := dst.Rect
	if clip != nil {
		limit = limit.Intersect(clip.Rect)
	}
	fill := r.fillMask(sh, m, dst.Rect)
	if hasFills {
		if err := r.paintAll(n, n.Fills, fill.Intersect(clip), m, dst); err != nil {
			return err
		}
	}
	r.innerShadows(fx.inner, fill, dst, clip)
	if hasStrokes {
		sm := r.strokeMask(n, sh, m, fill, limit)
		if err := r.paintAll(n, n.Strokes, sm.Intersect(clip), m, dst); err != nil {
			return err
		}
	}
	return nil
}

// frameClip returns the coverage of a frame's (rounded) box.
func (r *renderer) frameClip(n *model.Node, m geom.Affine, limit image.Rectangle) *mask.Mask {
	r.rast.Reset()
	r.rast.AddPath(geom.RoundRectPath(geom.Rect{W: n.W, H: n.H}, n.Radii()), m)
	return r.rast.Fill(scan.NonZero, limit)
}

// anyVisible reports whether any paint draws something.
func anyVisible(ps []model.Paint) bool {
	for _, p := range ps {
		if p.Visible() {
			return true
		}
	}
	return false
}
