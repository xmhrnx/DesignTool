package model

// EffectType names a visual effect.
type EffectType string

// Effect types.
const (
	EffectDropShadow     EffectType = "DROP_SHADOW"
	EffectInnerShadow    EffectType = "INNER_SHADOW"
	EffectLayerBlur      EffectType = "LAYER_BLUR"
	EffectBackgroundBlur EffectType = "BACKGROUND_BLUR"
)

// Effect is a shadow or a blur.
type Effect struct {
	Type    EffectType `json:"type"`
	Color   Color      `json:"color,omitzero"`
	OffsetX float64    `json:"offsetX,omitempty"`
	OffsetY float64    `json:"offsetY,omitempty"`
	Radius  float64    `json:"radius,omitempty"` // blur radius
	Spread  float64    `json:"spread,omitempty"`
	Hidden  bool       `json:"hidden,omitempty"`
}

// DropShadow builds a drop shadow.
func DropShadow(c Color, x, y, blur, spread float64) Effect {
	return Effect{Type: EffectDropShadow, Color: c, OffsetX: x, OffsetY: y, Radius: blur, Spread: spread}
}
