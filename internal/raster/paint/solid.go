package paint

// Solid is a shader that paints one color everywhere.
type Solid struct {
	// C is the premultiplied color.
	C Color
}

// Shade fills dst with the solid color.
func (s Solid) Shade(_, _ int, dst []Color) {
	for i := range dst {
		dst[i] = s.C
	}
}
