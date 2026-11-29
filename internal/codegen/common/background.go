package common

import "designtool/internal/model"

// BackgroundKind is the kind of a background layer.
type BackgroundKind int

// Background kinds.
const (
	BgSolid BackgroundKind = iota
	BgLinear
	BgRadial
	BgImage
)

// Background is one fill layer. Colors already include the paint's
// opacity.
type Background struct {
	Kind BackgroundKind
	// Color is the solid color; ColorVar the variable bound to it.
	Color    model.Color
	ColorVar string
	// Angle (CSS degrees) and Stops describe gradients.
	Angle float64
	Stops []model.ColorStop
	// ImageURI is a data: URI for image fills; ScaleMode how it fits.
	ImageURI  string
	ScaleMode model.ScaleMode
}

// MainColor is the color that best stands for the layer: the solid
// color, or a gradient's first stop. Used where only one color fits.
func (b Background) MainColor() model.Color {
	if b.Kind != BgSolid && len(b.Stops) > 0 {
		return b.Stops[0].Color
	}
	return b.Color
}
