package pdf

import (
	"fmt"

	"designtool/internal/codegen/pdf/content"
	"designtool/internal/codegen/pdf/shape"
	"designtool/internal/model"
)

// drawNode draws n into b, whose CTM is n's parent coordinate space.
// Layers with opacity or a blend mode are drawn as a transparency group
// so overlapping children composite first.
func (e *exporter) drawNode(b *content.Builder, n *model.Node) error {
	if n.Hidden || n.EffectiveOpacity() <= 0 {
		return nil
	}
	opacity := n.EffectiveOpacity()
	blend := blendName(n.BlendMode)
	b.Save()
	b.Concat(n.LocalTransform())
	if err := e.dropShadows(b, n, opacity); err != nil {
		return err
	}
	if opacity >= 1 && blend == "" {
		if err := e.drawContent(b, n); err != nil {
			return err
		}
		return b.Restore()
	}
	fb := content.New()
	if err := e.drawContent(fb, n); err != nil {
		return err
	}
	bbox, err := e.extent(n)
	if err != nil {
		return err
	}
	ref, err := e.form(fb, bbox, groupRGB)
	if err != nil {
		return err
	}
	b.ExtGState(e.res.extGState(extKey{fillAlpha: opacity, strokeAlpha: opacity, blend: blend}))
	b.XObject(e.res.xobject(ref, "Fm"))
	return b.Restore()
}

// drawContent draws n's own fills and strokes, then its children (cut to
// the frame when it clips content), in n's box coordinates.
func (e *exporter) drawContent(b *content.Builder, n *model.Node) error {
	if err := e.drawShape(b, n); err != nil {
		return fmt.Errorf("pdf: node %s: %w", n.ID, err)
	}
	if len(n.Children) == 0 {
		return nil
	}
	clip := n.ClipContent && n.Type.IsFrameLike()
	if clip {
		b.Save()
		b.Path(shape.FrameClip(n), identity)
		b.Clip(false)
	}
	for _, c := range n.Children {
		if err := e.drawNode(b, c); err != nil {
			return err
		}
	}
	if clip {
		return b.Restore()
	}
	return nil
}

// drawShape paints a layer's fills, then its strokes.
func (e *exporter) drawShape(b *content.Builder, n *model.Node) error {
	hasFills := anyVisible(n.Fills)
	hasStrokes := anyVisible(n.Strokes) && n.Stroke.Weight >= 0
	if !hasFills && !hasStrokes {
		return nil
	}
	sh, err := shape.Of(n)
	if err != nil || sh == nil {
		return err
	}
	if hasFills {
		reg := e.regionOf(sh)
		for _, p := range n.Fills {
			if err := e.fill(b, n, sh, reg, p); err != nil {
				return err
			}
		}
	}
	if hasStrokes {
		return e.strokes(b, n, sh)
	}
	return nil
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
