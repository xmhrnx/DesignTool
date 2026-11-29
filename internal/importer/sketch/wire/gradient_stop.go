package wire

// GradientStop is one color stop of a gradient.
type GradientStop struct {
	Color    Color   `json:"color"`
	Position float64 `json:"position"`
}
