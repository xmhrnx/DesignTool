package canvas

import "designtool/internal/model"

// Blend is a separable blend mode for compositing layers.
type Blend uint8

const (
	// Normal is plain source-over.
	Normal Blend = iota
	// Multiply darkens by multiplying colors.
	Multiply
	// Screen lightens by inverting, multiplying and inverting.
	Screen
	// Overlay multiplies or screens depending on the backdrop.
	Overlay
	// Darken keeps the darker color.
	Darken
	// Lighten keeps the lighter color.
	Lighten
)

// BlendOf maps a model blend mode to a Blend (unknown modes are Normal).
func BlendOf(m model.BlendMode) Blend {
	switch m {
	case model.BlendMultiply:
		return Multiply
	case model.BlendScreen:
		return Screen
	case model.BlendOverlay:
		return Overlay
	case model.BlendDarken:
		return Darken
	case model.BlendLighten:
		return Lighten
	}
	return Normal
}

// mix returns B(cb, cs) for straight (non-premultiplied) channel values.
func (b Blend) mix(cb, cs float32) float32 {
	switch b {
	case Multiply:
		return cb * cs
	case Screen:
		return cb + cs - cb*cs
	case Overlay:
		if cb <= 0.5 {
			return 2 * cb * cs
		}
		return 1 - 2*(1-cb)*(1-cs)
	case Darken:
		return min(cb, cs)
	case Lighten:
		return max(cb, cs)
	}
	return cs
}
