package pdf

import (
	"math"

	"designtool/internal/codegen/pdf/content"
	"designtool/internal/codegen/pdf/shape"
	"designtool/internal/geom"
	"designtool/internal/model"
)

// shadowSteps is how many grown copies approximate a blurred shadow.
const shadowSteps = 6

// dropShadowsOf returns n's visible drop shadows.
func dropShadowsOf(n *model.Node) []model.Effect {
	var out []model.Effect
	for _, fx := range n.Effects {
		if !fx.Hidden && fx.Type == model.EffectDropShadow && fx.Color.A > 0 {
			out = append(out, fx)
		}
	}
	return out
}

// dropShadows draws n's drop shadows beneath it, in n's coordinates.
// PDF has no blur, so each shadow is approximated: the casting outline is
// grown by the spread and then by fractions of the blur radius, and the
// copies are stacked with opacities chosen so the coverage of each band
// follows the tail of the rasterizer's Gaussian (sigma = radius/2),
// reaching full strength inside the spread outline.
func (e *exporter) dropShadows(b *content.Builder, n *model.Node, opacity float64) error {
	list := dropShadowsOf(n)
	if len(list) == 0 {
		return nil
	}
	var caster geom.Path
	if err := addCaster(n, identity, true, &caster); err != nil {
		return err
	}
	if len(caster) == 0 {
		return nil
	}
	for _, fx := range list {
		if err := e.dropShadow(b, caster, fx, opacity); err != nil {
			return err
		}
	}
	return nil
}

// addCaster appends the outline that casts n's shadow, mapped by m: the
// layer's own shape when it paints, plus its visible children unless a
// painted clipping frame already covers them.
func addCaster(n *model.Node, m geom.Affine, top bool, out *geom.Path) error {
	if n.Hidden || (!top && n.EffectiveOpacity() <= 0) {
		return nil
	}
	painted := anyVisible(n.Fills) || anyVisible(n.Strokes)
	if painted {
		sh, err := shape.Of(n)
		if err != nil {
			return err
		}
		if sh != nil {
			*out = append(*out, sh.Path.Transform(m)...)
		}
	}
	if painted && n.ClipContent && n.Type.IsFrameLike() {
		return nil
	}
	for _, c := range n.Children {
		if err := addCaster(c, m.Mul(c.LocalTransform()), false, out); err != nil {
			return err
		}
	}
	return nil
}

// dropShadow draws one shadow of the caster outline.
func (e *exporter) dropShadow(b *content.Builder, caster geom.Path, fx model.Effect, opacity float64) error {
	spread, blur := math.Max(0, fx.Spread), math.Max(0, fx.Radius)
	steps := 1
	if blur > 0 {
		steps = shadowSteps
	}
	bounds := caster.Bounds().Inset(spread + blur + 1)
	outer := content.New()
	sigma := blur / 2
	prev := 0.0
	for j := 1; j <= steps; j++ {
		grow := spread + blur*float64(steps-j)/float64(steps)
		cover := 1.0
		if j < steps {
			mid := blur * (float64(steps-j) - 0.5) / float64(steps)
			cover = 0.5 * math.Erfc(mid/(sigma*math.Sqrt2))
		}
		// Compositing this copy at alpha over the copies before it brings
		// the total coverage inside it from prev to cover.
		alpha := 1 - (1-cover)/(1-prev)
		prev = cover
		layer := content.New()
		layer.FillRGB(fx.Color.R, fx.Color.G, fx.Color.B)
		layer.Path(caster, identity)
		if grow > 0 {
			layer.StrokeRGB(fx.Color.R, fx.Color.G, fx.Color.B)
			layer.LineWidth(2 * grow)
			layer.LineJoin(content.JoinRound)
			layer.FillStroke()
		} else {
			layer.Fill(false)
		}
		ref, err := e.form(layer, bounds, groupRGB)
		if err != nil {
			return err
		}
		outer.Save()
		e.alpha(outer, alpha)
		outer.XObject(e.res.xobject(ref, "Fm"))
		if err := outer.Restore(); err != nil {
			return err
		}
	}
	ref, err := e.form(outer, bounds, groupRGB)
	if err != nil {
		return err
	}
	b.Save()
	b.Concat(geom.Translate(fx.OffsetX, fx.OffsetY))
	e.alpha(b, fx.Color.A*opacity)
	b.XObject(e.res.xobject(ref, "Fm"))
	return b.Restore()
}
