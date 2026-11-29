package raster

import (
	"math"

	"designtool/internal/model"
	"designtool/internal/raster/blur"
)

// effectSet is a node's visible effects grouped by kind. Blur radii are
// in design units.
type effectSet struct {
	drop, inner    []model.Effect
	layerBlur      float64
	backgroundBlur float64
}

// effectsOf collects the visible effects of n.
func effectsOf(n *model.Node) effectSet {
	var fx effectSet
	for _, e := range n.Effects {
		if e.Hidden {
			continue
		}
		switch e.Type {
		case model.EffectDropShadow:
			if e.Color.A > 0 {
				fx.drop = append(fx.drop, e)
			}
		case model.EffectInnerShadow:
			if e.Color.A > 0 {
				fx.inner = append(fx.inner, e)
			}
		case model.EffectLayerBlur:
			fx.layerBlur = math.Max(fx.layerBlur, e.Radius)
		case model.EffectBackgroundBlur:
			fx.backgroundBlur = math.Max(fx.backgroundBlur, e.Radius)
		}
	}
	return fx
}

// sigma converts an effect blur radius in design units to a device-pixel
// Gaussian standard deviation.
func sigma(radius, scale float64) float64 {
	return blur.SigmaForRadius(math.Max(0, radius) * scale)
}

// layerBlurExtent is how far, in device pixels, the layer blur spreads.
func (fx effectSet) layerBlurExtent(scale float64) int {
	return blur.Extent(sigma(fx.layerBlur, scale))
}

// shadowMargin is how far, in device pixels, drop shadows reach beyond
// the content that casts them.
func (fx effectSet) shadowMargin(scale float64) int {
	m := 0
	for _, e := range fx.drop {
		reach := (math.Max(math.Abs(e.OffsetX), math.Abs(e.OffsetY)) + math.Max(0, e.Spread)) * scale
		m = max(m, int(math.Ceil(reach))+blur.Extent(sigma(e.Radius, scale))+1)
	}
	return m
}

// margin is how far, in device pixels, all effects of a node reach
// beyond its content.
func (fx effectSet) margin(scale float64) int {
	return fx.shadowMargin(scale) + fx.layerBlurExtent(scale)
}
