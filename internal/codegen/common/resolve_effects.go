package common

import "designtool/internal/model"

// resolveEffects turns visible effects into shadows and blurs, taking
// a shared effect style when the layer has one.
func (r *Resolver) resolveEffects(n *model.Node, _ bool, s *Style) error {
	effects := n.Effects
	if st := r.doc.Style(n.EffectStyleID); n.EffectStyleID != "" && st != nil {
		effects = st.Effects
	}
	for _, e := range effects {
		if e.Hidden {
			continue
		}
		switch e.Type {
		case model.EffectDropShadow, model.EffectInnerShadow:
			s.Shadows = append(s.Shadows, Shadow{
				X: e.OffsetX, Y: e.OffsetY, Blur: e.Radius, Spread: e.Spread,
				Color: e.Color, Inset: e.Type == model.EffectInnerShadow,
			})
		case model.EffectLayerBlur:
			s.Blur = e.Radius
		case model.EffectBackgroundBlur:
			s.BackdropBlur = e.Radius
		}
	}
	return nil
}
