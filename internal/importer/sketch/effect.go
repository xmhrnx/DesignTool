package sketch

import (
	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// effects converts shadows, inner shadows and the blur of a style.
// Disabled shadows are kept hidden; a disabled blur is dropped, since
// Sketch stores one on nearly every layer.
func (c *converter) effects(s *wire.Style) []model.Effect {
	var out []model.Effect
	for _, sh := range s.Shadows {
		out = append(out, shadow(model.EffectDropShadow, sh))
	}
	for _, sh := range s.InnerShadows {
		out = append(out, shadow(model.EffectInnerShadow, sh))
	}
	if b := s.Blur; b != nil && b.IsEnabled {
		e := model.Effect{Type: model.EffectLayerBlur, Radius: b.Radius}
		switch b.Type {
		case wire.BlurBackground:
			e.Type = model.EffectBackgroundBlur
		case wire.BlurMotion, wire.BlurZoom:
			c.count("%d motion and zoom blurs were imported as layer blurs")
		}
		out = append(out, e)
	}
	return out
}

// shadow converts one shadow; its context opacity scales the color.
func shadow(t model.EffectType, sh wire.Shadow) model.Effect {
	return model.Effect{
		Type:    t,
		Color:   toColor(sh.Color).WithAlpha(opacityOf(sh.ContextSettings)),
		OffsetX: sh.OffsetX, OffsetY: sh.OffsetY,
		Radius: sh.BlurRadius, Spread: sh.Spread,
		Hidden: !sh.IsEnabled,
	}
}
