package figma

import (
	"designtool/internal/importer/figma/wire"
	"designtool/internal/model"
)

// effectTypes maps Figma effects to the model's.
var effectTypes = map[string]model.EffectType{
	"DROP_SHADOW": model.EffectDropShadow, "INNER_SHADOW": model.EffectInnerShadow,
	"LAYER_BLUR": model.EffectLayerBlur, "BACKGROUND_BLUR": model.EffectBackgroundBlur,
}

// effects converts shadows and blurs.
func (c *converter) effects(in []wire.Effect) []model.Effect {
	var out []model.Effect
	for _, e := range in {
		t, ok := effectTypes[e.Type]
		if !ok {
			c.warnf("effects of type %s were skipped", e.Type)
			continue
		}
		me := model.Effect{Type: t, Radius: e.Radius, Spread: e.Spread, Hidden: !isVisible(e.Visible)}
		if e.Color != nil {
			me.Color = *e.Color
		}
		if e.Offset != nil {
			me.OffsetX, me.OffsetY = e.Offset.X, e.Offset.Y
		}
		out = append(out, me)
	}
	return out
}
