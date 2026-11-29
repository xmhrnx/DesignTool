package model

// PaintType says how a fill or stroke paints.
type PaintType string

// Paint types.
const (
	PaintSolid  PaintType = "SOLID"
	PaintLinear PaintType = "GRADIENT_LINEAR"
	PaintRadial PaintType = "GRADIENT_RADIAL"
	PaintImage  PaintType = "IMAGE"
)

// ScaleMode says how an image paint fills its layer.
type ScaleMode string

// Image scale modes.
const (
	ScaleFill    ScaleMode = "FILL"
	ScaleFit     ScaleMode = "FIT"
	ScaleCrop    ScaleMode = "CROP"
	ScaleTile    ScaleMode = "TILE"
	ScaleStretch ScaleMode = "STRETCH"
)

// Paint is one fill or stroke layer.
type Paint struct {
	Type    PaintType `json:"type"`
	Color   Color     `json:"color,omitzero"`
	Opacity float64   `json:"opacity,omitempty"` // 0 means 1
	Hidden  bool      `json:"hidden,omitempty"`
	// Gradients: stops along the gradient and the angle in degrees
	// (CSS convention: 180 is top to bottom).
	Stops []ColorStop `json:"stops,omitempty"`
	Angle float64     `json:"angle,omitempty"`
	// Images: the hash of the image in Document.Images.
	ImageRef  string    `json:"imageRef,omitempty"`
	ScaleMode ScaleMode `json:"scaleMode,omitempty"`
	// Variable bound to the color of a solid paint.
	ColorVar string `json:"colorVar,omitempty"`
}

// ColorStop is one stop of a gradient.
type ColorStop struct {
	Position float64 `json:"position"`
	Color    Color   `json:"color"`
}

// Solid builds a solid paint.
func Solid(c Color) Paint { return Paint{Type: PaintSolid, Color: c} }

// SolidHex builds a solid paint from a hex color.
func SolidHex(hex string) Paint { return Solid(MustColor(hex)) }

// LinearGradient builds a linear gradient at angle (degrees, CSS
// convention) through colors spread evenly.
func LinearGradient(angle float64, colors ...Color) Paint {
	p := Paint{Type: PaintLinear, Angle: angle}
	for i, c := range colors {
		pos := 0.0
		if len(colors) > 1 {
			pos = float64(i) / float64(len(colors)-1)
		}
		p.Stops = append(p.Stops, ColorStop{Position: pos, Color: c})
	}
	return p
}

// EffectiveOpacity returns the paint's opacity, 1 when unset.
func (p Paint) EffectiveOpacity() float64 {
	if p.Opacity == 0 {
		return 1
	}
	return p.Opacity
}

// Visible reports whether the paint draws anything.
func (p Paint) Visible() bool {
	return !p.Hidden && (p.Type != PaintSolid || p.Color.A > 0)
}
